# LogStream — Implementation Plan

## Task 1: Project Setup and Module Initialization
**Depends on:** None
**Description:** Initialize the Go module, create the full directory structure, and set up `go.mod` with all required dependencies. Also scaffold empty stub files so subsequent tasks have clear targets.
**Deliverables:**
- `go.mod` (module declaration + all dependencies pinned)
- `go.sum` (generated via `go mod tidy`)
- Directory tree: `cmd/`, `internal/ingest/`, `internal/parser/`, `internal/dsl/`, `internal/detect/`, `internal/store/`, `docs/decisions/`, `.github/workflows/`

---

## Task 2: Parser and SQLite Store
**Depends on:** Task 1
**Description:** Implement the `LogRecord` struct and the three-format normalizer (JSON, logfmt, plaintext) in `internal/parser/parser.go`. Implement the SQLite persistence layer in `internal/store/store.go` — schema creation, insert, and query-by-time-range operations.
**Deliverables:**
- `internal/parser/parser.go`
- `internal/store/store.go`

---

## Task 3: Ingestion and Anomaly Detection
**Depends on:** Task 2
**Description:** Implement the three source readers (file tail, stdin, HTTP poll with configurable interval and backpressure) in `internal/ingest/ingest.go`. Implement the sliding-window anomaly detector (configurable window size and standard-deviation threshold) in `internal/detect/detect.go`.
**Deliverables:**
- `internal/ingest/ingest.go`
- `internal/detect/detect.go`

---

## Task 4: DSL Engine and CLI Commands
**Depends on:** Task 3
**Description:** Implement the structured query DSL (lexer → parser → evaluator supporting filter expressions and `| count by <field>` aggregation) in `internal/dsl/dsl.go`. Wire everything into the three Cobra subcommands (`tail`, `query`, `replay`) and the root command entry point.
**Deliverables:**
- `internal/dsl/dsl.go`
- `cmd/tail.go`
- `cmd/query.go`
- `cmd/replay.go`
- `main.go`

---

## Task 5: Infrastructure, Docs, and CI
**Depends on:** Task 4
**Description:** Write the `Dockerfile` (multi-stage, scratch final image), the GitHub Actions CI workflow (`go vet`, `go test ./...`, build), the three ADR documents, and the `README.md` with usage examples.
**Deliverables:**
- `Dockerfile`
- `.github/workflows/ci.yml`
- `docs/decisions/adr-001-kafka.md`
- `docs/decisions/adr-002-elasticsearch.md`
- `docs/decisions/adr-003-grpc.md`
- `README.md`
