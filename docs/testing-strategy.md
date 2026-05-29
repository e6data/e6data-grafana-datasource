# Testing strategy

## Layers

| Layer | Scope | Where |
|-------|-------|-------|
| Backend unit | settings/validation, SSRF, TLS, redaction, error taxonomy, decode (Decimal128, epoch-micros, nulls, constants), macros, frame building, session blue/green & re-auth, concurrency limiter | `pkg/**/*_test.go` |
| Backend integration | client lifecycle against a fake `QueryEngineServiceClient` (auth → prepare → execute → metadata → fetch → cancel), resource endpoints | `pkg/e6/grpc`, `pkg/plugin` |
| Frontend unit | datasource (`applyTemplateVariables`, `filterQuery`, `metricFindQuery`), ConfigEditor secret handling | `src/**/*.test.ts(x)` |
| End-to-end | Grafana + mock engine: config save/test, panel query, variables, cancel | `tests/e2e` (Playwright) |

## Coverage

- Gate: **80%** lines, enforced in CI for both backend and frontend.
- Backend total is measured over logic packages; generated placeholders
  (`pkg/protocol/*`) and the `main` entrypoint are excluded (`mage coverage`).
- Decode correctness uses golden tests with values constructed to match the
  Python reference decoder (`datainputstream.py`).

## Determinism without a live cluster

The mock engine (`tests/mocke6`) speaks the real wire protocol with canned data,
so integration/e2e tests — and Grafana reviewers — never need a real cluster.
Backend unit tests use an in-process fake `E6Client`, requiring no network.

## Running locally

```bash
mage coverage          # backend unit + integration with coverage
npm test               # frontend unit
docker compose up --build && npm run e2e   # end-to-end
```

## Contract testing (planned)

A CI job that runs the suite against a real e6data trial cluster on a schedule,
to catch wire-contract drift before it reaches users (see roadmap).
