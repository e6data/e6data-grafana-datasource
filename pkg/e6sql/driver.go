// Package e6sql adapts the native gRPC e6.E6Client to Go's database/sql/driver
// interface. This lets the Grafana backend reuse the shared grafana/sqlds
// framework (macros, connection pooling, retries, resource routing) — the
// architecture Grafana's first-party SQL datasources use — while keeping the
// native-gRPC transport and its full type fidelity (see docs/adr/0002).
package e6sql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
	"github.com/e6data/e6data-grafana-datasource/pkg/instrument"
)

// tagDownstream wraps an *e6.Error so sqlds's ClassifyError (which calls
// backend.IsDownstreamError) routes it to ErrorSourceDownstream. That makes
// Grafana's panel use the actual error text (the e6.Error's actionable
// UserMessage) instead of the generic "An error occurred within the plugin"
// toast it shows for plugin-source errors. Non-classified errors are returned
// unchanged.
func tagDownstream(err error) error {
	if err == nil {
		return nil
	}
	var classified *e6.Error
	if errors.As(err, &classified) && classified.IsDownstream() {
		return backend.DownstreamError(err)
	}
	return err
}

// ClientFactory dials a fresh e6.E6Client for a new database/sql connection.
type ClientFactory func(ctx context.Context) (e6.E6Client, error)

// Connector implements driver.Connector: database/sql calls Connect to obtain a
// connection from the pool. Each connection owns its own e6.E6Client (gRPC
// channel + session), matching database/sql's per-connection model.
type Connector struct {
	newClient ClientFactory
	catalog   string
	schema    string
	maxRows   int
}

// NewConnector builds a Connector. catalog/schema are the per-query defaults;
// maxRows caps rows returned to Grafana (0 = unlimited at this layer).
func NewConnector(newClient ClientFactory, catalog, schema string, maxRows int) *Connector {
	return &Connector{newClient: newClient, catalog: catalog, schema: schema, maxRows: maxRows}
}

func (c *Connector) Connect(ctx context.Context) (driver.Conn, error) {
	client, err := c.newClient(ctx)
	if err != nil {
		return nil, err
	}
	return &conn{client: client, catalog: c.catalog, schema: c.schema, maxRows: c.maxRows}, nil
}

func (c *Connector) Driver() driver.Driver { return drv{} }

// drv satisfies driver.Driver; DSN-based Open is unsupported (use sql.OpenDB).
type drv struct{}

func (drv) Open(string) (driver.Conn, error) {
	return nil, errors.New("e6sql: use sql.OpenDB with a Connector, not sql.Open")
}

type conn struct {
	client  e6.E6Client
	catalog string
	schema  string
	maxRows int
}

var (
	_ driver.QueryerContext = (*conn)(nil)
	_ driver.Pinger         = (*conn)(nil)
)

func (c *conn) Ping(ctx context.Context) error { return c.client.Ping(ctx) }

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if len(args) > 0 {
		return nil, errors.New("e6sql: parameterized arguments are not supported; macros are interpolated upstream")
	}
	start := time.Now()
	instrument.Default.ActiveQueries.Inc()
	r, err := c.client.Execute(ctx, e6.ExecuteRequest{
		SQL:     query,
		Catalog: c.catalog,
		Schema:  c.schema,
		MaxRows: c.maxRows,
	})
	if err != nil {
		instrument.Default.ActiveQueries.Dec()
		instrument.Default.ObserveQuery(instrument.OutcomeError, time.Since(start).Seconds(), -1)
		return nil, tagDownstream(err)
	}
	return newRows(r, start), nil
}

func (c *conn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("e6sql: prepared statements are not supported")
}
func (c *conn) Begin() (driver.Tx, error) {
	return nil, errors.New("e6sql: transactions are not supported")
}
func (c *conn) Close() error { return c.client.Close() }

// rows adapts an e6.Rows stream to driver.Rows, reporting column type metadata
// so sqlutil builds correctly-typed (nullable) Grafana frame fields.
type rows struct {
	inner    e6.Rows
	columns  []string
	types    []string // engine type name per column (e.g. LONG, TIMESTAMP)
	started  time.Time
	doneOnce sync.Once
}

var (
	_ driver.Rows                           = (*rows)(nil)
	_ driver.RowsColumnTypeScanType         = (*rows)(nil)
	_ driver.RowsColumnTypeDatabaseTypeName = (*rows)(nil)
	_ driver.RowsColumnTypeNullable         = (*rows)(nil)
)

func newRows(inner e6.Rows, started time.Time) *rows {
	schema := inner.Schema()
	cols := make([]string, len(schema.Columns))
	types := make([]string, len(schema.Columns))
	for i, col := range schema.Columns {
		cols[i] = col.Name
		types[i] = col.EngineType
	}
	return &rows{inner: inner, columns: cols, types: types, started: started}
}

func (r *rows) Columns() []string { return r.columns }

func (r *rows) Close() error {
	r.doneOnce.Do(func() {
		instrument.Default.ActiveQueries.Dec()
		outcome := instrument.OutcomeSuccess
		if r.inner.Err() != nil {
			outcome = instrument.OutcomeError
		}
		instrument.Default.ObserveQuery(outcome, time.Since(r.started).Seconds(), int(r.inner.Stats().RowsReturned))
	})
	return r.inner.Close()
}

func (r *rows) Next(dest []driver.Value) error {
	if !r.inner.Next() {
		if err := r.inner.Err(); err != nil {
			return tagDownstream(err)
		}
		return io.EOF
	}
	vals, err := r.inner.Scan()
	if err != nil {
		return tagDownstream(err)
	}
	for i := range dest {
		if i < len(vals) {
			dest[i] = toDriverValue(vals[i])
		} else {
			dest[i] = nil
		}
	}
	return nil
}

func (r *rows) ColumnTypeDatabaseTypeName(i int) string { return normalize(r.types[i]) }
func (r *rows) ColumnTypeNullable(int) (nullable, ok bool) { return true, true }

func (r *rows) ColumnTypeScanType(i int) reflect.Type {
	switch normalize(r.types[i]) {
	case "BOOLEAN", "BOOL":
		return reflect.TypeOf(sql.NullBool{})
	case "INTEGER", "INT", "INT32":
		return reflect.TypeOf(sql.NullInt32{})
	case "LONG", "BIGINT", "INT64":
		return reflect.TypeOf(sql.NullInt64{})
	case "FLOAT", "DOUBLE", "REAL", "DECIMAL", "DECIMAL128", "NUMERIC":
		return reflect.TypeOf(sql.NullFloat64{})
	case "DATE", "DATETIME", "TIMESTAMP", "TIMESTAMP_TZ", "TIMESTAMPTZ":
		return reflect.TypeOf(sql.NullTime{})
	default:
		return reflect.TypeOf(sql.NullString{})
	}
}

// toDriverValue coerces decoded values to the subset allowed by driver.Value
// (int64/float64/bool/[]byte/string/time.Time/nil).
func toDriverValue(v any) driver.Value {
	switch x := v.(type) {
	case nil:
		return nil
	case int32:
		return int64(x)
	case int:
		return int64(x)
	case int64:
		return x
	case float32:
		return float64(x)
	case float64, bool, string, []byte, time.Time:
		return x
	default:
		return nil
	}
}

func normalize(t string) string {
	t = strings.ToUpper(strings.TrimSpace(t))
	if i := strings.IndexByte(t, '('); i >= 0 {
		t = t[:i]
	}
	return strings.TrimSpace(t)
}
