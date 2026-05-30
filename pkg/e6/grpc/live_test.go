package grpc

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
)

// TestLive runs against a real e6data cluster when E6_HOST + E6_TOKEN are set in
// the environment. It is skipped otherwise, so it is safe to commit and run in
// CI as a contract/smoke test (point it at a trial cluster via secrets).
//
//	E6_HOST=... E6_PORT=443 E6_CLUSTER=... E6_CATALOG=... E6_SCHEMA=... \
//	E6_USER=you@org E6_TOKEN=... go test -run TestLive -v ./pkg/e6/grpc/
func TestLive(t *testing.T) {
	host := os.Getenv("E6_HOST")
	token := os.Getenv("E6_TOKEN")
	if host == "" || token == "" {
		t.Skip("live test skipped: set E6_HOST and E6_TOKEN to run")
	}
	port := 443
	if p := os.Getenv("E6_PORT"); p != "" {
		port, _ = strconv.Atoi(p)
	}
	catalog := os.Getenv("E6_CATALOG")
	schema := os.Getenv("E6_SCHEMA")

	client, err := Dial(Config{
		Host:           host,
		Port:           port,
		TLSEnabled:     true,
		Cluster:        os.Getenv("E6_CLUSTER"),
		Username:       os.Getenv("E6_USER"),
		Token:          token,
		DefaultCatalog: catalog,
		DefaultSchema:  schema,
		MaxRows:        50,
	})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = client.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()

	if err := client.Ping(ctx); err != nil {
		t.Logf("Ping (authenticate + healthCheck) error: %v", err)
	} else {
		t.Log("authenticate + healthCheck OK")
	}

	if cats, err := client.Catalogs(ctx); err != nil {
		t.Logf("Catalogs error: %v", err)
	} else {
		t.Logf("catalogs: %v", cats)
	}
	if schemas, err := client.Schemas(ctx, catalog); err != nil {
		t.Logf("Schemas error: %v", err)
	} else {
		t.Logf("schemas in %q: %v", catalog, trunc(schemas))
	}
	tables, err := client.Tables(ctx, catalog, schema)
	if err != nil {
		t.Logf("Tables error: %v", err)
	} else {
		t.Logf("tables in %q.%q: %v", catalog, schema, trunc(tables))
	}

	// Basic literal query: exercises the full prepare/execute/metadata/decode path.
	runQuery(ctx, t, client, "SELECT 1 AS i, CAST(1.5 AS DOUBLE) AS d, 'hello' AS s")

	// Sample type-rich tables (bare names rely on the connection's default
	// catalog/schema) to exercise real decimal/date/timestamp column types.
	for _, tbl := range []string{"date_dim", "store_sales"} {
		runQuery(ctx, t, client, "SELECT * FROM "+tbl+" LIMIT 2")
	}
}

func runQuery(ctx context.Context, t *testing.T, client e6.E6Client, sql string) {
	t.Helper()
	rows, err := client.Execute(ctx, e6.ExecuteRequest{SQL: sql})
	if err != nil {
		t.Logf("query %q: execute error: %v", sql, err)
		return
	}
	defer func() { _ = rows.Close() }()
	sch := rows.Schema()
	cols := make([]string, len(sch.Columns))
	for i, c := range sch.Columns {
		cols[i] = c.Name + ":" + c.EngineType
	}
	t.Logf("query %q -> queryId=%s schema=%v", sql, rows.QueryID(), cols)
	n := 0
	for rows.Next() {
		vals, err := rows.Scan()
		if err != nil {
			t.Logf("scan error: %v", err)
			break
		}
		if n < 3 {
			t.Logf("  row %d: %v", n, vals)
		}
		n++
	}
	if err := rows.Err(); err != nil {
		t.Logf("iteration error: %v", err)
	}
	t.Logf("  total rows: %d", n)
}

func trunc[T any](s []T) []T {
	if len(s) > 15 {
		return s[:15]
	}
	return s
}
