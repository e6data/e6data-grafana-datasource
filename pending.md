# Pending work

Status snapshot (2026-05-29): the plugin **builds a validator-passing artifact**.
`npm run build` + `mage buildAll` produce a complete `dist/` (module.js + plugin.json
+ cross-platform `gpx_e6data_*` binaries) that passes `plugincheck2` with **0 errors**.
Backend is wired end-to-end (real protobuf+gRPC, hand-written Thrift codec, e2e test);
frontend typechecks against real `@grafana/*` types; `go vet` clean; backend tests
**86.9%**. The engine contract is pinned (buf module) and cert-expiry is surfaced in
CheckHealth. It is now **built on `sqlds`** (ADR-0002 implemented) — the architecture Grafana's
first-party SQL datasources use. The remaining items are largely external
(signing token, trial cluster, branding/screenshots). Ordered by priority.

> **Headline architectural item (from the Databricks benchmark):** adopt
> `grafana/sqlds` via an e6data `database/sql` driver — see
> [docs/adr/0002-adopt-sqlds-and-sql-driver.md](docs/adr/0002-adopt-sqlds-and-sql-driver.md)
> and `docs/DESIGN_REVIEW.md`. Every first-party Grafana SQL datasource uses this
> pattern; our custom backend works but diverges from what reviewers expect.
> Tracked as epic E11 in `docs/PROJECT_PLAN.md`. **Recommended before catalog review.**
>
> Recently added (this iteration): retry/backoff, metadata cache, `$__timeGroup`
> macros, config parity (retries/pause/cache-TTL/default-format/debug), and
> tooling (Dockerfile, ESLint, Prettier, Jest).

---

## 1. Make it run (Milestone 1) — mostly DONE

- [x] **Generated the wire code.** `pkg/protocol/engine` is real protoc output
  (`mage proto:gen`). Toolchain: `brew install protobuf thrift` + `go install
  google.golang.org/protobuf/cmd/protoc-gen-go@latest` and
  `.../grpc/cmd/protoc-gen-go-grpc@latest`.
- [x] **Real Thrift codec.** `pkg/protocol/vector` has a hand-written
  `DecodeChunk`/`EncodeChunk` over the Apache Thrift Go runtime, round-trip tested
  across 10 types. The decoder in `pkg/e6/grpc/decode.go` is unchanged.
- [x] **End-to-end proven.** `TestEndToEndQueryThroughRealGRPC` drives the client
  through a real gRPC server (protobuf + Thrift + decode, incl. NULLs). The mock
  engine (`tests/mocke6`) builds/runs with no build tag.
- [x] **Frontend typechecks** against real `@grafana/*` types (`npx tsc --noEmit`
  clean after `npm install`).
- [x] **Webpack bundle builds.** Adopted the real create-plugin 7.6.2 `.config`;
  `npm run build` emits `dist/module.js` + copies `plugin.json`/README/LICENSE/img.
- [x] **Cross-platform backend binaries** via `mage buildAll` (linux/darwin/windows,
  amd64+arm64) into `dist/`.
- [x] **Passes `plugincheck2`** (the Grafana plugin-validator) with **0 errors**
  (warnings only: unsigned [expected], broken links [repo not yet public], add
  screenshots).
- [x] **Cert-expiry surfaced in CheckHealth** (`security.InspectServerCert`, tested).
- [ ] **Green docker-compose + Playwright e2e** in CI (`docker compose up
  --build`, then `npm run e2e`).
- [x] **Validated against a real e6data cluster** (2026-05-29): authenticate,
  catalogs/schemas/tables discovery, query execution, and decode of
  INTEGER/STRING/DATE/DOUBLE + NULLs all verified via the env-gated
  `TestLive` (`pkg/e6/grpc/live_test.go`).
- [x] **Auto-resume on suspended cluster** — e6data clusters auto-suspend when
  idle; the client now calls `ClusterService.resume` (vendored `proto/cluster.proto`,
  `pkg/protocol/cluster`) and waits for ready on a 503, then retries. Validated live.

---

## 2. Blocking — Grafana catalog submission (Milestone 2)

