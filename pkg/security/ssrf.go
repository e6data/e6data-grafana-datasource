// Package security holds the cross-cutting controls the plugin must enforce
// before touching the network or emitting logs: SSRF validation, TLS setup, and
// secret redaction.
package security

import (
	"fmt"
	"net"
	"strings"
)

// LookupIP resolves a host to IPs. It is a package var so tests can inject a
// deterministic resolver and exercise the DNS-rebinding guard.
var LookupIP = net.LookupIP

// metadataIPs are cloud instance-metadata endpoints that must never be reachable
// from a data source, regardless of other settings.
var metadataIPs = []net.IP{
	net.ParseIP("169.254.169.254"), // AWS/GCP/Azure IMDS
	net.ParseIP("fd00:ec2::254"),   // AWS IMDSv6
	net.ParseIP("100.100.100.200"), // Alibaba Cloud
}

// ValidateOutboundHost enforces SSRF policy on a configured host.
//
//   - If allowlist is non-empty, host must match an entry (case-insensitive).
//   - Cloud metadata endpoints are ALWAYS rejected.
//   - Unless allowPrivate is true, loopback/link-local/private/unspecified/
//     multicast addresses are rejected.
//
// The host is resolved and every returned IP is checked, which closes the
// DNS-rebinding hole where a public name resolves to an internal address.
func ValidateOutboundHost(host string, allowPrivate bool, allowlist []string) error {
	host = strings.TrimSpace(host)
	if host == "" {
		return fmt.Errorf("host is empty")
	}
	if strings.Contains(host, ":") && net.ParseIP(host) == nil {
		// Reject host:port or malformed inputs; callers pass a bare host.
		return fmt.Errorf("host must not include a port or scheme")
	}

	if len(allowlist) > 0 && !inAllowlist(host, allowlist) {
		return fmt.Errorf("host %q is not in the configured allowlist", host)
	}

	var ips []net.IP
	if literal := net.ParseIP(host); literal != nil {
		ips = []net.IP{literal}
	} else {
		resolved, err := LookupIP(host)
		if err != nil {
			return fmt.Errorf("could not resolve host: %w", err)
		}
		if len(resolved) == 0 {
			return fmt.Errorf("host %q resolved to no addresses", host)
		}
		ips = resolved
	}

	for _, ip := range ips {
		if isMetadataIP(ip) {
			return fmt.Errorf("host resolves to a blocked metadata endpoint")
		}
		if allowPrivate {
			continue
		}
		if reason := disallowedReason(ip); reason != "" {
			return fmt.Errorf("host resolves to a %s address; enable 'allow private networks' for self-hosted clusters", reason)
		}
	}
	return nil
}

func inAllowlist(host string, allowlist []string) bool {
	for _, a := range allowlist {
		if strings.EqualFold(strings.TrimSpace(a), host) {
			return true
		}
	}
	return false
}

func isMetadataIP(ip net.IP) bool {
	for _, m := range metadataIPs {
		if m != nil && m.Equal(ip) {
			return true
		}
	}
	return false
}

// disallowedReason returns a non-empty category if the IP is in a range that is
// blocked by default.
func disallowedReason(ip net.IP) string {
	switch {
	case ip.IsLoopback():
		return "loopback"
	case ip.IsUnspecified():
		return "unspecified"
	case ip.IsLinkLocalUnicast(), ip.IsLinkLocalMulticast():
		return "link-local"
	case ip.IsMulticast():
		return "multicast"
	case ip.IsPrivate():
		return "private"
	default:
		return ""
	}
}
