// Package e6 defines the transport-agnostic client abstraction the Grafana
// backend uses to talk to e6data. The primary implementation (pkg/e6/grpc)
// speaks the native QueryEngineService gRPC protocol; an alternate Trino-gateway
// implementation (pkg/e6/trino) can drop in behind the same interface.
package e6

import "context"

// E6Client is the seam between the Grafana plugin and any e6data transport.
// Implementations must be safe for concurrent use by multiple goroutines
// (dashboards refresh in parallel).
type E6Client interface {
	// Ping verifies connectivity and credentials without running a user query.
	Ping(ctx context.Context) error

	// Execute prepares and runs a SQL statement and returns a streaming Rows
	// iterator. The query is not fully materialized server-side until rows are
	// consumed; callers must Close the Rows to release engine resources.
	Execute(ctx context.Context, req ExecuteRequest) (Rows, error)

	// Cancel aborts an in-flight query by id.
	Cancel(ctx context.Context, queryID string) error

	// Status reports whether a query has completed and how many rows it produced.
	Status(ctx context.Context, queryID string) (QueryStatus, error)

	// Validate performs a server-side dry run of the SQL (no execution),
	// returning a non-nil error if the statement is invalid.
	Validate(ctx context.Context, req ValidateRequest) error

	// Metadata discovery (powers variables, Explore, and autocomplete).
	Catalogs(ctx context.Context) ([]string, error)
	Schemas(ctx context.Context, catalog string) ([]string, error)
	Tables(ctx context.Context, catalog, schema string) ([]string, error)
	Columns(ctx context.Context, catalog, schema, table string) ([]Column, error)

	// ClusterStatus returns the engine's view of the configured cluster's
	// lifecycle state (e.g. "active", "suspended", "resuming"). Empty when the
	// engine doesn't expose a cluster control plane.
	ClusterStatus(ctx context.Context) (ClusterState, error)

	// Close releases pooled connections/sessions held by the client.
	Close() error
}

// ClusterState surfaces the engine's cluster lifecycle to the Config UI so
// users can see whether the configured cluster is reachable / running.
type ClusterState struct {
	// Status is the raw lifecycle string from the engine (e.g. "active",
	// "suspended", "resuming"). Lowercased and trimmed by the implementation.
	Status string `json:"status"`
	// Ready reports whether Status maps to a usable cluster (active/running).
	Ready bool `json:"ready"`
}

// ExecuteRequest carries everything needed to run one statement.
type ExecuteRequest struct {
	SQL     string
	Catalog string // overrides the datasource default when non-empty
	Schema  string // overrides the datasource default when non-empty
	MaxRows int    // hard cap on rows returned to Grafana (0 = client default)
}

// ValidateRequest is the dry-run form of ExecuteRequest.
type ValidateRequest struct {
	SQL     string
	Catalog string
	Schema  string
}

// Column describes a table column for metadata listings.
type Column struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// QueryStatus is the result of a Status call.
type QueryStatus struct {
	Done     bool  `json:"done"`
	RowCount int64 `json:"rowCount"`
}

// QueryStats are best-effort execution statistics surfaced to the query
// inspector. They never contain secrets.
type QueryStats struct {
	QueryID      string `json:"queryId"`
	ExecutionMS  int64  `json:"executionMs"`
	ParsingMS    int64  `json:"parsingMs,omitempty"`
	QueueingMS   int64  `json:"queueingMs,omitempty"`
	RowsReturned int64  `json:"rowsReturned"`
	Cached       bool   `json:"cached,omitempty"`
}

// ResultColumn describes one column of a result set, as reported by the engine's
// result metadata.
type ResultColumn struct {
	Name       string
	EngineType string // e6data type name, e.g. "LONG", "TIMESTAMP", "DECIMAL128"
	Zone       string // timezone offset for temporal columns (may be empty)
	Format     string // engine-provided format hint (may be empty)
}

// ResultSchema is the column layout of a result set.
type ResultSchema struct {
	Columns  []ResultColumn
	RowCount int64
}

// Rows is a forward-only iterator over a result set. It is consumed once.
//
//	rows, err := client.Execute(ctx, req)
//	defer rows.Close()
//	for rows.Next() {
//	    vals, err := rows.Scan() // []any, one element per column, nil = NULL
//	}
//	err = rows.Err()
type Rows interface {
	// QueryID is the engine-assigned id (for the inspector and cancellation).
	QueryID() string
	// Schema returns the column layout. Valid after the first Next or immediately
	// after Execute for implementations that fetch metadata eagerly.
	Schema() ResultSchema
	// Next advances to the next row, fetching a new batch from the engine when
	// the current one is exhausted. Returns false at end-of-stream or on error.
	Next() bool
	// Scan returns the current row's values (one per column; nil for NULL).
	Scan() ([]any, error)
	// Stats returns best-effort execution statistics gathered so far.
	Stats() QueryStats
	// Err returns the first non-EOF error encountered during iteration.
	Err() error
	// Close releases engine resources for this query.
	Close() error
}
