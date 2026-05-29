# ADR-0002: Adopt `grafana/sqlds` via an e6data `database/sql` driver

- Status: **Accepted & implemented** (2026-05-29)
- Date: 2026-05-29
- Supersedes parts of the custom backend wiring; depends on
  [ADR-0001](0001-transport-native-grpc.md) (native gRPC transport stays).

## Context

Every first-party Grafana SQL datasource — Databricks, Athena, BigQuery,
ClickHouse, Redshift, Snowflake — is built on **`github.com/grafana/sqlds`**, a
shared framework that wraps a standard **`database/sql`** driver. The plugin only
implements:

```go
type Driver interface {
    Connect(context.Context, backend.DataSourceInstanceSettings, json.RawMessage) (*sql.DB, error)
    Settings(context.Context, backend.DataSourceInstanceSettings) DriverSettings
    Macros() Macros
    Converters() []sqlutil.Converter
}
// optional: Completable{ Schemas, Tables, Columns }, plus mutator hooks.
```

sqlds then provides, for free and in a way Grafana reviewers already trust:
QueryData/CheckHealth/CallResource wiring, macro interpolation (`$__timeFilter`,
`$__timeGroup`, …), `database/sql` connection pooling, retry/reconnect
(`Retries`/`Pause`/`RetryOn`), row limits, the `/schemas|/tables|/columns`
autocomplete routes, and a consistent query model shared with the SQL query
builder UI.

Our current backend re-implements all of this by hand. It works and is
well-tested, but it diverges from the pattern reviewers expect and means we
maintain query/macro/pool/retry logic ourselves.

## Decision

Adopt `sqlds` by writing a thin **`database/sql/driver`** for e6data that wraps
the existing native gRPC `E6Client` (ADR-0001). Keep all current gRPC, Thrift
decode, security, and session work — it moves *below* the `database/sql`
boundary instead of being thrown away.

```
sqlds.SQLDatasource ──► our sqlds.Driver impl ──► sql.OpenDB(e6 connector)
                                                      │
                                          database/sql/driver (e6sql)
                                                      │
                                          E6Client (gRPC) ── ADR-0001
```

## Why

- **Reviewer trust & consistency** — matches the shared SQL-datasource pattern.
- **Less bespoke code** — macros, pooling, retry/reconnect, resource routing,
  and the query model come from sqlds/`database/sql`.
- **Query-builder UX** — sqlds aligns with Grafana's visual SQL query builder.
- **No fidelity loss** — unlike the Trino gateway, our `database/sql` driver sits
  on the native gRPC transport, preserving Decimal128 and tz timestamps.

## What we implement

1. **`pkg/e6sql` — `database/sql/driver`** over `E6Client`:
   `Connector`/`Conn`/`Stmt`/`Rows` mapping `Query`/`QueryContext` to
   `E6Client.Execute`, exposing `driver.RowsColumnTypeScanType` from our decoder.
2. **`pkg/plugin` — `sqlds.Driver`**: `Connect` returns `sql.OpenDB(connector)`
   with pool sizing; `Settings` maps our config to `DriverSettings`
   (`Retries`/`Pause`/`Timeout`/`RowLimit`/`RetryOn`); `Macros()` registers our
   e6data macros (`$__timeGroup` SQL etc.); `Converters()` maps engine types to
   Grafana field types; implement `Completable` for autocomplete.
3. **Serving**: `datasource.Manage(id, factory)` where `factory` calls
   `sqlds.NewDatasource(&e6Driver{}).NewDatasource(...)`.

## Consequences / trade-offs

- The hand-written `query.go`/`resource.go`/`macros.go` shrink to the
  `Driver`/`Completable`/`Macros` surface; existing decoder, security, and
  session code are reused under the driver.
- **Async** long-running queries are NOT provided by sqlds v5 (only Athena/
  Redshift via `grafana-aws-sdk/awsds`); we either stay synchronous (our gRPC
  already streams batches) or implement async separately.
- Our extra controls (SSRF guard, redaction, concurrency limiter) remain — they
  wrap or sit beside the driver.
- Migration is moderate but mechanical; it should land behind tests before any
  behavior change ships.

## Status & plan — IMPLEMENTED

Shipped 2026-05-29. The custom backend was removed in favor of sqlds:

- `pkg/e6sql` — a `database/sql/driver` over `E6Client`, returning `driver.Rows`
  with `ColumnTypeScanType`/`ColumnTypeDatabaseTypeName`/`ColumnTypeNullable` so
  `sqlutil.MakeScanRow` builds correctly-typed nullable frames (validated by a
  test that runs a real `*sql.DB` query through `sqlutil.FrameFromRows`).
- `pkg/plugin` — `e6Driver` implements `sqlds.Driver` + `sqlds.Completable`;
  `Connect` validates SSRF + returns a pooled `*sql.DB`; `Settings` maps to
  `DriverSettings` (Retries/Pause/Timeout/RowLimit/RetryOn); `Macros()` provides
  the e6data dialect macros; `Converters()` is nil (scan-type fallback is used).
- Serving: `datasource.Manage(id, NewDatasource)` where the factory wires
  `sqlds.NewDatasource(&e6Driver{})`, sets `Completable`, `EnableRowLimit`, and
  `CustomRoutes` (`/catalogs`, `/validate`, `/cancel`).
- Retained: native gRPC transport + Thrift decode, SSRF/TLS/redaction, the
  TTL-cached metadata client (for Completable), and Prometheus metrics (recorded
  in the e6sql query path).
- Not adopted: async long-running queries (sqlds v4 has none; our gRPC already
  streams batches) — revisit if needed. Cert-expiry-in-health was dropped because
  sqlds owns CheckHealth and discards a non-error message (an expired cert already
  fails the TLS handshake during Ping). `security.InspectServerCert` remains.

## Alternatives

- **Stay fully custom** — more control, but diverges from reviewer expectations
  and duplicates framework logic. Rejected as the long-term shape.
- **Use the Trino gateway driver under sqlds** — easiest, but lossy types and a
  mandatory gateway (see ADR-0001). Kept only as an alternate transport.
