# Repository map

A navigation guide to every meaningful file in this plugin, what it does, and
where to look first when you need to change something. Click the path to open
the file.

> If you just want to **run** the plugin: see the README's one-command Docker
> flow.
> If you want to **understand the design**: start at
> [`docs/architecture.md`](architecture.md) and the
> [ADRs](adr/).
> If you want to **publish**: see [`pending.md`](../pending.md).

---

## 1. Plugin manifest & frontend (TypeScript)

The browser-side: config editor, query editor, datasource class, and the
metadata that Grafana reads to render the plugin tile.

| File | What it does |
|---|---|
| [`src/plugin.json`](../src/plugin.json) | Grafana plugin manifest. id, type, logos, screenshots, links, `grafanaDependency`, `executable` (backend binary stem). Catalog reads this directly. |
| [`src/module.ts`](../src/module.ts) | Wires `DataSource`, `ConfigEditor`, `QueryEditor`, `VariableQueryEditor` to the `PluginManifest` Grafana loads at startup. |
| [`src/datasource.ts`](../src/datasource.ts) | The `DataSource` class. Extends `DataSourceWithBackend`, exposes `defaultCatalog`/`defaultSchema` to the editor, `applyTemplateVariables`, `metricFindQuery`, and resource helpers (`getCatalogs`, `getSchemas`, `getTables`, `getColumns`, `validateSql`, `cancelQuery`, `getClusterStatus`). |
| [`src/types.ts`](../src/types.ts) | TS types for the query model (`E6Query`), the jsonData (`E6DataSourceOptions`), the secureJsonData (`E6SecureJsonData`), and column metadata. |
| [`src/components/ConfigEditor.tsx`](../src/components/ConfigEditor.tsx) | Settings page (Connection / Auth / TLS / Performance / Behavior sections). Includes the **Check status** button + status pill backed by `/cluster-status`. |
| [`src/components/QueryEditor.tsx`](../src/components/QueryEditor.tsx) | Per-query editor: Format dropdown, **Catalog/Schema Select dropdowns** populated from `/catalogs` and `/schemas`, Monaco SQL editor with autocomplete, Validate + Run buttons. |
| [`src/components/VariableQueryEditor.tsx`](../src/components/VariableQueryEditor.tsx) | Editor used for dashboard template variables (raw SQL input). |
| [`src/e6ql/`](../src/e6ql/) | Monaco SQL language definition + the schema-aware completion provider that calls the resource endpoints above. |
| [`src/img/`](../src/img/) | `logo.png` (200×200 square mark), `screenshot-config.png`, `screenshot-query-editor.png`. All referenced from `plugin.json`. |
| [`src/README.md`](../src/README.md) | Catalog "Overview" tab content — shipped inside the plugin zip. |

**Test files** mirror each source file (e.g. `ConfigEditor.test.tsx`).
Coverage gate: 75 % (enforced in CI).

---

## 2. Backend (Go)

The plugin's executable. Speaks e6data's native gRPC + Thrift protocol via
`sqlds` so dashboards work for Explore, Variables, Annotations, and Alerting.

### Top-level

| File | What it does |
|---|---|
| [`go.mod`](../go.mod) / [`go.sum`](../go.sum) | Module = `github.com/e6data/e6data-grafana-datasource`. Pinned at Go 1.26 (required by `grafana-plugin-sdk-go` ≥ 0.292.1). |
| [`Magefile.go`](../Magefile.go) | Build targets: `mage build:linux`, `build:darwin`, `build:windows`, `buildAll`, `coverage`, `lint`. |
| [`pkg/main.go`](../pkg/main.go) | `datasource.Manage("e6data-queryengine-datasource", plugin.NewDatasource, ...)`. Entry point of the `gpx_e6data_*` binary Grafana spawns. |

### `pkg/plugin/` — Grafana SDK glue

Wires Grafana's QueryData/CheckHealth/CallResource handlers to the SQL driver.

