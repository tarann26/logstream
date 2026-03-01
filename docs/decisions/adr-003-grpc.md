# ADR-003: Defer gRPC as Streaming Protocol

## Status

Deferred (v2)

## Context

Structured log streaming between distributed log agents could benefit from gRPC, which provides
bidirectional streaming, strong typing via Protocol Buffers, and efficient binary serialization.
gRPC was evaluated as the transport protocol for remote log sources.

## Decision

Deferred to v2. Adopting gRPC in v1 would require: (1) maintaining `.proto` schema files and a
protobuf compilation step in CI; (2) implementing bidirectional streaming lifecycle management;
(3) adding TLS certificate handling for mutual auth. This complexity is out of scope for a
v1 CLI-focused tool where remote sources are an edge case.

## Consequences

- **Positive:** v1 stays simple — HTTP polling covers the remote source use case without
  schema files, code generation, or streaming lifecycle management.
- **Positive:** No protobuf compiler (`protoc`) required in the build toolchain.
- **Positive:** Faster v1 delivery; gRPC complexity deferred until the feature is validated.
- **Negative:** HTTP polling introduces latency (poll interval) compared to gRPC push streams.
- **Negative:** No bidirectional flow control or backpressure in v1.
- **Future path:** gRPC streaming can be added as a named source type (e.g., `--url grpc://...`)
  in a future release once the HTTP polling interface is proven and `.proto` schema governance is
  established.
