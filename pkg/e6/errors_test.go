package e6

import (
	"context"
	"errors"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestClassifyGRPCCodes(t *testing.T) {
	cases := []struct {
		code codes.Code
		want Category
	}{
		{codes.Unauthenticated, CategoryAuth},
		{codes.PermissionDenied, CategoryAuthz},
		{codes.InvalidArgument, CategoryValidation},
		{codes.DeadlineExceeded, CategoryTimeout},
		{codes.ResourceExhausted, CategoryRateLimit},
		{codes.Unavailable, CategoryNetwork},
		{codes.Canceled, CategoryQuery},
		{codes.Internal, CategoryEngine},
	}
	for _, c := range cases {
		got := Classify(status.Error(c.code, "boom"))
		if got.Category != c.want {
			t.Fatalf("code %v => %v, want %v", c.code, got.Category, c.want)
		}
	}
}

func TestClassifyClusterSuspended(t *testing.T) {
	// e6data returns suspended-cluster as Unavailable+"cluster is suspended".
	// We route that to CategoryClusterSuspended so the panel shows an
	// actionable message ("wake it from the e6data console") rather than the
	// generic "Could not reach the engine".
	err := status.Error(codes.Unavailable, "status: 503, cluster is suspended")
	got := Classify(err)
	if got.Category != CategoryClusterSuspended {
		t.Fatalf("suspended => %v, want CategoryClusterSuspended", got.Category)
	}
	if msg := got.Error(); !strings.Contains(strings.ToLower(msg), "suspended") {
		t.Fatalf("Error() should surface the suspended cluster hint, got %q", msg)
	}
}

func TestClassifyContext(t *testing.T) {
	if Classify(context.DeadlineExceeded).Category != CategoryTimeout {
		t.Fatal("deadline should be timeout")
	}
	if Classify(context.Canceled).Category != CategoryQuery {
		t.Fatal("cancel should be query")
	}
}

func TestClassifyGRPCAuthByMessage(t *testing.T) {
	// The engine returns invalid-session as Internal+text, not Unauthenticated.
	// Without message inspection, the caller's auth-retry path would never fire
	// and a stale session ID would wedge every subsequent query.
	cases := []string{
		"Access denied. Invalid session user@example.com",
		"unauthenticated",
		":\nAccess denied. Invalid session yash.raj@e6data.com",
	}
	for _, msg := range cases {
		got := Classify(status.Error(codes.Internal, msg))
		if got.Category != CategoryAuth {
			t.Fatalf("Internal/%q => %v, want CategoryAuth", msg, got.Category)
		}
	}
}

func TestClassifyHeuristics(t *testing.T) {
	if Classify(errors.New("access denied for user")).Category != CategoryAuth {
		t.Fatal("expected auth")
	}
	if Classify(errors.New("x509: certificate signed by unknown authority")).Category != CategoryNetwork {
		t.Fatal("expected network")
	}
	if Classify(errors.New("weird engine thing")).Category != CategoryEngine {
		t.Fatal("expected engine fallback")
	}
}

func TestClassifyIdempotent(t *testing.T) {
	orig := newError(CategoryAuth, "x", nil)
	if Classify(orig) != orig {
		t.Fatal("classifying an *Error should return it unchanged")
	}
}

func TestUserMessageDoesNotLeakCause(t *testing.T) {
	e := Classify(status.Error(codes.Unauthenticated, "secret-internal-detail"))
	if got := e.UserMessage(); got == "" || contains(got, "secret-internal-detail") {
		t.Fatalf("user message leaked internals: %q", got)
	}
}

func TestIsDownstream(t *testing.T) {
	if newError(CategoryInternal, "x", nil).IsDownstream() {
		t.Fatal("internal should not be downstream")
	}
	if !newError(CategoryNetwork, "x", nil).IsDownstream() {
		t.Fatal("network should be downstream")
	}
}

func TestErrorStringAndUnwrap(t *testing.T) {
	cause := errors.New("root cause")
	e := newError(CategoryEngine, "boom", cause)
	if !contains(e.Error(), "root cause") || !contains(e.Error(), "engine") {
		t.Fatalf("error string missing parts: %q", e.Error())
	}
	if e.Unwrap() != cause {
		t.Fatal("Unwrap should return cause")
	}
	if newError(CategoryAuth, "x", nil).Error() == "" {
		t.Fatal("error string should be non-empty without cause")
	}
}

func TestUserMessageAllCategories(t *testing.T) {
	cats := []Category{
		CategoryAuth, CategoryAuthz, CategoryValidation, CategoryQuery,
		CategoryNetwork, CategoryTimeout, CategoryRateLimit, CategoryEngine, CategoryInternal,
	}
	for _, c := range cats {
		if msg := newError(c, "detail", nil).UserMessage(); msg == "" {
			t.Fatalf("category %s produced empty user message", c)
		}
	}
}

func TestClassifyMoreBranches(t *testing.T) {
	if Classify(status.Error(codes.FailedPrecondition, "x")).Category != CategoryEngine {
		t.Fatal("FailedPrecondition should map to engine")
	}
	if Classify(errors.New("connection refused")).Category != CategoryNetwork {
		t.Fatal("connection refused should map to network")
	}
	if Classify(nil) != nil {
		t.Fatal("nil should classify to nil")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
