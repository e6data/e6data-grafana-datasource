package e6sql

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/grafana/grafana-plugin-sdk-go/data/sqlutil"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
)

// --- fakes ---

type fakeRows struct {
	schema e6.ResultSchema
	data   [][]any
	idx    int
}

func (r *fakeRows) QueryID() string         { return "q" }
func (r *fakeRows) Schema() e6.ResultSchema { return r.schema }
func (r *fakeRows) Next() bool              { r.idx++; return r.idx <= len(r.data) }
func (r *fakeRows) Scan() ([]any, error)    { return r.data[r.idx-1], nil }
func (r *fakeRows) Stats() e6.QueryStats    { return e6.QueryStats{} }
func (r *fakeRows) Err() error              { return nil }
func (r *fakeRows) Close() error            { return nil }

type fakeClient struct {
	schema e6.ResultSchema
	rows   [][]any
}

func (c *fakeClient) Ping(context.Context) error { return nil }
func (c *fakeClient) Execute(context.Context, e6.ExecuteRequest) (e6.Rows, error) {
	return &fakeRows{schema: c.schema, data: c.rows}, nil
}
func (c *fakeClient) Cancel(context.Context, string) error { return nil }
func (c *fakeClient) Status(context.Context, string) (e6.QueryStatus, error) {
	return e6.QueryStatus{}, nil
}
func (c *fakeClient) Validate(context.Context, e6.ValidateRequest) error { return nil }
func (c *fakeClient) Catalogs(context.Context) ([]string, error)         { return nil, nil }
func (c *fakeClient) Schemas(context.Context, string) ([]string, error)  { return nil, nil }
func (c *fakeClient) Tables(context.Context, string, string) ([]string, error) {
	return nil, nil
}
func (c *fakeClient) Columns(context.Context, string, string, string) ([]e6.Column, error) {
	return nil, nil
}
func (c *fakeClient) ClusterStatus(context.Context) (e6.ClusterState, error) {
	return e6.ClusterState{Status: "active", Ready: true}, nil
}
func (c *fakeClient) Close() error { return nil }

func TestQueryThroughDatabaseSQL(t *testing.T) {
	ts := time.Date(2026, 5, 29, 12, 0, 0, 0, time.UTC)
	fc := &fakeClient{
		schema: e6.ResultSchema{Columns: []e6.ResultColumn{
			{Name: "id", EngineType: "LONG"},
			{Name: "name", EngineType: "STRING"},
			{Name: "amount", EngineType: "DECIMAL128"},
			{Name: "ts", EngineType: "TIMESTAMP"},
		}},
		rows: [][]any{
			{int64(1), "alice", float64(12.5), ts},
			{int64(2), nil, float64(0), ts}, // null name
		},
	}
	connector := NewConnector(func(context.Context) (e6.E6Client, error) { return fc, nil }, "hive", "public", 100)
	db := sql.OpenDB(connector)
	defer func() { _ = db.Close() }()
	sqlRows, err := db.QueryContext(context.Background(), "select id, name, amount, ts from t")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sqlRows.Close() }()
	frame, err := sqlutil.FrameFromRows(sqlRows, -1)
	if err != nil {
		t.Fatalf("FrameFromRows: %v", err)
	}
	if len(frame.Fields) != 4 {
		t.Fatalf("expected 4 fields, got %d", len(frame.Fields))
	}
	if frame.Fields[0].Type() != data.FieldTypeNullableInt64 {
		t.Fatalf("id type = %v, want nullable int64", frame.Fields[0].Type())
	}
	if frame.Fields[1].Type() != data.FieldTypeNullableString {
		t.Fatalf("name type = %v", frame.Fields[1].Type())
	}
	if frame.Fields[2].Type() != data.FieldTypeNullableFloat64 {
		t.Fatalf("amount type = %v", frame.Fields[2].Type())
	}
	if frame.Fields[3].Type() != data.FieldTypeNullableTime {
		t.Fatalf("ts type = %v", frame.Fields[3].Type())
	}
	if frame.Rows() != 2 {
		t.Fatalf("expected 2 rows, got %d", frame.Rows())
	}
	// Row 0 id == 1
	if v, _ := frame.Fields[0].ConcreteAt(0); v.(int64) != 1 {
		t.Fatalf("row0 id = %v", v)
	}
	// Row 1 name is NULL
	if _, ok := frame.Fields[1].ConcreteAt(1); ok {
		t.Fatal("row1 name should be NULL")
	}
}
