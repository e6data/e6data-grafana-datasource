package e6

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ctrlFake is a configurable E6Client for decorator tests: it counts calls and
// can fail the first N of them with a chosen error.
type ctrlFake struct {
	catalogsCalls int
	executeCalls  int
	failFirst     int
	failErr       error
}

func (f *ctrlFake) Catalogs(context.Context) ([]string, error) {
	f.catalogsCalls++
	if f.catalogsCalls <= f.failFirst {
		return nil, f.failErr
	}
	return []string{"c"}, nil
}
func (f *ctrlFake) Execute(context.Context, ExecuteRequest) (Rows, error) {
	f.executeCalls++
	if f.executeCalls <= f.failFirst {
		return nil, f.failErr
	}
	return &noopRows{}, nil
}
func (f *ctrlFake) Ping(context.Context) error                       { return nil }
func (f *ctrlFake) Cancel(context.Context, string) error             { return nil }
func (f *ctrlFake) Status(context.Context, string) (QueryStatus, error) {
	return QueryStatus{}, nil
}
func (f *ctrlFake) Validate(context.Context, ValidateRequest) error { return nil }
func (f *ctrlFake) ClusterStatus(context.Context) (ClusterState, error) {
	return ClusterState{Status: "active", Ready: true}, nil
}
func (f *ctrlFake) Schemas(context.Context, string) ([]string, error) {
	return []string{"s"}, nil
}
func (f *ctrlFake) Tables(context.Context, string, string) ([]string, error) { return nil, nil }
func (f *ctrlFake) Columns(context.Context, string, string, string) ([]Column, error) {
	return nil, nil
}
func (f *ctrlFake) Close() error { return nil }

func noWait(r E6Client) {
	if rc, ok := r.(*RetryClient); ok {
		rc.waitFn = func(context.Context, int) error { return nil }
	}
}

func TestRetryRetriesTransient(t *testing.T) {
	f := &ctrlFake{failFirst: 2, failErr: status.Error(codes.Unavailable, "engine down")}
	r := NewRetryClient(f, 3, 0)
	noWait(r)

	cats, err := r.Catalogs(context.Background())
	if err != nil {
		t.Fatalf("expected success after retries, got %v", err)
	}
	if len(cats) != 1 || f.catalogsCalls != 3 {
		t.Fatalf("expected 3 attempts and success, calls=%d", f.catalogsCalls)
	}
}

func TestRetryGivesUpAfterMax(t *testing.T) {
	f := &ctrlFake{failFirst: 99, failErr: status.Error(codes.Unavailable, "down")}
	r := NewRetryClient(f, 2, 0)
	noWait(r)
	if _, err := r.Catalogs(context.Background()); err == nil {
		t.Fatal("expected failure after exhausting retries")
	}
	if f.catalogsCalls != 3 { // initial + 2 retries
		t.Fatalf("expected 3 attempts, got %d", f.catalogsCalls)
	}
}

func TestRetryDoesNotRetryNonTransient(t *testing.T) {
	f := &ctrlFake{failFirst: 99, failErr: status.Error(codes.Unauthenticated, "bad token")}
	r := NewRetryClient(f, 5, 0)
	noWait(r)
	if _, err := r.Catalogs(context.Background()); err == nil {
		t.Fatal("expected auth error")
	}
	if f.catalogsCalls != 1 {
		t.Fatalf("auth errors must not retry, got %d attempts", f.catalogsCalls)
	}
}

func TestRetryExecuteEstablishment(t *testing.T) {
	f := &ctrlFake{failFirst: 1, failErr: status.Error(codes.Unavailable, "down")}
	r := NewRetryClient(f, 3, 0)
	noWait(r)
	rows, err := r.Execute(context.Background(), ExecuteRequest{SQL: "select 1"})
	if err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	if f.executeCalls != 2 {
		t.Fatalf("expected 2 execute attempts, got %d", f.executeCalls)
	}
}

