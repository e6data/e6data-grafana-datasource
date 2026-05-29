# Critical design review (Phase 12)

Reviewed from four hostile viewpoints. This is intentionally pessimistic: it
lists what would block approval or trust, not what already works.

## As a Grafana plugin reviewer

**Blockers**
- **No reviewer-testable live target.** The catalog requires reviewers to
  exercise the plugin. The mock helps but a trial cluster is needed.
- **Screenshots/branding missing.** `plugin.json`'s `screenshots` is empty;
  plugin id/org slug unconfirmed.

**Resolved since earlier reviews**
- ✅ **Built on `sqlds`** (ADR-0002): `e6Driver` implements `sqlds.Driver` +
  `Completable` over a `pkg/e6sql` `database/sql` driver — the architecture
  first-party SQL datasources use. The custom backend was removed.
- ✅ Wire code is real: protoc-generated `pkg/protocol/engine` + hand-written
  Thrift codec; `TestEndToEndQueryThroughRealGRPC` executes a real query.
- ✅ Frontend typechecks; the **webpack bundle builds** and the packaged zip
  **passes `plugincheck2` with 0 errors**.

**Weaknesses**
- Autocomplete is keyword/table-level only; no column awareness or query builder,
  which mature SQL datasources ship.
- No async long-running query support (sqlds v4 has none); acceptable since the
  gRPC transport streams batches, but very long queries hold a request.

## As a security engineer

**Strengths:** secrets server-side only, SSRF guard with DNS-rebinding + metadata
block, redaction layer with tests, input validation, TLS defaults.

**Gaps / required improvements**
- **TLS skip-verify is a footgun.** It's gated and warned, but should be
  visually flagged in the UI and ideally disabled on Grafana Cloud.
- **Cert-expiry not surfaced.** Helper exists; not wired into CheckHealth.
- **Redaction is best-effort regex.** Defense-in-depth, but the authoritative
  control is never logging secrets in the first place — audit every log site.
- **No supply-chain attestation.** Add SLSA provenance / signed checksums and
  pin GitHub Actions by SHA (currently by tag).
- **Mock server is unauthenticated by design** — fine for tests, but must never
  be deployable as a real endpoint; keep it behind the build tag.

## As an OSS maintainer

- **Vendored contract drift is a time bomb.** `proto/*` copied from a connector
  repo with no version pin. Without a versioned `e6-engine-api`, an engine change
  silently breaks users. Highest maintenance risk.
- **Two transports, one funded.** The Trino transport is a stub; either commit to
  it (tests, CI) or clearly label it experimental to avoid bit-rot.
- **Coverage gate excludes generated + entrypoint.** Reasonable, but once codegen
  lands, ensure the decode wiring is exercised by integration tests, not just the
  struct-level unit tests.
- **CODEOWNERS references teams that may not exist** — will block PR merges.

## As an enterprise customer

- **No async/long-running query story yet.** Streaming bounds memory, but a
  multi-minute query still ties up a request; async polling is expected.
- **No connection pooling tuning surfaced.** `database/sql` pooling comes with
  sqlds; today we rely on one gRPC channel + a concurrency limiter. Document the
  concurrency model and limits explicitly.
- **No HA/failover guidance** for blue/green and planner stickiness under engine
  restarts; document expected behavior.
- **Audit logging** of who ran what (beyond Grafana's own audit) is absent;
  document what the plugin does and doesn't log.

## Required before "officially trusted" status

1. ✅ Built on `sqlds` + a `database/sql` driver (ADR-0002).
2. ✅ Real wire code + decoder + end-to-end test against a real gRPC server.
   Still TODO: validate against a real e6data **cluster**.
3. **Provide reviewer test access** (mock + trial cluster) and finalize
   **branding/screenshots**. *(now the critical path)*
4. ✅ Engine contract pinned (buf module). TODO: a contract-test CI job against a
   real cluster; long-term a first-party `e6-engine-api` module.
5. Pin Actions by SHA; add release provenance. (Signing already wired in CI.)
6. ✅ Frontend typechecks and the bundle builds (passes `plugincheck2`). TODO:
   column-aware autocomplete / visual query builder.
7. Decide async-query strategy for long-running analytics.

## Honest verdict

The plugin is now **architecturally aligned and shippable as an artifact**: it is
built on `sqlds` (the pattern Grafana's first-party SQL datasources use), executes
real queries end-to-end over native gRPC, builds a bundle that passes
`plugincheck2` with zero errors, and its security posture exceeds the Databricks
baseline (backend ~81% tested). The remaining gaps are largely **operational/
external**, not code: reviewers need a live e6data cluster, the plugin id/branding
and screenshots must be finalized, and signing requires the org's access token.
Once those land (plus a contract-test job and SHA-pinned Actions), this is a
credible candidate for the Grafana catalog. Outstanding product polish: async
queries, column-aware autocomplete, and a visual query builder.
