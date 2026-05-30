package grpc

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	"github.com/grafana/grafana-plugin-sdk-go/backend/log"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/cluster"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/engine"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/vector"
	"github.com/e6data/e6data-grafana-datasource/pkg/security"
)

// resumeWait bounds how long we wait for a suspended cluster to come back.
const resumeWait = 3 * time.Minute

var errEmptySession = errors.New("authenticate returned an empty session id")

// Config configures a gRPC client. SSRF validation of Host is the caller's
// responsibility (the datasource validates before dialing).
type Config struct {
	Host          string
	Port          int
	TLSEnabled    bool
	TLSSkipVerify bool
	CACert        string

	Cluster  string
	Username string
	Token    string

	DefaultCatalog string
	DefaultSchema  string

	MaxRows       int
	MaxBatchBytes int
}

// Client is the native-gRPC implementation of e6.E6Client.
type Client struct {
	cfg     Config
	conn    *grpc.ClientConn
	eng     engine.QueryEngineServiceClient
	cluster cluster.ClusterServiceClient // nil in stub-based tests
	sess    *session
	active  sync.Map // queryID -> plannerIP, for cancellation routing
}

var _ e6.E6Client = (*Client)(nil)

// Dial creates a client and a (lazy) gRPC connection. grpc.NewClient does not
// open a socket until the first RPC, so Dial is cheap and connection errors
// surface on first use (typically Ping).
func Dial(cfg Config) (*Client, error) {
	if cfg.MaxBatchBytes <= 0 {
		cfg.MaxBatchBytes = 256 << 20
	}
	var creds credentials.TransportCredentials
	if cfg.TLSEnabled {
		tlsCfg, err := security.BuildClientTLSConfig(cfg.CACert, cfg.TLSSkipVerify, cfg.Host)
		if err != nil {
			return nil, err
		}
		creds = credentials.NewTLS(tlsCfg)
	} else {
		creds = insecure.NewCredentials()
	}

	target := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	conn, err := grpc.NewClient(target,
		grpc.WithTransportCredentials(creds),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                30 * time.Second,
			Timeout:             20 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(cfg.MaxBatchBytes)),
	)
	if err != nil {
		return nil, e6.Classify(err)
	}
	eng := engine.NewQueryEngineServiceClient(conn)
	return &Client{
		cfg:     cfg,
		conn:    conn,
		eng:     eng,
		cluster: cluster.NewClusterServiceClient(conn),
		sess:    newSession(eng, cfg.Cluster, cfg.Username, cfg.Token),
	}, nil
}

// newClientWithStub is used by tests to inject a fake engine client.
func newClientWithStub(cfg Config, eng engine.QueryEngineServiceClient) *Client {
	return &Client{cfg: cfg, eng: eng, sess: newSession(eng, cfg.Cluster, cfg.Username, cfg.Token)}
}

// isSuspended reports whether an error is the engine's "cluster is suspended"
// (503) response.
func isSuspended(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "suspend")
}

