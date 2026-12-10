package capture

import (
	"bufio"
	"crypto/tls"
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
)

const (
	gachaHostPrefix = "gf2-gacha-record"
	idleTimeout     = 3 * time.Minute
	dialTimeout     = 10 * time.Second
)

// Captured 是从游戏 HTTPS 请求中捕获到的抽卡记录接口凭证。
type Captured struct {
	URL           string // 完整的接口地址，如 https://gf2-gacha-record-cn/list?xxx
	Authorization string // 请求头 Authorization 中的访问令牌
	Host          string
}

// IsGachaHost 判断主机名是否为抽卡记录接口域名。
func IsGachaHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return strings.Contains(host, gachaHostPrefix)
}

// Server 是一个本地 HTTP(S) 正向代理：
//   - 对抽卡记录域名执行 TLS 中间人解密，捕获请求 URL 与 Authorization 后原样转发；
//   - 其余流量仅建立隧道透传，不解密。
type Server struct {
	ln       net.Listener
	ca       *CA
	upstream *url.URL
	captured chan Captured
	forward  func(*http.Request) (*http.Response, error)

	mu     sync.Mutex
	conns  map[net.Conn]struct{}
	closed bool
}

// NewServer 启动监听 127.0.0.1 随机端口的代理。upstream 为需要级联的上级代理（可为 nil）。
func NewServer(ca *CA, upstream *url.URL) (*Server, error) {
	transport := &http.Transport{
		Proxy:               nil, // 见下方注释：nil 表示使用环境变量代理；无上级代理时也保持该行为
		TLSHandshakeTimeout: dialTimeout,
		DialContext:         (&net.Dialer{Timeout: dialTimeout}).DialContext,
		ForceAttemptHTTP2:   false,
	}
	if upstream != nil {
		transport.Proxy = http.ProxyURL(upstream)
	}
	return newServer(ca, upstream, func(req *http.Request) (*http.Response, error) {
		return transport.RoundTrip(req)
	})
}

func newServer(ca *CA, upstream *url.URL, forward func(*http.Request) (*http.Response, error)) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, errors.Wrap(err, "failed to listen for capture proxy")
	}
	s := &Server{
		ln:       ln,
		ca:       ca,
		upstream: upstream,
		captured: make(chan Captured, 16),
		forward:  forward,
		conns:    map[net.Conn]struct{}{},
	}
	go s.acceptLoop()
	return s, nil
}

// Port 返回代理监听端口。
func (s *Server) Port() int {
	return s.ln.Addr().(*net.TCPAddr).Port
}

// Captured 返回捕获结果通道。
func (s *Server) Captured() <-chan Captured {
	return s.captured
}

// Close 关闭监听器与所有已建立的连接。
func (s *Server) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	ln := s.ln
	conns := make([]net.Conn, 0, len(s.conns))
	for c := range s.conns {
		conns = append(conns, c)
	}
	s.mu.Unlock()

	ln.Close()
	for _, c := range conns {
		c.Close()
	}
	return nil
}

func (s *Server) acceptLoop() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			c.Close()
			return
		}
		s.conns[c] = struct{}{}
		s.mu.Unlock()
		go s.handleConn(c)
	}
}

func (s *Server) forget(c net.Conn) {
	s.mu.Lock()
	delete(s.conns, c)
	s.mu.Unlock()
}

func (s *Server) handleConn(c net.Conn) {
	defer func() {
		s.forget(c)
		c.Close()
	}()

	_ = c.SetDeadline(time.Now().Add(idleTimeout))
	br := bufio.NewReader(c)
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}

	if req.Method == http.MethodConnect {
		s.handleConnect(c, br, req)
		return
	}
	s.handlePlain(c, req)
}

// handleConnect 处理 CONNECT 隧道：抽卡域名走中间人解密，其余域名透传。
func (s *Server) handleConnect(c net.Conn, br *bufio.Reader, req *http.Request) {
	target := req.Host
	if _, _, err := net.SplitHostPort(target); err != nil {
		target += ":443"
	}
	host := stripPort(target)

	if IsGachaHost(target) {
		leaf, err := s.ca.LeafForHost(host)
		if err != nil {
			writeError(c, "Internal Server Error")
			return
		}
		if _, err := io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
			return
		}
		s.mitm(c, br, host, leaf)
		return
	}

	// 非目标域名：先拨号成功再回 200，避免客户端把失败响应当成隧道数据
	var upstream net.Conn
	var err error
	if s.upstream != nil {
		upstream, err = dialViaUpstream(s.upstream, target)
	} else {
		upstream, err = net.DialTimeout("tcp", target, dialTimeout)
	}
	if err != nil {
		writeError(c, "Bad Gateway")
		return
	}
	if _, err := io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		upstream.Close()
		return
	}
	s.tunnel(c, br, upstream)
}

