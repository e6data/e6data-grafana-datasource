package instrument

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestObserveQueryRecords(t *testing.T) {
	m := newMetrics(prometheus.NewRegistry()) // isolated registry to avoid global state
	m.ObserveQuery(OutcomeSuccess, 0.25, 100)
	m.ObserveQuery(OutcomeError, 1.5, -1)

	if got := testutil.ToFloat64(m.QueriesTotal.WithLabelValues(OutcomeSuccess)); got != 1 {
		t.Fatalf("success counter = %v, want 1", got)
	}
	if got := testutil.ToFloat64(m.QueriesTotal.WithLabelValues(OutcomeError)); got != 1 {
		t.Fatalf("error counter = %v, want 1", got)
	}
}

func TestActiveQueriesGauge(t *testing.T) {
	m := newMetrics(prometheus.NewRegistry())
	m.ActiveQueries.Inc()
	m.ActiveQueries.Inc()
	m.ActiveQueries.Dec()
	if got := testutil.ToFloat64(m.ActiveQueries); got != 1 {
		t.Fatalf("active gauge = %v, want 1", got)
	}
}
