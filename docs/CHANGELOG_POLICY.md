# Changelog policy

- `CHANGELOG.md` follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
- Versioning is [SemVer](https://semver.org/); pre-1.0 while the API stabilizes.
- Entries are derived from [Conventional Commits](https://www.conventionalcommits.org/):
  `feat:` → Added, `fix:` → Fixed, `feat!:`/`BREAKING CHANGE:` → Changed/Removed
  with a migration note.
- Unreleased changes accumulate under an `## [Unreleased]` heading; at release
  time it is renamed to the version with the date, and the release workflow
  extracts that section for the GitHub Release notes.
- User-facing wording: describe the impact on dashboard authors/operators, not
  internal refactors. Security fixes are called out explicitly (with CVE/GHSA
  links when applicable) per [SECURITY.md](../SECURITY.md).
- Every PR that changes behavior, config, or the wire contract must update the
  `Unreleased` section (enforced via the PR checklist).
