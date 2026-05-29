# Authentication design

## Current: access-token authentication

e6data authenticates with a **username + access token**. The plugin sends these
via the `authenticate` RPC, which returns a **session id** that is cached
per-connection and reused for all subsequent RPCs (the token is not resent).

- Username is non-secret (`jsonData.username`).
- Access token is a secret (`secureJsonData.accessToken`), decrypted only in the
  backend.
- Routing metadata headers accompany every call: `cluster-name`, `plannerip`
  (engine IP from `prepareStatement`, for sticky routing), and `strategy`
  (blue/green; the client probes the other side on a mismatch).
- The session manager (`pkg/e6/grpc/session.go`) re-authenticates automatically
  on auth errors.

## Credential rotation

Tokens are updated by editing the datasource and re-saving. On save Grafana
re-creates the plugin instance (the old gRPC connection is disposed via
`Datasource.Dispose`), so the new token takes effect immediately with no stale
sessions.

## Future extension points

The `E6Client` interface and `Config` struct are the seam for additional auth
methods. None change the query/frontend layers:

| Method | Approach |
|--------|----------|
| OAuth2 / SSO | Add a token source that fetches/refreshes a bearer credential and injects it as gRPC metadata or as the `password` field; store client id/secret in `secureJsonData`. |
| Service accounts | Map a service-account key to the username/token pair; rotate via the same save flow. |
| API keys | Treat as an alternate secret field; validate and forward like the access token. |
| JWT | Accept a signed assertion, exchange it for a session, refresh before expiry. |

These are designed-for but not implemented; see [roadmap.md](roadmap.md).
