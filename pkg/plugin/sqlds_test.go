package plugin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
	"github.com/e6data/e6data-grafana-datasource/pkg/models"
)

// fakeMeta implements e6.E6Client for Completable/route tests.
type fakeMeta struct {
	schemas     []string
	tables      []string
	columns     []e6.Column
	validateErr error
	cancelled   []string
}

func (f *fakeMeta) Ping(context.Context) error                              { return nil }
func (f *fakeMeta) Execute(context.Context, e6.ExecuteRequest) (e6.Rows, error) { return nil, nil }
func (f *fakeMeta) Cancel(_ context.Context, id string) error               { f.cancelled = append(f.cancelled, id); return nil }
func (f *fakeMeta) Status(context.Context, string) (e6.QueryStatus, error)  { return e6.QueryStatus{}, nil }
func (f *fakeMeta) Validate(context.Context, e6.ValidateRequest) error      { return f.validateErr }
func (f *fakeMeta) Catalogs(context.Context) ([]string, error)              { return []string{"hive"}, nil }
func (f *fakeMeta) Schemas(context.Context, string) ([]string, error)       { return f.schemas, nil }
func (f *fakeMeta) Tables(context.Context, string, string) ([]string, error) { return f.tables, nil }
func (f *fakeMeta) Columns(context.Context, string, string, string) ([]e6.Column, error) {
	return f.columns, nil
}
func (f *fakeMeta) ClusterStatus(context.Context) (e6.ClusterState, error) {
	return e6.ClusterState{Status: "active", Ready: true}, nil
}
func (f *fakeMeta) Close() error { return nil }

func driverWithMeta(m e6.E6Client) *e6Driver {
	return &e6Driver{settings: &models.Settings{}, meta: m}
}

func TestSettingsMapping(t *testing.T) {
	drv := &e6Driver{}
	dsi := backend.DataSourceInstanceSettings{
		JSONData:                []byte(`{"host":"engine.e6data.com","username":"u","retries":7,"retryPauseSeconds":2,"maxRows":5000,"queryTimeoutSeconds":120}`),
		DecryptedSecureJSONData: map[string]string{"accessToken": "tok-123456"},
	}
	s := drv.Settings(context.Background(), dsi)
	if s.Retries != 7 || s.Pause != 2 || s.RowLimit != 5000 || s.Timeout.Seconds() != 120 {
		t.Fatalf("unexpected settings mapping: %+v", s)
	}
	if len(s.RetryOn) == 0 || !s.Errors {
		t.Fatal("expected RetryOn and Errors set")
	}
}

func TestCompletable(t *testing.T) {
	drv := driverWithMeta(&fakeMeta{
		schemas: []string{"public", "sales"},
		tables:  []string{"orders"},
		columns: []e6.Column{{Name: "id", Type: "LONG"}, {Name: "ts", Type: "TIMESTAMP"}},
	})
	ctx := context.Background()
	if s, err := drv.Schemas(ctx, map[string]string{"catalog": "hive"}); err != nil || len(s) != 2 {
		t.Fatalf("schemas = %v err=%v", s, err)
	}
	if tb, err := drv.Tables(ctx, map[string]string{"catalog": "hive", "schema": "public"}); err != nil || len(tb) != 1 {
		t.Fatalf("tables = %v err=%v", tb, err)
	}
	cols, err := drv.Columns(ctx, map[string]string{"catalog": "hive", "schema": "public", "table": "orders"})
	if err != nil || len(cols) != 2 || cols[0] != "id" {
		t.Fatalf("columns = %v err=%v", cols, err)
	}
}

func TestHandleValidate(t *testing.T) {
	drv := driverWithMeta(&fakeMeta{})
	body, _ := json.Marshal(map[string]string{"sql": "select 1"})
	req := httptest.NewRequest(http.MethodPost, "/validate", strings.NewReader(string(body)))
	rw := httptest.NewRecorder()
	drv.handleValidate(rw, req)
	var got map[string]any
	_ = json.Unmarshal(rw.Body.Bytes(), &got)
	if got["valid"] != true {
		t.Fatalf("expected valid=true, got %v", got)
	}
}

func TestHandleCancel(t *testing.T) {
	fm := &fakeMeta{}
	drv := driverWithMeta(fm)
	body, _ := json.Marshal(map[string]string{"queryId": "q-1"})
	req := httptest.NewRequest(http.MethodPost, "/cancel", strings.NewReader(string(body)))
	rw := httptest.NewRecorder()
	drv.handleCancel(rw, req)
	if rw.Code != http.StatusOK || len(fm.cancelled) != 1 || fm.cancelled[0] != "q-1" {
		t.Fatalf("cancel failed: code=%d cancelled=%v", rw.Code, fm.cancelled)
	}
}