// resume asks the ClusterService to resume a suspended cluster and polls until it
// reports ready (or resumeWait elapses). e6data clusters auto-suspend when idle,
// so dashboards/health checks must transparently resume them.
func (c *Client) resume(ctx context.Context) error {
	if c.cluster == nil {
		return errors.New("cluster client unavailable")
	}
	req := &cluster.ResumeRequest{User: c.cfg.Username, Password: c.cfg.Token}
	var resumeErr error = errors.New("resume not attempted")
	for _, s := range []Strategy{StrategyBlue, StrategyGreen} {
		if _, err := c.cluster.Resume(outgoingContext(ctx, c.cfg.Cluster, "", s), req); err == nil {
			resumeErr = nil
			break
		} else {
			resumeErr = err
		}
	}
	if resumeErr != nil {
		return e6.Classify(resumeErr)
	}

	deadline := time.Now().Add(resumeWait)
	for {
		for _, s := range []Strategy{StrategyBlue, StrategyGreen} {
			resp, err := c.cluster.Status(outgoingContext(ctx, c.cfg.Cluster, "", s),
				&cluster.ClusterStatusRequest{User: c.cfg.Username, Password: c.cfg.Token})
			if err == nil && statusReady(resp.GetStatus()) {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("cluster did not become ready within timeout")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}

// statusReady interprets a ClusterStatusResponse: ready means a non-transitional
// state (e.g. "active"/"running"), not suspended/resuming/pending.
func statusReady(status string) bool {
	l := strings.ToLower(strings.TrimSpace(status))
	if l == "" {
		return false
	}
	for _, bad := range []string{"suspend", "resum", "pend", "start", "stop", "init"} {
		if strings.Contains(l, bad) {
			return false
		}
	}
	return true
}

// ensureWithResume ensures a session, resuming the cluster once if authenticate
// fails because the cluster is suspended.
func (c *Client) ensureWithResume(ctx context.Context) (string, Strategy, error) {
	sid, strat, err := c.sess.ensure(ctx)
	if err != nil && isSuspended(err) {
		if rerr := c.resume(ctx); rerr == nil {
			c.sess.invalidate()
			sid, strat, err = c.sess.ensure(ctx)
		}
	}
	return sid, strat, err
}

// call ensures a session, runs fn with the routing context, and retries once
// after resuming a suspended cluster and/or re-authenticating.
func (c *Client) call(ctx context.Context, plannerIP string, fn func(mdCtx context.Context, sessionID string) error) error {
	sid, strat, err := c.ensureWithResume(ctx)
	if err != nil {
		return err
	}
	runErr := fn(outgoingContext(ctx, c.cfg.Cluster, plannerIP, strat), sid)
	if isSuspended(runErr) {
		if rerr := c.resume(ctx); rerr == nil {
			c.sess.invalidate()
			if sid, strat, err = c.sess.ensure(ctx); err == nil {
				runErr = fn(outgoingContext(ctx, c.cfg.Cluster, plannerIP, strat), sid)
			}
		}
	}
	if runErr != nil && e6.Classify(runErr).Category == e6.CategoryAuth {
		c.sess.invalidate()
		sid, strat, err = c.sess.ensure(ctx)
		if err != nil {
			return err
		}
		runErr = fn(outgoingContext(ctx, c.cfg.Cluster, plannerIP, strat), sid)
	}
	if runErr != nil {
		return e6.Classify(runErr)
	}
	return nil
}

// Ping authenticates and performs a lightweight health check.
func (c *Client) Ping(ctx context.Context) error {
	return c.call(ctx, "", func(mdCtx context.Context, _ string) error {
		_, err := c.eng.HealthCheck(mdCtx, &engine.HealthCheckRequest{})
		return err
	})
}

// Execute prepares, executes, and returns a streaming Rows over the result.
func (c *Client) Execute(ctx context.Context, req e6.ExecuteRequest) (e6.Rows, error) {
	catalog := orDefault(req.Catalog, c.cfg.DefaultCatalog)
	schema := orDefault(req.Schema, c.cfg.DefaultSchema)
	maxRows := req.MaxRows
	if maxRows <= 0 {
		maxRows = c.cfg.MaxRows
	}

	sid, strat, err := c.ensureWithResume(ctx)
	if err != nil {
		return nil, err
	}

	var prep *engine.PrepareStatementResponse
	prepare := func(sessionID string, s Strategy) error {
		// Match the reference Python connector: send no plannerip header and no
		// PlannerIp body field on the *first* RPC after authenticate. The engine
		// picks a planner and returns its engineIP in the response, which the
		// follow-up Execute/GetResultMetadata/GetNextResultBatch calls use as
		// their plannerip. Passing the auth-response engineIP here makes the
		// engine reject the call with "Application error processing RPC".
		prepReq := &engine.PrepareStatementV2Request{
			SessionId:   sessionID,
			Schema:      schema,
			Catalog:     catalog,
			QueryString: req.SQL,
		}
		log.DefaultLogger.Info("e6 prepareStatementV2",
			"cluster", c.cfg.Cluster,
			"strategy", s,
			"sessionIdLen", len(sessionID),
			"schema", schema, "catalog", catalog)
		var perr error
		prep, perr = c.eng.PrepareStatementV2(outgoingContext(ctx, c.cfg.Cluster, "", s), prepReq)
		if perr != nil {
			log.DefaultLogger.Warn("e6 prepareStatementV2 failed", "err", perr)
		}
		return perr
	}
	if perr := prepare(sid, strat); perr != nil {
		if isSuspended(perr) {
			if rerr := c.resume(ctx); rerr == nil {
				c.sess.invalidate()
				if sid, strat, err = c.sess.ensure(ctx); err == nil {
					perr = prepare(sid, strat)
				}
			}
		}
		if perr != nil && e6.Classify(perr).Category == e6.CategoryAuth {
			c.sess.invalidate()
			if sid, strat, err = c.sess.ensure(ctx); err != nil {
				return nil, err
			}
			perr = prepare(sid, strat)
		}
		if perr != nil {
			return nil, e6.Classify(perr)
		}
	}

	plannerIP, queryID := prep.EngineIP, prep.QueryId
	c.active.Store(queryID, plannerIP)

	mdCtx := outgoingContext(ctx, c.cfg.Cluster, plannerIP, strat)
	if _, err := c.eng.ExecuteStatementV2(mdCtx, &engine.ExecuteStatementV2Request{
		EngineIP: plannerIP, SessionId: sid, QueryId: queryID,
	}); err != nil {
		c.active.Delete(queryID)
		return nil, e6.Classify(err)
	}

	metaResp, err := c.eng.GetResultMetadata(mdCtx, &engine.GetResultMetadataRequest{
		EngineIP: plannerIP, SessionId: sid, QueryId: queryID,
	})
	if err != nil {
		c.active.Delete(queryID)
		return nil, e6.Classify(err)
	}
	schemaParsed, err := parseResultMetadata(metaResp.ResultMetaData)
	if err != nil {
		c.active.Delete(queryID)
		return nil, e6.Classify(err)
	}

	return &rows{
		ctx:       ctx,
		eng:       c.eng,
		cluster:   c.cfg.Cluster,
		plannerIP: plannerIP,
		sessionID: sid,
		strategy:  strat,
		queryID:   queryID,
		schema:    *schemaParsed,
		maxRows:   maxRows,
		idx:       -1,
		started:   time.Now(),
		onClose:   func() { c.active.Delete(queryID) },
	}, nil
}

// Cancel aborts an in-flight query.
func (c *Client) Cancel(ctx context.Context, queryID string) error {
	plannerIP, _ := c.active.Load(queryID)
	ip, _ := plannerIP.(string)
	err := c.call(ctx, ip, func(mdCtx context.Context, sid string) error {
		_, e := c.eng.CancelQuery(mdCtx, &engine.CancelQueryRequest{EngineIP: ip, SessionId: sid, QueryId: queryID})
		return e
	})
	c.active.Delete(queryID)
	return err
}

// ClusterStatus queries ClusterService.Status across both blue/green strategies
// and returns the first successful response. Used by the Config editor to
// surface "Active / Suspended / Resuming" inline next to the Cluster name.
func (c *Client) ClusterStatus(ctx context.Context) (e6.ClusterState, error) {
	if c.cluster == nil {
		return e6.ClusterState{}, errors.New("cluster control plane unavailable")
	}
	req := &cluster.ClusterStatusRequest{User: c.cfg.Username, Password: c.cfg.Token}
	var firstErr error
	for _, s := range []Strategy{StrategyBlue, StrategyGreen} {
		resp, err := c.cluster.Status(outgoingContext(ctx, c.cfg.Cluster, "", s), req)
		if err == nil {
			status := strings.ToLower(strings.TrimSpace(resp.GetStatus()))
			return e6.ClusterState{Status: status, Ready: statusReady(resp.GetStatus())}, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return e6.ClusterState{}, e6.Classify(firstErr)
}

// Status reports completion and row count for a query.
func (c *Client) Status(ctx context.Context, queryID string) (e6.QueryStatus, error) {
	plannerIP, _ := c.active.Load(queryID)
	ip, _ := plannerIP.(string)
	var out e6.QueryStatus
	err := c.call(ctx, ip, func(mdCtx context.Context, sid string) error {
		resp, e := c.eng.Status(mdCtx, &engine.StatusRequest{EngineIP: ip, SessionId: sid, QueryId: queryID})
		if e != nil {
			return e
		}
		out = e6.QueryStatus{Done: resp.Status, RowCount: resp.RowCount}
		return nil
	})
	return out, err
}

// Validate performs a server-side dry run.
func (c *Client) Validate(ctx context.Context, req e6.ValidateRequest) error {
	catalog := orDefault(req.Catalog, c.cfg.DefaultCatalog)
	schema := orDefault(req.Schema, c.cfg.DefaultSchema)
	return c.call(ctx, "", func(mdCtx context.Context, sid string) error {
		_, e := c.eng.DryRunV2(mdCtx, &engine.DryRunRequestV2{
			SessionId: sid, Schema: schema, Catalog: catalog, QueryString: req.SQL,
		})
		return e
	})
}

// Catalogs lists available catalogs.
func (c *Client) Catalogs(ctx context.Context) ([]string, error) {
	var out []string
	err := c.call(ctx, "", func(mdCtx context.Context, _ string) error {
		resp, e := c.eng.GetCataloges(mdCtx, &engine.GetCatalogesRequest{})
		if e != nil {
			return e
		}
		for _, cr := range resp.CatalogResponses {
			out = append(out, cr.Name)
		}
		return nil
	})
	return out, err
}

// Schemas lists schemas/databases in a catalog.
func (c *Client) Schemas(ctx context.Context, catalog string) ([]string, error) {
	catalog = orDefault(catalog, c.cfg.DefaultCatalog)
	var out []string
	err := c.call(ctx, "", func(mdCtx context.Context, sid string) error {
		resp, e := c.eng.GetSchemaNamesV2(mdCtx, &engine.GetSchemaNamesV2Request{SessionId: sid, Catalog: catalog})
		if e != nil {
			return e
		}
		out = resp.Schemas
		return nil
	})
	return out, err
}

// Tables lists tables in a schema.
func (c *Client) Tables(ctx context.Context, catalog, schema string) ([]string, error) {
	catalog = orDefault(catalog, c.cfg.DefaultCatalog)
	var out []string
	err := c.call(ctx, "", func(mdCtx context.Context, sid string) error {
		resp, e := c.eng.GetTablesV2(mdCtx, &engine.GetTablesV2Request{SessionId: sid, Schema: schema, Catalog: catalog})
		if e != nil {
			return e
		}
		out = resp.Tables
		return nil
	})
	return out, err
}

// Columns lists columns of a table.
func (c *Client) Columns(ctx context.Context, catalog, schema, table string) ([]e6.Column, error) {
	catalog = orDefault(catalog, c.cfg.DefaultCatalog)
	var out []e6.Column
	err := c.call(ctx, "", func(mdCtx context.Context, sid string) error {
		resp, e := c.eng.GetColumnsV2(mdCtx, &engine.GetColumnsV2Request{SessionId: sid, Schema: schema, Table: table, Catalog: catalog})
		if e != nil {
			return e
		}
		for _, f := range resp.FieldInfo {
			out = append(out, e6.Column{Name: f.FieldName, Type: f.FieldType})
		}
		return nil
	})
	return out, err
}

// Close releases the gRPC connection.
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// rows is the streaming iterator returned by Execute. It pulls one Thrift result
// batch at a time via getNextResultBatch and decodes it lazily, bounding memory.
type rows struct {
	ctx       context.Context
	eng       engine.QueryEngineServiceClient
	cluster   string
	plannerIP string
	sessionID string
	strategy  Strategy
	queryID   string
	schema    e6.ResultSchema
	maxRows   int
	started   time.Time
	onClose   func()

	chunk     *vector.Chunk
	chunkRows int
	idx       int
	emitted   int
	cur       []any
	done      bool
	err       error
}

func (r *rows) QueryID() string        { return r.queryID }
func (r *rows) Schema() e6.ResultSchema { return r.schema }

func (r *rows) Next() bool {
	if r.err != nil || r.done {
		return false
	}
	if r.maxRows > 0 && r.emitted >= r.maxRows {
		r.done = true
		return false
	}
	for r.chunk == nil || r.idx+1 >= r.chunkRows {
		if !r.fetch() {
			return false
		}
	}
	r.idx++
	row := make([]any, len(r.schema.Columns))
	for ci, col := range r.schema.Columns {
		var v *vector.Vector
		if ci < len(r.chunk.Vectors) {
			v = r.chunk.Vectors[ci]
		}
		val, err := vectorValue(v, col.EngineType, r.idx)
		if err != nil {
			r.err = e6.Classify(err)
			return false
		}
		row[ci] = val
	}
	r.cur = row
	r.emitted++
	return true
}

func (r *rows) fetch() bool {
	mdCtx := outgoingContext(r.ctx, r.cluster, r.plannerIP, r.strategy)
	resp, err := r.eng.GetNextResultBatch(mdCtx, &engine.GetNextResultBatchRequest{
		EngineIP: r.plannerIP, SessionId: r.sessionID, QueryId: r.queryID,
	})
	if err != nil {
		r.err = e6.Classify(err)
		return false
	}
	if len(resp.ResultBatch) == 0 {
		r.done = true
		return false
	}
	chunk, err := vector.DecodeChunk(resp.ResultBatch)
	if err != nil {
		r.err = e6.Classify(err)
		return false
	}
	n := rowCount(chunk)
	if n == 0 {
		r.done = true
		return false
	}
	r.chunk = chunk
	r.chunkRows = n
	r.idx = -1
	return true
}

func (r *rows) Scan() ([]any, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.cur, nil
}

func (r *rows) Stats() e6.QueryStats {
	return e6.QueryStats{
		QueryID:      r.queryID,
		ExecutionMS:  time.Since(r.started).Milliseconds(),
		RowsReturned: int64(r.emitted),
	}
}

func (r *rows) Err() error { return r.err }

func (r *rows) Close() error {
	if r.onClose != nil {
		r.onClose()
	}
	mdCtx := outgoingContext(r.ctx, r.cluster, r.plannerIP, r.strategy)
	done := true
	_, err := r.eng.ClearOrCancelQuery(mdCtx, &engine.ClearOrCancelQueryRequest{
		EngineIP: r.plannerIP, SessionId: r.sessionID, QueryId: r.queryID, IsDone: &done,
	})
	if err != nil {
		return e6.Classify(err)
	}
	return nil
}
