package e6

import (
	"context"
	"sync"
	"time"
)

// CachingClient decorates an E6Client with a short-TTL cache for metadata
// discovery (catalogs/schemas/tables/columns). Editing a query triggers many
// repeated metadata lookups for autocomplete; caching them cuts engine chatter.
// Query execution and health are never cached.
type CachingClient struct {
	inner E6Client
	ttl   time.Duration
	now   func() time.Time

	mu      sync.Mutex
	entries map[string]cacheEntry
}

type cacheEntry struct {
	value   any
	expires time.Time
}

var _ E6Client = (*CachingClient)(nil)

// NewCachingClient wraps inner. ttl <= 0 disables caching (returns inner).
func NewCachingClient(inner E6Client, ttl time.Duration) E6Client {
	if ttl <= 0 {
		return inner
	}
	return &CachingClient{inner: inner, ttl: ttl, now: time.Now, entries: map[string]cacheEntry{}}
}

func cached[T any](c *CachingClient, key string, fn func() (T, error)) (T, error) {
	c.mu.Lock()
	if e, ok := c.entries[key]; ok && c.now().Before(e.expires) {
		v := e.value.(T)
		c.mu.Unlock()
		return v, nil
	}
	c.mu.Unlock()

	v, err := fn()
	if err != nil {
		return v, err
	}
	c.mu.Lock()
	c.entries[key] = cacheEntry{value: v, expires: c.now().Add(c.ttl)}
	c.mu.Unlock()
	return v, nil
}

func (c *CachingClient) Catalogs(ctx context.Context) ([]string, error) {
	return cached(c, "catalogs", func() ([]string, error) { return c.inner.Catalogs(ctx) })
}
func (c *CachingClient) Schemas(ctx context.Context, catalog string) ([]string, error) {
	return cached(c, "schemas:"+catalog, func() ([]string, error) { return c.inner.Schemas(ctx, catalog) })
}
func (c *CachingClient) Tables(ctx context.Context, catalog, schema string) ([]string, error) {
	return cached(c, "tables:"+catalog+":"+schema, func() ([]string, error) { return c.inner.Tables(ctx, catalog, schema) })
}
func (c *CachingClient) Columns(ctx context.Context, catalog, schema, table string) ([]Column, error) {
	return cached(c, "columns:"+catalog+":"+schema+":"+table, func() ([]Column, error) {
		return c.inner.Columns(ctx, catalog, schema, table)
	})
}

// Pass-through (never cached).
func (c *CachingClient) Ping(ctx context.Context) error { return c.inner.Ping(ctx) }
func (c *CachingClient) ClusterStatus(ctx context.Context) (ClusterState, error) {
	return c.inner.ClusterStatus(ctx)
}
func (c *CachingClient) Execute(ctx context.Context, req ExecuteRequest) (Rows, error) {
	return c.inner.Execute(ctx, req)
}
func (c *CachingClient) Cancel(ctx context.Context, queryID string) error {
	return c.inner.Cancel(ctx, queryID)
}
func (c *CachingClient) Status(ctx context.Context, queryID string) (QueryStatus, error) {
	return c.inner.Status(ctx, queryID)
}
func (c *CachingClient) Validate(ctx context.Context, req ValidateRequest) error {
	return c.inner.Validate(ctx, req)
}
func (c *CachingClient) Close() error { return c.inner.Close() }
