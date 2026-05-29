package security

import (
	"net"
	"testing"
)

func withResolver(t *testing.T, m map[string][]net.IP) {
	t.Helper()
	orig := LookupIP
	LookupIP = func(host string) ([]net.IP, error) {
		if ips, ok := m[host]; ok {
			return ips, nil
		}
		return nil, &net.DNSError{Err: "not found", Name: host}
	}
	t.Cleanup(func() { LookupIP = orig })
}

func TestValidateOutboundHost(t *testing.T) {
	withResolver(t, map[string][]net.IP{
		"engine.e6data.com": {net.ParseIP("203.0.113.10")},
		"rebind.evil.com":   {net.ParseIP("10.0.0.5")},     // DNS rebinding to private
		"metadata.evil.com": {net.ParseIP("169.254.169.254")},
		"selfhosted.local":  {net.ParseIP("10.1.2.3")},
	})

	tests := []struct {
		name         string
		host         string
		allowPrivate bool
		allowlist    []string
		wantErr      bool
	}{
		{"public host ok", "engine.e6data.com", false, nil, false},
		{"public IP literal ok", "203.0.113.10", false, nil, false},
		{"loopback literal blocked", "127.0.0.1", false, nil, true},
		{"unspecified blocked", "0.0.0.0", false, nil, true},
		{"metadata blocked even if private allowed", "metadata.evil.com", true, nil, true},
		{"dns rebinding to private blocked", "rebind.evil.com", false, nil, true},
		{"private allowed for self-hosted", "selfhosted.local", true, nil, false},
		{"allowlist miss blocked", "engine.e6data.com", false, []string{"other.host"}, true},
		{"allowlist hit ok", "engine.e6data.com", false, []string{"engine.e6data.com"}, false},
		{"host with port rejected", "engine.e6data.com:443", false, nil, true},
		{"empty host rejected", "", false, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateOutboundHost(tt.host, tt.allowPrivate, tt.allowlist)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateOutboundHost(%q) err=%v, wantErr=%v", tt.host, err, tt.wantErr)
			}
		})
	}
}

func TestIsMetadataIP(t *testing.T) {
	if !isMetadataIP(net.ParseIP("169.254.169.254")) {
		t.Fatal("expected IMDS IP to be flagged")
	}
	if isMetadataIP(net.ParseIP("8.8.8.8")) {
		t.Fatal("public DNS should not be flagged as metadata")
	}
}
