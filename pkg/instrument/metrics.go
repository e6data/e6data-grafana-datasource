// Package instrument exposes Prometheus metrics for the data source. The Grafana
// plugin SDK scrapes the process default registry, so collectors are registered
// once as a package-level singleton (instance managers create many datasource
// instances; metrics must not be re-registered per instance).
package instrument

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const namespace = "e6data_datasource"

// Metrics holds the collectors for query observability.
type Metrics struct {
	QueriesTotal  *prometheus.CounterVec // labeled by outcome: success|error|cancelled|timeout
	QueryDuration prometheus.Histogram
	ActiveQueries prometheus.Gauge
	RowsReturned  prometheus.Histogram
}

// Default is the process-wide metrics instance.
var Default = newMetrics(prometheus.DefaultRegisterer)

func newMetrics(reg prometheus.Registerer) *Metrics {
	factory := promauto.With(reg)
	return &Metrics{
		QueriesTotal: factory.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "queries_total",
			Help:      "Total queries executed, labeled by outcome.",
		}, []string{"outcome"}),
		QueryDuration: factory.NewHistogram(prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "query_duration_seconds",
			Help:      "Query execution wall-clock duration.",
			Buckets:   prometheus.ExponentialBuckets(0.05, 2, 12), // 50ms .. ~3.4min
		}),
		ActiveQueries: factory.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "active_queries",
			Help:      "Currently executing queries.",
		}),
		RowsReturned: factory.NewHistogram(prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "rows_returned",
			Help:      "Rows returned per query.",
			Buckets:   prometheus.ExponentialBuckets(10, 10, 7), // 10 .. 10M
		}),
	}
}

// Outcome labels.
const (
	OutcomeSuccess   = "success"
	OutcomeError     = "error"
	OutcomeCancelled = "cancelled"
	OutcomeTimeout   = "timeout"
)

// ObserveQuery records a completed query.
func (m *Metrics) ObserveQuery(outcome string, seconds float64, rows int) {
	m.QueriesTotal.WithLabelValues(outcome).Inc()
	m.QueryDuration.Observe(seconds)
	if rows >= 0 {
		m.RowsReturned.Observe(float64(rows))
	}
}
