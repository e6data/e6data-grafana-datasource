# Development roadmap

## Milestone 0 — Foundation (this scaffold)
- [x] Phase 0 architecture validation + ADR-0001
- [x] Repo, CI/security/e2e/release workflows, signing strategy
- [x] Native gRPC `E6Client`: session/blue-green/re-auth, streaming decode
- [x] SSRF/TLS/redaction, settings validation, error taxonomy
- [x] QueryData/CheckHealth/CallResource, macros, metrics
- [x] React config/query/variable editors, Monaco completion
- [x] Mock engine, docs, compliance checklist

## Milestone 1 — Wire-complete (make it run for real)
- [ ] `mage proto:gen`: commit generated `pkg/protocol/{engine,vector}`
- [ ] Replace `vector.DecodeChunk` placeholder with the Thrift decoder
- [ ] Build + run the mock engine; green docker-compose e2e
- [ ] Validate against a real e6data cluster; capture screenshots
- [ ] Wire `CertExpiryWarning` into CheckHealth via a TLS verify callback

## Milestone 2 — Catalog submission
- [ ] Community signing in CI on tags
- [ ] Provide reviewer test access (mock + trial cluster)
- [ ] Confirm plugin id/branding with Grafana
- [ ] First submission + address review feedback

## Milestone 3 — Polish & performance
- [ ] Short-lived metadata cache (catalogs/schemas/tables)
- [ ] Column-level, alias-aware autocomplete
- [ ] Optional string-preserving DECIMAL128 mode (lossless)
- [ ] OpenTelemetry trace export wiring
- [ ] Query history surfacing in the inspector

## Milestone 4 — Auth & transports
- [ ] OAuth2 / SSO / service-account credential sources
- [ ] Complete the Trino-gateway transport (`pkg/e6/trino`)
- [ ] Contract tests against a versioned `e6-engine-api`

## Ongoing
- [ ] Dependency hygiene (Dependabot/Renovate), CVE triage
- [ ] Grafana version-support window updates
- [ ] Community issue triage and docs upkeep
