# Task 5: Infrastructure, Docs, and CI

## System Overview

This task produces all non-Go artifacts: a multi-stage Dockerfile for containerized deployment, a GitHub Actions CI workflow for automated build/lint/test, three Architecture Decision Records documenting rejected technology choices, and the README with complete usage examples. These files depend on the finalized source layout from prior tasks but contain no Go code themselves.

## Files to Implement

### Dockerfile

**Responsibilities:**
- Stage 1 (`builder`): Use `golang:1.22-alpine` base, copy source, run `go mod download` then `go build -o /logstream .`
- Stage 2 (`final`): Use `alpine:3.19` (not `scratch`, to allow shell access and CA certs for HTTPS polling)
- Copy `/logstream` binary from builder stage
- Set `ENTRYPOINT ["/logstream"]`
- Include `LABEL` with version and description
- Cross-platform: must build on Linux x86_64, Linux ARM64, macOS ARM64 (Apple Silicon), macOS Intel

**Public Interface:**
```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /logstream .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /logstream /logstream
ENTRYPOINT ["/logstream"]
```

**Dependencies:**
- Requires `go.mod`, `go.sum`, and all Go source files from tasks 1–4

---

### .github/workflows/ci.yml

**Responsibilities:**
- Trigger on `push` and `pull_request` to `main` and `master`
- Job `build-and-test` runs on `ubuntu-latest`
- Steps: checkout → set up Go 1.22 → cache Go module cache → `go vet ./...` → `go test ./... -race -count=1` → `go build ./...`
- Use `actions/cache` to cache `~/go/pkg/mod`

**Public Interface:**
```yaml
name: CI
on:
  push:
    branches: [main, master]
  pull_request:
    branches: [main, master]
jobs:
  build-and-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
          cache: true
      - run: go vet ./...
      - run: go test ./... -race -count=1
      - run: go build ./...
```

**Dependencies:**
- Valid `go.mod` and passing tests from tasks 1–4

---

### docs/decisions/adr-001-kafka.md

**Responsibilities:**
- Document the decision to reject Apache Kafka as a log transport
- Follow ADR format: Title, Status, Context, Decision, Consequences

**Content:**
- Context: LogStream needed a log transport mechanism between sources and sinks
- Decision: Rejected — Kafka requires a running broker (ZooKeeper or KRaft), making it incompatible with LogStream's self-contained, zero-dependency CLI design
- Consequences: Simpler deployment, no external process management; trades off horizontal scalability and replay guarantees at high throughput

---

### docs/decisions/adr-002-elasticsearch.md

**Responsibilities:**
- Document the decision to reject Elasticsearch as a storage backend
- Follow ADR format

**Content:**
- Context: Needed a query-capable log storage backend
- Decision: Rejected — Elasticsearch requires a running cluster (JVM, significant RAM), incompatible with embedded/local-first design goal
- Consequences: SQLite provides full-text-searchable, zero-dependency local storage; trades off distributed search and horizontal scale

---

### docs/decisions/adr-003-grpc.md

**Responsibilities:**
- Document the decision to defer gRPC as a streaming protocol
- Follow ADR format

**Content:**
- Context: Structured streaming between log agents could benefit from gRPC
- Decision: Deferred to v2 — adds protobuf schema maintenance and bidirectional streaming complexity out of scope for v1 CLI-focused tooling
- Consequences: HTTP polling covers v1 remote source use case; gRPC streaming can be added as a named source type in a future release

---

### README.md

**Responsibilities:**
- Project overview (2–3 sentences)
- Prerequisites section (Go 1.22, Docker optional)
- Installation: `go build -o logstream .`
- Usage examples for all three CLI commands with real flag usage
- DSL syntax reference table
- Docker usage example
- Link to `docs/decisions/` for ADRs

**Example Usage section must include:**
```bash
# Tail a file and store to SQLite
./logstream tail --file /var/log/app.log --sink sqlite --db ./logs.db

# Tail stdin
cat app.log | ./logstream tail --sink sqlite --db ./logs.db

# Tail with anomaly detection
./logstream tail --file app.log --sink stdout --detect --threshold 2.5 --window 100

# Query stored logs with DSL
./logstream query --db ./logs.db "level=error AND service~auth | count by host"

# Replay with anomaly detection
./logstream replay --db ./logs.db --from "2026-02-01T00:00:00Z" --to "2026-02-02T00:00:00Z" --detect

# Docker
docker build -t logstream .
docker run --rm -v $(pwd)/logs:/data logstream tail --file /data/app.log --db /data/logs.db
```

## Dependency Contracts (Read-Only)

### From task-4: CLI flags and commands

```
logstream tail
  --file string       path to log file to tail
  --url string        HTTP endpoint to poll
  --sink string       output sink: stdout|file|sqlite (default "stdout")
  --db string         SQLite database path (required for sqlite sink)
  --out string        output file path (required for file sink)
  --detect            enable anomaly detection
  --threshold float   stddev threshold for anomaly (default 3.0)
  --window int        sliding window size (default 100)

logstream query
  --db string         SQLite database path
  --from string       start time RFC3339
  --to string         end time RFC3339
  [query string]      DSL filter expression

logstream replay
  --db string         SQLite database path
  --from string       start time RFC3339
  --to string         end time RFC3339
  --detect            enable anomaly detection
  --threshold float   stddev threshold (default 3.0)
  --window int        sliding window size (default 100)
```

## Test Expectations

### Infrastructure Tests

These files contain no Go logic; tests for this task focus on structural validation:

- [ ] `test_dockerfile_exists`: `Dockerfile` exists at project root
- [ ] `test_dockerfile_has_two_stages`: `Dockerfile` contains both `FROM golang:1.22` and `FROM alpine`
- [ ] `test_dockerfile_cgo_disabled`: `Dockerfile` build stage sets `CGO_ENABLED=0`
- [ ] `test_ci_yml_exists`: `.github/workflows/ci.yml` exists
- [ ] `test_ci_yml_runs_tests`: `ci.yml` content contains `go test`
- [ ] `test_ci_yml_runs_vet`: `ci.yml` content contains `go vet`
- [ ] `test_adr_files_exist`: All three ADR files exist under `docs/decisions/`
- [ ] `test_readme_exists`: `README.md` exists at project root
- [ ] `test_readme_has_usage`: `README.md` contains the string `logstream tail`

### Test Data Requirements
- Tests are file-existence and content-string checks; no fixtures needed

### Mocking Requirements
- No mocks needed; tests read files from disk
