# e6data data source for Grafana

[![CI](https://github.com/e6data/e6data-grafana-datasource/actions/workflows/ci.yml/badge.svg)](https://github.com/e6data/e6data-grafana-datasource/actions/workflows/ci.yml)
[![Security](https://github.com/e6data/e6data-grafana-datasource/actions/workflows/security.yml/badge.svg)](https://github.com/e6data/e6data-grafana-datasource/actions/workflows/security.yml)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

A production-grade **backend** Grafana data source plugin for the
[e6data](https://www.e6data.com) distributed SQL engine.

Credentials never leave the Grafana server: the access token is stored in
`secureJsonData` and used only by the Go backend, which speaks e6data's native
gRPC protocol (`QueryEngineService`) directly — the same protocol used by the
official Python connector and JDBC driver.

## Highlights

- **Backend execution** — works in Grafana OSS, Enterprise, and Cloud.
- **Native gRPC transport** — full type fidelity (Decimal128, timezone-aware
  timestamps) with no intermediate gateway to operate.
- **Long-running & large queries** — chunked result fetching with configurable
  row/byte caps; query cancellation wired to e6data `cancelQuery`.
- **Metadata-aware** — catalog/schema/table/column discovery powers template
  variables, Explore, and SQL autocomplete.
- **Secure by default** — TLS verification, custom CA bundles, SSRF guards,
  and log redaction baked into the backend.

## Architecture

```
Grafana (browser)  ──► Grafana server ──► e6 backend plugin ──► E6Client ──► e6data engine
   React panels          DataSourceWithBackend     (Go)       (gRPC+Thrift)
```

See [docs/architecture.md](docs/architecture.md) and the
[ADRs](docs/adr/) for the full design and the transport decision record.

## Quick start (development)

Prerequisites: Go 1.22+, Node 20+, [Mage](https://magefile.org), Docker.

```bash
# backend
mage -v                 # build backend for the host platform
mage coverage           # run Go tests with coverage

# frontend
npm ci
npm run dev             # watch-build the frontend
npm test                # jest unit tests

# full stack (Grafana + plugin + mock e6data engine)
docker compose up --build
# Grafana on http://localhost:3000 — the e6data data source is auto-provisioned
# against the in-repo mock engine (tests/mocke6).
```

## Configuration

| Field | Stored in | Notes |
|-------|-----------|-------|
| Host | jsonData | e6data engine/planner host |
| Port | jsonData | default 443 |
| Database | jsonData | default database |
| Catalog | jsonData | catalog name |
| Cluster name | jsonData | e6data cluster UUID/name (gRPC `cluster-name` header) |
| Username | jsonData | e6data username (email) |
| **Access token** | **secureJsonData** | never sent to the browser |
| TLS enabled | jsonData | on by default |
| CA certificate | secureJsonData | optional custom CA bundle (PEM) |

See [docs/configuration.md](docs/configuration.md) and
[docs/security.md](docs/security.md).

## Contributing

Issues and PRs welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) and the
[developer guide](docs/developer-guide.md). Security reports: [SECURITY.md](SECURITY.md).

## License

[Apache-2.0](LICENSE).
