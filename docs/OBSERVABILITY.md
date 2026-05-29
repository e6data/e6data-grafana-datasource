# Observability

## Metrics (Prometheus)

Registered on the process default registry (`pkg/instrument`) and scraped via the
plugin's metrics endpoint. Namespace `e6data_datasource`:

| Metric | Type | Labels | Meaning |
|--------|------|--------|---------|
| `queries_total` | counter | `outcome` (success/error/cancelled/timeout) | queries executed |
| `query_duration_seconds` | histogram | — | wall-clock execution time |
| `active_queries` | gauge | — | in-flight queries |
| `rows_returned` | histogram | — | rows per query |

These cover the PRD's required signals: active queries, failed queries, query
duration, throughput (rate of `queries_total`), timeout count
(`queries_total{outcome="timeout"}`), and cancellation count
(`outcome="cancelled"`).

## Logs

Structured logs via the Grafana plugin SDK logger. Every message is passed
through `security.Redactor`, so tokens, passwords, `Authorization`/`Bearer`, and
`accessToken` JSON never appear. The **Debug** datasource setting enables verbose
logging for troubleshooting. Each query failure logs its error **category**
(see the error taxonomy in `pkg/e6/errors.go`).

## Tracing (planned)

OpenTelemetry export is on the roadmap. The plugin SDK supports context
propagation; spans would wrap Execute/metadata RPCs with attributes for query id
and category (never secrets). See [roadmap.md](roadmap.md).

## Query inspector

Each frame carries `Meta.ExecutedQueryString` (interpolated SQL — no secrets) and
`Meta.Custom` with `queryId`, `executionMs`, and `rowsReturned`. This mirrors the
Databricks "Generated SQL" link while guaranteeing no credential leakage.

## Dashboards / alerts (suggested)

- Alert on `rate(queries_total{outcome="error"}[5m])` and the p95 of
  `query_duration_seconds`.
- Watch `active_queries` against the configured **Max concurrent queries** to
  detect saturation during refresh storms.
