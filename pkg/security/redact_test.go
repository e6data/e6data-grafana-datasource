package security

import (
	"errors"
	"strings"
	"testing"
)

func TestRedactorMasksKnownSecret(t *testing.T) {
	r := NewRedactor("super-secret-token-value")
	out := r.String("connecting with token super-secret-token-value to host")
	if strings.Contains(out, "super-secret-token-value") {
		t.Fatalf("known secret leaked: %q", out)
	}
	if !strings.Contains(out, redactionMask) {
		t.Fatalf("expected mask in output: %q", out)
	}
}

func TestRedactorMasksPatterns(t *testing.T) {
	r := NewRedactor()
	cases := []string{
		"Authorization: Bearer abc.def.ghi",
		"password=hunter2",
		`{"accessToken":"leaky","host":"x"}`,
	}
	for _, c := range cases {
		out := r.String(c)
		if strings.Contains(out, "hunter2") || strings.Contains(out, "abc.def.ghi") || strings.Contains(out, "leaky") {
			t.Fatalf("pattern not redacted: %q -> %q", c, out)
		}
	}
}

func TestRedactorPreservesJSONKey(t *testing.T) {
	r := NewRedactor()
	out := r.String(`{"accessToken":"leaky"}`)
	if !strings.Contains(out, `"accessToken":"`) {
		t.Fatalf("expected key preserved, got %q", out)
	}
}

func TestRedactorErrorNilSafe(t *testing.T) {
	r := NewRedactor("secret123")
	if r.Error(nil) != nil {
		t.Fatal("expected nil for nil error")
	}
	err := r.Error(errors.New("auth failed for token secret123"))
	if strings.Contains(err.Error(), "secret123") {
		t.Fatalf("secret leaked in error: %v", err)
	}
}

func TestRedactorIgnoresShortValues(t *testing.T) {
	r := NewRedactor("ab") // too short to mask safely
	out := r.String("abracadabra")
	if out != "abracadabra" {
		t.Fatalf("short secret should not be masked, got %q", out)
	}
}
