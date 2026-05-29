package security

import (
	"regexp"
	"strings"
)

const redactionMask = "***REDACTED***"

// redactRule masks a secret-shaped substring while preserving its label so logs
// stay debuggable. Rules are applied in order; earlier rules consume the value
// so later, broader rules cannot re-match it.
type redactRule struct {
	re   *regexp.Regexp
	repl string
}

var redactRules = []redactRule{
	// JSON: "accessToken":"value" -> "accessToken":"***REDACTED***"
	{
		regexp.MustCompile(`(?i)("(?:accesstoken|password|cacert|secret|apikey|token)"\s*:\s*")[^"]*(")`),
		`${1}` + redactionMask + `${2}`,
	},
	// Authorization header, value possibly "Bearer xxx".
	{
		regexp.MustCompile(`(?i)\b(authorization)(\s*[:=]\s*)(?:bearer\s+)?\S+`),
		`${1}${2}` + redactionMask,
	},
	// key=value / key: value for common secret keys.
	{
		regexp.MustCompile(`(?i)\b(access[_-]?token|password|passwd|secret|api[_-]?key)(\s*[:=]\s*)\S+`),
		`${1}${2}` + redactionMask,
	},
	// Inline bearer token not attached to an Authorization label.
	{
		regexp.MustCompile(`(?i)\b(bearer)\s+[A-Za-z0-9._~+/=\-]+`),
		`${1} ` + redactionMask,
	},
}

// Redactor scrubs known secret values and secret-shaped patterns from strings
// before they reach logs, errors, telemetry, or the query inspector.
type Redactor struct {
	secrets []string
}

// NewRedactor builds a redactor for the given known-secret values. Empty and
// very short values are ignored to avoid masking benign text.
func NewRedactor(secrets ...string) *Redactor {
	r := &Redactor{}
	for _, s := range secrets {
		if len(s) >= 4 {
			r.secrets = append(r.secrets, s)
		}
	}
	return r
}

// String returns s with all known secrets and secret-shaped patterns masked.
func (r *Redactor) String(s string) string {
	if s == "" {
		return s
	}
	for _, secret := range r.secrets {
		s = strings.ReplaceAll(s, secret, redactionMask)
	}
	for _, rule := range redactRules {
		s = rule.re.ReplaceAllString(s, rule.repl)
	}
	return s
}

// Error returns a copy of err with its message redacted. nil-safe.
func (r *Redactor) Error(err error) error {
	if err == nil {
		return nil
	}
	return redactedError{msg: r.String(err.Error())}
}

type redactedError struct{ msg string }

func (e redactedError) Error() string { return e.msg }
