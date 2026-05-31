package models

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// QueryFormat controls how result rows are shaped into Grafana frames.
type QueryFormat string

const (
	FormatTable      QueryFormat = "table"
	// FormatTimeSeries matches sqlds v4's sqlutil format string "timeseries".
	// Keep this in sync with the frontend QueryEditor format options.
	FormatTimeSeries QueryFormat = "timeseries"
	FormatLogs       QueryFormat = "logs"
)

// QueryModel is the per-panel query payload sent by the frontend.
type QueryModel struct {
	RawSQL string      `json:"rawSql"`
	Format QueryFormat `json:"format"`

	// Optional per-query overrides of the datasource defaults.
	Catalog string `json:"catalog,omitempty"`
	Schema  string `json:"schema,omitempty"`

	// Populated from the enclosing backend.DataQuery (not the JSON body).
	RefID         string `json:"-"`
	MaxDataPoints int64  `json:"-"`
	IntervalMS    int64  `json:"-"`
	TimeRange     backend.TimeRange `json:"-"`
}

// ParseQuery decodes and validates a single Grafana query.
func ParseQuery(q backend.DataQuery) (*QueryModel, error) {
	var m QueryModel
	if len(q.JSON) > 0 {
		if err := json.Unmarshal(q.JSON, &m); err != nil {
			return nil, fmt.Errorf("invalid query JSON: %w", err)
		}
	}
	if m.Format == "" {
		m.Format = FormatTable
	}
	m.RefID = q.RefID
	m.MaxDataPoints = q.MaxDataPoints
	m.IntervalMS = q.Interval.Milliseconds()
	m.TimeRange = q.TimeRange

	if strings.TrimSpace(m.RawSQL) == "" {
		return nil, fmt.Errorf("query %q has empty SQL", q.RefID)
	}
	switch m.Format {
	case FormatTable, FormatTimeSeries, FormatLogs:
	default:
		return nil, fmt.Errorf("query %q has unknown format %q", q.RefID, m.Format)
	}
	if err := validateIdentifier("catalog", m.Catalog); err != nil {
		return nil, err
	}
	if err := validateIdentifier("schema", m.Schema); err != nil {
		return nil, err
	}
	return &m, nil
}