| File | What it does |
|---|---|
| [`pkg/plugin/sqlds.go`](../pkg/plugin/sqlds.go) | The `e6Driver` struct: implements `sqlds.Driver` + `sqlds.Completable`. `Connect` validates settings + SSRF, opens an `e6sql` `sql.DB`. Custom resource routes (`/catalogs`, `/validate`, `/cancel`, `/cluster-status`) live here. |
| [`pkg/plugin/macros.go`](../pkg/plugin/macros.go) | Grafana macros: `$__timeFilter`, `$__timeFrom`, `$__timeTo`, `$__unixEpochFilter`, `$__unixEpochFrom/To`, `$__timeGroup`. Interpolated server-side before the SQL hits the engine. |

### `pkg/e6sql/` — `database/sql` driver shim

Adapts the gRPC client to the `database/sql/driver` interface that `sqlds` consumes.

| File | What it does |
|---|---|
| [`pkg/e6sql/driver.go`](../pkg/e6sql/driver.go) | `Connector` + `conn` + `rows`. `tagDownstream(err)` wraps classified errors with `backend.DownstreamError` so Grafana's UI shows the actual message ("The e6data cluster is suspended…") instead of the generic "An error occurred within the plugin" toast. |

### `pkg/e6/` — transport-agnostic client interface

| File | What it does |
|---|---|
| [`pkg/e6/client.go`](../pkg/e6/client.go) | `E6Client` interface (Ping, Execute, Cancel, Status, Validate, Catalogs, Schemas, Tables, Columns, ClusterStatus, Close), plus value types (`ExecuteRequest`, `Rows`, `QueryStats`, `ClusterState`). |
| [`pkg/e6/errors.go`](../pkg/e6/errors.go) | The error taxonomy: `CategoryAuth`, `Authz`, `Validation`, `Query`, `Network`, `Timeout`, `RateLimit`, `Engine`, `ClusterSuspended`, `Internal`. `classifyGRPC` maps a gRPC status to a category, with text-based detection for "cluster is suspended" and "Invalid session" so the right retry path fires. `UserMessage()` returns the actionable sentence Grafana shows. |
| [`pkg/e6/cache.go`](../pkg/e6/cache.go) | `CachingClient` decorator — TTL caches metadata calls (catalogs/schemas/tables/columns). |
| [`pkg/e6/retry.go`](../pkg/e6/retry.go) | `RetryClient` decorator — retries transient calls with backoff (skips Cancel and ClusterStatus). |
| [`pkg/e6/pool.go`](../pkg/e6/pool.go) | `LimitedClient` decorator — semaphore-based concurrency cap on Execute. |

### `pkg/e6/grpc/` — native gRPC implementation

The "real" client. Implements `e6.E6Client` against the engine's
`QueryEngineService` and `ClusterService`.

| File | What it does |
|---|---|
| [`pkg/e6/grpc/client.go`](../pkg/e6/grpc/client.go) | `Dial(cfg)` → `*Client`. `Execute` walks prepare → execute → metadata → fetch loop. Auto-resume on `cluster is suspended` (`resume()` calls `ClusterService.Resume` then polls `Status`). `ClusterStatus(ctx)` is the same path but read-only. |
| [`pkg/e6/grpc/session.go`](../pkg/e6/grpc/session.go) | Per-client session cache. Authenticate, blue/green strategy probe, invalidate-on-stale. Stores the engineIP returned by Authenticate for later RPCs. |
| [`pkg/e6/grpc/headers.go`](../pkg/e6/grpc/headers.go) | Outgoing-context builder: sets the `cluster-name`, `plannerip`, and `strategy` gRPC metadata headers. |
| [`pkg/e6/grpc/decode.go`](../pkg/e6/grpc/decode.go) | Thrift-binary column-vector decoder → Go values. Handles Decimal128 (16-byte big-endian / 10^scale), epoch-microsecond timestamps, null bitmaps, constant vectors. |
| [`pkg/e6/grpc/types.go`](../pkg/e6/grpc/types.go) | `VectorType` → `data.FieldType` mapping. |

### `pkg/e6/trino/` — alt transport stub

| File | What it does |
|---|---|
| [`pkg/e6/trino/client.go`](../pkg/e6/trino/client.go) | Placeholder behind the `e6.E6Client` interface. Lets ADR-0001's alt-transport seam stay alive without leaking the unused stub into production. |

### `pkg/security/` — outbound safety

