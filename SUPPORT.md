# Getting support

Thanks for using the e6data Grafana data source plugin. This page tells you
where to go for what.

## Documentation

Start with the [README](README.md) and the [`docs/`](docs/) directory. The
navigation index [`docs/REPO_MAP.md`](docs/REPO_MAP.md) links every meaningful
file in the repo with what it does.

Key pages:

- **[`docs/installation.md`](docs/installation.md)** — install the plugin (catalog, sideload, or the docker-compose turnkey stack in the repo root).
- **[`docs/configuration.md`](docs/configuration.md)** — every datasource field explained.
- **[`docs/troubleshooting.md`](docs/troubleshooting.md)** — common errors and how to diagnose them.
- **[`docs/examples.md`](docs/examples.md)** — validated SQL patterns (time series, multi-series, macros).
- **[`docs/security.md`](docs/security.md)** — threat model and controls.

## Community / questions

- **General questions** ("how do I…?", best-practice, integration advice):
  open a [GitHub Discussion](https://github.com/e6data/e6data-grafana-datasource/discussions)
  or the **Grafana Community forum** (<https://community.grafana.com/>) and tag
  `e6data`.
- **Bug reports** — use the
  [Bug report issue template](https://github.com/e6data/e6data-grafana-datasource/issues/new?template=bug_report.yml).
- **Feature requests** — use the
  [Feature request template](https://github.com/e6data/e6data-grafana-datasource/issues/new?template=feature_request.yml).

Before opening an issue, please check the
[open issues](https://github.com/e6data/e6data-grafana-datasource/issues)
and the [`docs/troubleshooting.md`](docs/troubleshooting.md) page.

## Security

**Do not** open a public issue for security vulnerabilities. See
[`SECURITY.md`](SECURITY.md) for the private-report channel
(`devops@e6data.com` or a private GitHub Security Advisory).

## Commercial support

Trial-cluster access, dedicated support, and consulting for e6data engine
deployments: <https://www.e6data.com/contact>.

## What's out of scope for this repo

- **The e6data engine itself.** Bug reports about the engine (as opposed to
  the plugin) should go through your e6data support channel or
  <https://www.e6data.com/contact>.
- **Grafana itself.** For Grafana bugs unrelated to this plugin, use
  <https://github.com/grafana/grafana/issues>.
