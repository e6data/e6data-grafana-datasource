# Metadata design

The backend exposes metadata over `CallResource` (`pkg/plugin/resource.go`),
backed by the engine's discovery RPCs. These power template variables, Explore,
and the SQL editor's autocomplete.

| Endpoint | Method | Engine RPC | Returns |
|----------|--------|-----------|---------|
| `catalogs` | GET | `getCataloges` | `["hive", …]` |
| `schemas?catalog=` | GET | `getSchemaNamesV2` | `["public", …]` |
| `tables?catalog=&schema=` | GET | `getTablesV2` | `["orders", …]` |
| `columns?catalog=&schema=&table=` | GET | `getColumnsV2` | `[{name,type}, …]` |
| `validate` | POST | `dryRunV2` | `{valid, error?}` |
| `cancel` | POST | `cancelQuery` | `{ok, error?}` |

All responses are non-secret. Errors are classified and returned with a safe
message and an appropriate HTTP status (502 for downstream, 500 for plugin bugs).

## Autocomplete

`src/e6ql/completion.ts` registers a Monaco completion provider that offers SQL
keywords, Grafana macros, and table names for the query's active catalog/schema
(fetched via the resource endpoints, best-effort). Column-level, alias-aware
completion is a planned enhancement (see [roadmap.md](roadmap.md)).

## Template variables

`DataSource.metricFindQuery` runs the variable's SQL through the backend and maps
the first column of the result to variable options. Examples:

```sql
SHOW SCHEMAS;
SELECT DISTINCT region FROM sales;
```

## Caching

Metadata is currently fetched on demand. A short-lived in-memory cache for
catalogs/schemas/tables (keyed by datasource + parent) is a planned optimization
to reduce chatter during editing; see [roadmap.md](roadmap.md).
