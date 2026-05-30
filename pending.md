# Pending — what's left before publishing to the Grafana plugin catalog

Status (2026-05-30): the plugin is **catalog-ready as code and assets** (live
validated end-to-end against the real e6data cluster, sqlds-based,
SHA-pinned Actions, real screenshots + square logo wired into `plugin.json`,
Apache-2.0 licensed, validator-passing). The remaining work is **org-level
configuration in the e6data GitHub org + a Grafana Cloud signing token + a
human decision about reviewer test access**.

---

## What's missing for publishing

### 1. Grafana plugin signing token (REQUIRED)

`.github/workflows/release.yml` is wired to sign the packaged zip with
`@grafana/sign-plugin`, but only runs when `GRAFANA_ACCESS_POLICY_TOKEN` is
present. Without a signed zip, Grafana will not accept the plugin.

- Where to get it: **grafana.com → Org → Access Policies → New** with scope
  `plugins:write`. Bind it to the e6data org's Grafana Cloud account (create
  the account first if it doesn't exist).
- Where to put it: **GitHub repo → Settings → Secrets and variables → Actions
  → New repository secret** named exactly `GRAFANA_ACCESS_POLICY_TOKEN`.
- Owner: e6data ops / whoever holds the Grafana Cloud admin login.

### 2. Reviewer test access decision (REQUIRED)

Grafana plugin reviewers need to exercise the plugin during review. We
already ship an in-repo mock engine (`tests/mocke6`) that the docker-compose
profile starts, so the *minimum* requirement is satisfied. But reviewers
typically prefer a real cluster:

- **Option A** (recommended) — provide a short-lived trial e6data cluster +
  credentials in the Grafana plugin submission form. The cluster can be
  small and limited; reviewers run a handful of queries.
- **Option B** — point them at the in-repo mock + the live-cluster test
  pattern documented in `docs/testing-strategy.md`.

Owner: e6data product / cluster ops decision.

### 3. CODEOWNERS teams must exist (REQUIRED — blocks PR merges otherwise)

`.github/CODEOWNERS` references six teams in the e6data GitHub org:
`@e6data/grafana-plugin-maintainers`, `@e6data/backend`, `@e6data/frontend`,
`@e6data/engine-api`, `@e6data/devops`, `@e6data/security`. Every referenced
team must exist in the org, or branch protection will fail on every PR.

- Verify with the e6data GitHub org admin which of those six teams exist.
- For any that don't exist: either create them or edit `.github/CODEOWNERS`
  to drop them.

### 4. Contact emails must be real, monitored mailboxes

The Grafana review checks that `SECURITY.md` and `CODE_OF_CONDUCT.md` point
to routable inboxes:

- `security@e6data.com` — referenced in `SECURITY.md`.
- `conduct@e6data.com` — referenced in `CODE_OF_CONDUCT.md`.

- Confirm both exist as real distribution lists at e6data, or replace with
  whichever addresses are real (e.g. `security@e6data.com` may map to a
  shared SOC mailbox).

### 5. Tag a release and let the workflow run

Once items 1–4 are addressed:

```bash
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

`.github/workflows/release.yml` then:
1. Builds frontend + cross-platform backend binaries.
2. Packages the zip.
3. Signs with `@grafana/sign-plugin` (uses the secret from item 1).
4. Runs `plugincheck` on the signed artifact.
5. Attaches the signed zip + SHA-256 to a GitHub Release.

### 6. Submit to Grafana's plugin publishing form

After step 5 produces a GitHub Release:

- Open the Grafana publishing form at
  <https://grafana.com/grafana/plugins/publish>.
- Paste the GitHub Release zip URL + the SHA-256 checksum.
- Wait for Grafana's reviewer feedback; iterate.

---

## What's already done (for context, not to redo)

- **Plugin id** `e6data-queryengine-datasource` finalized; module path
  `github.com/e6data/e6data-grafana-datasource` aligned.
- **Square logo** `src/img/logo.png` (200×200, transparent).
- **Screenshots** `src/img/screenshot-config.png` + `screenshot-query-editor.png`
  (2000×1177 / 2000×1352), wired into `plugin.json.info.screenshots`.
- **LICENSE** Apache-2.0 at repo root (bundler copies it into the zip).
- **README.md / CHANGELOG.md** at repo root (bundler copies both into the zip;
  webpack/rspack config falls back to `src/README.md` if present, which it is).
- **grafanaDependency** `>=10.4.0` declared.
- **Backend binaries** `gpx_e6data_<os>_<arch>` (linux, darwin, windows ×
  amd64+arm64) built by `mage` in CI.
- **Validator** `@grafana/plugin-validator` runs in CI on the packaged zip —
  **0 errors** on last run.
- **GitHub Actions** all pinned to commit SHAs (supply-chain hardening).
- **Live-cluster validation** end-to-end against
  `e6fe361911-ue1a.e6compute.xyz` — auth, prepare, execute, result decode,
  catalogs/schemas, auto-resume on suspension.
- **Test coverage** backend ~81% / frontend ~89%, clear of the 80% CI gate.
- **Docs** README, install/config/security/troubleshooting/developer-guide,
  ADRs 0001 (transport) + 0002 (sqlds), `docs/examples.md`, design review.
- **Community health** `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`,
  PR + issue templates, dependabot/renovate configured.
- **Single open PR** (`#17` on `feat/docker-turnkey`) bundles the turnkey
  docker stack + Actions SHA pinning + live-cluster fixes + Config status
  pill + Query editor dropdowns + classifier improvements.

---

## Post-launch (not blocking)

- Async long-running queries (sqlds v4 has no async; gRPC streams batches
  within one request today).
- Column-level, alias-aware autocomplete in `src/e6ql/completion.ts`.
- Visual query builder (Databricks ships one alongside the SQL editor).
- Lossless `DECIMAL128` mode (preserve as string vs. float64).
- OpenTelemetry tracing (Prometheus metrics already exposed).
- Query history surfacing in the inspector.
- Additional auth (OAuth2 / SSO / service accounts / JWT).
- Complete the Trino-gateway transport (`pkg/e6/trino` is a stub).
- Upstream ask: `listClusters` RPC in `ClusterService` so we can turn the
  Cluster name input into a live dropdown (currently text + status check).

See `docs/DESIGN_REVIEW.md`, `docs/compliance-checklist.md`, and
`docs/roadmap.md` for the full picture.
