# Project plan — issues, board, milestones

Planning artifact (Phases 8–10). The repo is not yet a GitHub repo; once
`git init` + remote are set, these become real issues/milestones/Project board.
Status reflects the current scaffold: **[x] done**, **[~] partial**, **[ ] todo**.

## Labels

`epic`, `feature`, `security`, `testing`, `docs`, `release`, `ci`, `frontend`,
`backend`, `good-first-issue`, `blocked`, `needs-cluster`.

## Epics → milestones

| Epic | Milestone |
|------|-----------|
| E1 Plugin skeleton | M1 |
| E2 Authentication | M2 |
| E3 Query engine | M3 |
| E4 Metadata APIs | M4 |
| E5 Frontend UX | M5 |
| E6 Observability | M6 |
| E7 Security hardening | M7 |
| E8 Testing | M8 |
| E9 Grafana review | M9 |
| E10 Public release | M10 |
| E11 sqlds migration | post-M3 (ADR-0002) |

## Issues

Format: **ID — title** · _acceptance_ · deps · `labels` · status

### E1 Plugin skeleton (M1)
1. **Repo scaffold + plugin.json** · backend plugin builds, `plugin.json` valid · — · `epic,backend` · [x]
2. **go.mod + Magefile build** · `mage buildAll` produces `gpx_e6data_*` · #1 · `backend,ci` · [x]
3. **Frontend scaffold (module/types/datasource)** · `npm run build` emits module.js · #1 · `frontend` · [~]
4. **CI: lint/build/test** · PR runs FE+BE lint, build, unit tests · #1 · `ci` · [x]
5. **Vendor proto/thrift + `mage proto:gen`** · contract vendored; gen target runs · #1 · `backend` · [~]

### E2 Authentication (M2)
6. **Access-token auth (secureJsonData)** · token stored server-side; auth RPC works · #5 · `feature,backend,security` · [x]
7. **ConfigEditor connection + secret fields** · host/port/cluster/catalog/db/user/token UI · #3 · `frontend` · [x]
8. **CheckHealth (authenticate + healthCheck)** · Save & test reports OK/error · #6 · `backend` · [x]
9. **Credential rotation flow** · re-save replaces token; old session disposed · #6 · `backend` · [x]
10. **OAuth2/SSO seam design** · interface for token sources documented · #6 · `feature,backend` · [~]
11. **Service-account auth** · service principal credential source · #10 · `feature,backend` · [ ]

### E3 Query engine (M3)
12. **Query model + parse/validate** · rawSql/format/catalog/schema parsed · #5 · `backend` · [x]
13. **Execute lifecycle (prepare/exec/meta/fetch)** · returns streaming rows + queryId · #5 · `backend` · [x]
14. **Thrift columnar decode** · Decimal128, epoch-micros, nulls, constants · #13 · `backend` · [x]
15. **Frame building + type mapping** · nullable typed fields per engine type · #14 · `backend` · [x]
16. **Time macros ($__timeFilter/From/To/unixEpoch/intervalMs)** · expand correctly · #12 · `feature,backend` · [x]
17. **$__timeGroup / $__timeGroupAlias** · bucket expressions expand · #16 · `feature,backend` · [x]
18. **Query cancellation** · cancel resource → cancelQuery; ctx timeout aborts · #13 · `feature,backend` · [x]
19. **Retry/backoff (transient)** · network/rate-limit retried with backoff · #13 · `backend` · [x]
20. **Row/byte caps + streaming memory bound** · MaxRows/MaxBatchBytes enforced · #13 · `backend` · [x]
21. **Async long-running query support** · queryId + cross-request polling · #13 · `feature,backend` · [ ]
22. **Validate SQL (dryRun)** · validate endpoint returns valid/error · #13 · `feature,backend` · [x]

### E4 Metadata APIs (M4)
23. **catalogs/schemas/tables/columns resources** · 4 GET routes return JSON · #13 · `feature,backend` · [x]
24. **Metadata cache (TTL)** · repeated lookups hit cache · #23 · `backend` · [x]
25. **Template variables (metricFindQuery)** · first column → options · #23 · `feature,frontend` · [x]
26. **Annotations support** · annotation queries map to events · #15 · `feature` · [~]

### E5 Frontend UX (M5)
27. **Monaco SQL editor** · highlighting + run/validate · #3 · `frontend` · [x]
28. **Schema-aware autocomplete** · keywords/macros/tables suggested · #23,#27 · `frontend` · [~]
29. **Column-level autocomplete** · alias-aware column suggestions · #28 · `frontend` · [ ]
30. **Variable query editor** · SQL editor for variables · #25 · `frontend` · [x]
31. **Annotation editor** · field mapping UI · #26 · `frontend` · [ ]
32. **Visual query builder** · build queries without SQL · #27 · `feature,frontend` · [ ]
33. **Config behavior fields (retries/cache/format/debug)** · UI present · #7 · `frontend` · [x]
34. **A11y + keyboard nav + theme** · WCAG pass, dark/light · #27 · `frontend` · [ ]

