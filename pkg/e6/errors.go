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
	CategoryAuth             Category = "authentication"
	CategoryAuthz            Category = "authorization"
	CategoryValidation       Category = "validation"
	CategoryQuery            Category = "query"
	CategoryNetwork          Category = "network"
	CategoryTimeout          Category = "timeout"
	CategoryRateLimit        Category = "rate_limit"
	CategoryEngine           Category = "engine"
	CategoryClusterSuspended Category = "cluster_suspended"
	CategoryInternal         Category = "internal"
)

// Error is a classified e6data error. The wrapped cause is retained for logs
// (after redaction) but UserMessage is what surfaces to dashboards.
type Error struct {
	Category Category
	Message  string
	cause    error
}

func (e *Error) Error() string {
	// For categories whose UserMessage is itself actionable (the user can do
	// something concrete), return that as the .Error() text so the bubbled
	// message shown in Grafana panels/toasts is the actionable one instead of
	// a stack of "category: message: cause" prefixes. The raw cause is still
	// reachable via errors.Unwrap for logs.
	switch e.Category {
	case CategoryClusterSuspended, CategoryAuth, CategoryAuthz, CategoryTimeout, CategoryRateLimit:
		return e.UserMessage()
	}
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
	case CategoryClusterSuspended:
		return "The e6data cluster is suspended. Wake it from the e6data console (or wait for auto-resume) and rerun the query."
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
	lower := strings.ToLower(msg)
	// e6data signals a suspended cluster as Unavailable with a "cluster is
	// suspended" message. Surface that as its own category so dashboards see
	// an actionable user message instead of the generic "engine unavailable".
	if strings.Contains(lower, "cluster is suspended") || strings.Contains(lower, "cluster suspended") {
		return newError(CategoryClusterSuspended, "cluster is suspended", cause)
	}
	// The engine sometimes returns auth failures as code=Internal with the
	// "Access denied" / "Invalid session" text in the message (e.g. when a
	// cached session ID outlives a cluster resume). Detect those by content so
	// the caller's auth-retry path can invalidate the session and re-auth.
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