func TestRetryDisabled(t *testing.T) {
	f := &ctrlFake{}
	if NewRetryClient(f, 0, 0) != f {
		t.Fatal("max<=0 should return inner unwrapped")
	}
}

func TestRetryRespectsCancelledContext(t *testing.T) {
	f := &ctrlFake{failFirst: 99, failErr: status.Error(codes.Unavailable, "down")}
	r := NewRetryClient(f, 5, 0).(*RetryClient)
	r.waitFn = func(context.Context, int) error { return context.Canceled }
	if _, err := r.Catalogs(context.Background()); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if f.catalogsCalls != 1 {
		t.Fatalf("should stop after first failure when ctx cancelled, got %d", f.catalogsCalls)
	}
}

func TestCacheHitsWithinTTL(t *testing.T) {
	f := &ctrlFake{}
	c := NewCachingClient(f, time.Minute).(*CachingClient)
	clock := time.Now()
	c.now = func() time.Time { return clock }

	_, _ = c.Catalogs(context.Background())
	_, _ = c.Catalogs(context.Background())
	if f.catalogsCalls != 1 {
		t.Fatalf("expected 1 inner call within TTL, got %d", f.catalogsCalls)
	}

	clock = clock.Add(2 * time.Minute) // expire
	_, _ = c.Catalogs(context.Background())
	if f.catalogsCalls != 2 {
		t.Fatalf("expected re-fetch after TTL, got %d", f.catalogsCalls)
	}
}

func TestCacheDoesNotCacheErrors(t *testing.T) {
	f := &ctrlFake{failFirst: 1, failErr: errors.New("boom")}
	c := NewCachingClient(f, time.Minute)
	if _, err := c.Catalogs(context.Background()); err == nil {
		t.Fatal("expected first call to error")
	}
	if _, err := c.Catalogs(context.Background()); err != nil {
		t.Fatalf("second call should succeed: %v", err)
	}
	if f.catalogsCalls != 2 {
		t.Fatalf("errors must not be cached, got %d calls", f.catalogsCalls)
	}
}

func TestCacheDisabled(t *testing.T) {
	f := &ctrlFake{}
	if NewCachingClient(f, 0) != f {
		t.Fatal("ttl<=0 should return inner unwrapped")
	}
}

func TestRetryPassthroughs(t *testing.T) {
	r := NewRetryClient(&ctrlFake{}, 2, 0)
	noWait(r)
	ctx := context.Background()
	if err := r.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := r.Validate(ctx, ValidateRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Status(ctx, "q"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Schemas(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Tables(ctx, "c", "s"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Columns(ctx, "c", "s", "t"); err != nil {
		t.Fatal(err)
	}
	if err := r.Cancel(ctx, "q"); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCachePassthroughsAndKinds(t *testing.T) {
	c := NewCachingClient(&ctrlFake{}, time.Minute)
	ctx := context.Background()
	if _, err := c.Schemas(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Tables(ctx, "c", "s"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Columns(ctx, "c", "s", "t"); err != nil {
		t.Fatal(err)
	}
	if err := c.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Execute(ctx, ExecuteRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Status(ctx, "q"); err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(ctx, ValidateRequest{}); err != nil {
		t.Fatal(err)
	}
	if err := c.Cancel(ctx, "q"); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRetryDefaultWait(t *testing.T) {
	r := NewRetryClient(&ctrlFake{}, 1, time.Millisecond).(*RetryClient)
	// pause>0 branch: returns after the fixed delay.
	if err := r.defaultWait(context.Background(), 0); err != nil {
		t.Fatalf("fixed-pause wait: %v", err)
	}
	// exponential branch (pause=0).
	r2 := NewRetryClient(&ctrlFake{}, 1, 0).(*RetryClient)
	if err := r2.defaultWait(context.Background(), 0); err != nil {
		t.Fatalf("backoff wait: %v", err)
	}
	// cancelled context returns promptly.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r2.defaultWait(ctx, 5); err == nil {
		t.Fatal("expected cancelled-context error from wait")
	}
}
