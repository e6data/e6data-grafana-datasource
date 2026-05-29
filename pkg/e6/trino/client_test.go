package trino

import (
	"context"
	"errors"
	"testing"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
)

func TestStubReturnsNotImplemented(t *testing.T) {
	c := New(Config{Host: "h"})
	ctx := context.Background()

	if err := c.Ping(ctx); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Ping: %v", err)
	}
	if _, err := c.Execute(ctx, e6.ExecuteRequest{}); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Execute: %v", err)
	}
	if _, err := c.Catalogs(ctx); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Catalogs: %v", err)
	}
	if err := c.Cancel(ctx, "q"); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Cancel: %v", err)
	}
	if _, err := c.Status(ctx, "q"); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Status: %v", err)
	}
	if err := c.Validate(ctx, e6.ValidateRequest{}); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Validate: %v", err)
	}
	if _, err := c.Schemas(ctx, "c"); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Schemas: %v", err)
	}
	if _, err := c.Tables(ctx, "c", "s"); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Tables: %v", err)
	}
	if _, err := c.Columns(ctx, "c", "s", "t"); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("Columns: %v", err)
	}
	if err := c.Close(); err != nil {
		t.Fatalf("Close should be nil: %v", err)
	}
}
