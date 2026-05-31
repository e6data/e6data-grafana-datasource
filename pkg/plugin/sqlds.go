// Package plugin wires e6data into Grafana via the shared grafana/sqlds
// framework: the e6Driver implements sqlds.Driver (backed by the e6sql
// database/sql driver over the native gRPC client) and sqlds.Completable for
// schema autocomplete. See docs/adr/0002.
package plugin

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/data/sqlutil"
	"github.com/grafana/sqlds/v4"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
	e6grpc "github.com/e6data/e6data-grafana-datasource/pkg/e6/grpc"
	"github.com/e6data/e6data-grafana-datasource/pkg/e6sql"
	"github.com/e6data/e6data-grafana-datasource/pkg/models"
	"github.com/e6data/e6data-grafana-datasource/pkg/security"
)

// pluginID must match src/plugin.json "id" and the executable's Manage id.
const pluginID = "e6data-queryengine-datasource"

// e6Driver implements sqlds.Driver + sqlds.Completable for e6data.
type e6Driver struct {
	mu       sync.Mutex
	settings *models.Settings
	redactor *security.Redactor
	meta     e6.E6Client // lazily-created, TTL-cached metadata client
}

var (
	_ sqlds.Driver      = (*e6Driver)(nil)
	_ sqlds.Completable = (*e6Driver)(nil)
)

func grpcConfig(s *models.Settings) e6grpc.Config {
	return e6grpc.Config{
		Host:           s.Host,
		Port:           s.Port,
		TLSEnabled:     s.TLSEnabled,
		TLSSkipVerify:  s.TLSSkipVerify,
		CACert:         s.CACert,
		Cluster:        s.ClusterName,
		Username:       s.Username,
		Token:          s.AccessToken,
		DefaultCatalog: s.Catalog,
		DefaultSchema:  s.Database,
		MaxRows:        s.MaxRows,
		MaxBatchBytes:  s.MaxBatchBytes,
	}
}

// Connect validates settings, enforces SSRF policy, and returns a pooled *sql.DB
// backed by the e6sql driver. sqlds calls db.Ping for health checks.
func (d *e6Driver) Connect(_ context.Context, dsi backend.DataSourceInstanceSettings, _ json.RawMessage) (*sql.DB, error) {
	s, err := models.LoadSettings(dsi)
	if err != nil {
		return nil, backend.DownstreamError(err)
	}
	if err := security.ValidateOutboundHost(s.Host, s.AllowPrivateNetworks, s.HostAllowlist); err != nil {
		return nil, backend.DownstreamError(err)
	}

	d.mu.Lock()
	d.settings = s
	d.redactor = security.NewRedactor(s.AccessToken, s.CACert)
	d.mu.Unlock()

	cfg := grpcConfig(s)
	connector := e6sql.NewConnector(func(context.Context) (e6.E6Client, error) {
		return e6grpc.Dial(cfg)
	}, s.Catalog, s.Database, s.MaxRows)

	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(s.MaxConcurrentQueries)
	db.SetMaxIdleConns(s.MaxConcurrentQueries)
	db.SetConnMaxIdleTime(5 * time.Minute)
	return db, nil
}

// Settings maps the datasource config to sqlds tuning (retries, timeout, row
// limit). RetryOn substrings match the gRPC error text for transient failures.
func (d *e6Driver) Settings(_ context.Context, dsi backend.DataSourceInstanceSettings) sqlds.DriverSettings {
	s, err := models.LoadSettings(dsi)
	if err != nil {
		return sqlds.DriverSettings{}
	}
	return sqlds.DriverSettings{
		Timeout:  s.QueryTimeout(),
		Retries:  s.Retries,
		Pause:    s.RetryPauseSeconds,
		RetryOn:  []string{"Unavailable", "ResourceExhausted", "connection refused", "engine unavailable"},
		RowLimit: int64(s.MaxRows),
		Errors:   true,
	}
}

func (d *e6Driver) Macros() sqlds.Macros               { return e6Macros() }
func (d *e6Driver) Converters() []sqlutil.Converter    { return nil }

// metaClient lazily dials a TTL-cached client for metadata/validation/cancel.
func (d *e6Driver) metaClient() (e6.E6Client, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.meta != nil {
		return d.meta, nil
	}
	if d.settings == nil {
		return nil, fmt.Errorf("datasource is not connected")
	}
	c, err := e6grpc.Dial(grpcConfig(d.settings))
	if err != nil {
		return nil, err
	}
	d.meta = e6.NewCachingClient(c, d.settings.MetadataCacheTTL())
	return d.meta, nil
}

func (d *e6Driver) closeMeta() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.meta != nil {
		_ = d.meta.Close()
		d.meta = nil
	}
}

// --- sqlds.Completable (autocomplete: /schemas, /tables, /columns) ---

func (d *e6Driver) Schemas(ctx context.Context, opts sqlds.Options) ([]string, error) {
	c, err := d.metaClient()
	if err != nil {
		return nil, err
	}
	return c.Schemas(ctx, opts["catalog"])
}

