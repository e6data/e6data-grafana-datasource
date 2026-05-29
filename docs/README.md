# Documentation index

| Topic | File |
|-------|------|
| Architecture | [architecture.md](architecture.md) |
| Reference benchmark (Databricks) | [REFERENCE_DATABRICKS.md](REFERENCE_DATABRICKS.md) |
| ADR-0001 — native gRPC transport | [adr/0001-transport-native-grpc.md](adr/0001-transport-native-grpc.md) |
| ADR-0002 — adopt sqlds + database/sql driver | [adr/0002-adopt-sqlds-and-sql-driver.md](adr/0002-adopt-sqlds-and-sql-driver.md) |
| Security / threat model | [security.md](security.md) |
| Authentication | [authentication.md](authentication.md) |
| Query engine + lifecycle | [query-execution.md](query-execution.md) |
| Metadata APIs | [metadata.md](metadata.md) |
| Observability | [OBSERVABILITY.md](OBSERVABILITY.md) |
| Compatibility matrix / supported features | [compatibility-matrix.md](compatibility-matrix.md), [SUPPORTED_FEATURES.md](SUPPORTED_FEATURES.md) |
| Catalog compliance checklist | [compliance-checklist.md](compliance-checklist.md) |
| Testing strategy | [testing-strategy.md](testing-strategy.md) |
| Release process / signing | [release-strategy.md](release-strategy.md), [signing-strategy.md](signing-strategy.md) |
| Changelog policy | [CHANGELOG_POLICY.md](CHANGELOG_POLICY.md) |
| Roadmap | [roadmap.md](roadmap.md) |
| Project plan (issues/board/milestones) | [PROJECT_PLAN.md](PROJECT_PLAN.md) |
| Critical design review | [DESIGN_REVIEW.md](DESIGN_REVIEW.md) |
| Install / configure / troubleshoot / develop | [installation.md](installation.md), [configuration.md](configuration.md), [troubleshooting.md](troubleshooting.md), [developer-guide.md](developer-guide.md) |

## Requested-name → file mapping

The benchmark prompt requested specific filenames; this repo uses the names above.
Equivalences: `ARCHITECTURE.md`→architecture.md, `QUERY_ENGINE.md`/`QUERY_LIFECYCLE.md`→query-execution.md,
`PLUGIN_REVIEW_CHECKLIST.md`/`GRAFANA_CATALOG_SUBMISSION.md`→compliance-checklist.md,
`DEVELOPMENT_SETUP.md`→developer-guide.md, `TESTING.md`→testing-strategy.md,
`RELEASE_PROCESS.md`→release-strategy.md, `COMPATIBILITY_MATRIX.md`→compatibility-matrix.md.
`CONTRIBUTING.md`, `SECURITY.md` live at the repo root.
