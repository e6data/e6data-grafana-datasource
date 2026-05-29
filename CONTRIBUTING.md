# Contributing

Thanks for helping improve the e6data data source for Grafana.

## Ground rules

- Be respectful — see [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
- Contributions are accepted under the project [Apache-2.0](LICENSE) license.
- Never commit secrets, real cluster hostnames, or credentials. CI runs secret
  scanning; the redaction tests in `pkg/security` must stay green.

## Development setup

See [docs/developer-guide.md](docs/developer-guide.md). In short:

```bash
mage -v && mage coverage     # backend build + tests
npm ci && npm run build && npm test   # frontend
docker compose up --build    # full stack against the mock engine
```

## Commit and PR conventions

- Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`,
  `fix:`, `docs:`, `refactor:`, `test:`, `chore:`). The changelog and version
  bump are derived from these.
- Keep PRs focused. Include tests; backend and frontend coverage gates are 80%.
- All status checks (lint, build, unit tests, CodeQL, gosec, govulncheck, Trivy,
  npm audit) must pass before review.

## Changing the wire contract

`proto/e6x_engine.proto` and `proto/e6x_vector.thrift` are vendored from the
e6data engine contract. Do not hand-edit generated code under
`pkg/protocol/`. Update the vendored contract, then run `mage proto:gen` and
commit the regenerated output in the same PR.

## Reporting bugs / requesting features

Open an issue using the templates in `.github/ISSUE_TEMPLATE/`. For security
issues, follow [SECURITY.md](SECURITY.md) instead of opening a public issue.