func (d *e6Driver) Tables(ctx context.Context, opts sqlds.Options) ([]string, error) {
	c, err := d.metaClient()
	if err != nil {
		return nil, err
	}
	return c.Tables(ctx, opts["catalog"], opts["schema"])
}

func (d *e6Driver) Columns(ctx context.Context, opts sqlds.Options) ([]string, error) {
	c, err := d.metaClient()
	if err != nil {
		return nil, err
	}
	cols, err := c.Columns(ctx, opts["catalog"], opts["schema"], opts["table"])
	if err != nil {
		return nil, err
	}
	names := make([]string, len(cols))
	for i, col := range cols {
		names[i] = col.Name
	}
	return names, nil
}

// --- custom resource routes (catalogs, validate, cancel) ---

// handleCatalogs lists catalogs (sqlds Completable only covers schemas/tables/columns).
func (d *e6Driver) handleCatalogs(rw http.ResponseWriter, req *http.Request) {
	c, err := d.metaClient()
	if err != nil {
		writeJSON(rw, http.StatusBadGateway, map[string]any{"error": e6.Classify(err).UserMessage()})
		return
	}
	cats, err := c.Catalogs(req.Context())
	if err != nil {
		writeJSON(rw, http.StatusBadGateway, map[string]any{"error": e6.Classify(err).UserMessage()})
		return
	}
	if cats == nil {
		cats = []string{}
	}
	writeJSON(rw, http.StatusOK, cats)
}

func (d *e6Driver) handleValidate(rw http.ResponseWriter, req *http.Request) {
	var body struct {
		SQL     string `json:"sql"`
		Catalog string `json:"catalog"`
		Schema  string `json:"schema"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		writeJSON(rw, http.StatusBadRequest, map[string]any{"valid": false, "error": "invalid request body"})
		return
	}
	c, err := d.metaClient()
	if err != nil {
		writeJSON(rw, http.StatusBadGateway, map[string]any{"valid": false, "error": e6.Classify(err).UserMessage()})
		return
	}
	if err := c.Validate(req.Context(), e6.ValidateRequest{SQL: body.SQL, Catalog: body.Catalog, Schema: body.Schema}); err != nil {
		writeJSON(rw, http.StatusOK, map[string]any{"valid": false, "error": e6.Classify(err).UserMessage()})
		return
	}
	writeJSON(rw, http.StatusOK, map[string]any{"valid": true})
}

// handleClusterStatus reports the engine's view of the configured cluster's
// lifecycle (active / suspended / resuming) so the Config editor can show a
// status pill inline next to the Cluster name field.
func (d *e6Driver) handleClusterStatus(rw http.ResponseWriter, req *http.Request) {
	c, err := d.metaClient()
	if err != nil {
		writeJSON(rw, http.StatusBadGateway, map[string]any{"error": e6.Classify(err).UserMessage()})
		return
	}
	state, err := c.ClusterStatus(req.Context())
	if err != nil {
		writeJSON(rw, http.StatusBadGateway, map[string]any{"error": e6.Classify(err).UserMessage()})
		return
	}
	writeJSON(rw, http.StatusOK, state)
}

func (d *e6Driver) handleCancel(rw http.ResponseWriter, req *http.Request) {
	var body struct {
		QueryID string `json:"queryId"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body.QueryID == "" {
		writeJSON(rw, http.StatusBadRequest, map[string]any{"ok": false, "error": "queryId is required"})
		return
	}
	c, err := d.metaClient()
	if err != nil {
		writeJSON(rw, http.StatusBadGateway, map[string]any{"ok": false, "error": e6.Classify(err).UserMessage()})
		return
	}
	if err := c.Cancel(req.Context(), body.QueryID); err != nil {
		writeJSON(rw, http.StatusOK, map[string]any{"ok": false, "error": e6.Classify(err).UserMessage()})
		return
	}
	writeJSON(rw, http.StatusOK, map[string]any{"ok": true})
}

func writeJSON(rw http.ResponseWriter, status int, payload any) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status)
	_ = json.NewEncoder(rw).Encode(payload)
}

// instance wraps the sqlds datasource so the metadata client is also released
// when Grafana disposes the instance.
type instance struct {
	*sqlds.SQLDatasource
	driver *e6Driver
}

func (i *instance) Dispose() {
	i.SQLDatasource.Dispose()
	i.driver.closeMeta()
}

// NewDatasource is the instance factory registered with datasource.Manage.
func NewDatasource(ctx context.Context, dsi backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	drv := &e6Driver{}
	ds := sqlds.NewDatasource(drv)
	ds.Completable = drv
	ds.EnableRowLimit = true
	ds.CustomRoutes = map[string]func(http.ResponseWriter, *http.Request){
		"/catalogs":       drv.handleCatalogs,
		"/validate":       drv.handleValidate,
		"/cancel":         drv.handleCancel,
		"/cluster-status": drv.handleClusterStatus,
	}
	if _, err := ds.NewDatasource(ctx, dsi); err != nil {
		return nil, err
	}
	return &instance{SQLDatasource: ds, driver: drv}, nil
}

// PluginID exposes the id for the main entrypoint.
func PluginID() string { return pluginID }
