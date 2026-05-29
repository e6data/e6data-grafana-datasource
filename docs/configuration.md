# Configuration guide

Add the **e6data** data source (Connections → Data sources → Add), then configure:

## Connection
| Field | Required | Description |
|-------|----------|-------------|
| Host | ✅ | Engine/planner host, no scheme or port (e.g. `engine.e6data.com`) |
| Port | | Default `443` |
| Cluster name | | e6data cluster name/UUID (sent as the `cluster-name` header) |
| Catalog | | Default catalog for queries |
| Database | | Default schema/database |

## Authentication
| Field | Required | Description |
|-------|----------|-------------|
| Username | ✅ | e6data username (email) |
| Access token | ✅ | Secret; stored encrypted, never sent to the browser |

## TLS / Security
| Field | Default | Description |
|-------|---------|-------------|
| TLS enabled | on | Use TLS to the engine |
| Skip TLS verify | off | Insecure; disables certificate verification |
| CA certificate | | Optional custom CA bundle (PEM) |
| Allow private networks | off | Permit private/loopback hosts for self-hosted clusters (metadata endpoints remain blocked) |

## Performance
| Field | Default | Description |
|-------|---------|-------------|
| Query timeout (s) | 300 | Per-query timeout |
| Max rows | 1,000,000 | Hard cap on rows returned to Grafana |
| Max concurrent queries | 10 | In-flight query limit per datasource (refresh-storm protection) |

Click **Save & test** to verify connectivity (authenticate + health check).

## Provisioning

```yaml
# /etc/grafana/provisioning/datasources/e6data.yaml
apiVersion: 1
datasources:
  - name: e6data
    type: e6data-queryengine-datasource
    jsonData:
      host: engine.e6data.com
      port: 443
      clusterName: <cluster-uuid>
      catalog: hive
      database: public
      username: you@e6data.com
      tlsEnabled: true
    secureJsonData:
      accessToken: ${E6DATA_TOKEN}
```

Use environment-variable interpolation for the token; never commit secrets.
A full mock-backed example lives in [`provisioning/`](../provisioning).