| File | What it does |
|---|---|
| [`pkg/security/ssrf.go`](../pkg/security/ssrf.go) | `ValidateOutboundHost` — blocks loopback / link-local / RFC1918 / AWS metadata endpoints. DNS-rebinding guard via resolved-IP check. `allowPrivateNetworks` opts in for self-hosted clusters. |
| [`pkg/security/tls.go`](../pkg/security/tls.go) | `BuildClientTLSConfig` — verify by default, custom CA bundle, optional skip-verify (logged). Cert-expiry inspection helper. |
| [`pkg/security/redact.go`](../pkg/security/redact.go) | Log-line redactor. Strips the access token + CA cert from anything that reaches the logger or error responses. |

### `pkg/models/` — request parsing & settings

| File | What it does |
|---|---|
| [`pkg/models/settings.go`](../pkg/models/settings.go) | Parses `jsonData` + `secureJsonData` into a `Settings` struct. Validates host, port, identifiers (catalog/schema/cluster), and rejects unsafe combinations early. |
| [`pkg/models/query.go`](../pkg/models/query.go) | `QueryModel` JSON shape (format, catalog override, schema override) + `ParseQuery`. Format constants kept in sync with the frontend (`sqlds`-compatible `"timeseries"` / `"table"` / `"logs"`). |

### `pkg/protocol/` — generated wire types

| File | What it does |
|---|---|
| [`pkg/protocol/engine/`](../pkg/protocol/engine/) | `protoc`-generated Go for `QueryEngineService` (auth, prepare, execute, metadata, fetch, cancel). |
| [`pkg/protocol/cluster/`](../pkg/protocol/cluster/) | `protoc`-generated Go for `ClusterService` (resume, suspend, status). |
| [`pkg/protocol/vector/`](../pkg/protocol/vector/) | Thrift-go for the columnar result envelope (`Chunk`, `Vector`, `VectorType`, nullsets, …). |

### `pkg/instrument/`

| File | What it does |
|---|---|
| [`pkg/instrument/metrics.go`](../pkg/instrument/metrics.go) | Prometheus collectors: active queries gauge, query-outcome counter, query-duration histogram. Exposed via Grafana's plugin SDK metrics endpoint. |

---

## 3. Engine contract (vendored)

| File | What it does |
|---|---|
| [`proto/e6x_engine.proto`](../proto/e6x_engine.proto) | The QueryEngineService source of truth. Pinned to an upstream commit via `buf.yaml`. |
| [`proto/cluster.proto`](../proto/cluster.proto) | ClusterService (resume / suspend / status). |
| [`proto/e6x_vector.thrift`](../proto/e6x_vector.thrift) | Columnar result envelope (Thrift-binary). |
| [`proto/buf.yaml`](../proto/buf.yaml) / [`buf.gen.yaml`](../proto/buf.gen.yaml) | `buf` config that pins the contract version and drives codegen. |
| [`proto/README.md`](../proto/README.md) | Regeneration instructions. |

---

## 4. Container & dev stack

| File | What it does |
|---|---|
| [`Dockerfile`](../Dockerfile) | Multi-stage: node:20 builds the frontend; golang:1.26 cross-builds the backend; `grafana/grafana:${GRAFANA_VERSION}` ships with the plugin baked into `/var/lib/grafana/plugins/e6data-queryengine-datasource/`. |
| [`docker-compose.yaml`](../docker-compose.yaml) | One-shot turnkey stack: `docker compose up --build`. Mounts `./provisioning` so datasources auto-load. Optional `mocke6` service behind `--profile mock`. |
| [`provisioning/datasources/local.yaml.example`](../provisioning/datasources/local.yaml.example) | Template for a live e6data cluster — copy to `local.yaml` (gitignored) and fill in. |
| [`provisioning/datasources/e6data.yaml`](../provisioning/datasources/e6data.yaml) | Provisions the "e6data (mock)" datasource against the in-repo mock engine. |
| [`provisioning/dashboards/dashboards.yaml`](../provisioning/dashboards/dashboards.yaml) | Grafana dashboard provisioning config. |
| [`tests/mocke6/`](../tests/mocke6/) | In-process gRPC mock implementing `QueryEngineService`. Drives unit tests + the dev "e6data (mock)" datasource. Also serves Grafana plugin-catalog reviewers who don't want to spin up a real cluster. |

