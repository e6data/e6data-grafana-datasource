# mock e6data engine

A minimal gRPC server implementing `QueryEngineService` with canned data. It
serves two purposes:

1. **End-to-end testing** — `docker-compose.yaml` runs it alongside Grafana so
   the plugin can be exercised without a live e6data cluster.
2. **Reviewer access** — satisfies the Grafana catalog requirement that the
   plugin's technology be available for testing.

## Build & run

```bash
go run ./tests/mocke6 -addr :50051
```

It speaks the real wire protocol using the generated gRPC code
(`pkg/protocol/engine`) and the hand-written Thrift codec (`pkg/protocol/vector`),
and builds as part of the normal module (no build tag).

## What it returns

| RPC | Behavior |
|-----|----------|
| authenticate | returns a fixed session id |
| prepareStatementV2 / executeStatementV2 | returns a fixed query id |
| getResultMetadata | schema `(id LONG, name STRING)` |
| getNextResultBatch | one chunk of 2 rows, then EOF |
| getCataloges / getSchemaNamesV2 / getTablesV2 / getColumnsV2 | canned metadata |
| dryRunV2 | always valid |
| cancelQuery / clearOrCancelQuery / healthCheck | succeed |
