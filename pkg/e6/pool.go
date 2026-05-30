package e6

import (
	"context"
	"sync"
)

// LimitedClient decorates an E6Client to bound the number of concurrently
// executing queries per datasource instance. This protects the engine (and the
// plugin's memory) from dashboard refresh storms where many panels fire at once.
//
// A slot is held for the entire lifetime of a result stream: it is acquired in
// Execute and released when the returned Rows is closed. Metadata calls hold a
// slot only for the duration of the call.
type LimitedClient struct {
	inner E6Client
	sem   chan struct{}
}

var _ E6Client = (*LimitedClient)(nil)

// NewLimitedClient wraps inner, allowing at most maxConcurrent in-flight queries.
// maxConcurrent <= 0 disables limiting (returns inner unwrapped).
func NewLimitedClient(inner E6Client, maxConcurrent int) E6Client {
	if maxConcurrent <= 0 {
		return inner
	}
	return &LimitedClient{inner: inner, sem: make(chan struct{}, maxConcurrent)}
}

func (l *LimitedClient) acquire(ctx context.Context) error {
	select {
	case l.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *LimitedClient) release() { <-l.sem }

func (l *LimitedClient) Execute(ctx context.Context, req ExecuteRequest) (Rows, error) {
	if err := l.acquire(ctx); err != nil {
		return nil, err
	}
	rows, err := l.inner.Execute(ctx, req)
	if err != nil {
		l.release()
		return nil, err
	}
	return &limitedRows{Rows: rows, release: l.release}, nil
}

func (l *LimitedClient) withSlot(ctx context.Context, fn func() error) error {
	if err := l.acquire(ctx); err != nil {
		return err
	}
	defer l.release()
	return fn()
}

func (l *LimitedClient) Catalogs(ctx context.Context) (out []string, err error) {
	err = l.withSlot(ctx, func() error { out, err = l.inner.Catalogs(ctx); return err })
	return
}
func (l *LimitedClient) Schemas(ctx context.Context, catalog string) (out []string, err error) {
	err = l.withSlot(ctx, func() error { out, err = l.inner.Schemas(ctx, catalog); return err })
	return
}
func (l *LimitedClient) Tables(ctx context.Context, catalog, schema string) (out []string, err error) {
	err = l.withSlot(ctx, func() error { out, err = l.inner.Tables(ctx, catalog, schema); return err })
	return
}
func (l *LimitedClient) Columns(ctx context.Context, catalog, schema, table string) (out []Column, err error) {
	err = l.withSlot(ctx, func() error { out, err = l.inner.Columns(ctx, catalog, schema, table); return err })
	return
}

// Pass-through for non-gated operations.
func (l *LimitedClient) Ping(ctx context.Context) error { return l.inner.Ping(ctx) }
func (l *LimitedClient) Cancel(ctx context.Context, queryID string) error {
	return l.inner.Cancel(ctx, queryID)
}
func (l *LimitedClient) Status(ctx context.Context, queryID string) (QueryStatus, error) {
	return l.inner.Status(ctx, queryID)
}
func (l *LimitedClient) Validate(ctx context.Context, req ValidateRequest) error {
	return l.inner.Validate(ctx, req)
}
func (l *LimitedClient) ClusterStatus(ctx context.Context) (ClusterState, error) {
	// Cheap control-plane call: don't reserve a query slot.
	return l.inner.ClusterStatus(ctx)
}
func (l *LimitedClient) Close() error { return l.inner.Close() }

// limitedRows releases the concurrency slot exactly once, when the stream closes.
type limitedRows struct {
	Rows
	release func()
	once    sync.Once
}

func (r *limitedRows) Close() error {
	err := r.Rows.Close()
	r.once.Do(r.release)
	return err
}
