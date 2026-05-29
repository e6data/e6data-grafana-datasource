# Grafana compatibility matrix

| Capability | Supported | Notes |
|------------|-----------|-------|
| Grafana OSS | ✅ | `grafanaDependency >= 10.4.0` |
| Grafana Enterprise | ✅ | Same backend plugin |
| Grafana Cloud | ✅ | Requires a signed build |
| Backend execution | ✅ | All queries run server-side |
| Panels / table / time series | ✅ | `format: table | time_series` |
| Logs | ✅ | `format: logs` |
| Explore | ✅ | Uses the standard query editor |
| Template variables | ✅ | First column of the result → options |
| Annotations | ✅ | `annotations: true`; standard query editor |
| Alerting | ✅ | Backend queries are alert-evaluable |
| Query inspector | ✅ | Shows SQL, query id, timings — no secrets |
| Query cancellation | ✅ | Context timeout + `cancel` resource → `cancelQuery` |
| Transformations | ✅ | Standard DataFrames |
| Provisioning | ✅ | See `provisioning/` |
| Prometheus metrics | ✅ | `e6data_datasource_*` via the plugin's metrics endpoint |
| Public dashboards | ⚠️ | Inherits Grafana's backend-datasource support; not separately tested |

## Deployment targets

| Target | Status |
|--------|--------|
| Self-hosted e6data (private network) | ✅ via **Allow private networks** |
| e6data Cloud | ✅ default (public host, TLS on) |
| Behind Trino gateway | ⚪ alternate transport stubbed (`pkg/e6/trino`) |

## Tested versions

E2E runs against Grafana `10.4.0` (declared minimum) and `latest`. Update this
table as the support window evolves.
