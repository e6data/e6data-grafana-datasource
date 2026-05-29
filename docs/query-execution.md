# Query execution design

## Lifecycle

```
authenticate ─► prepareStatementV2 ─► executeStatementV2 ─► getResultMetadata
                  └─ {queryId, engineIP}                         └─ schema blob
                                                          ▼
                                    loop getNextResultBatch ─► Thrift Chunk ─► rows
                                                          ▼
                                       clearOrCancelQuery (on Close)
```

`Execute` returns a streaming `Rows` iterator. Batches are fetched and decoded
lazily, so memory is bounded by one chunk plus the frame under construction,
capped by `MaxRows` and `MaxBatchBytes`.

## Cancellation

Each active query's `engineIP` is tracked by `queryId`. The frontend can POST to
the `cancel` resource endpoint; the backend issues `cancelQuery{engineIP,
sessionId, queryId}`. Query context timeouts (`queryTimeoutSeconds`) also abort
in-flight work, and `Rows.Close` issues `clearOrCancelQuery` to release engine
resources.

## Result decoding (`pkg/e6/grpc/decode.go`)

Result metadata is a Java `DataOutputStream` blob (`long` rowcount, `int` field
count, then per field: UTF name, type, zone, format). Row data arrives as Thrift
columnar `Chunk`s (one `Vector` per column with a null bitmap).

Type handling:

| e6data type | Wire | Grafana field | Notes |
|-------------|------|---------------|-------|
| BOOLEAN | bool | nullable bool | |
| INTEGER | int32 | nullable int32 | |
| LONG/BIGINT | int64 | nullable int64 | |
| FLOAT/DOUBLE | float64 | nullable float64 | |
| DECIMAL128 | 16-byte two's-complement + scale | nullable float64 | Precision beyond float64 is lost; preserve as string if exactness is required (planned option). |
| DATE/DATETIME/TIMESTAMP/TIMESTAMP_TZ | int64 epoch **microseconds** | nullable time | Timezone from per-vector/per-row offset; default UTC. |
| STRING/VARCHAR/CHAR/BINARY/ARRAY/MAP/STRUCT/INT96 | string | nullable string | Complex types rendered as strings. |

NULLs use the per-vector `nullSet` bitmap; constant vectors broadcast a single
value across all rows.

## Formats

- `table` — wide frame, one field per column.
- `time_series` — same frame; Grafana renders as a graph when a time field is
  present.
- `logs` — frame tagged `PreferredVisualization = logs`.

## Macros

Expanded server-side against the panel time range:
`$__timeFilter(col)`, `$__unixEpochFilter(col)`, `$__timeFrom`, `$__timeTo`,
`$__timeFromMillis`, `$__timeToMillis`, `$__unixEpochFrom`, `$__unixEpochTo`,
`$__intervalMs`.
