# ADR-0001: Use a native Go gRPC client as the primary transport

- Status: Accepted
- Date: 2026-05-29

## Context

The plugin must execute SQL against the e6data engine from a Grafana **backend**
plugin (Go). e6data exposes several interfaces:

| Interface | Notes |
|-----------|-------|
| Native gRPC API (`QueryEngineService`) | proto3 envelope; result payloads are Thrift-binary columnar `Chunk`/`Vector`. The contract used by the Python connector and JDBC driver. |
| JDBC Type-4 driver | Java-only; same gRPC+Thrift underneath. Not usable from Go. |
| Trino gateway (`e6-trino-gateway`) | GA, Trino REST. Reusable via a Trino Go driver, but maps DECIMAL and complex types to varchar and must be deployed in front of every cluster. |
| PostgreSQL-wire gateway (`e6-pg-gateway`) | Early POC: no releases, BI-tool-specific stubbing, cleartext auth, prod routing undelivered. |
| Python SDK | Reference client; not embeddable in a Grafana plugin. |

A Python sidecar/embedded runtime is **disqualifying** for the Grafana plugin
catalog (unsignable runtime bundling, CVE surface, packaging/lifecycle fragility)
and is rejected outright.

The real decision is between a **native Go gRPC client** generated from the
contract and **reusing the Trino gateway** via a Trino Go driver.

## Decision

Implement a **native Go gRPC client** (generated from `e6x_engine.proto` plus
Apache Thrift Go codegen from `e6x_vector.thrift`) as the primary transport,
hidden behind an `E6Client` interface (`pkg/e6/client.go`) so a Trino-driver
implementation (`pkg/e6/trino`) can drop in as an alternate transport with no
changes to the datasource, query, or frontend layers.

## Rationale

- **Type fidelity** — native decoding preserves Decimal128 and timezone-aware
  timestamps; the Trino gateway degrades DECIMAL and complex types to varchar.
- **No extra infrastructure** — connects directly to the engine like the JDBC
  and Python clients; the Trino path requires operating a gateway per cluster.
- **Performance** — columnar Thrift batches with no SQL-text double hop.
- **Security** — full control of redaction and TLS; no intermediate component.
- **Catalog story** — a genuine first-party backend plugin, not a Trino reskin.
- **Roadmap alignment** — tracks e6data's first-party engine API rather than a
  compatibility shim.

## Consequences

- We maintain vendored generated code (`pkg/protocol/*`) against an evolving
  contract. Mitigations: vendor and pin `proto/*`, regenerate via `mage proto:gen`,
  contract-test against a real cluster in CI, and coordinate with the engine team
  to publish a versioned `e6-engine-api` contract (buf module or tagged repo).
- We must implement the Thrift columnar decoder (Decimal128, epoch-micros, null
  bitmaps) and the blue/green + `plannerip` stickiness + re-auth logic ourselves;
  these are covered by golden and session tests.
- The Trino transport remains a maintained fallback for environments that
  already front e6data with the gateway.

## Alternatives considered

- **Trino gateway first** — faster to a demo, but lossy types, mandatory gateway
  deployment, and weak differentiation. Kept as the alternate transport.
- **PG-wire gateway** — too immature to depend on (see context).
- **Python sidecar / embedded runtime** — rejected; incompatible with catalog
  signing and our security posture.
