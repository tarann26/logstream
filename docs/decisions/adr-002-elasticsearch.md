# ADR-002: Reject Elasticsearch as Storage Backend

## Status

Rejected

## Context

LogStream needed a query-capable storage backend for persisted log entries. Elasticsearch is a
common choice for log storage because it provides full-text search, rich query DSL, and horizontal
scaling. It was evaluated as a storage backend for `logstream query` and `logstream replay`.

## Decision

Rejected. Elasticsearch requires a running cluster backed by the JVM and significant RAM (typically
1–4 GB minimum). This is incompatible with LogStream's embedded, local-first design goal. Users
running LogStream on a laptop, in a container, or in a resource-constrained CI environment should
not need to stand up a JVM process.

## Consequences

- **Positive:** SQLite provides full-text-searchable, zero-dependency local storage via the FTS5
  extension, satisfying the v1 query requirements.
- **Positive:** A single `.db` file is portable and easily inspected with standard tooling.
- **Positive:** No cluster provisioning, index mapping, or retention policy management required.
- **Negative:** Trades off distributed search across multiple nodes.
- **Negative:** Does not scale horizontally for very high-volume log streams (>100M entries).
- **Alternative:** SQLite with FTS5 via `modernc.org/sqlite` (no CGO required) handles all v1
  query, filter, and aggregation use cases.
