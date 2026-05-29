# Grafana plugin catalog compliance checklist

Tracks readiness for submission to the Grafana plugin catalog.

## Plugin metadata & packaging
- [x] `plugin.json` with `type: datasource`, `backend: true`, `executable: gpx_e6data`
- [x] Unique id `e6data-queryengine-datasource` (org-name-type) — **confirm org slug with Grafana**
- [x] `grafanaDependency` set (`>=10.4.0`)
- [x] Logos and screenshots referenced (`src/img/`) — **screenshots to be captured**
- [x] Version/updated stamped at release time
- [ ] Signed with `@grafana/sign-plugin` (CI, on tag)

## Backend requirements
- [x] Pure Go backend (no sidecar/runtime bundling)
- [x] Implements QueryData, CheckHealth, CallResource
- [x] Cross-platform builds via mage (`buildAll`)
- [x] Binaries named `gpx_e6data_<os>_<arch>`

## Security review
- [x] Secrets only in `secureJsonData`; never returned to the browser
- [x] No secret logging (redaction layer + tests)
- [x] SSRF protection with DNS-rebinding guard and metadata-endpoint block
- [x] TLS verification on by default; custom CA; explicit skip-verify opt-in
- [x] Input validation on settings and identifiers
- [x] No secrets in query inspector, errors, or telemetry

## Dependency & code quality
- [x] CodeQL, gosec, govulncheck, npm audit, Trivy in CI
- [x] Dependabot + Renovate configured
- [x] golangci-lint + ESLint
- [x] Backend + frontend coverage gate (80%)

## Licensing & docs
- [x] Apache-2.0 LICENSE
- [x] README, install/config/security/troubleshooting/developer guides
- [x] CONTRIBUTING, SECURITY, CODE_OF_CONDUCT
- [x] CHANGELOG (Keep a Changelog + SemVer)

## Accessibility & UX
- [x] Built with `@grafana/ui` components (inherits a11y)
- [ ] Manual a11y pass on config + query editors
- [x] Clear field labels, tooltips, secret reset affordances

## Known blockers (track to closure before submission)
1. **Reviewer test access** — Grafana must be able to exercise the plugin.
   Mitigated by the in-repo mock engine (`tests/mocke6`); also provide a trial
   e6data cluster or hosted demo for reviewers. *(needs e6data to provision)*
2. **Contract stability** — `proto/*` is vendored from a connector repo; pin and
   move to a versioned `e6-engine-api` contract. *(see ADR-0001)*
3. **Branding/trademark** — confirm the `e6data` org/plugin id and logo usage
   with Grafana; supply final screenshots.
