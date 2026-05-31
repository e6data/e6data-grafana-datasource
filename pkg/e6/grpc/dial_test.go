package grpc

import (
	"testing"
)

func TestDialInsecure(t *testing.T) {
	// grpc.NewClient is lazy: no socket is opened, so Dial succeeds without a server.
	c, err := Dial(Config{Host: "engine.example.com", Port: 443, TLSEnabled: false, Cluster: "c"})
	if err != nil {
		t.Fatalf("insecure dial: %v", err)
	}
	defer func() { _ = c.Close() }()
	if c.conn == nil {
		t.Fatal("expected a connection handle")
	}
}

func TestDialTLS(t *testing.T) {
	c, err := Dial(Config{Host: "engine.example.com", Port: 443, TLSEnabled: true, Cluster: "c"})
	if err != nil {
		t.Fatalf("tls dial: %v", err)
	}
	defer func() { _ = c.Close() }()
}

func TestDialBadCA(t *testing.T) {
	_, err := Dial(Config{Host: "h", Port: 443, TLSEnabled: true, CACert: "not-a-pem-cert"})
	if err == nil {
		t.Fatal("expected error for invalid CA cert")
	}
}

func TestCloseNilConn(t *testing.T) {
	c := newClientWithStub(Config{}, &fakeEngine{})
	if err := c.Close(); err != nil { // no conn set in stub client
		t.Fatalf("Close with nil conn: %v", err)
	}
}
