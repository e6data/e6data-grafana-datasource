# Security Policy

## Reporting a vulnerability

**Do not open a public issue for security vulnerabilities.**

Please report suspected vulnerabilities privately via GitHub's
[private security advisories](https://github.com/e6data/e6data-grafana-datasource/security/advisories/new)
or by email to `security@e6data.com`. Include reproduction steps, affected
versions, and impact. We aim to acknowledge within 3 business days and to ship a
fix or mitigation within 90 days, coordinating disclosure with you.

## Supported versions

Security fixes target the latest released minor version. Older versions may
receive fixes at maintainer discretion.

## Security model (summary)

- The access token is stored only in Grafana `secureJsonData` and is decrypted
  exclusively in the backend process. It is never returned to the browser, the
  query inspector, logs, errors, or telemetry.
- All outbound connections are validated against SSRF rules (loopback,
  link-local, and cloud metadata endpoints are blocked by default; DNS-rebinding
  is mitigated by validating the resolved IP).
- TLS verification is on by default; custom CA bundles are supported. Disabling
  verification requires an explicit, logged opt-in.
- Structured logs are passed through a redaction layer that scrubs tokens,
  passwords, headers, and connection strings.

See [docs/security.md](docs/security.md) for the full threat model and controls.
