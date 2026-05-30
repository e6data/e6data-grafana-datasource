# Grafana plugin catalog compliance checklist

Tracks readiness for submission to the Grafana plugin catalog. Status as of 2026-05-30.

## Plugin metadata & packaging
- [x] `plugin.json` with `type: datasource`, `backend: true`, `executable: gpx_e6data`
- [x] Plugin id `e6data-queryengine-datasource` (org `e6data` confirmed)
- [x] `grafanaDependency` set (`>=10.4.0`)
- [x] Logo at `src/img/logo.png` (referenced from `plugin.json`)
- [ ] **Screenshots** in `src/img/` + re-added to `plugin.json.screenshots`
      *(captured during a local live-cluster test — pending)*
- [x] Version/updated stamped at release time
- [ ] **Signed** with `@grafana/sign-plugin` *(needs `GRAFANA_ACCESS_POLICY_TOKEN` repo secret)*

## Backend requirements
- [x] Pure Go backend, no sidecar/runtime bundling
- [x] Built on `grafana/sqlds` (ADR-0002) — the first-party SQL datasource pattern
- [x] QueryData, CheckHealth, CallResource via `sqlds.SQLDatasource`
- [x] Cross-platform binaries `gpx_e6data_<os>_<arch>` (linux/darwin/windows, amd64+arm64)
- [x] Engine contract is a `buf` module pinned to an upstream commit (`proto/buf.yaml`)
- [x] Auto-resume on suspended-cluster (503) via `ClusterService.resume`

## Security review
- [x] Secrets only in `secureJsonData`; never returned to the browser
- [x] No secret logging (redaction layer + tests)
- [x] SSRF protection with DNS-rebinding guard and metadata-endpoint block
- [x] TLS verification on by default; custom CA; explicit skip-verify opt-in
- [x] Input validation on settings and identifiers
- [x] No secrets in query inspector, errors, or telemetry
- [x] All workflow Actions pinned by commit SHA (supply-chain hardening)

## Dependency & code quality
- [x] CodeQL, gosec, govulncheck, npm audit, Trivy (token-gated Snyk) in CI
- [x] Dependabot active on the repo (GitHub Actions + npm + gomod)
- [x] golangci-lint + ESLint
- [x] Backend coverage ~81%, frontend ~89% — clear of the 80% CI gate

## Licensing & docs
- [x] Apache-2.0 LICENSE
- [x] README, install/config/security/troubleshooting/developer guides
- [x] CONTRIBUTING, SECURITY, CODE_OF_CONDUCT (contact emails to be confirmed)
- [x] CHANGELOG (Keep a Changelog + SemVer)
- [x] ADRs (`docs/adr/0001`, `docs/adr/0002`) and design review

## Validation
- [x] `plugincheck2` (`@grafana/plugin-validator`) on the packaged zip — **0 errors**
- [x] Validated end-to-end against a live e6data cluster (auth, metadata,
      INTEGER/STRING/DATE/DOUBLE + NULL decode), 2026-05-29

## Accessibility & UX
- [x] Built with `@grafana/ui` components (inherits a11y)
- [x] Clear field labels, tooltips, secret reset affordances
- [ ] Manual a11y pass on config + query editors

## Remaining blockers (track to closure before submission)
1. **Signing token** — add `GRAFANA_ACCESS_POLICY_TOKEN` as a GitHub Actions
   secret (Org → Grafana Cloud Access Policies → scope `plugins:write`).
2. **Screenshots** — config page + query editor.
3. **Reviewer test access** — trial cluster or hosted demo decision.
4. **CODEOWNERS teams** — make sure the `@e6data/*` teams referenced in
   `.github/CODEOWNERS` exist in the org, or trim the file.
5. **Contact emails** in `SECURITY.md` / `CODE_OF_CONDUCT.md` confirmed.
6. **Open PRs merged**: PR #16 (Actions SHA-pin + docker live-DS) plus the open
   Dependabot Action-version PRs.
