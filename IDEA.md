# LogStream

A lightweight log aggregation and analysis CLI that collects structured logs from multiple sources, applies real-time filtering, and surfaces anomalies using statistical thresholds.

## Concept

LogStream is a command-line tool for developers and platform engineers who need to aggregate, filter, and analyze logs across distributed services without the overhead of a full observability stack. It reads from files, stdin, or HTTP endpoints, normalizes log formats (JSON, logfmt, plaintext), and provides real-time pattern detection and alerting.

## Why This Fits the Role

Demonstrates systems-level thinking, CLI design, data pipeline construction, and practical DevOps tooling — core competencies for backend and platform engineering roles.

## Key Features

1. **Multi-source ingestion** — tail files, consume stdin, or poll HTTP log endpoints with configurable intervals and backpressure handling
2. **Real-time anomaly detection** — sliding window rate analysis flags log level spikes (e.g., error rate exceeds 3σ baseline) with configurable sensitivity
3. **Structured query language** — filter and transform log streams using a simple DSL (`level=error AND service~"auth" | count by host`)
4. **Output sinks** — write filtered results to stdout, file, or a local SQLite store for historical querying
5. **Replay mode** — load historical logs from SQLite and re-run queries against past data for incident investigation

## Keyword Coverage Report

### Tier 1 — Core Architecture
- **Go** — primary implementation language; suits CLI tooling and concurrent I/O
- **SQLite** — embedded store for log persistence and historical replay; no external dependency
- **CLI (cobra/flag)** — command-line interface is the product surface

### Tier 2 — Surface Integration
- **Docker** — `Dockerfile` for containerized deployment alongside log-producing services
- **GitHub Actions** — `.github/workflows/ci.yml` for build, lint, and test
- **JSON/logfmt** — first-class input format support baked into the parser

### Tier 3 — Documentation Only (ADRs)
- **Kafka** — considered for log transport; rejected because it requires an external broker, adding ops overhead for a self-contained CLI tool
- **Elasticsearch** — considered as a storage backend; rejected in favor of SQLite to keep zero-dependency local usage
- **gRPC** — considered for structured log streaming between agents; deferred as out of scope for v1

### Not Covered
- Frontend/UI — not applicable; this is a backend/platform tool
- Cloud provider SDKs — out of scope; tool is cloud-agnostic by design
