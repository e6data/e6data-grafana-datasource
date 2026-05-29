// Package models defines the data source configuration and query models, plus
// their validation. All secrets live in SecureJSONData and never round-trip to
// the browser.
package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// Default tuning values applied when the operator leaves a field blank.
const (
	DefaultPort            = 443
	DefaultQueryTimeout    = 5 * time.Minute
	DefaultMaxRows         = 1_000_000
	DefaultMaxBatchBytes   = 256 << 20 // 256 MiB hard ceiling per result fetch
	DefaultDialTimeout     = 15 * time.Second
	DefaultMaxConcurrent   = 10
	DefaultRetries         = 4
	DefaultMetadataCacheTTL = 60 * time.Second
	maxIdentifierLen       = 256
	maxHostLen             = 255
)

// Settings is the fully parsed, validated data source configuration.
type Settings struct {
	// Connection
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Database    string `json:"database"`
	Catalog     string `json:"catalog"`
	ClusterName string `json:"clusterName"`
	Username    string `json:"username"`

	// TLS
	TLSEnabled    bool `json:"tlsEnabled"`
	TLSSkipVerify bool `json:"tlsSkipVerify"`

	// Tuning
	QueryTimeoutSeconds  int `json:"queryTimeoutSeconds"`
	DialTimeoutSeconds   int `json:"dialTimeoutSeconds"`
	MaxRows              int `json:"maxRows"`
	MaxBatchBytes        int `json:"maxBatchBytes"`
	MaxConcurrentQueries int `json:"maxConcurrentQueries"`

	// Resilience (parity with the Grafana Databricks datasource).
	Retries           int `json:"retries"`           // transient-failure retry attempts
	RetryPauseSeconds int `json:"retryPauseSeconds"`  // fixed delay between retries (0 = backoff)

	// Metadata cache TTL for catalogs/schemas/tables/columns (0 disables).
	MetadataCacheTTLSeconds int `json:"metadataCacheTtlSeconds"`

	// DefaultQueryFormat seeds new panels ("table" or "time_series").
	DefaultQueryFormat string `json:"defaultQueryFormat"`

	// Debug enables verbose (redacted) backend logging.
	Debug bool `json:"debug"`

	// SSRF: optional explicit allowlist of permitted hostnames. When set, the
	// configured Host must match an entry. Loopback/link-local/metadata are
	// always blocked unless AllowPrivateNetworks is enabled (self-hosted).
	HostAllowlist        []string `json:"hostAllowlist"`
	AllowPrivateNetworks bool     `json:"allowPrivateNetworks"`

	// Secrets (decrypted, never serialized back to the client).
	AccessToken string `json:"-"`
	CACert      string `json:"-"`
}

// jsonData is the on-disk shape of the non-secret config.
type jsonData Settings

// LoadSettings parses and validates an instance's settings. Secrets are read
// from the already-decrypted secure map provided by Grafana.
func LoadSettings(s backend.DataSourceInstanceSettings) (*Settings, error) {
	var jd jsonData
	if len(s.JSONData) > 0 {
		if err := json.Unmarshal(s.JSONData, &jd); err != nil {
			return nil, fmt.Errorf("invalid jsonData: %w", err)
		}
	}
	out := Settings(jd)

	out.AccessToken = s.DecryptedSecureJSONData["accessToken"]
	out.CACert = s.DecryptedSecureJSONData["caCert"]

	out.applyDefaults()
	if err := out.Validate(); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Settings) applyDefaults() {
	if s.Port == 0 {
		s.Port = DefaultPort
	}
	if s.QueryTimeoutSeconds == 0 {
		s.QueryTimeoutSeconds = int(DefaultQueryTimeout.Seconds())
	}
	if s.DialTimeoutSeconds == 0 {
		s.DialTimeoutSeconds = int(DefaultDialTimeout.Seconds())
	}
	if s.MaxRows == 0 {
		s.MaxRows = DefaultMaxRows
	}
	if s.MaxBatchBytes == 0 {
		s.MaxBatchBytes = DefaultMaxBatchBytes
	}
	if s.MaxConcurrentQueries == 0 {
		s.MaxConcurrentQueries = DefaultMaxConcurrent
	}
	if s.Retries == 0 {
		s.Retries = DefaultRetries
	}
	if s.MetadataCacheTTLSeconds == 0 {
		s.MetadataCacheTTLSeconds = int(DefaultMetadataCacheTTL.Seconds())
	}
	if s.DefaultQueryFormat == "" {
		s.DefaultQueryFormat = "table"
	}
	s.Host = strings.TrimSpace(s.Host)
}

// QueryTimeout returns the configured per-query timeout.
func (s *Settings) QueryTimeout() time.Duration {
	return time.Duration(s.QueryTimeoutSeconds) * time.Second
}

// DialTimeout returns the configured connection dial timeout.
func (s *Settings) DialTimeout() time.Duration {
	return time.Duration(s.DialTimeoutSeconds) * time.Second
}

// RetryPause returns the fixed delay between retries (0 means use backoff).
func (s *Settings) RetryPause() time.Duration {
	return time.Duration(s.RetryPauseSeconds) * time.Second
}

// MetadataCacheTTL returns the metadata cache lifetime (0 disables caching).
func (s *Settings) MetadataCacheTTL() time.Duration {
	return time.Duration(s.MetadataCacheTTLSeconds) * time.Second
}

// Validate enforces structural constraints before any network use. It never
// includes secret values in error messages.
func (s *Settings) Validate() error {
	if s.Host == "" {
		return fmt.Errorf("host is required")
	}
	if len(s.Host) > maxHostLen || strings.ContainsAny(s.Host, " \t\r\n/\\@") {
		return fmt.Errorf("host contains invalid characters or is too long")
	}
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	if s.Username == "" {
		return fmt.Errorf("username is required")
	}
	if s.AccessToken == "" {
		return fmt.Errorf("access token is required")
	}
	for _, f := range []struct {
		name, val string
	}{
		{"database", s.Database},
		{"catalog", s.Catalog},
		{"cluster name", s.ClusterName},
	} {
		if err := validateIdentifier(f.name, f.val); err != nil {
			return err
		}
	}
	if s.QueryTimeoutSeconds < 0 || s.DialTimeoutSeconds < 0 {
		return fmt.Errorf("timeouts must be non-negative")
	}
	if s.MaxRows < 0 || s.MaxBatchBytes < 0 {
		return fmt.Errorf("limits must be non-negative")
	}
	if s.Retries < 0 || s.RetryPauseSeconds < 0 || s.MetadataCacheTTLSeconds < 0 {
		return fmt.Errorf("retries, retry pause, and cache TTL must be non-negative")
	}
	switch s.DefaultQueryFormat {
	case "", "table", "time_series":
	default:
		return fmt.Errorf("defaultQueryFormat must be 'table' or 'time_series'")
	}
	if s.CACert != "" && !strings.Contains(s.CACert, "BEGIN CERTIFICATE") {
		return fmt.Errorf("CA certificate must be PEM-encoded")
	}
	return nil
}

// validateIdentifier permits empty values (optional fields) but rejects control
// characters and anything that could be used to inject into the wire protocol or
// gRPC metadata headers.
func validateIdentifier(name, v string) error {
	if v == "" {
		return nil
	}
	if len(v) > maxIdentifierLen {
		return fmt.Errorf("%s is too long (max %d)", name, maxIdentifierLen)
	}
	for _, r := range v {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%s contains control characters", name)
		}
	}
	return nil
}