---

## 5. Tests

| File | What it does |
|---|---|
| [`tests/e2e/datasource.spec.ts`](../tests/e2e/datasource.spec.ts) | Playwright spec covering config save + a panel query against the mock. Currently off the per-PR trigger — selectors need refresh after the catalog/schema dropdowns + status pill landed. |
| [`playwright.config.ts`](../playwright.config.ts) | Playwright config. |
| `pkg/**/*_test.go` | Go unit + golden-file tests per package. |
| `src/**/*.test.tsx?` | Jest tests per React component / TS module. |

CI floors: backend ≥ 75 %, frontend ≥ 75 %. Real coverage is ~82 % / ~79 %.

---

## 6. CI / Release

| File | What it does |
|---|---|
| [`.github/workflows/ci.yml`](../.github/workflows/ci.yml) | Lint + typecheck + test + build + package + plugin-validator on every PR. Runs on the e6data **runs-on.com** self-hosted runners (`runs-on=${{ github.run_id }}/runner=<spec>`). |
| [`.github/workflows/security.yml`](../.github/workflows/security.yml) | CodeQL (Go + JS/TS), gosec, govulncheck, npm audit, Trivy fs scan. PR + scheduled. SARIF upload is `continue-on-error` until GitHub Advanced Security is enabled on the repo. |
| [`.github/workflows/e2e.yml`](../.github/workflows/e2e.yml) | Playwright vs Grafana (10.4.0 + latest) over docker-compose + mock-e6. Currently **push-on-main + workflow_dispatch** only (off the PR trigger pending selector refresh). |
| [`.github/workflows/release.yml`](../.github/workflows/release.yml) | On `v*.*.*` tag: build → stamp version/date in `plugin.json` → sign (`@grafana/sign-plugin`, gated on `GRAFANA_ACCESS_POLICY_TOKEN`) → package zip → validate → GitHub Release with zip + SHA-1. |
| [`.github/CODEOWNERS`](../.github/CODEOWNERS) | `@e6data/backend` is default owner. `@e6data/devops` reviews `.github/` paths. |
| [`.github/dependabot.yml`](../.github/dependabot.yml) | npm + gomod + github-actions update schedule. |

---

## 7. Documentation

| File | When you'd read it |
|---|---|
| [`README.md`](../README.md) | Project-level intro + the one-command Docker quickstart. |
| [`docs/architecture.md`](architecture.md) | High-level system diagram + control flow. |
| [`docs/adr/0001-transport-native-grpc.md`](adr/0001-transport-native-grpc.md) | Why native gRPC, not a sidecar / Trino-only. |
| [`docs/adr/0002-adopt-sqlds-and-sql-driver.md`](adr/0002-adopt-sqlds-and-sql-driver.md) | Why we sit on `grafana/sqlds` instead of writing our own QueryData. |
| [`docs/security.md`](security.md) | Threat model + controls (matches `pkg/security/*`). |
| [`docs/authentication.md`](authentication.md) | Token model + future-state (OAuth2, SSO, JWT). |
| [`docs/query-execution.md`](query-execution.md) | The prepare/execute/fetch loop in detail. |
| [`docs/metadata.md`](metadata.md) | How catalog/schema/table/column discovery powers variables + autocomplete. |
| [`docs/compatibility-matrix.md`](compatibility-matrix.md) | Tested Grafana versions × OS/arch. |
| [`docs/configuration.md`](configuration.md) | Every datasource field documented. |
| [`docs/installation.md`](installation.md) | Production install steps (catalog / sideload / docker). |
| [`docs/troubleshooting.md`](troubleshooting.md) | Common errors + how to diagnose. |
| [`docs/developer-guide.md`](developer-guide.md) | Local dev workflow + how to add a feature. |
| [`docs/testing-strategy.md`](testing-strategy.md) | What we test and how. |
| [`docs/release-strategy.md`](release-strategy.md) | SemVer + tag → release pipeline. |
| [`docs/signing-strategy.md`](signing-strategy.md) | Community vs commercial signing + private signing. |
| [`docs/compliance-checklist.md`](compliance-checklist.md) | Grafana catalog submission checklist. |
| [`docs/examples.md`](examples.md) | Working SQL examples (timeseries, multi-series, macros). |
| [`docs/roadmap.md`](roadmap.md) | Post-launch features. |
| [`docs/OBSERVABILITY.md`](OBSERVABILITY.md) | Prometheus metrics + log structure. |
| [`docs/SUPPORTED_FEATURES.md`](SUPPORTED_FEATURES.md) | Feature matrix. |
| [`docs/DESIGN_REVIEW.md`](DESIGN_REVIEW.md) | Cross-cutting design rationale. |
| [`docs/REFERENCE_DATABRICKS.md`](REFERENCE_DATABRICKS.md) | What the Databricks datasource does that we either match or deferred. |
| [`docs/PROJECT_PLAN.md`](PROJECT_PLAN.md) | Original delivery plan. |
| [`docs/CHANGELOG_POLICY.md`](CHANGELOG_POLICY.md) | Keep-a-changelog conventions. |
| [`CHANGELOG.md`](../CHANGELOG.md) | Release notes (also becomes the catalog Changelog tab). |
| [`CONTRIBUTING.md`](../CONTRIBUTING.md) | PR + commit conventions. |
| [`SECURITY.md`](../SECURITY.md) | Report channel (`devops@e6data.com`) + supported versions. |
| [`CODE_OF_CONDUCT.md`](../CODE_OF_CONDUCT.md) | Contributor Covenant 2.1 + report channel. |
| [`pending.md`](../pending.md) | What's left before publishing. |
| [`LICENSE`](../LICENSE) | Apache-2.0. |

