# Release strategy

## Versioning

- [Semantic Versioning](https://semver.org). Pre-1.0 while the API stabilizes.
- [Conventional Commits](https://www.conventionalcommits.org) drive the changelog
  and the version bump.
- `CHANGELOG.md` follows Keep a Changelog.

## Release flow

1. Land changes on `main` (all CI + security checks green).
2. Update `CHANGELOG.md` (move `Unreleased` → the new version).
3. Tag `vX.Y.Z` and push. The `release.yml` workflow then:
   - builds the frontend and all backend binaries (`mage buildAll`);
   - stamps `plugin.json` version/date;
   - signs the plugin (`@grafana/sign-plugin`, token-gated);
   - validates the signed package (`grafana/plugin-actions/plugincheck`);
   - zips `e6data-queryengine-datasource-X.Y.Z.zip` + `.sha1`;
   - creates a GitHub Release with the changelog section and artifacts.

## Catalog publishing

After a tagged release, submit/update via Grafana's publishing flow (the signed
zip URL + SHA-256). The first submission triggers the manual catalog review (see
[compliance-checklist.md](compliance-checklist.md)).

## Supported versions

Security fixes target the latest released minor. See [SECURITY.md](../SECURITY.md).

## Artifact integrity

Every release ships a checksum; the zip is signed so Grafana verifies the
MANIFEST at install time.
