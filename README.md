# LogStream

A lightweight, zero-dependency CLI for real-time log aggregation, filtering, and anomaly detection across distributed services. LogStream reads from files, stdin, or HTTP endpoints, normalizes multiple log formats, and surfaces patterns using statistical analysis—without the complexity of a full observability stack.

## The Problem It Solves

In distributed systems, logs are scattered across services. Centralized logging requires infrastructure (Elasticsearch, Datadog, Splunk), which adds cost and operational complexity. LogStream bridges this gap: it runs as a lightweight CLI that developers and platform engineers can deploy to aggregate logs locally, detect anomalies in real time, and replay historical incidents without external dependencies.

## Why It's Interesting

- **Systems-level design**: Demonstrates concurrent I/O (file tailing, HTTP polling, database writes)
- **Real-time signal processing**: Sliding window statistics for anomaly detection at scale
- **DSL implementation**: Custom query language with lexer, parser, and evaluator
- **Zero-dependency philosophy**: Pure Go with SQLite (via modernc.org/sqlite) — no CGO, no brokers, no cloud SDKs
- **CLI tooling**: Production-grade command structure and error handling

## Tech Stack

| Component | Choice | Why |
|-----------|--------|-----|
| **Language** | Go 1.22 | Concurrency primitives (goroutines), fast compilation, distributable binaries, standard library strengths (JSON parsing, net/http) |
| **Database** | SQLite (modernc.org/sqlite) | Embedded, zero configuration, ACID transactions, pure Go (no CGO), perfect for local log storage and replay queries |
| **CLI Framework** | Cobra | Structured command hierarchy, auto-generated help, flag parsing, shell completion |
| **Containerization** | Docker | Multi-stage builds minimize binary size, enables deployment alongside log-producing services |
| **CI/CD** | GitHub Actions | Native integration, build verification on push, test coverage reporting |

## Prerequisites

- Go 1.22 or later
- Docker (optional, for containerized usage)

## Installation

```bash
git clone https://github.com/logstream/logstream
cd logstream
go build -o logstream .
```

## Usage

### Tail a file and store to SQLite

```bash
./logstream tail --file /var/log/app.log --sink sqlite --db ./logs.db
```

### Tail stdin

```bash
cat app.log | ./logstream tail --sink sqlite --db ./logs.db
```

### Tail with anomaly detection

```bash
./logstream tail --file app.log --sink stdout --detect --threshold 2.5 --window 100
```

### Query stored logs with DSL

```bash
./logstream query --db ./logs.db "level=error AND service~auth | count by host"
```

### Replay with anomaly detection

```bash
./logstream replay --db ./logs.db --from "2026-02-01T00:00:00Z" --to "2026-02-02T00:00:00Z" --detect
```

### Docker

```bash
docker build -t logstream .
docker run --rm -v $(pwd)/logs:/data logstream tail --file /data/app.log --db /data/logs.db
```

## CLI Reference

### `logstream tail`

| Flag | Description | Default |
|------|-------------|---------|
| `--file string` | Path to log file to tail | — |
| `--url string` | HTTP endpoint to poll | — |
| `--sink string` | Output sink: `stdout`, `file`, `sqlite` | `stdout` |
| `--db string` | SQLite database path (required for sqlite sink) | — |
| `--out string` | Output file path (required for file sink) | — |
| `--detect` | Enable anomaly detection | false |
| `--threshold float` | Stddev threshold for anomaly | 3.0 |
| `--window int` | Sliding window size | 100 |

### `logstream query`

| Flag | Description |
|------|-------------|
| `--db string` | SQLite database path |
| `--from string` | Start time (RFC3339) |
| `--to string` | End time (RFC3339) |
| `[query string]` | DSL filter expression |

### `logstream replay`

| Flag | Description | Default |
|------|-------------|---------|
| `--db string` | SQLite database path | — |
| `--from string` | Start time (RFC3339) | — |
| `--to string` | End time (RFC3339) | — |
| `--detect` | Enable anomaly detection | false |
| `--threshold float` | Stddev threshold | 3.0 |
| `--window int` | Sliding window size | 100 |

## DSL Syntax Reference

