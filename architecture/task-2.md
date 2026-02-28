# Task 2: Parser and SQLite Store

## System Overview

This task implements two core internal packages: the multi-format log parser and the SQLite persistence layer. The parser normalizes raw log lines from JSON, logfmt, and plaintext formats into the canonical `LogRecord` struct. The store layer handles schema creation, record insertion, and time-range queries against a local SQLite database. These two packages are consumed by the ingestion pipeline and CLI query commands.

## Files to Implement

### internal/parser/parser.go

**Responsibilities:**
- Detect log format (JSON, logfmt, plaintext) from raw input string
- Parse JSON log lines into `LogRecord` (handles `level`/`lvl`/`severity` key variants)
- Parse logfmt lines into `LogRecord` using `go-logfmt/logfmt`
- Parse plaintext lines into `LogRecord` with heuristic level detection
- Normalize `level` strings to `LogLevel` constants (case-insensitive)
- Extract `timestamp` from multiple field names (`time`, `ts`, `timestamp`, `@timestamp`)
- Fall back to `time.Now()` when no parseable timestamp is found

**Public Interface:**
```go
package parser

// Parse takes a raw log line and returns a normalized LogRecord.
// It auto-detects the format (JSON, logfmt, plaintext).
func Parse(raw string) (LogRecord, error)

// ParseJSON parses a JSON-encoded log line.
func ParseJSON(raw string) (LogRecord, error)

// ParseLogfmt parses a logfmt-encoded log line.
func ParseLogfmt(raw string) (LogRecord, error)

// ParsePlaintext wraps a raw plaintext line in a LogRecord with heuristic level detection.
func ParsePlaintext(raw string) LogRecord

// NormalizeLevel converts a raw level string to a LogLevel constant.
func NormalizeLevel(raw string) LogLevel
```

**Dependencies:**
- `internal/parser` (types.go — `LogRecord`, `LogLevel` constants) — defined in task-1
- `github.com/go-logfmt/logfmt`

**Example Usage:**
```go
record, err := parser.Parse(`{"level":"error","msg":"connection refused","service":"auth","ts":1709123456}`)
// record.Level == parser.LevelError
// record.Message == "connection refused"
// record.Service == "auth"

record2, err := parser.Parse(`level=warn msg="high latency" service=api`)
// record2.Level == parser.LevelWarn

record3, err := parser.Parse(`ERROR: disk full on /dev/sda1`)
// record3.Level == parser.LevelError
```

---

### internal/store/store.go

**Responsibilities:**
- Open (or create) a SQLite database file
- Create the `logs` table on first open if it doesn't exist
- Insert a single `LogRecord` into the database
- Query records by time range (start/end `time.Time`)
- Close the database connection

**Public Interface:**
```go
package store

import (
    "time"
    "logstream/internal/parser"
)

type Store struct { /* unexported fields */ }

// Open opens (or creates) the SQLite database at the given path and
// ensures the schema is initialized. Returns error on failure.
func Open(path string) (*Store, error)

// Close closes the underlying database connection.
func (s *Store) Close() error

// Insert persists a single LogRecord to the database.
func (s *Store) Insert(record parser.LogRecord) error

// QueryRange returns all LogRecords with Timestamp in [from, to].
// Returns empty slice (not nil) when no records match.
func (s *Store) QueryRange(from, to time.Time) ([]parser.LogRecord, error)
```

**Schema:**
```sql
CREATE TABLE IF NOT EXISTS logs (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp INTEGER NOT NULL,  -- Unix nanoseconds
    level     TEXT    NOT NULL,
    message   TEXT    NOT NULL,
    service   TEXT,
    host      TEXT,
    fields    TEXT,              -- JSON-encoded map[string]string
    raw       TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_logs_timestamp ON logs(timestamp);
```

**Dependencies:**
- `internal/parser` (types.go — `LogRecord`, `LogLevel`) — defined in task-1
- `modernc.org/sqlite`

