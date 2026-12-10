package capture

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadOrCreateCAStable(t *testing.T) {
	dir := t.TempDir()

	ca1, err := LoadOrCreateCA(dir)
	if err != nil {
		t.Fatalf("first load: %v", err)
	}
	ca2, err := LoadOrCreateCA(dir)
	if err != nil {
		t.Fatalf("second load: %v", err)
	}
	if ca1.cert.SerialNumber.Cmp(ca2.cert.SerialNumber) != 0 {
		t.Fatal("ca should be stable across reloads")
	}
	if _, err := os.Stat(filepath.Join(dir, caCertFile)); err != nil {
		t.Fatalf("ca cert file missing: %v", err)
	}
}

func TestLeafForHost(t *testing.T) {
	ca, err := LoadOrCreateCA(t.TempDir())
	if err != nil {
		t.Fatalf("load ca: %v", err)
	}
	leaf, err := ca.LeafForHost("gf2-gacha-record-cn")
	if err != nil {
		t.Fatalf("leaf: %v", err)
	}
	leafCert, err := x509.ParseCertificate(leaf.Certificate[0])
	if err != nil {
		t.Fatalf("parse leaf: %v", err)
	}
	if err := leafCert.VerifyHostname("gf2-gacha-record-cn"); err != nil {
		t.Fatalf("leaf hostname: %v", err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca.cert)
	if _, err := leafCert.Verify(x509.VerifyOptions{Roots: roots, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err != nil {
		t.Fatalf("leaf verify: %v", err)
	}
}

func TestIsGachaHost(t *testing.T) {
	cases := map[string]bool{
		"gf2-gacha-record":          true,
		"gf2-gacha-record-cn":       true,
		"gf2-gacha-record-us":       true,
		"gf2-gacha-record-intl:443": true,
		"GF2-Gacha-Record-JP":       true,
		"example.com":               false,
		"gf2-gacha.evil.com":        false,
		"127.0.0.1:8080":            false,
	}
	for host, want := range cases {
		if got := IsGachaHost(host); got != want {
			t.Errorf("IsGachaHost(%q) = %v, want %v", host, got, want)
		}
	}
}

// startBackend 启动一个回显 Authorization 与查询串的明文后端。
func startBackend(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Echo-Auth", r.Header.Get("Authorization"))
		_, _ = io.WriteString(w, "backend-ok:"+r.URL.RawQuery)
	}))
	t.Cleanup(backend.Close)
	u, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatalf("parse backend url: %v", err)
	}
	return backend, u.Host
}

func testCAPool(t *testing.T, ca *CA) *x509.CertPool {
	t.Helper()
	pemBytes, err := os.ReadFile(ca.CertPEMPath())
	if err != nil {
		t.Fatalf("read ca pem: %v", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pemBytes) {
		t.Fatal("failed to append ca pem")
	}
	return pool
}

// TestMITMCapture 模拟游戏通过代理访问抽卡接口，验证凭证被捕获且请求被正确转发。
func TestMITMCapture(t *testing.T) {
	_, backendHost := startBackend(t)

	ca, err := LoadOrCreateCA(t.TempDir())
	if err != nil {
		t.Fatalf("load ca: %v", err)
	}

	directTransport := &http.Transport{
		Proxy: func(*http.Request) (*url.URL, error) { return nil, nil },
	}
	forward := func(req *http.Request) (*http.Response, error) {
		req.URL.Scheme = "http"
		req.URL.Host = backendHost
		req.Host = backendHost
		return directTransport.RoundTrip(req)
	}

	srv, err := newServer(ca, nil, forward)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	defer srv.Close()

	proxyURL, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", srv.Port()))
	client := &http.Client{
		Transport: &http.Transport{
			Proxy:           http.ProxyURL(proxyURL),
			TLSClientConfig: &tls.Config{RootCAs: testCAPool(t, ca)},
		},
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("POST", "https://gf2-gacha-record-cn/list?type_id=1", strings.NewReader("type_id=1"))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer test-token")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("request through proxy: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status %d: %s", resp.StatusCode, body)
	}
	if got := string(body); got != "backend-ok:type_id=1" {
		t.Fatalf("unexpected body %q", got)
	}
	if got := resp.Header.Get("X-Echo-Auth"); got != "Bearer test-token" {
		t.Fatalf("authorization not forwarded, got %q", got)
	}

	select {
	case captured := <-srv.Captured():
		if captured.URL != "https://gf2-gacha-record-cn/list?type_id=1" {
			t.Errorf("captured url = %q", captured.URL)
		}
		if captured.Authorization != "Bearer test-token" {
			t.Errorf("captured authorization = %q", captured.Authorization)
		}
		if captured.Host != "gf2-gacha-record-cn" {
			t.Errorf("captured host = %q", captured.Host)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("nothing captured")
	}
}

// TestTunnelNonGacha 验证非抽卡域名的 CONNECT 隧道透传。
func TestTunnelNonGacha(t *testing.T) {
	_, backendHost := startBackend(t)

	ca, err := LoadOrCreateCA(t.TempDir())
	if err != nil {
		t.Fatalf("load ca: %v", err)
	}
	srv, err := NewServer(ca, nil)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	defer srv.Close()

	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", srv.Port()), 3*time.Second)
	if err != nil {
		t.Fatalf("dial proxy: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))

	fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", backendHost, backendHost)
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatalf("connect response: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("connect status = %d", resp.StatusCode)
	}

	fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", backendHost)
	resp2, err := http.ReadResponse(br, &http.Request{Method: "GET"})
	if err != nil {
		t.Fatalf("tunneled response: %v", err)
	}
	body, _ := io.ReadAll(resp2.Body)
	if !strings.Contains(string(body), "backend-ok:") {
		t.Fatalf("unexpected tunneled body %q", body)
	}
}
