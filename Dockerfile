# Builds a Grafana image with the e6data plugin baked in, for demos and e2e.
# Build the plugin first (npm run build && mage -v build:linux) so ./dist exists.
ARG GRAFANA_VERSION=latest

FROM grafana/grafana:${GRAFANA_VERSION}

# Unsigned local/dev builds must be explicitly allowed.
ENV GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=e6data-queryengine-datasource \
    GF_DEFAULT_APP_MODE=development

COPY dist /var/lib/grafana/plugins/e6data-queryengine-datasource

# A signed release should instead be installed via grafana-cli or the catalog;
# see docs/installation.md and docs/signing-strategy.md.
