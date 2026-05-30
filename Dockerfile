# syntax=docker/dockerfile:1
#
# Turnkey local stack: builds the e6data Grafana plugin from source and serves
# it inside a Grafana image. No local Go/Node toolchain needed — just Docker.
#
#   docker compose up --build
#
ARG GRAFANA_VERSION=latest

# --- Stage 1: build the frontend bundle ---
FROM node:20-bullseye AS frontend
WORKDIR /src
# Install deps in a separate layer for caching.
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund --silent
# Bring in the files the build actually reads.
COPY README.md CHANGELOG.md LICENSE ./
COPY .config ./.config
COPY tsconfig.json jest.config.js jest-setup.js .eslintrc .prettierrc.js ./
COPY src ./src
RUN npm run build

# --- Stage 2: build the backend for the runtime's arch ---
FROM --platform=$BUILDPLATFORM golang:1.26 AS backend
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY proto ./proto
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" \
    -o /out/gpx_e6data_${TARGETOS:-linux}_${TARGETARCH:-amd64} ./pkg

# --- Stage 3: Grafana with the plugin baked in ---
FROM grafana/grafana:${GRAFANA_VERSION}
ENV GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=e6data-queryengine-datasource \
    GF_DEFAULT_APP_MODE=development
COPY --from=frontend /src/dist /var/lib/grafana/plugins/e6data-queryengine-datasource
COPY --from=backend  /out/    /var/lib/grafana/plugins/e6data-queryengine-datasource/
