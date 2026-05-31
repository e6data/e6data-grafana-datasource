# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project adheres
to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Releases are cut
from [Conventional Commits](https://www.conventionalcommits.org/).

## [0.1.0] - 2026-05-31

### Added (v0.1.0)
- **Turnkey docker stack**: `docker compose up --build` produces a Grafana
  container with the plugin baked in (no local Go/Node toolchain required).
- **Catalog/Schema dropdowns** in the QueryEditor, backed by live
  `/catalogs` and `/schemas` metadata endpoints.
- **Cluster status pill + Check status button** on the ConfigEditor,
  surfacing `ClusterService.Status` (Active / Suspended / Resuming).
- **`docs/REPO_MAP.md`** — navigation index linking every meaningful file.
- **`docs/examples.md`** — validated timeseries query template.
- Two catalog screenshots (config page + query editor) and the square
  200×200 hex mark for the catalog tile.

### Changed (v0.1.0)
- Error classification + propagation reworked so Grafana shows actionable
  toasts: "Invalid session" / "Access denied" / "cluster is suspended"
  surface their UserMessage instead of the generic "An error occurred
  within the plugin" placeholder. Implemented via `backend.DownstreamError`
  tagging at the `database/sql` boundary.
- Query format value standardised on `"timeseries"` (matches sqlds v4's
  `sqlutil.FormatQueryOption`).
- `prepareStatementV2` matches the reference Python connector — no
  plannerip header / body on the first prepare; the engine returns
  engineIP for the subsequent RPCs to use.
- CI runners migrated to e6data's `runs-on.com` self-hosted runner pool
  (was failing to dispatch on GitHub-hosted minutes).
- Plugin validator step calls `@grafana/plugin-validator` directly
  (the upstream `grafana/plugin-actions/plugincheck` action was removed).
- SARIF upload steps marked `continue-on-error` until GitHub Advanced
  Security is enabled on the repo.

### Fixed (v0.1.0)
- `package.json` ⇄ `package-lock.json` drift that broke `npm ci` in the
  Docker frontend stage (lockfile regenerated against the manifest).
- Stale-session "Invalid session" loops after a cluster resume — the
  classifier now detects auth content in `code=Internal` responses and
  triggers the session-invalidate + re-auth path.

### Added
- Initial backend data source plugin scaffold for the e6data SQL engine.
- Native gRPC transport (`QueryEngineService`) behind an `E6Client` interface.
- Server-side secret handling, SSRF guards, TLS/custom-CA support, log redaction.
- Metadata resource endpoints (catalogs/schemas/tables/columns) and SQL validation.
- Mock e6data gRPC engine for tests and Grafana reviewer evaluation.
- Retry/backoff for transient failures and a TTL metadata cache (Databricks parity).
- `$__timeGroup` and `$__timeGroupAlias` macros.
- Config parity: retries, retry pause, metadata cache TTL, default query format, debug.
- Dockerfile, ESLint, Prettier, and Jest configuration.
- Benchmark report against the Databricks datasource and ADR-0002 recommending
  adoption of `grafana/sqlds` via a `database/sql` driver.
- Generated gRPC client/server (`pkg/protocol/engine`) from `e6x_engine.proto`.
- Hand-written Thrift columnar codec (`DecodeChunk`/`EncodeChunk`) in
  `pkg/protocol/vector`, round-trip tested across all column types.
- End-to-end test driving the client through a real gRPC server (protobuf +
  Thrift + decode), and a mock e6data engine runnable without a build tag.
- Frontend verified to typecheck against the real `@grafana/*` types.

### Changed
- **Backend migrated to the `grafana/sqlds` framework** (ADR-0002): added a
  `pkg/e6sql` `database/sql` driver over the gRPC client and an `e6Driver`
  implementing `sqlds.Driver` + `sqlds.Completable`. Removed the bespoke
  QueryData/CheckHealth/resource implementations in favor of the shared framework
  (macros, connection pooling, retries, autocomplete routes). Resource endpoints
  `/catalogs`, `/validate`, `/cancel` are served as custom routes.
- Adopted the `@grafana/create-plugin` build toolchain; the plugin now builds a
  bundle that passes `plugincheck2` with zero errors.
- **Auto-resume**: on a "cluster is suspended" (503) the client now calls
  `ClusterService.resume` and waits for the cluster to become ready, then retries —
  so idle (auto-suspended) clusters work transparently. Validated against a live
  cluster, along with metadata discovery and INTEGER/STRING/DATE/DOUBLE + NULL decode.
- **Branding finalized**: plugin id `e6data-queryengine-datasource` (org `e6data`),
  real logo at `src/img/logo.png`, author/website e6data. Go module path and doc
  links aligned to `github.com/e6data/e6data-grafana-datasource`.
- **Repo published** to `github.com/e6data/e6data-grafana-datasource` (`main`);
  Dependabot active.
- **GitHub Actions pinned by commit SHA** across all workflows (Dependabot still
  bumps them via the version comment).
- **Docker live-test stack**: `docker-compose.yaml` documents the live flow and a
  gitignored `provisioning/datasources/local.yaml` ("e6data (live)") is the
  default datasource for local runs when present.
- **Frontend test coverage** raised to ~89% lines (18 tests, 6 suites), clearing
  the 80% CI gate.
