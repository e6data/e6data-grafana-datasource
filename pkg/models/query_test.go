package models

import (
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

func mkQuery(refID, json string) backend.DataQuery {
	return backend.DataQuery{
		RefID:         refID,
		MaxDataPoints: 100,
		Interval:      10 * time.Second,
		TimeRange:     backend.TimeRange{From: time.Now().Add(-time.Hour), To: time.Now()},
		JSON:          []byte(json),
	}
}

func TestParseQueryDefaultsToTable(t *testing.T) {
	m, err := ParseQuery(mkQuery("A", `{"rawSql":"select 1"}`))
	if err != nil {
		t.Fatal(err)
	}
	if m.Format != FormatTable {
		t.Fatalf("expected default table format, got %q", m.Format)
	}
	if m.RefID != "A" || m.IntervalMS != 10000 {
		t.Fatalf("enclosing fields not populated: %+v", m)
	}
}

func TestParseQueryRejectsEmptySQL(t *testing.T) {
	if _, err := ParseQuery(mkQuery("A", `{"rawSql":"   "}`)); err == nil {
		t.Fatal("expected error for empty SQL")
	}
}

func TestParseQueryRejectsUnknownFormat(t *testing.T) {
	if _, err := ParseQuery(mkQuery("A", `{"rawSql":"select 1","format":"bogus"}`)); err == nil {
		t.Fatal("expected error for unknown format")
	}
}

func TestParseQueryAcceptsTimeSeries(t *testing.T) {
	m, err := ParseQuery(mkQuery("A", `{"rawSql":"select t, v","format":"time_series"}`))
	if err != nil {
		t.Fatal(err)
	}
	if m.Format != FormatTimeSeries {
		t.Fatalf("unexpected format %q", m.Format)
	}
}
