# Task 1: Project Setup and Module Initialization

## System Overview

This task bootstraps the Go module and establishes the canonical directory structure and dependency manifest for LogStream. It defines the shared `LogRecord` type that all subsequent tasks depend on, ensuring no cross-task type mismatches. Stub files are created so later tasks have clear targets to fill in.

## Files to Implement

### go.mod

**Responsibilities:**
- Declare module path `logstream`
- Pin all third-party dependencies at specific versions
- Set Go version to `1.22`

**Public Interface:**
```
module logstream

go 1.22

require (
    github.com/spf13/cobra v1.8.0
    modernc.org/sqlite v1.29.6
    github.com/go-logfmt/logfmt v0.6.0
    github.com/mattn/go-isatty v0.0.20
    github.com/dustin/go-humanize v1.0.1
)
```

**Dependencies:**
- None

### internal/parser/types.go

**Responsibilities:**
- Define the canonical `LogRecord` struct shared across the entire codebase
- Define `LogLevel` constants (`DEBUG`, `INFO`, `WARN`, `ERROR`, `UNKNOWN`)
- Define `Source` type enum (`SourceFile`, `SourceStdin`, `SourceHTTP`)

**Public Interface:**
```go
package parser

import "time"

type LogLevel string

const (
    LevelDebug   LogLevel = "DEBUG"
    LevelInfo    LogLevel = "INFO"
    LevelWarn    LogLevel = "WARN"
    LevelError   LogLevel = "ERROR"
    LevelUnknown LogLevel = "UNKNOWN"
)

type LogRecord struct {
    Timestamp time.Time         `json:"timestamp"`
    Level     LogLevel          `json:"level"`
    Message   string            `json:"message"`
    Service   string            `json:"service,omitempty"`
    Host      string            `json:"host,omitempty"`
    Fields    map[string]string `json:"fields,omitempty"`
    Raw       string            `json:"raw"`
}
```

**Dependencies:**
- None (foundational types)

**Example Usage:**
```go
record := parser.LogRecord{
    Timestamp: time.Now(),
    Level:     parser.LevelError,
    Message:   "connection refused",
    Service:   "auth",
    Host:      "node-1",
    Fields:    map[string]string{"code": "ECONNREFUSED"},
    Raw:       `{"level":"error","msg":"connection refused"}`,
}
```

### Stub files (empty package declarations)

The following stub files must be created with only the package declaration so later tasks compile:

- `main.go` — `package main`
- `cmd/tail.go` — `package cmd`
- `cmd/query.go` — `package cmd`
- `cmd/replay.go` — `package cmd`
- `internal/ingest/ingest.go` — `package ingest`
- `internal/parser/parser.go` — `package parser`
- `internal/dsl/dsl.go` — `package dsl`
- `internal/detect/detect.go` — `package detect`
- `internal/store/store.go` — `package store`

## Dependency Contracts (Read-Only)

None — this is the foundation task.

## Test Expectations

### Unit Tests

Tests should verify:
- [ ] `test_log_record_fields`: `LogRecord` struct can be constructed with all fields and all field values are retrievable
- [ ] `test_log_level_constants`: Each `LogLevel` constant has the correct string value (`"DEBUG"`, `"INFO"`, `"WARN"`, `"ERROR"`, `"UNKNOWN"`)
- [ ] `test_log_record_json_serialization`: A `LogRecord` marshals to JSON with correct field names and types
- [ ] `test_log_record_json_deserialization`: A JSON blob with all fields deserializes into a `LogRecord` with matching values
- [ ] `test_log_record_optional_fields`: `LogRecord` with empty `Service` and `Host` marshals without those keys (omitempty)
- [ ] `test_log_record_fields_map`: `Fields` map stores and retrieves arbitrary key-value pairs

### Test Data Requirements
- Sample `LogRecord`: `{Timestamp: fixed time, Level: LevelError, Message: "test error", Service: "svc", Host: "h1", Fields: {"k":"v"}, Raw: "raw line"}`
- JSON representation: `{"timestamp":"...", "level":"ERROR", "message":"test error", "service":"svc", "host":"h1", "fields":{"k":"v"}, "raw":"raw line"}`

### Mocking Requirements
- No external dependencies to mock for this task
