# Troubleshooting

Error messages are intentionally safe (no internals/secrets). Use the categories
below to map a message to a cause. Backend logs (redacted) carry the category.

| Symptom | Likely cause | Fix |
|---------|--------------|-----|
| "Authentication with e6data failed" | Wrong username/token, or token rotated | Re-enter the access token and Save & test |
| "Access denied … catalog/schema/table" | Token lacks permission | Grant access in e6data or pick another object |
| "Could not reach the e6data engine" | Wrong host/port, firewall, TLS mismatch | Verify host/port; check TLS settings and CA |
| "host resolves to a blocked metadata endpoint" | SSRF guard | Use the real engine host; never an IMDS address |
| "host resolves to a private address…" | SSRF guard for a self-hosted cluster | Enable **Allow private networks** |
| "The query exceeded the configured timeout" | Long query vs. timeout | Increase **Query timeout** or optimize the query |
| "rate limiting requests" | Too many concurrent queries | Lower dashboard refresh / **Max concurrent queries** |
| "CA certificate must be PEM-encoded" | Malformed CA paste | Paste the full PEM including BEGIN/END lines |
| Save & test fails only on Cloud | Unsigned plugin | Use a signed release build |

## Diagnostics

- **Query inspector** shows the executed SQL, the engine query id, and execution
  time. Share the query id (not the token) with e6data support.
- **Backend logs**: set Grafana `log.level = debug`. The plugin logs structured,
  redacted entries with the error category.
- **Metrics**: scrape `e6data_datasource_*` (queries_total by outcome,
  query_duration_seconds, active_queries, rows_returned).

## Local stack

```bash
docker compose logs grafana   # plugin load + query logs
docker compose logs mocke6    # mock engine
```
