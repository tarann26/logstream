# ADR-001: Reject Apache Kafka as Log Transport

## Status

Rejected

## Context

LogStream needed a log transport mechanism to move log events from sources (file tails, HTTP
endpoints, stdin) to sinks (stdout, file, SQLite). Apache Kafka is a widely-used distributed
streaming platform that could serve this role.

## Decision

Rejected. Apache Kafka requires a running broker process (ZooKeeper in older versions, KRaft in
newer versions), which is fundamentally incompatible with LogStream's design goal of being a
self-contained, zero-external-dependency CLI tool. A user should be able to install and run
LogStream without standing up any additional infrastructure.

## Consequences

- **Positive:** Simpler deployment — no broker to install, configure, or manage.
- **Positive:** No external process management or health checking required.
- **Positive:** Works in air-gapped or restricted environments without broker connectivity.
- **Negative:** Trades off horizontal scalability that Kafka's partition model provides.
- **Negative:** No built-in message replay guarantees at high throughput (>millions of events/sec).
- **Alternative:** LogStream uses direct in-process channels for source-to-sink transport, keeping
  all log movement within the single binary.
