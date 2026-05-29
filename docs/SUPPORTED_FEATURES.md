# Supported features

| Feature | Status | Notes |
|---------|--------|-------|
| Backend query execution | ✅ | All queries run server-side |
| Access-token auth (secureJsonData) | ✅ | Token never reaches the browser |
| OAuth2 / SSO / service accounts | 🚧 | Interface seams designed (`docs/authentication.md`) |
| Table / time series / logs formats | ✅ | `format` field |
| Macros: `$__timeFilter`, `$__timeFrom/To`, `$__timeFromMillis/ToMillis` | ✅ | |
| Macros: `$__unixEpochFilter/From/To`, `$__intervalMs` | ✅ | |
| Macros: `$__timeGroup`, `$__timeGroupAlias` | ✅ | dialect validate pending |
| Template variables | ✅ | First column → options |
| Annotations | ✅ | Standard query editor |
| Alerting | ✅ | Backend datasource |
| Explore | ✅ | |
| Transformations | ✅ | Standard DataFrames |
| Query cancellation | ✅ | Resource endpoint + ctx timeout |
| Retries / backoff | ✅ | Transient (network/rate-limit) |
| Metadata cache | ✅ | TTL-based |
| Schema autocomplete (keywords/macros/tables) | ✅ | |
| Column-level autocomplete | 🚧 | Roadmap |
| Visual query builder | 🚧 | Roadmap |
| Async / long-running queries | 🚧 | Roadmap |
| Monaco SQL editor | ✅ | |
| Prometheus metrics | ✅ | `e6data_datasource_*` |
| OpenTelemetry tracing | 🚧 | Roadmap |
| Provisioning | ✅ | `provisioning/` |
| TLS + custom CA | ✅ | Verify on by default |
| SSRF protection | ✅ | DNS-rebinding + metadata block |
| Grafana OSS / Enterprise / Cloud | ✅ | Cloud needs a signed build |

Legend: ✅ implemented · 🚧 planned (see [roadmap.md](roadmap.md)).
