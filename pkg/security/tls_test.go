package security

import (
	"crypto/x509"
	"testing"
	"time"
)

func TestBuildClientTLSConfigDefaults(t *testing.T) {
	cfg, err := BuildClientTLSConfig("", false, "engine.e6data.com")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MinVersion != 0x0303 { // TLS 1.2
		t.Fatalf("expected TLS 1.2 floor, got %x", cfg.MinVersion)
	}
	if cfg.InsecureSkipVerify {
		t.Fatal("verification must be on by default")
	}
	if cfg.ServerName != "engine.e6data.com" {
		t.Fatalf("unexpected server name %q", cfg.ServerName)
	}
}

func TestBuildClientTLSConfigBadCA(t *testing.T) {
	if _, err := BuildClientTLSConfig("not-a-pem", false, "h"); err == nil {
		t.Fatal("expected error for invalid CA PEM")
	}
}

func TestCertExpiryWarning(t *testing.T) {
	now := time.Date(2026, 5, 29, 0, 0, 0, 0, time.UTC)
	mk := func(notAfter time.Time) []*x509.Certificate {
		return []*x509.Certificate{{NotAfter: notAfter}}
	}

	if w := CertExpiryWarning(mk(now.Add(365*24*time.Hour)), now, 14*24*time.Hour); w != "" {
		t.Fatalf("healthy cert should not warn, got %q", w)
	}
	if w := CertExpiryWarning(mk(now.Add(3*24*time.Hour)), now, 14*24*time.Hour); w == "" {
		t.Fatal("expected soon-to-expire warning")
	}
	if w := CertExpiryWarning(mk(now.Add(-time.Hour)), now, 14*24*time.Hour); w == "" {
		t.Fatal("expected expired warning")
	}
	if w := CertExpiryWarning(nil, now, time.Hour); w != "" {
		t.Fatal("no certs should not warn")
	}
}
