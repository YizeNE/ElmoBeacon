package capture

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/pkg/errors"
)

const (
	caCertFile   = "ca.crt"
	caKeyFile    = "ca.key"
	caCommonName = "ElmoBeacon Capture CA"
	caValidity   = 10 * 365 * 24 * time.Hour
	leafValidity = 365 * 24 * time.Hour
)

// CA 是内置抓包使用的本地根证书，负责为被拦截的域名签发叶子证书。
type CA struct {
	dir  string
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
	der  []byte

	mu    sync.Mutex
	leafs map[string]tls.Certificate
}

// LoadOrCreateCA 加载目录中的根证书，不存在（或已损坏/过期）时重新生成。
func LoadOrCreateCA(dir string) (*CA, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, errors.Wrap(err, "failed to create capture cert dir")
	}

	certPath := filepath.Join(dir, caCertFile)
	keyPath := filepath.Join(dir, caKeyFile)

	if certPEM, err := os.ReadFile(certPath); err == nil {
		if keyPEM, err := os.ReadFile(keyPath); err == nil {
			if ca, err := parseCA(certPEM, keyPEM); err == nil {
				return ca, nil
			}
		}
	}

	ca, certPEM, keyPEM, err := createCA()
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		return nil, errors.Wrap(err, "failed to write ca cert")
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return nil, errors.Wrap(err, "failed to write ca key")
	}
	ca.dir = dir
	return ca, nil
}

func createCA() (*CA, []byte, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, errors.Wrap(err, "failed to generate ca key")
	}

	serial, err := randSerial()
	if err != nil {
		return nil, nil, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: caCommonName, Organization: []string{"MccWiki"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(caValidity),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, nil, errors.Wrap(err, "failed to create ca certificate")
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, nil, errors.Wrap(err, "failed to parse created ca certificate")
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, nil, nil, errors.Wrap(err, "failed to marshal ca key")
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	return &CA{cert: cert, key: key, der: der, leafs: map[string]tls.Certificate{}}, certPEM, keyPEM, nil
}

func parseCA(certPEM, keyPEM []byte) (*CA, error) {
	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil || certBlock.Type != "CERTIFICATE" {
		return nil, errors.New("invalid ca cert pem")
	}
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse ca cert")
	}
	if !cert.IsCA || cert.Subject.CommonName != caCommonName {
		return nil, errors.New("certificate is not the capture ca")
	}
	if cert.NotAfter.Before(time.Now().Add(24 * time.Hour)) {
		return nil, errors.New("capture ca expired")
	}

	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return nil, errors.New("invalid ca key pem")
	}
	key, err := x509.ParseECPrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse ca key")
	}

	return &CA{cert: cert, key: key, der: certBlock.Bytes, leafs: map[string]tls.Certificate{}}, nil
}

// CertPEMPath 返回根证书 PEM 文件路径（用于安装到系统证书库）。
func (ca *CA) CertPEMPath() string {
	return filepath.Join(ca.dir, caCertFile)
}

// LeafForHost 为指定域名签发（并缓存）服务端证书。
func (ca *CA) LeafForHost(host string) (tls.Certificate, error) {
	ca.mu.Lock()
	defer ca.mu.Unlock()

	if cached, ok := ca.leafs[host]; ok {
		return cached, nil
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, errors.Wrap(err, "failed to generate leaf key")
	}
	serial, err := randSerial()
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: host},
		DNSNames:              []string{host},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(leafValidity),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.cert, &key.PublicKey, ca.key)
	if err != nil {
		return tls.Certificate{}, errors.Wrap(err, "failed to create leaf certificate")
	}

	leaf := tls.Certificate{
		Certificate: [][]byte{der, ca.der},
		PrivateKey:  key,
	}
	ca.leafs[host] = leaf
	return leaf, nil
}

func randSerial() (*big.Int, error) {
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, errors.Wrap(err, "failed to generate serial")
	}
	return serial, nil
}