| Syntax | Description | Example |
|--------|-------------|---------|
| `field=value` | Exact match | `level=error` |
| `field~value` | Substring match | `service~auth` |
| `field!=value` | Not equal | `level!=debug` |
| `AND` | Logical AND | `level=error AND host=web-1` |
| `OR` | Logical OR | `level=error OR level=warn` |
| `\| count by field` | Aggregate count grouped by field | `\| count by host` |
| `\| limit N` | Limit result rows | `\| limit 50` |

## Architecture Decisions

See [`docs/decisions/`](docs/decisions/) for Architecture Decision Records:

- [ADR-001: Reject Kafka as log transport](docs/decisions/adr-001-kafka.md)
- [ADR-002: Reject Elasticsearch as storage backend](docs/decisions/adr-002-elasticsearch.md)
- [ADR-003: Defer gRPC as streaming protocol](docs/decisions/adr-003-grpc.md)

## Project Structure

```
logstream/
├── main.go                      # Entry point, root Cobra command
├── cmd/
│   ├── tail.go                  # `logstream tail` command for live ingestion
│   ├── query.go                 # `logstream query` command for SQLite lookups
│   └── replay.go                # `logstream replay` command for historical analysis
├── internal/
│   ├── ingest/
│   │   └── ingest.go            # Source readers: file tailing, stdin, HTTP polling
│   ├── parser/
│   │   ├── parser.go            # Multi-format parser (JSON, logfmt, plaintext)
│   │   └── types.go             # LogRecord struct definition
│   ├── dsl/
│   │   └── dsl.go               # DSL lexer, parser, evaluator; filtering & aggregation
│   ├── detect/
│   │   └── detect.go            # Sliding window anomaly detection engine
│   └── store/
│       └── store.go             # SQLite persistence and query layer
├── tests/
│   └── unit/                    # Comprehensive unit tests (30+ test cases)
├── docs/
│   └── decisions/               # Architecture Decision Records
├── Dockerfile                   # Multi-stage build, CGO disabled
├── .github/
│   └── workflows/
│       └── ci.yml               # GitHub Actions: build, lint, test on push
├── go.mod                       # Go module definition with dependencies
└── README.md                    # This file
```

**Key Abstractions:**
- **LogRecord**: Unified struct for all log formats (level, timestamp, message, service, host, extra fields)
- **Parser**: Format-agnostic normalization (JSON, logfmt, plaintext all → LogRecord)
- **DSL Evaluator**: Executes filter expressions and aggregations on record streams
- **Detector**: Maintains rolling statistics; flags anomalies when error rate exceeds threshold
- **Store**: SQLite wrapper for persistence, time-range queries, bulk replay

## Troubleshooting

### 1. Dependency Version Conflicts

**Issue**: `go build` fails with "cannot find module" or version mismatch errors

**Solutions**:
```bash
# Clear Go cache and re-download dependencies
go clean -modcache
go mod tidy
go mod download

# If working behind a proxy, explicitly set GOPROXY
export GOPROXY=https://proxy.golang.org,direct
go mod tidy
```

**Common conflict**: `modernc.org/sqlite` requires Go 1.18+. Ensure `go version` reports 1.22 or later.

---

### 2. Environment Variable Misconfiguration

**Issue**: SQLite database not created or written; missing file errors

**Problem**: Forgetting to provide required flags. Example:
```bash
# ❌ Wrong: no --db flag for sqlite sink
./logstream tail --file app.log --sink sqlite

# ✅ Correct: provide database path
./logstream tail --file app.log --sink sqlite --db ./logs.db
```

**Solutions**:
- Always specify `--db <path>` when using `--sink sqlite`
- For file sink, specify `--out <path>`
- Use absolute paths to avoid path resolution issues:
  ```bash
  ./logstream tail --file $(pwd)/app.log --db $(pwd)/logs.db
  ```

---

### 3. Platform-Specific Issues

#### macOS

**Issue**: `Permission denied` when executing binary
```bash
chmod +x ./logstream
```

**Issue**: File tailing on macOS sometimes misses initial lines
```bash
# Workaround: start tailing from a known position
tail -f app.log | ./logstream tail --sink stdout
```

#### Linux

**Issue**: Binary compiled on macOS doesn't run on Linux
```bash
# Rebuild on target platform
GOOS=linux GOARCH=amd64 go build -o logstream .
```

