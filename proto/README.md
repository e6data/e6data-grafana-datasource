# `proto/` — vendored e6data wire contract

This directory is the **source of truth** for the e6data engine client contract,
vendored from the e6data engine API (mirrored in the public
`e6data/e6data-python-connector`):

- `e6x_engine.proto` — proto3 definition of `service QueryEngineService` (unary RPCs).
- `e6x_vector.thrift` — Thrift columnar result format (`Chunk`/`Vector`) carried in
  `GetNextResultBatchResponse.resultBatch` and `GetResultMetadataResponse.resultMetaData`.

## Regenerating Go code

```bash
mage proto:gen
```

This runs `protoc` (+ `protoc-gen-go`, `protoc-gen-go-grpc`) on the proto, writing
into `pkg/protocol/engine`. **Do not hand-edit the generated output.**

`pkg/protocol/vector` is NOT generated: it is a hand-maintained Thrift binary
codec (`DecodeChunk`/`EncodeChunk`) over the Apache Thrift Go runtime, kept so the
columnar decoder can use clean Go field names. Update it by hand when
`e6x_vector.thrift` changes and keep its round-trip test green.

## Contract pin

The vendored contract is pinned to a specific upstream commit. The directory is a
[buf](https://buf.build) module (`buf.yaml`) so the schema can be linted and
checked for breaking changes (`buf lint`, `buf breaking --against '.git#branch=main'`).

| Field | Value |
|-------|-------|
| Upstream source | `e6data/e6data-python-connector` |
| Pinned commit | `86f94a9c3bbd2de99356a39d59cab022125c21fc` |
| Pinned date | 2026-05-04 |
| Vendored on | 2026-05-29 |
| Local edit | added `option go_package` (required for Go codegen) |

## Updating the contract

1. Bump `e6x_engine.proto` / `e6x_vector.thrift` from the upstream commit and
   update the **Pinned commit** above.
2. `buf lint` and `buf breaking` (CI gate) to catch incompatible changes.
3. `mage proto:gen` (or `buf generate`) to regenerate `pkg/protocol/engine`, and
   hand-update `pkg/protocol/vector` if the Thrift schema changed.
4. Commit the regenerated code + the codec changes in the same PR.

Long-term: promote this to a versioned, first-party `e6-engine-api` module owned
by the engine team (see docs/adr/0001).