### E6 Observability (M6)
35. **Prometheus metrics** · queries/duration/active/rows exposed · #13 · `backend` · [x]
36. **Structured + redacted logging** · no secrets in logs; debug toggle · #6 · `security,backend` · [x]
37. **Query inspector meta (queryId/time)** · shown, no secrets · #15 · `feature` · [x]
38. **OpenTelemetry tracing** · spans for execute/metadata · #35 · `backend` · [ ]

### E7 Security hardening (M7)
39. **SSRF guard + DNS-rebinding** · blocks loopback/private/metadata · #6 · `security,backend` · [x]
40. **TLS + custom CA + skip-verify opt-in** · secure defaults · #6 · `security,backend` · [x]
41. **Secret redaction layer + tests** · masks tokens/patterns · #36 · `security` · [x]
42. **Cert-expiry surfaced in health** · warn before expiry · #40 · `security,backend` · [ ]
43. **Security scans in CI (CodeQL/gosec/govulncheck/Trivy/npm audit)** · run on PR · #4 · `security,ci` · [x]
44. **Threat model + disclosure policy** · documented · — · `security,docs` · [x]

### E8 Testing (M8)
45. **Backend unit + integration (80%)** · coverage gate green · #13 · `testing,backend` · [x]
46. **Frontend unit tests** · datasource + editors · #3 · `testing,frontend` · [~]
47. **Mock e6 gRPC engine** · canned data for tests/reviewers · #5 · `testing` · [~]
48. **E2E (Playwright) via docker-compose** · golden path passes · #47 · `testing` · [~]
49. **Contract test vs real cluster** · scheduled CI job · #47 · `testing,needs-cluster` · [ ]

### E9 Grafana review (M9)
50. **Plugin-validator green on signed zip** · `plugincheck` passes · #4 · `release` · [~]
51. **Reviewer test access (mock + trial cluster)** · reviewers can run it · #47 · `release,needs-cluster` · [ ]
52. **Branding/plugin-id confirmed + screenshots** · logos/screens final · — · `release,docs` · [ ]
53. **Versioned engine API contract** · pin/own `proto` contract · #5 · `backend,blocked` · [ ]

### E10 Public release (M10)
54. **Community signing in CI on tag** · signed artifacts · #50 · `release,ci` · [~]
55. **Release pipeline (changelog/zip/sha/GitHub Release)** · tag → release · #54 · `release` · [x]
56. **Catalog submission** · submitted + feedback addressed · #51,#52,#54 · `release` · [ ]

### E11 sqlds migration (post-M3, ADR-0002)
57. **e6 `database/sql` driver over E6Client** · Query/Rows/columns map · #13 · `backend` · [ ]
58. **Implement `sqlds.Driver` (Connect/Settings/Macros/Converters)** · serves via sqlds · #57 · `backend` · [ ]
59. **Completable for autocomplete** · schemas/tables/columns via sqlds · #57 · `backend,frontend` · [ ]
60. **Cutover + parity tests** · behavior matches custom backend · #58 · `testing,backend` · [ ]

## Project board (columns → issues)

- **Backlog:** 11, 21, 29, 31, 32, 38, 49, 56, 57–60
- **Ready:** 10, 26, 28, 34, 42, 52
- **In Progress:** 3, 46, 47, 48
- **Review:** —
- **Blocked:** 51 (needs cluster), 53 (needs contract), 49 (needs cluster)
- **Security Review:** 42
- **Release Ready:** 50, 54
- **Done:** 1, 2, 4, 5(part), 6, 7, 8, 9, 12–20, 22, 23, 24, 25, 35, 36, 37, 39, 40, 41, 43, 44, 45, 55

## Milestones — complexity, order, risk

| # | Milestone | Complexity | Order | Top risk |
|---|-----------|-----------|-------|----------|
| M1 | Plugin skeleton | M | 1 | none — done |
| M2 | Authentication | M | 2 | OAuth/SSO scope creep |
| M3 | Query engine | L | 3 | Thrift decode correctness; needs codegen |
| M4 | Metadata APIs | S | 4 | engine metadata RPC quirks |
| M5 | Frontend UX | L | 6 | query builder + a11y effort |
| M6 | Observability | S | 5 | low |
| M7 | Security hardening | M | 5 | cert-expiry plumbing |
| M8 | Testing | L | 7 | e2e needs codegen + mock build |
| M9 | Grafana review | M | 8 | reviewer cluster access; contract stability |
| M10 | Public release | M | 9 | signing token; catalog feedback loop |
| (E11) | sqlds migration | L | post-M3 | behavior parity during cutover |

**Implementation order:** M1 → M2 → M3 (+codegen) → M4 → M6 → M7 → M5 → M8 →
M9 → M10, with E11 (sqlds) scheduled after M3 stabilizes and before M9 so review
sees the canonical architecture.

**Highest risks:** (1) wire-contract drift — mitigate with a versioned contract +
contract tests; (2) reviewer test access — mitigate with the mock + a trial
cluster; (3) sqlds cutover regressions — mitigate with parity tests before
behavior changes ship.
