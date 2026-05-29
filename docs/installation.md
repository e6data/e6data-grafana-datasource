# Installation guide

## From the Grafana catalog (once published)

- **Grafana Cloud**: Administration → Plugins → search "e6data" → Install.
- **Self-hosted**: `grafana-cli plugins install e6data-queryengine-datasource`, then
  restart Grafana.

## From a release zip

```bash
grafana-cli --pluginUrl \
  https://github.com/e6data/e6data-grafana-datasource/releases/download/vX.Y.Z/e6data-queryengine-datasource-X.Y.Z.zip \
  plugins install e6data-queryengine-datasource
```

Or unzip into the Grafana plugins directory
(`/var/lib/grafana/plugins/e6data-queryengine-datasource`) and restart.

## Local development build

```bash
npm ci && npm run build          # frontend → dist/
mage -v buildAll                 # backend → dist/gpx_e6data_*
docker compose up --build        # Grafana + mock engine at http://localhost:3000
```

Unsigned local builds need:

```
GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=e6data-queryengine-datasource
```

(already set in `docker-compose.yaml`).

## Requirements

- Grafana >= 10.4.0
- Network reach from the Grafana server to the e6data engine host/port
- A valid e6data username + access token
