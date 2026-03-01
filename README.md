# LogStream

LogStream is a zero-dependency CLI tool for tailing, storing, querying, and replaying log streams.
It supports file tails, stdin, and HTTP polling as sources, with SQLite storage and a built-in
anomaly detection engine. No broker, no cluster — just a single binary.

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