**Example Usage:**
```go
s, err := store.Open("./logs.db")
if err != nil { log.Fatal(err) }
defer s.Close()

record := parser.LogRecord{Timestamp: time.Now(), Level: parser.LevelError, Message: "fail", Raw: "raw"}
s.Insert(record)

from := time.Now().Add(-1 * time.Hour)
records, err := s.QueryRange(from, time.Now())
// len(records) >= 1
```

## Dependency Contracts (Read-Only)

### From task-1: internal/parser/types.go

```go
type LogLevel string

const (
    LevelDebug   LogLevel = "DEBUG"
    LevelInfo    LogLevel = "INFO"
    LevelWarn    LogLevel = "WARN"
    LevelError   LogLevel = "ERROR"
    LevelUnknown LogLevel = "UNKNOWN"
)

type LogRecord struct {
    Timestamp time.Time
    Level     LogLevel
    Message   string
    Service   string
    Host      string
    Fields    map[string]string
    Raw       string
}
```

## Test Expectations

### Unit Tests — parser

- [ ] `test_parse_json_full`: Given `{"level":"error","msg":"db down","service":"api","host":"h1","ts":1709000000}`, returns `LogRecord{Level: LevelError, Message: "db down", Service: "api", Host: "h1"}`
- [ ] `test_parse_json_level_variants`: Keys `lvl`, `level`, `severity` are all recognized as the level field
- [ ] `test_parse_json_timestamp_variants`: Keys `ts`, `time`, `timestamp`, `@timestamp` are all parsed as Timestamp
- [ ] `test_parse_json_fallback_timestamp`: JSON with no timestamp field returns record with Timestamp close to `time.Now()`
- [ ] `test_parse_logfmt_basic`: Given `level=warn msg="slow query" service=db`, returns `LogRecord{Level: LevelWarn, Message: "slow query", Service: "db"}`
- [ ] `test_parse_plaintext_error`: Given `ERROR: disk full`, returns `LogRecord{Level: LevelError, Message: "ERROR: disk full"}`
- [ ] `test_parse_plaintext_info`: Given `INFO starting server`, returns `LogRecord{Level: LevelInfo}`
- [ ] `test_parse_plaintext_unknown`: Given `some random text`, returns `LogRecord{Level: LevelUnknown}`
- [ ] `test_parse_auto_detect_json`: `Parse("{\"level\":\"info\",...}")` routes to JSON parser
- [ ] `test_parse_auto_detect_logfmt`: `Parse("level=info msg=ok")` routes to logfmt parser
- [ ] `test_normalize_level_case_insensitive`: `NormalizeLevel("ERROR")`, `NormalizeLevel("error")`, `NormalizeLevel("Error")` all return `LevelError`
- [ ] `test_normalize_level_unknown`: `NormalizeLevel("fatal")` returns `LevelUnknown` (not a recognized value)

### Unit Tests — store

- [ ] `test_store_open_creates_db`: `Open(":memory:")` returns non-nil `*Store` with no error
- [ ] `test_store_insert_and_query`: Insert 1 record, `QueryRange(t-1s, t+1s)` returns slice with that record
- [ ] `test_store_query_range_empty`: `QueryRange` with range before any inserted records returns empty slice `[]parser.LogRecord{}`
- [ ] `test_store_query_range_boundary`: Record at exactly `from` timestamp is included; record before `from` is excluded
- [ ] `test_store_insert_multiple`: Insert 5 records, `QueryRange` covering all returns all 5 in ascending timestamp order
- [ ] `test_store_fields_roundtrip`: Record with `Fields: {"code": "500", "path": "/api"}` is persisted and retrieved with identical map
- [ ] `test_store_close_idempotent`: Calling `Close()` twice does not panic

### Test Data Requirements
- Use `":memory:"` SQLite path for all store tests (no file I/O)
- Fixed timestamp: `time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)`
- Sample records at `T`, `T+10s`, `T+20s`, `T+30s`, `T+1h`

### Mocking Requirements
- No mocks needed; use in-memory SQLite for store tests
- Parser tests operate purely on strings; no external calls
