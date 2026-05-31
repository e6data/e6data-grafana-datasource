package grpc

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/engine"
)

func TestClientPing(t *testing.T) {
	f := &fakeEngine{}
	c := newClientWithStub(Config{Cluster: "cluster-x"}, f)
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.lastOutgoingMD.Get(headerClusterName); len(got) == 0 || got[0] != "cluster-x" {
		t.Fatalf("cluster header not propagated: %v", got)
	}
}

func TestExecuteLifecycle(t *testing.T) {
	f := &fakeEngine{}
	f.metaFn = func(ctx context.Context, in *engine.GetResultMetadataRequest) (*engine.GetResultMetadataResponse, error) {
		// plannerip must be set on metadata call (sticky routing).
		if got := strategyAndPlanner(ctx); got.planner != "10.0.0.9" {
			t.Errorf("expected plannerip on metadata call, got %q", got.planner)
		}
		return &engine.GetResultMetadataResponse{ResultMetaData: metaBlob(1, [][4]string{{"id", "LONG", "", ""}})}, nil
	}
	// default batchFn returns empty batch => clean EOF, exercising the loop.
	c := newClientWithStub(Config{Cluster: "c", MaxRows: 100}, f)

	rows, err := c.Execute(context.Background(), e6.ExecuteRequest{SQL: "select id from t", Catalog: "hive", Schema: "public"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	if rows.QueryID() != "q-1" {
		t.Fatalf("queryID = %q", rows.QueryID())
	}
	if sch := rows.Schema(); len(sch.Columns) != 1 || sch.Columns[0].Name != "id" {
		t.Fatalf("schema = %+v", sch)
	}
	if rows.Next() {
		t.Fatalf("expected no rows from empty batch")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("unexpected iteration error: %v", err)
	}
	if rows.Stats().QueryID != "q-1" {
		t.Fatalf("stats queryID = %q", rows.Stats().QueryID)
	}
}

func TestExecuteReauthRetry(t *testing.T) {
	f := &fakeEngine{}
	attempts := 0
	f.prepareFn = func(ctx context.Context, in *engine.PrepareStatementV2Request) (*engine.PrepareStatementResponse, error) {
		attempts++
		if attempts == 1 {
			return nil, status.Error(codes.Unauthenticated, "session expired")
		}
		return &engine.PrepareStatementResponse{EngineIP: "10.0.0.9", QueryId: "q-2", SessionId: in.SessionId}, nil
	}
	f.metaFn = func(ctx context.Context, in *engine.GetResultMetadataRequest) (*engine.GetResultMetadataResponse, error) {
		return &engine.GetResultMetadataResponse{ResultMetaData: metaBlob(0, nil)}, nil
	}
	c := newClientWithStub(Config{Cluster: "c"}, f)
	rows, err := c.Execute(context.Background(), e6.ExecuteRequest{SQL: "select 1"})
	if err != nil {
		t.Fatalf("expected reauth+retry success, got %v", err)
	}
	defer func() { _ = rows.Close() }()
	if attempts != 2 {
		t.Fatalf("expected 2 prepare attempts, got %d", attempts)
	}
	if rows.QueryID() != "q-2" {
		t.Fatalf("queryID = %q", rows.QueryID())
	}
}

func TestRowsDecodeErrorSurfaces(t *testing.T) {
	f := &fakeEngine{}
	f.metaFn = func(ctx context.Context, in *engine.GetResultMetadataRequest) (*engine.GetResultMetadataResponse, error) {
		return &engine.GetResultMetadataResponse{ResultMetaData: metaBlob(1, [][4]string{{"id", "LONG", "", ""}})}, nil
	}
	// Return a non-empty batch; the placeholder wire decoder reports an error,
	// which must surface through rows.Err (not panic, not silently end).
	f.batchFn = func(ctx context.Context, in *engine.GetNextResultBatchRequest) (*engine.GetNextResultBatchResponse, error) {
		return &engine.GetNextResultBatchResponse{ResultBatch: []byte{0x01, 0x02}}, nil
	}
	c := newClientWithStub(Config{Cluster: "c"}, f)
	rows, err := c.Execute(context.Background(), e6.ExecuteRequest{SQL: "select id from t"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	if rows.Next() {
		t.Fatal("expected Next to fail on decode error")
	}
	if rows.Err() == nil {
		t.Fatal("expected decode error on rows.Err()")
	}
	if _, err := rows.Scan(); err == nil {
		t.Fatal("Scan should return the iteration error")
	}
}

func TestMetadataMethods(t *testing.T) {
	c := newClientWithStub(Config{Cluster: "c", DefaultCatalog: "hive"}, &fakeEngine{})
	ctx := context.Background()

	cats, err := c.Catalogs(ctx)
	if err != nil || len(cats) != 2 || cats[0] != "hive" {
		t.Fatalf("catalogs = %v err=%v", cats, err)
	}
	schemas, err := c.Schemas(ctx, "hive")
	if err != nil || len(schemas) != 2 {
		t.Fatalf("schemas = %v err=%v", schemas, err)
	}
	tables, err := c.Tables(ctx, "hive", "public")
	if err != nil || len(tables) != 2 {
		t.Fatalf("tables = %v err=%v", tables, err)
	}
	cols, err := c.Columns(ctx, "hive", "public", "orders")
	if err != nil || len(cols) != 1 || cols[0].Name != "id" || cols[0].Type != "LONG" {
		t.Fatalf("columns = %v err=%v", cols, err)
	}
}

func TestValidateAndStatus(t *testing.T) {
	c := newClientWithStub(Config{Cluster: "c"}, &fakeEngine{})
	if err := c.Validate(context.Background(), e6.ValidateRequest{SQL: "select 1"}); err != nil {
		t.Fatalf("validate: %v", err)
	}
	st, err := c.Status(context.Background(), "q-1")
	if err != nil || !st.Done || st.RowCount != 7 {
		t.Fatalf("status = %+v err=%v", st, err)
	}
}

func TestCancelRoutesToPlanner(t *testing.T) {
	f := &fakeEngine{}
	var gotIP string
	f.cancelFn = func(ctx context.Context, in *engine.CancelQueryRequest) (*engine.CancelQueryResponse, error) {
		gotIP = in.EngineIP
		return &engine.CancelQueryResponse{}, nil
	}
	f.metaFn = func(ctx context.Context, in *engine.GetResultMetadataRequest) (*engine.GetResultMetadataResponse, error) {
		return &engine.GetResultMetadataResponse{ResultMetaData: metaBlob(0, nil)}, nil
	}
	c := newClientWithStub(Config{Cluster: "c"}, f)
	rows, err := c.Execute(context.Background(), e6.ExecuteRequest{SQL: "select 1"})
	if err != nil {
		t.Fatal(err)
	}
	// Cancel an in-flight query (before Close, which would clear the routing entry).
	if err := c.Cancel(context.Background(), "q-1"); err != nil {
		t.Fatal(err)
	}
	if gotIP != "10.0.0.9" {
		t.Fatalf("cancel routed to %q, want planner 10.0.0.9", gotIP)
	}
	_ = rows.Close()
}

type strat struct{ planner string }

func strategyAndPlanner(ctx context.Context) strat {
	md, _ := metadata.FromOutgoingContext(ctx)
	p := ""
	if v := md.Get(headerPlannerIP); len(v) > 0 {
		p = v[0]
	}
	return strat{planner: p}
}
