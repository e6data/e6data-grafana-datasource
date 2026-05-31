package e6

import (
	"context"
	"errors"
	"testing"
	"time"
)

// poolFake is a minimal E6Client whose Execute returns a closable rows handle.
type poolFake struct {
	execErr error
}

func (poolFake) Ping(context.Context) error { return nil }
func (p poolFake) Execute(context.Context, ExecuteRequest) (Rows, error) {
	if p.execErr != nil {
		return nil, p.execErr
	}
	return &noopRows{}, nil
}
func (poolFake) Cancel(context.Context, string) error             { return nil }
func (poolFake) Status(context.Context, string) (QueryStatus, error) { return QueryStatus{}, nil }
func (poolFake) Validate(context.Context, ValidateRequest) error  { return nil }
func (poolFake) Catalogs(context.Context) ([]string, error)       { return []string{"c"}, nil }
func (poolFake) Schemas(context.Context, string) ([]string, error) { return nil, nil }
func (poolFake) Tables(context.Context, string, string) ([]string, error) {
	return nil, nil
}
func (poolFake) Columns(context.Context, string, string, string) ([]Column, error) {
	return nil, nil
}
func (poolFake) ClusterStatus(context.Context) (ClusterState, error) {
	return ClusterState{Status: "active", Ready: true}, nil
}
func (poolFake) Close() error { return nil }

type noopRows struct{}

func (noopRows) QueryID() string         { return "" }
func (noopRows) Schema() ResultSchema     { return ResultSchema{} }
func (noopRows) Next() bool               { return false }
func (noopRows) Scan() ([]any, error)     { return nil, nil }
func (noopRows) Stats() QueryStats        { return QueryStats{} }
func (noopRows) Err() error               { return nil }
func (noopRows) Close() error             { return nil }

func TestLimitedClientDisabledWhenZero(t *testing.T) {
	inner := poolFake{}
	if NewLimitedClient(inner, 0) != inner {
		t.Fatal("zero concurrency should return inner unwrapped")
	}
}

func TestLimitedClientBoundsConcurrency(t *testing.T) {
	lc := NewLimitedClient(poolFake{}, 1)

	rows, err := lc.Execute(context.Background(), ExecuteRequest{SQL: "a"})
	if err != nil {
		t.Fatal(err)
	}

	// A second Execute must block while the slot is held.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := lc.Execute(ctx, ExecuteRequest{SQL: "b"}); err == nil {
		t.Fatal("expected second Execute to block until slot frees")
	}

	// Closing the first stream releases the slot.
	_ = rows.Close()
	rows2, err := lc.Execute(context.Background(), ExecuteRequest{SQL: "c"})
	if err != nil {
		t.Fatalf("slot should be free after close: %v", err)
	}
	_ = rows2.Close()
}

func TestLimitedClientReleasesOnExecuteError(t *testing.T) {
	lc := NewLimitedClient(poolFake{execErr: errors.New("nope")}, 1)
	if _, err := lc.Execute(context.Background(), ExecuteRequest{}); err == nil {
		t.Fatal("expected error")
	}
	// Slot must have been released despite the error.
	done := make(chan error, 1)
	go func() {
		_, err := lc.Execute(context.Background(), ExecuteRequest{})
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected error from second call too")
		}
	case <-time.After(time.Second):
		t.Fatal("slot was not released after Execute error")
	}
}

func TestLimitedClientPassesThroughMetadata(t *testing.T) {
	lc := NewLimitedClient(poolFake{}, 2)
	cats, err := lc.Catalogs(context.Background())
	if err != nil || len(cats) != 1 || cats[0] != "c" {
		t.Fatalf("catalogs passthrough failed: %v %v", cats, err)
	}
}

func TestLimitedClientAllPassthroughs(t *testing.T) {
	lc := NewLimitedClient(poolFake{}, 3)
	ctx := context.Background()
	if err := lc.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := lc.Cancel(ctx, "q"); err != nil {
		t.Fatal(err)
	}
	if _, err := lc.Status(ctx, "q"); err != nil {
		t.Fatal(err)
	}
	if err := lc.Validate(ctx, ValidateRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := lc.Schemas(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := lc.Tables(ctx, "c", "s"); err != nil {
		t.Fatal(err)
	}
	if _, err := lc.Columns(ctx, "c", "s", "t"); err != nil {
		t.Fatal(err)
	}
	if err := lc.Close(); err != nil {
		t.Fatal(err)
	}
}
