package security

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"testing"
	"time"
)

// startTLSServer launches a local TLS listener presenting a self-signed cert
// expiring at notAfter, returning host/port and a stop func.
func startTLSServer(t *testing.T, notAfter time.Time) (string, int, func()) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     notAfter,
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				_ = c.(*tls.Conn).Handshake()
			}(conn)
		}
	}()
	addr := ln.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port, func() { _ = ln.Close() }
}

func TestInspectServerCertWarnsOnExpiry(t *testing.T) {
	host, port, stop := startTLSServer(t, time.Now().Add(72*time.Hour))
	defer stop()

	w := InspectServerCert(context.Background(), host, port, "", true /*skipVerify: self-signed*/, 14*24*time.Hour)
	if w == "" {
		t.Fatal("expected an expiry warning for a cert expiring in 72h within a 14d window")
	}
}

func TestInspectServerCertHealthy(t *testing.T) {
	host, port, stop := startTLSServer(t, time.Now().Add(365*24*time.Hour))
	defer stop()

	if w := InspectServerCert(context.Background(), host, port, "", true, 14*24*time.Hour); w != "" {
		t.Fatalf("healthy cert should not warn, got %q", w)
	}
}

func TestInspectServerCertNonFatalOnDialError(t *testing.T) {
	// Nothing is listening on this port; must return "" rather than error/panic.
	if w := InspectServerCert(context.Background(), "127.0.0.1", 1, "", true, time.Hour); w != "" {
		t.Fatalf("expected empty string on dial failure, got %q", w)
	}
}