---

## 8. Build tooling

| File | What it does |
|---|---|
| [`package.json`](../package.json) | Frontend deps, scripts (`build`, `dev`, `test`, `lint`, `typecheck`, `e2e`), engines pin (`node >= 20`). |
| [`package-lock.json`](../package-lock.json) | Lockfile. Regenerated when deps change — keep in sync (we got bit at the start). |
| [`tsconfig.json`](../tsconfig.json) | TypeScript config, extends `@grafana/create-plugin`. |
| [`jest.config.js`](../jest.config.js) / [`jest-setup.js`](../jest-setup.js) | Frontend test runner config + DOM polyfills. |
| `.config/` | `@grafana/create-plugin` scaffold (webpack/rspack/eslint/prettier). Don't edit by hand — managed by `npx @grafana/create-plugin update`. |

---

## Quick "where do I…" index

- **Add a new query macro** → [`pkg/plugin/macros.go`](../pkg/plugin/macros.go).
- **Add a new query option in the editor** → [`src/types.ts`](../src/types.ts) + [`src/components/QueryEditor.tsx`](../src/components/QueryEditor.tsx) + [`pkg/models/query.go`](../pkg/models/query.go).
- **Add a new datasource config field** → [`src/types.ts`](../src/types.ts) + [`src/components/ConfigEditor.tsx`](../src/components/ConfigEditor.tsx) + [`pkg/models/settings.go`](../pkg/models/settings.go) + [`pkg/e6/grpc/client.go`](../pkg/e6/grpc/client.go).
- **Add a new resource endpoint (e.g. `/foo`)** → [`pkg/plugin/sqlds.go`](../pkg/plugin/sqlds.go) (`handleFoo` + `CustomRoutes` map) + [`src/datasource.ts`](../src/datasource.ts) (`getFoo()` helper).
- **Add a new client method (e.g. `ListClusters`)** → [`pkg/e6/client.go`](../pkg/e6/client.go) (interface) → implement in [`pkg/e6/grpc/client.go`](../pkg/e6/grpc/client.go), [`pkg/e6/trino/client.go`](../pkg/e6/trino/client.go), and each decorator ([`cache.go`](../pkg/e6/cache.go), [`retry.go`](../pkg/e6/retry.go), [`pool.go`](../pkg/e6/pool.go)).
- **Change an error message users see** → [`pkg/e6/errors.go`](../pkg/e6/errors.go) → `UserMessage()`.
- **Change CI behaviour** → [`.github/workflows/*.yml`](../.github/workflows/).
- **Update the engine contract** → [`proto/*`](../proto/) → regenerate per [`proto/README.md`](../proto/README.md).
