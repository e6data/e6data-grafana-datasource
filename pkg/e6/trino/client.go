// Package trino is the alternate e6.E6Client transport that talks to e6data via
// the e6-trino-gateway (Trino REST API) using a standard Trino Go driver.
//
// It exists today as a stub to prove the E6Client seam: the native gRPC client
// is the primary, recommended transport (see docs/adr/0001). This implementation
// is intended for environments that already front e6data with the Trino gateway.
//
// ROADMAP: implement using github.com/trinodb/trino-go-client. Known caveat from
// the gateway type mapper — DECIMAL and complex types arrive as varchar; the
// frame builder must account for reduced fidelity vs. the native transport.
package trino

import (
	"context"
	"errors"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
)

// ErrNotImplemented is returned by every method until the Trino transport is built.
var ErrNotImplemented = errors.New("trino transport not implemented — use the native gRPC client (see docs/adr/0001)")

// Config holds Trino-gateway connection parameters.
type Config struct {
	Host          string
	Port          int
	TLSEnabled    bool
	Username      string
	Token         string
	Catalog       string
	Schema        string
	MaxRows       int
}

// Client is a placeholder E6Client backed by the Trino gateway.
type Client struct{ cfg Config }

var _ e6.E6Client = (*Client)(nil)

// New constructs the (currently stubbed) Trino-backed client.
func New(cfg Config) *Client { return &Client{cfg: cfg} }

func (c *Client) Ping(context.Context) error                      { return ErrNotImplemented }
func (c *Client) Execute(context.Context, e6.ExecuteRequest) (e6.Rows, error) {
	return nil, ErrNotImplemented
}
func (c *Client) Cancel(context.Context, string) error             { return ErrNotImplemented }
func (c *Client) Status(context.Context, string) (e6.QueryStatus, error) {
	return e6.QueryStatus{}, ErrNotImplemented
}
func (c *Client) Validate(context.Context, e6.ValidateRequest) error { return ErrNotImplemented }
func (c *Client) Catalogs(context.Context) ([]string, error)        { return nil, ErrNotImplemented }
func (c *Client) Schemas(context.Context, string) ([]string, error) { return nil, ErrNotImplemented }
func (c *Client) Tables(context.Context, string, string) ([]string, error) {
	return nil, ErrNotImplemented
}
func (c *Client) Columns(context.Context, string, string, string) ([]e6.Column, error) {
	return nil, ErrNotImplemented
}
func (c *Client) ClusterStatus(context.Context) (e6.ClusterState, error) {
	return e6.ClusterState{}, ErrNotImplemented
}
func (c *Client) Close() error { return nil }