// mitm 解密到抽卡域名的 HTTPS 流量，捕获凭证后把请求原样转发给真实服务器。
func (s *Server) mitm(c net.Conn, br *bufio.Reader, host string, leaf tls.Certificate) {
	// 客户端可能在收到 200 之前就把 TLS 数据发了过来，这些字节仍缓冲在 br 中，
	// 因此 TLS 层必须优先从 br 读取。
	raw := &bufferedConn{Conn: c, reader: br}
	tlsConn := tls.Server(raw, &tls.Config{
		Certificates: []tls.Certificate{leaf},
		NextProtos:   []string{"http/1.1"}, // 强制 HTTP/1.1，简化转发
		MinVersion:   tls.VersionTLS12,
	})
	_ = tlsConn.SetDeadline(time.Now().Add(30 * time.Second))
	if err := tlsConn.Handshake(); err != nil {
		return
	}
	_ = tlsConn.SetDeadline(time.Time{})

	_ = tlsConn.SetReadDeadline(time.Now().Add(idleTimeout))
	ireq, err := http.ReadRequest(bufio.NewReader(tlsConn))
	if err != nil {
		return
	}
	_ = tlsConn.SetReadDeadline(time.Time{})

	s.serveTunneledRequest(tlsConn, ireq, host)
}

func (s *Server) serveTunneledRequest(client net.Conn, req *http.Request, host string) {
	fullURL := "https://" + host + req.RequestURI

	if IsGachaHost(host) && strings.HasPrefix(req.URL.Path, "/list") {
		if auth := req.Header.Get("Authorization"); auth != "" {
			s.offer(Captured{URL: fullURL, Authorization: auth, Host: host})
		}
	}

	// 改写为客户端请求形式，供 Transport 转发
	req.URL = &url.URL{Scheme: "https", Host: host, Path: req.URL.Path, RawQuery: req.URL.RawQuery}
	req.RequestURI = ""
	req.Host = host
	req.Header.Del("Proxy-Connection")

	resp, err := s.forward(req)
	if err != nil {
		req.Body.Close()
		writeError(client, "Bad Gateway")
		return
	}
	defer resp.Body.Close()
	defer req.Body.Close()

	// 强制 Connection: close，避免在劫持连接上处理 keep-alive 复用
	resp.Close = true
	resp.Header.Set("Connection", "close")
	resp.Proto = "HTTP/1.1"
	resp.ProtoMajor = 1
	resp.ProtoMinor = 1
	_ = resp.Write(client)
}

// handlePlain 处理非 CONNECT 的明文 HTTP 代理请求（游戏基本不会用到，兜底实现）。
func (s *Server) handlePlain(c net.Conn, req *http.Request) {
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}

	if IsGachaHost(host) && strings.HasPrefix(req.URL.Path, "/list") {
		if auth := req.Header.Get("Authorization"); auth != "" {
			scheme := req.URL.Scheme
			if scheme == "" {
				scheme = "http"
			}
			s.offer(Captured{URL: scheme + "://" + host + req.RequestURI, Authorization: auth, Host: host})
		}
	}

	req.RequestURI = ""
	req.Header.Del("Proxy-Connection")

	resp, err := s.forward(req)
	if err != nil {
		if req.Body != nil {
			req.Body.Close()
		}
		writeError(c, "Bad Gateway")
		return
	}
	defer resp.Body.Close()
	if req.Body != nil {
		defer req.Body.Close()
	}

	resp.Close = true
	resp.Header.Set("Connection", "close")
	resp.Proto = "HTTP/1.1"
	resp.ProtoMajor = 1
	resp.ProtoMinor = 1
	_ = resp.Write(c)
}

// tunnel 为非目标域名建立透明 TCP 隧道（可级联到上级代理）。
func (s *Server) tunnel(client net.Conn, br *bufio.Reader, upstream net.Conn) {
	defer upstream.Close()
	defer client.Close()

	go func() {
		_, _ = io.Copy(upstream, br)
		if tcp, ok := upstream.(*net.TCPConn); ok {
			tcp.CloseWrite()
		}
	}()
	_, _ = io.Copy(client, upstream)
	if tcp, ok := client.(*net.TCPConn); ok {
		tcp.CloseWrite()
	}
}

func (s *Server) offer(c Captured) {
	select {
	case s.captured <- c:
	default:
	}
}

func writeError(c net.Conn, status string) {
	_, _ = io.WriteString(c, "HTTP/1.1 "+status+"\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
}

func stripPort(hostport string) string {
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return h
	}
	return hostport
}

// dialViaUpstream 通过上级 HTTP 代理建立 CONNECT 隧道。
func dialViaUpstream(upstream *url.URL, target string) (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", upstream.Host, dialTimeout)
	if err != nil {
		return nil, err
	}

	req := &http.Request{
		Method: http.MethodConnect,
		URL:    &url.URL{Opaque: target},
		Host:   target,
		Header: http.Header{},
	}
	if upstream.User != nil {
		if pw, ok := upstream.User.Password(); ok {
			raw := base64.StdEncoding.EncodeToString([]byte(upstream.User.Username() + ":" + pw))
			req.Header.Set("Proxy-Authorization", "Basic "+raw)
		}
	}
	if err := req.Write(conn); err != nil {
		conn.Close()
		return nil, err
	}

	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		conn.Close()
		return nil, err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		conn.Close()
		return nil, errors.Errorf("upstream proxy CONNECT failed: %s", resp.Status)
	}
	return &bufferedConn{Conn: conn, reader: br}, nil
}

type bufferedConn struct {
	net.Conn
	reader io.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	return c.reader.Read(p)
}
