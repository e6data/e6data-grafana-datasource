package security

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"strconv"
	"time"
)

// BuildClientTLSConfig produces a TLS config for dialing the e6data engine.
//
// Secure defaults: TLS 1.2 floor and full verification. A custom CA bundle (PEM)
// is appended to the system roots. Verification can be disabled only via an
// explicit skipVerify opt-in (the caller is expected to log a warning).
func BuildClientTLSConfig(caCertPEM string, skipVerify bool, serverName string) (*tls.Config, error) {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		ServerName:         serverName,
		InsecureSkipVerify: skipVerify, //nolint:gosec // gated behind explicit operator opt-in
	}

	if caCertPEM != "" {
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM([]byte(caCertPEM)) {
			return nil, fmt.Errorf("failed to parse custom CA certificate (expected PEM)")
		}
		cfg.RootCAs = pool
	}
	return cfg, nil
}

// InspectServerCert dials host:port over TLS and returns a cert-expiry warning
// (empty when healthy). It is best-effort and non-fatal: any dial/handshake
// error yields an empty string, since CheckHealth's primary signal is the gRPC
// Ping — this only adds an early heads-up about an expiring certificate.
func InspectServerCert(ctx context.Context, host string, port int, caCertPEM string, skipVerify bool, within time.Duration) string {
	cfg, err := BuildClientTLSConfig(caCertPEM, skipVerify, host)
	if err != nil {
		return ""
	}
	dialer := &tls.Dialer{Config: cfg}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return ""
	}
	defer func() { _ = conn.Close() }()
	tconn, ok := conn.(*tls.Conn)
	if !ok {
		return ""
	}
	return CertExpiryWarning(tconn.ConnectionState().PeerCertificates, time.Now(), within)
}

// CertExpiryWarning inspects peer certificates and returns a human-readable
// warning if the leaf certificate is expired or expires within `within`. It
// returns an empty string when the certificate is healthy. This is surfaced in
// CheckHealth so operators learn about expiry before it breaks dashboards.
func CertExpiryWarning(certs []*x509.Certificate, now time.Time, within time.Duration) string {
	if len(certs) == 0 {
		return ""
	}
	leaf := certs[0]
	switch {
	case now.After(leaf.NotAfter):
		return fmt.Sprintf("server certificate expired on %s", leaf.NotAfter.UTC().Format(time.RFC3339))
	case now.Add(within).After(leaf.NotAfter):
		return fmt.Sprintf("server certificate expires soon (%s)", leaf.NotAfter.UTC().Format(time.RFC3339))
	default:
		return ""
	}
}
