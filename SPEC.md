# LogStream — Technical Specification

## Tech Stack

- **Language:** Go 1.22
- **CLI framework:** [Cobra](https://github.com/spf13/cobra)
- **Database:** SQLite via `modernc.org/sqlite` (pure Go, zero CGO)
- **Key libraries:**
  - `go-logfmt/logfmt` — logfmt parsing
  - `mattn/go-isatty` — terminal detection for colored output
  - `dustin/go-humanize` — human-readable timestamps and sizes

## Features

1. **Multi-source ingestion** — tail files, read stdin, or poll HTTP endpoints; configurable interval and backpressure
2. **Format normalization** — parse JSON, logfmt, and plaintext into a unified log record struct
3. **Structured query DSL** — filter/aggregate with `level=error AND service~"auth" | count by host`
4. **Anomaly detection** — sliding window (configurable size) computes error rate baseline; flags spikes beyond N standard deviations
5. **Output sinks** — stdout (default), file append, or SQLite store
6. **Replay mode** — re-run a DSL query against historical SQLite data for incident investigation

## File / Folder Structure

```
logstream/
├── main.go                    # Entry point, Cobra root command setup
├── cmd/
│   ├── tail.go                # `logstream tail` — live ingestion from file/stdin/http
│   ├── query.go               # `logstream query` — DSL query against SQLite store
│   └── replay.go              # `logstream replay` — historical replay mode
├── internal/
│   ├── ingest/
│   │   └── ingest.go          # Source readers (file tail, stdin, HTTP poll)
│   ├── parser/
│   │   └── parser.go          # JSON / logfmt / plaintext normalization → LogRecord
│   ├── dsl/
│   │   └── dsl.go             # DSL lexer, parser, and evaluator
│   ├── detect/
│   │   └── detect.go          # Sliding window anomaly detection
│   └── store/
│       └── store.go           # SQLite persistence layer
├── Dockerfile
├── .github/
│   └── workflows/
│       └── ci.yml
├── docs/
│   └── decisions/
│       ├── adr-001-kafka.md
│       ├── adr-002-elasticsearch.md
│       └── adr-003-grpc.md
├── go.mod
├── go.sum
└── README.md
```

**Source file count:** 8 (within Backend 6–10 limit)

## Dependencies

```bash
go get github.com/spf13/cobra
go get modernc.org/sqlite
go get github.com/go-logfmt/logfmt
go get github.com/mattn/go-isatty
go get github.com/dustin/go-humanize
```

## How to Run

```bash
# Build
go build -o logstream .

# Tail a log file and store to SQLite
./logstream tail --file /var/log/app.log --sink sqlite --db ./logs.db

# Tail from stdin
cat app.log | ./logstream tail --sink sqlite --db ./logs.db

# Query stored logs
./logstream query --db ./logs.db "level=error AND service~auth | count by host"

# Replay historical data with anomaly detection
./logstream replay --db ./logs.db --from "2026-02-01T00:00:00Z" --detect

# Run via Docker
docker build -t logstream .
docker run --rm -v $(pwd)/logs:/data logstream tail --file /data/app.log --db /data/logs.db
```

## ADRs (docs/decisions/)

| ADR | Technology | Decision |
|-----|-----------|----------|
| 001 | Kafka | Rejected — requires external broker; incompatible with self-contained CLI goal |
| 002 | Elasticsearch | Rejected — replaced by SQLite for zero-dependency local storage |
| 003 | gRPC | Deferred — structured streaming between agents is out of scope for v1 |
