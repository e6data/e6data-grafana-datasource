package e6

import (
	"context"
	"math/rand"
	"time"
)

// RetryClient decorates an E6Client to retry transient failures (network and
// rate-limit categories), mirroring the Databricks datasource's Retries/Pause
// settings. Retries apply only to operation establishment — once Execute returns
// a streaming Rows, mid-stream errors are NOT retried (re-running a partially
// consumed query would be unsafe). Cancel and Close are never retried.
type RetryClient struct {
	inner E6Client
	max   int           // additional attempts after the first
	pause time.Duration // fixed delay between retries; 0 => exponential backoff
	// waitFn is the (ctx-aware) delay between attempts; overridable in tests.
	waitFn func(ctx context.Context, attempt int) error
}

var _ E6Client = (*RetryClient)(nil)

const (
	retryBackoffBase = 200 * time.Millisecond
	retryBackoffCap  = 5 * time.Second
)

// NewRetryClient wraps inner. max <= 0 disables retrying (returns inner).
func NewRetryClient(inner E6Client, max int, pause time.Duration) E6Client {
	if max <= 0 {
		return inner
	}
	r := &RetryClient{inner: inner, max: max, pause: pause}
	r.waitFn = r.defaultWait
	return r
}

// isRetryable reports whether an error is worth retrying.
func isRetryable(err error) bool {
	switch Classify(err).Category {
	case CategoryNetwork, CategoryRateLimit:
		return true
	default:
		return false
	}
}

func (r *RetryClient) defaultWait(ctx context.Context, attempt int) error {
	delay := r.pause
	if delay <= 0 {
		// Exponential backoff with full jitter, capped.
		exp := retryBackoffBase << attempt
		if exp > retryBackoffCap || exp <= 0 {
			exp = retryBackoffCap
		}
		delay = time.Duration(rand.Int63n(int64(exp)) + int64(retryBackoffBase))
	}
	t := time.NewTimer(delay)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (r *RetryClient) do(ctx context.Context, fn func() error) error {
	var err error
	for attempt := 0; ; attempt++ {
		if err = fn(); err == nil || !isRetryable(err) {
			return err
		}
		if attempt >= r.max {
			return err
		}
		if werr := r.waitFn(ctx, attempt); werr != nil {
			return werr
		}
	}
}

func retryValue[T any](ctx context.Context, r *RetryClient, fn func() (T, error)) (T, error) {
	var v T
	err := r.do(ctx, func() error {
		var e error
		v, e = fn()
		return e
	})
	return v, err
}

func (r *RetryClient) Execute(ctx context.Context, req ExecuteRequest) (Rows, error) {
	return retryValue(ctx, r, func() (Rows, error) { return r.inner.Execute(ctx, req) })
}
func (r *RetryClient) Ping(ctx context.Context) error {
	return r.do(ctx, func() error { return r.inner.Ping(ctx) })
}
func (r *RetryClient) Validate(ctx context.Context, req ValidateRequest) error {
	return r.do(ctx, func() error { return r.inner.Validate(ctx, req) })
}
func (r *RetryClient) Status(ctx context.Context, queryID string) (QueryStatus, error) {
	return retryValue(ctx, r, func() (QueryStatus, error) { return r.inner.Status(ctx, queryID) })
}
func (r *RetryClient) Catalogs(ctx context.Context) ([]string, error) {
	return retryValue(ctx, r, func() ([]string, error) { return r.inner.Catalogs(ctx) })
}
func (r *RetryClient) Schemas(ctx context.Context, catalog string) ([]string, error) {
	return retryValue(ctx, r, func() ([]string, error) { return r.inner.Schemas(ctx, catalog) })
}
func (r *RetryClient) Tables(ctx context.Context, catalog, schema string) ([]string, error) {
	return retryValue(ctx, r, func() ([]string, error) { return r.inner.Tables(ctx, catalog, schema) })
}
func (r *RetryClient) Columns(ctx context.Context, catalog, schema, table string) ([]Column, error) {
	return retryValue(ctx, r, func() ([]Column, error) { return r.inner.Columns(ctx, catalog, schema, table) })
}

// Not retried.
func (r *RetryClient) Cancel(ctx context.Context, queryID string) error {
	return r.inner.Cancel(ctx, queryID)
}
func (r *RetryClient) ClusterStatus(ctx context.Context) (ClusterState, error) {
	return r.inner.ClusterStatus(ctx)
}
func (r *RetryClient) Close() error { return r.inner.Close() }