**Issue**: File watching may hit inode limits with many files
```bash
# Increase inode watch limit
echo "fs.inotify.max_user_watches=524288" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

#### Windows

**Issue**: `logstream` command not found in PowerShell
```powershell
# Use ./ prefix
.\logstream.exe tail --file C:\logs\app.log --db logs.db

# Or add to PATH
$env:PATH += ";$pwd"
```

**Issue**: File paths with spaces or backslashes in DSL queries
```bash
# ✓ Use forward slashes or double backslashes in quoted paths
logstream query --db logs.db "service~\"my-service\" | count by host"
```

---

### 4. Database / SQLite Connection Problems

**Issue**: `database is locked` error

**Cause**: Multiple `logstream` processes writing to the same database simultaneously.

**Solutions**:
```bash
# 1. Ensure only one tail/replay process is running at a time
pgrep -f logstream  # List running logstream processes

# 2. Check for orphaned database locks
rm -f logs.db-wal logs.db-shm  # Delete WAL files (if safe)

# 3. Use a fresh database for each process
./logstream tail --file app1.log --db logs1.db &
./logstream tail --file app2.log --db logs2.db &
```

**Issue**: `cannot open database file`

**Solutions**:
```bash
# 1. Ensure directory exists
mkdir -p ./data
./logstream tail --file app.log --db ./data/logs.db

# 2. Check file permissions
ls -l logs.db
chmod 644 logs.db  # Ensure readable/writable

# 3. Verify disk space
df -h .
```

---

### 5. Port Conflicts (HTTP Polling)

**Issue**: HTTP polling endpoint is unreachable or times out

**Solutions**:
```bash
# 1. Verify endpoint is running
curl -s http://localhost:8080/logs | head

# 2. Check port is not blocked by firewall
lsof -i :8080  # macOS/Linux
netstat -ano | findstr :8080  # Windows

# 3. Increase timeout for slow endpoints (not yet built into v1 — use DSL filtering instead)
# For now, pre-filter logs before piping to logstream
curl -s http://localhost:8080/logs?level=error | ./logstream tail --sink sqlite --db logs.db
```

---

### 6. Common Error Messages and Solutions

| Error | Cause | Fix |
|-------|-------|-----|
| `flag provided but not defined: -db` | Typo in flag name | Use `--db`, not `-db` (unless it's a short flag like `-h`) |
| `open app.log: no such file or directory` | File path doesn't exist or is relative | Use absolute path: `$(pwd)/app.log` |
| `DSL parse error: expected operator, got EOF` | Incomplete query syntax | Check query structure: `level=error AND service~"auth"` |
| `no records match query` | Filter is too restrictive | Run query without filters first: `logstream query --db logs.db ""` |
| `out of memory` | Dataset too large for aggregation | Use `--limit N` in DSL or time-bound queries with `--from` and `--to` |
| `anomaly detection disabled` | Forgot `--detect` flag | Add `--detect` to tail/replay commands |

---

### 7. Performance and Optimization

**Issue**: Slow queries on large SQLite databases

**Solutions**:
```bash
# 1. Use time ranges to reduce dataset
./logstream query --db logs.db --from "2026-03-01T00:00:00Z" --to "2026-03-02T00:00:00Z" "level=error"

# 2. Limit result set
./logstream query --db logs.db "level=error | limit 1000"

# 3. Aggregate to reduce output
./logstream query --db logs.db "level=error | count by service"  # Groups results

# 4. Create a fresh database for older logs (archive strategy)
./logstream tail --file archive.log --db archive.db --from "2026-01-01T00:00:00Z" --to "2026-02-28T23:59:59Z"
```

**Issue**: Anomaly detection is too sensitive or not sensitive enough

**Solutions**:
```bash
# Adjust threshold (default 3.0 = 3 standard deviations)
./logstream tail --file app.log --detect --threshold 2.5 --window 100  # More sensitive
./logstream tail --file app.log --detect --threshold 4.0 --window 100  # Less sensitive

# Increase window size for stabler baseline
./logstream tail --file app.log --detect --window 500  # Larger window = slower detection but less noise
```

---

### Need Help?

- Review the [Architecture Decisions](docs/decisions/) for design rationale
- Check the [CLI Reference](#cli-reference) for flag details
- Run `./logstream --help` or `./logstream <command> --help` for built-in documentation
