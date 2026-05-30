package e6

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Category is the coarse classification of an e6data failure. It drives the
// error source reported to Grafana and the user-facing message, without leaking
// backend internals.
type Category string

const (
	CategoryAuth       Category = "authentication"
	CategoryAuthz      Category = "authorization"
	CategoryValidation Category = "validation"
	CategoryQuery      Category = "query"
	CategoryNetwork    Category = "network"
	CategoryTimeout    Category = "timeout"
	CategoryRateLimit  Category = "rate_limit"
	CategoryEngine     Category = "engine"
	CategoryInternal   Category = "internal"
)

// Error is a classified e6data error. The wrapped cause is retained for logs
// (after redaction) but UserMessage is what surfaces to dashboards.
type Error struct {
	Category Category
	Message  string
	cause    error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Category, e.Message, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.Category, e.Message)
}

func (e *Error) Unwrap() error { return e.cause }

// IsDownstream reports whether the error originates from e6data / the network
// (as opposed to a bug in the plugin). Grafana uses this to attribute errors.
func (e *Error) IsDownstream() bool {
	return e.Category != CategoryInternal
}

// UserMessage returns a safe, actionable message for dashboards.
func (e *Error) UserMessage() string {
	switch e.Category {
	case CategoryAuth:
		return "Authentication with e6data failed. Check the username and access token."
	case CategoryAuthz:
		return "Access denied by e6data for this catalog, schema, or table."
	case CategoryValidation:
		return "The query is invalid: " + e.Message
	case CategoryQuery:
		return "The e6data engine rejected the query: " + e.Message
	case CategoryNetwork:
		return "Could not reach the e6data engine. Check the host, port, and TLS settings."
	case CategoryTimeout:
		return "The query exceeded the configured timeout."
	case CategoryRateLimit:
		return "e6data is rate limiting requests. Reduce dashboard refresh frequency or concurrency."
	case CategoryEngine:
		return "The e6data engine reported an error while executing the query."
	default:
		return "An unexpected error occurred in the e6data data source."
	}
}

// newError builds a classified error.
func newError(cat Category, msg string, cause error) *Error {
	return &Error{Category: cat, Message: msg, cause: cause}
}

// Classify maps an arbitrary error (often a gRPC status) into the taxonomy.
func Classify(err error) *Error {
	if err == nil {
		return nil
	}
	var already *Error
	if errors.As(err, &already) {
		return already
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return newError(CategoryTimeout, "deadline exceeded", err)
	}
	if errors.Is(err, context.Canceled) {
		return newError(CategoryQuery, "query was cancelled", err)
	}

	if st, ok := status.FromError(err); ok {
		return classifyGRPC(st, err)
	}

	// Fall back to message heuristics for non-gRPC errors.
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "access denied"), strings.Contains(msg, "unauthenticated"):
		return newError(CategoryAuth, "access denied", err)
	case strings.Contains(msg, "tls"), strings.Contains(msg, "certificate"), strings.Contains(msg, "connection refused"):
		return newError(CategoryNetwork, "connection error", err)
	default:
		return newError(CategoryEngine, err.Error(), err)
	}
}

func classifyGRPC(st *status.Status, cause error) *Error {
	msg := st.Message()
	// The engine sometimes returns auth failures as code=Internal with the
	// "Access denied" / "Invalid session" text in the message (e.g. when a
	// cached session ID outlives a cluster resume). Detect those by content so
	// the caller's auth-retry path can invalidate the session and re-auth.
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "invalid session") ||
		strings.Contains(lower, "access denied") ||
		strings.Contains(lower, "unauthenticated") {
		return newError(CategoryAuth, "access denied", cause)
	}
	switch st.Code() {
	case codes.Unauthenticated:
		return newError(CategoryAuth, "unauthenticated", cause)
	case codes.PermissionDenied:
		return newError(CategoryAuthz, "permission denied", cause)
	case codes.InvalidArgument:
		return newError(CategoryValidation, msg, cause)
	case codes.DeadlineExceeded:
		return newError(CategoryTimeout, "deadline exceeded", cause)
	case codes.ResourceExhausted:
		return newError(CategoryRateLimit, "resource exhausted", cause)
	case codes.Unavailable:
		return newError(CategoryNetwork, "engine unavailable", cause)
	case codes.Canceled:
		return newError(CategoryQuery, "query cancelled", cause)
	case codes.FailedPrecondition, codes.Aborted:
		return newError(CategoryEngine, msg, cause)
	default:
		return newError(CategoryEngine, msg, cause)
	}
}
