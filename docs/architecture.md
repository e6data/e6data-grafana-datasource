# Architecture

## Overview

```
┌─────────────┐   query/config    ┌──────────────────┐   gRPC     ┌──────────────┐
│  Browser    │  ───────────────► │  Grafana server  │  ────────► │ e6data engine│
│  React UI   │   (no secrets)    │  backend plugin  │  +Thrift   │ QueryEngine  │
└─────────────┘                   └──────────────────┘            └──────────────┘
     src/                              pkg/ (Go)
```

The browser never sees the access token. The React app issues queries and
resource calls through Grafana's backend proxy; the Go backend holds the
credentials and speaks e6data's native `QueryEngineService` gRPC protocol.

## Backend layering (`pkg/`)

```
plugin/         Grafana SDK glue: QueryData, CheckHealth, CallResource, macros
   │            (datasource.go, query.go, health.go, resource.go, macros.go)
   ▼
e6/             Transport-agnostic E6Client interface + concurrency limiter + errors
   │            (client.go, pool.go, errors.go)
   ├── grpc/    Primary transport: session mgmt, blue/green, Thrift decode, type map
   └── trino/   Alternate transport stub (Trino gateway)
   ▼
protocol/       Generated wire types (engine = gRPC, vector = Thrift) — `mage proto:gen`
models/         Settings + query parsing and validation
security/       SSRF guard, TLS config, secret redaction
instrument/     Prometheus metrics
```

### Request flow (QueryData)

1. `plugin.QueryData` runs each panel query concurrently.
2. `models.ParseQuery` decodes/validates the query; `interpolateMacros` expands
   `$__time*` macros (template variables are already resolved client-side).
3. `E6Client.Execute` (gRPC) authenticates if needed, then
   `prepareStatementV2` → `executeStatementV2` → `getResultMetadata` and returns
   a streaming `Rows`.
4. `buildFrame` pulls batches via `getNextResultBatch`, Thrift-decodes each
   columnar `Chunk`, and appends typed nullable values to a `data.Frame`.
5. Stats (query id, execution time) attach to `frame.Meta`; no secrets.

### Key design choices

- **`E6Client` seam** isolates the wire protocol so transports are swappable
  (see [ADR-0001](adr/0001-transport-native-grpc.md)).
- **Streaming `Rows`** bounds memory; `MaxRows`/`MaxBatchBytes` cap result size.
- **`LimitedClient`** bounds concurrent queries per datasource to survive refresh
  storms; a slot is held for the whole result-stream lifetime.
- **Session manager** caches the session id, handles blue/green probing and
  `plannerip` stickiness via gRPC metadata headers, and re-authenticates on
  auth errors.

## Frontend (`src/`)

`DataSource` extends `DataSourceWithBackend`; all execution is backend-side.
`ConfigEditor` writes the token to `secureJsonData`. `QueryEditor` uses Monaco
with schema-aware completion fed by the backend metadata resource endpoints.