- [ ] **Reviewer test access.** Grafana reviewers must exercise the plugin. The
  mock engine helps; also provision a trial e6data cluster or hosted demo.
  *(needs e6data to provision)*
- [x] **Contract pinned.** `proto/` is now a buf module (`buf.yaml`) pinned to
  upstream commit `86f94a9…`; `buf lint`/`buf breaking` available. (Still
  recommended long-term: a first-party `e6-engine-api` module — ADR-0001.)
- [x] **Branding / plugin id** set: id `e6data-queryengine-datasource` (org `e6data`),
  real logo `src/img/logo.png`, author/website e6data; module path + links aligned to
  `github.com/e6data/e6data-grafana-datasource`. (A square SVG logo would polish the
  catalog tile later.)
- [ ] **Screenshots.** `plugin.json` `screenshots` is currently empty (so the
  validator passes). Capture real config + query-editor screenshots, add them to
  `src/img/`, and re-add the `screenshots` entries before submission.
- [ ] **Community signing.** Enable signing on tagged releases (needs the access
  token secret below); the release workflow already runs `sign-plugin` +
  `plugincheck`.
- [ ] **Manual accessibility pass** on the config and query editors.
- [x] **Adopted `sqlds` (ADR-0002).** `e6Driver` implements `sqlds.Driver` +
  `Completable` over a `pkg/e6sql` `database/sql` driver; custom backend removed.
- [x] **Pinned GitHub Actions by commit SHA** in all `.github/workflows/*`
  (version kept as a comment so Dependabot still bumps them). PR #16.

---

## 3. Prerequisites — CI / org setup

- [x] **git init + pushed** to `github.com/e6data/e6data-grafana-datasource` (`main`).
- [ ] **GitHub secrets:** `GRAFANA_ACCESS_POLICY_TOKEN` (signing, `release.yml`)
  and optional `SNYK_TOKEN` (`security.yml`).
- [ ] **CODEOWNERS teams** referenced in `.github/CODEOWNERS`
  (`@e6data/grafana-plugin-maintainers`, `@e6data/backend`, `@e6data/frontend`,
  `@e6data/engine-api`, `@e6data/devops`, `@e6data/security`) must exist, or the
  file must be adjusted.
- [ ] **Contact emails** in `SECURITY.md` / `CODE_OF_CONDUCT.md`
  (`security@e6data.com`, `conduct@e6data.com`) — confirm or replace.

---

## 4. Test gaps

- [ ] `pkg/e6/grpc` is at 79.1% — the `rows.Next`/`fetch`/`Scan` happy paths need
  real `DecodeChunk` (covered once codegen lands; integration/e2e will exercise
  them).
- [ ] Add a scheduled **contract test** CI job that runs the suite against a real
  e6data trial cluster to catch wire-contract drift.
- [x] Frontend coverage now **~89% lines** (18 tests across 6 suites), clears the
  80% CI gate.

---

## 5. Future enhancements (not blocking)

- [x] **Adopted `sqlds` (ADR-0002)** — `pkg/e6sql` `database/sql` driver +
  `sqlds.Driver`/`Completable`; query/macro/resource handling now run on the
  shared framework.
- [ ] Async long-running queries (sqlds v4 has none; gRPC streams batches today).
- [ ] Column-level, alias-aware SQL autocomplete (`src/e6ql/completion.ts` is
  currently keyword + macro + table-name only).
- [ ] Visual query builder (Databricks ships SQL editor + builder).
- [ ] Optional **lossless DECIMAL128** mode (preserve as string instead of
  float64) — see `docs/query-execution.md`.
- [ ] OpenTelemetry trace export wiring (metrics already exposed).
- [ ] Query history surfacing in the inspector.
- [ ] Additional auth: OAuth2 / SSO / service accounts / JWT — interface seams are
  in place (`docs/authentication.md`).
- [ ] Complete the Trino-gateway transport (`pkg/e6/trino` is a stub).

---

See `docs/roadmap.md` for the milestone view and
`docs/compliance-checklist.md` for the full catalog checklist.
