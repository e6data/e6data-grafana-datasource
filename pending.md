# Pending work

Status (2026-05-30): the plugin builds a **validator-passing** artifact (0 errors),
is built on **`grafana/sqlds`** (ADR-0002), runs **end-to-end against the live e6data
cluster** with **auto-resume** on suspended clusters, the repo is pushed to
`github.com/e6data/e6data-grafana-datasource`, and **all GitHub Actions are
SHA-pinned** (PR #16). Backend ~81% / frontend ~89% test coverage; `go vet` clean.

The remaining work, grouped by category — most catalog blockers are external/org
decisions, not code.

---

## 1. Catalog-submission blockers (you-owned)

1. **Signing token** — create `GRAFANA_ACCESS_POLICY_TOKEN` in the e6data Grafana
   Cloud account (Org → Access Policies → scope `plugins:write`) and add it as a
   GitHub Actions secret. Used by `.github/workflows/release.yml` via
   `@grafana/sign-plugin`. *(Required to publish.)*
2. **Screenshots** — capture 2 PNGs (config page + query editor) during a local
   test against the live cluster, drop them in `src/img/`, and re-add the
   `screenshots` array in `src/plugin.json`. (Empty array is what's clearing the
   validator today.)
3. **Reviewer test access** — decide whether Grafana reviewers get a trial
   cluster / hosted demo, or rely on the in-repo mock + the live cluster behind
   short-lived creds. *(e6data decision.)*
4. **CODEOWNERS teams** in `.github/CODEOWNERS` (`@e6data/grafana-plugin-maintainers`,
   `@e6data/backend`, `@e6data/frontend`, `@e6data/engine-api`, `@e6data/devops`,
   `@e6data/security`) must exist in the GitHub org, or edit the file to drop the
   ones that don't. *(Blocks PR merges otherwise.)*
5. **Contact emails** in `SECURITY.md` and `CODE_OF_CONDUCT.md`
   (`security@e6data.com`, `conduct@e6data.com`) — confirm they're real or
   replace.
6. **Merge open PRs** — PR #16 (Actions SHA-pin + docker live-DS wiring) and the
   open Dependabot PRs (GitHub Actions version updates).

## 2. Quality / hardening (nice-to-have, non-blocking)

7. **Docker-compose + Playwright e2e green in CI** — the spec exists at
   `tests/e2e/datasource.spec.ts`; selectors may need adjusting against a
   running stack.
8. **Scheduled contract-test job** that runs `TestLive` against a trial cluster
   to catch wire-contract drift (env-gated test is already in
   `pkg/e6/grpc/live_test.go`).
9. **Manual accessibility pass** on the config and query editors.
10. **Square SVG logo** for the catalog tile (the current PNG wordmark works but
    a square mark is more conventional).
11. **Cert-expiry surfacing** — `security.InspectServerCert` exists but is not
    wired into sqlds's `CheckHealth` (its OK message is fixed). Could be surfaced
    via a custom `/cert-expiry` resource route if useful.

## 3. Post-launch polish

12. **Async long-running queries** (sqlds v4 has no async; gRPC streams batches
    within one request today).
13. **Column-level, alias-aware autocomplete** (`src/e6ql/completion.ts` is
    keyword + macro + table-name only).
14. **Visual query builder** (Databricks ships one alongside the SQL editor).
15. **Lossless `DECIMAL128` mode** (preserve as string vs. float64; see
    `docs/query-execution.md`).
16. **OpenTelemetry tracing** (Prometheus metrics already exposed).
17. **Query history** surfacing in the inspector.
18. **Additional auth** — OAuth2, SSO, service accounts, JWT
    (`docs/authentication.md` outlines the seam).
19. **Complete the Trino-gateway transport** (`pkg/e6/trino` is a stub).

---

## Publish sequence

Once items 1–5 above are addressed:

```
# tag a release
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
# .github/workflows/release.yml runs: build → sign → plugincheck → GitHub Release
```

Then submit the signed zip URL + SHA-256 via Grafana's plugin publishing flow.
After Grafana review feedback, iterate.

---

## Already done (for context)

ADRs **0001** (native gRPC) and **0002** (sqlds) — implemented. Real protoc+Thrift
wire code, columnar decode, SSRF/TLS/redaction/cert-expiry, retry/backoff/
metadata cache, `$__time*`/`$__timeGroup*` macros, full sqlds.Driver + Completable,
streaming `Rows`, auto-resume on 503, Prometheus metrics, env-gated `TestLive`,
mock engine, cross-platform binaries, validator 0 errors, Config/Query/Variable
editors with Monaco + schema-aware autocomplete, branding (id +
logo + module path), `git init` + push, Actions pinned by SHA, docker-compose
wired for the live cluster (gitignored `provisioning/datasources/local.yaml`).

See `docs/DESIGN_REVIEW.md`, `docs/compliance-checklist.md`, and
`docs/roadmap.md` for the full picture.
