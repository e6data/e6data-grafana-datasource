# Reference benchmark: Grafana Databricks datasource

A reverse-engineering report used to benchmark the e6data plugin. For each area:
what Databricks does, why, what e6data should **copy**, and what we should **improve**.

> Key architectural finding: Grafana's first-party SQL datasources (Databricks,
> Athena, BigQuery, ClickHouse, Redshift, Snowflake) are built on the shared
> **`github.com/grafana/sqlds`** framework wrapping a **`database/sql`** driver
> (Databricks uses `databricks/databricks-sql-go`). See
> [ADR-0002](adr/0002-adopt-sqlds-and-sql-driver.md) for our response.

## 1. Architecture
- **Databricks:** Go backend implementing `sqlds.Driver` (`Connect → *sql.DB`,
  `Settings`, `Macros`, `Converters`) over `databricks-sql-go`; React frontend
  with SQL editor + visual query builder. sqlds centralizes query handling,
  macros, connection pooling (`database/sql`), retries, and resource routing.
- **Why:** consistency across all SQL datasources; less bespoke code; reviewers
  already trust the shared framework.
- **Copy:** the `sqlds.Driver` + `database/sql` pattern, the layered backend,
  SQL-editor-first UX, "Generated SQL" inspector link.
- **Improve:** e6data is gRPC+Thrift (no HTTP-SQL driver exists), so we provide a
  thin `database/sql` driver over our gRPC client to gain native type fidelity
  (Decimal128, tz timestamps) that the Databricks/Trino paths lose.

## 2. Authentication
- **Databricks:** PAT, OAuth M2M (service principal), OAuth passthrough, Azure
  OBO, Azure Entra M2M, and PDC for private networking; secrets in
  `secureJsonData`.
- **Why:** enterprise SSO/service-account needs; least-privilege.
- **Copy:** secrets-in-`secureJsonData`, multiple-method config UI, an auth
  abstraction. We already store the token server-side only.
- **Improve:** ship token auth now; design OAuth2/SSO/service-account seams
  (done — `docs/authentication.md`). Add token-rotation UX parity.

## 3. Query lifecycle
- **Databricks:** sqlds interpolates macros → `database/sql` query → row
  iteration → DataFrames; configurable Timeout, Max rows, Retries.
- **Why:** uniform, cancellable, bounded execution.
- **Copy:** macro interpolation, row/byte caps, per-query timeout, cancellation.
  We have all of these; we add `$__timeGroup`/`$__timeGroupAlias` for parity.
- **Improve:** native streaming `getNextResultBatch` avoids buffering whole
  results; add **async query** for very long runs (see roadmap).

## 4. Metadata discovery
- **Databricks:** `Completable` interface → `/schemas`, `/tables`, `/columns`
  resource routes; Unity Catalog 3-level namespace (`catalog.schema.table`).
- **Why:** powers autocomplete and the query builder.
- **Copy:** the three resource routes (we have catalogs/schemas/tables/columns)
  and 3-level namespacing (we already pass catalog + schema).
- **Improve:** add the short-TTL metadata cache (done) and column-aware
  autocomplete (roadmap).

## 5. Variables
- **Databricks:** `metricFindQuery` runs SQL; first column → options.
- **Copy:** identical model (implemented in `src/datasource.ts`).
- **Improve:** offer a built-in `SHOW SCHEMAS/TABLES` helper in the variable editor.

## 6. Annotations
- **Databricks:** standard query → frame → event mapping (time/text/tags).
- **Copy:** `annotations: true` + standard query editor (implemented).
- **Improve:** a guided annotation field-mapping UI.

## 7. Alerting
- **Databricks:** backend datasource → alert rules evaluate queries server-side.
- **Copy:** backend execution makes us alert-compatible out of the box.
- **Improve:** document alert-friendly query patterns and row caps.

## 8. Security
- **Databricks:** secrets in `secureJsonData`, TLS, debug logging toggle; runs in
  Grafana's backend plugin process.
- **Copy:** all of the above. We exceed it with an explicit SSRF guard
  (DNS-rebinding + metadata block), redaction layer, and input validation.
- **Improve:** keep our stronger posture; add cert-expiry surfacing in health.

## 9. Grafana Cloud compatibility
- **Databricks:** signed plugin; PDC for private connectivity.
- **Why:** Cloud only loads signed plugins; private targets need a tunnel.
- **Copy:** community signing in CI; document PDC for self-hosted e6data.
- **Improve:** our SSRF "allow private networks" toggle complements PDC.

## 10. Plugin signing workflow
- **Databricks (enterprise):** Grafana-signed; commercial level.
- **Copy:** `@grafana/sign-plugin` in CI on tags (implemented).
- **Improve:** document Community vs Commercial vs Private signing
  (`docs/signing-strategy.md`).

## 11. Catalog review workflow
- **Databricks:** automated validation + manual code/security review; technology
  must be testable by reviewers.
- **Copy:** plugin-validator in CI; an in-repo mock engine for reviewer testing.
- **Improve:** provide a trial cluster; pin a versioned engine API contract.

## 12. Enterprise expectations
- **Databricks:** retries/backoff, timeouts, row limits, debug logging,
  provisioning, observability, predictable errors.
- **Copy:** retries/backoff (added), timeouts, row/concurrency caps, debug
  toggle (added), provisioning, Prometheus metrics, error taxonomy.
- **Improve:** add metadata caching (added), async queries, and a contract-test
  job against a real cluster.

## Net gaps closed in this iteration
Retries/backoff, metadata caching, `$__timeGroup(+Alias)`, config parity
(retries/pause/cache-TTL/default-format/debug), Dockerfile + ESLint/Prettier/Jest,
and ADR-0002 recommending sqlds adoption. Remaining: sqlds migration, async
queries, visual query builder, column-aware autocomplete (see
[ROADMAP](roadmap.md) and [DESIGN_REVIEW](DESIGN_REVIEW.md)).

Sources: Grafana Databricks datasource docs (configure/troubleshoot),
`grafana/sqlds`, `databricks/databricks-sql-go`, `grafana/athena-datasource`.
