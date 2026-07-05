# Governance

This project is stewarded by **e6data** under the Apache-2.0 license. This
document describes how decisions are made and how the project is run day to
day.

## Roles

- **Users** — anyone using the plugin. Feedback and bug reports are how we
  find out what to work on.
- **Contributors** — anyone who has opened a PR or a well-scoped issue. Your
  changes are welcome; see [`CONTRIBUTING.md`](CONTRIBUTING.md).
- **Maintainers** — the people with commit and review rights on the repo.
  Current maintainers are the [`@e6data/backend`](https://github.com/orgs/e6data/teams/backend)
  and [`@e6data/devops`](https://github.com/orgs/e6data/teams/devops) teams
  (see [`MAINTAINERS.md`](MAINTAINERS.md) and [`.github/CODEOWNERS`](.github/CODEOWNERS)).

## Decisions

- **Small changes** (bug fixes, docs, tests, minor features): a single
  maintainer review is enough. Merge after CI is green.
- **Larger changes** (new features, dependency-major upgrades, security-model
  changes, protocol changes): open an issue first and discuss. Requires
  agreement from at least two maintainers before merge.
- **Architecture changes** (transport protocol, plugin id, module path,
  breaking backward-compatibility changes): captured in an ADR under
  [`docs/adr/`](docs/adr/) and merged after maintainer consensus.

Disagreements are resolved by discussion in the issue/PR. If maintainers
can't converge, the final decision rests with e6data (the project steward).

## Release cadence

- SemVer per [`docs/release-strategy.md`](docs/release-strategy.md).
- Patch releases (`0.1.x`) as needed for bug fixes.
- Minor releases (`0.x.0`) when new features land on `main`.
- Breaking changes are avoided until 1.0.0; when unavoidable, they're
  announced in [`CHANGELOG.md`](CHANGELOG.md) with a migration note.

## Roadmap

The living roadmap is at [`docs/roadmap.md`](docs/roadmap.md). Priorities are
set by e6data, informed by user demand and Grafana ecosystem changes.

## Amending this document

Changes to `GOVERNANCE.md` require maintainer consensus and are announced in
the PR description.
