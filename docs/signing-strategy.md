# Plugin signing strategy

Grafana verifies a signed `MANIFEST.txt` at load time. Unsigned plugins require
an explicit allow-list and are unsuitable for Grafana Cloud.

## Signature levels

| Level | Use | How |
|-------|-----|-----|
| **Community** | Public, free, listed in the catalog | Sign with a Grafana Cloud access policy token; distribution is public. |
| **Commercial** | Public, commercial offering | Same tooling, commercial agreement with Grafana. |
| **Private** | Internal/enterprise, not in the catalog | Sign with `--rootUrls` pinned to specific Grafana instances. |

This project targets **Community** signing for the public catalog.

## Mechanics

```bash
export GRAFANA_ACCESS_POLICY_TOKEN=…   # from grafana.com, scope: plugins:write
npm run build && mage -v buildAll      # produces ./dist
npx @grafana/sign-plugin@latest        # writes dist/MANIFEST.txt
```

CI performs this on tags (`release.yml`); the token is a repository secret
(`GRAFANA_ACCESS_POLICY_TOKEN`). The signed package is validated with
`grafana/plugin-actions/plugincheck` before release.

## Private/enterprise signing

For customers who self-host and do not want catalog distribution:

```bash
npx @grafana/sign-plugin@latest --rootUrls https://grafana.example.com
```

## Key handling

- The access policy token is stored only as an encrypted CI secret; never in the
  repo or logs.
- Rotate the token periodically and on any suspected exposure.
- Signing runs only on tagged releases from `main`, never on PRs from forks.
