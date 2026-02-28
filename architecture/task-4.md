# Task 4: DSL Engine and CLI Commands

## System Overview

This task implements the structured query DSL that filters and aggregates log streams, and wires all internal packages together into three Cobra CLI subcommands (`tail`, `query`, `replay`) plus the root entry point (`main.go`). The DSL lexer tokenizes query strings, the parser builds an AST, and the evaluator applies filter predicates and aggregation pipelines to `LogRecord` slices. CLI commands orchestrate the ingestion, detection, storage, and DSL evaluation layers into coherent end-to-end workflows.

## Files to Implement

### internal/dsl/dsl.go

**Responsibilities:**
- Lex query strings into tokens (identifiers, operators, string literals, punctuation)
- Parse token stream into an AST with filter expressions and optional `| count by <field>` aggregation clause
- Evaluate filter expressions against a `[]LogRecord` slice using `=` (exact) and `~` (substring) operators, combined with `AND`/`OR`
- Execute `count by <field>` aggregation and return a sorted `[]AggregateResult`
- Return parse errors with position information

**Public Interface:**
```go
package dsl

import "logstream/internal/parser"

// FilterExpr is a parsed filter expression.
type FilterExpr struct { /* unexported AST fields */ }

// AggregateResult holds a count for a single field value group.
type AggregateResult struct {
    Field string
    Value string
    Count int
}

// Query is a parsed DSL query with an optional aggregation clause.
type Query struct {
    Filter    *FilterExpr // nil means match all
    GroupBy   string      // empty means no aggregation
}

// Parse parses a DSL query string into a Query.
// Returns error with position info on invalid syntax.
func Parse(query string) (*Query, error)

// Filter applies the query's filter expression to records and returns matching records.
// If q.Filter is nil, all records are returned.
func (q *Query) Filter(records []parser.LogRecord) []parser.LogRecord

// Aggregate applies the query's filter and then groups results by the GroupBy field.
// Returns nil if q.GroupBy is empty.
// Results are sorted descending by Count.
func (q *Query) Aggregate(records []parser.LogRecord) []AggregateResult
```

**Supported DSL syntax:**
```
# Filter only
level=error
level=error AND service~"auth"
level=error OR level=warn

# Filter + aggregation
level=error AND service~"auth" | count by host

# Fields supported in filter: level, service, host, message
# Operators: = (exact match), ~ (substring match)
# Connectors: AND, OR (left-to-right, no precedence)
```

**Dependencies:**
- `logstream/internal/parser` — `LogRecord`, `LogLevel` from task-1

**Example Usage:**
```go
q, err := dsl.Parse(`level=error AND service~"auth" | count by host`)
if err != nil { log.Fatal(err) }

matching := q.Filter(records)
results := q.Aggregate(records)
// results[0] = {Field: "host", Value: "node-1", Count: 42}
```

---

### cmd/tail.go

**Responsibilities:**
- Define the `logstream tail` Cobra command
- Accept flags: `--file`, `--stdin` (bool), `--url`, `--sink` (stdout|file|sqlite), `--db`, `--out`, `--detect` (bool), `--threshold`, `--window`
- Wire `ingest.TailFile` / `ingest.ReadReader` / `ingest.PollHTTP` to the selected source
- Write records to the selected sink; if `--sink sqlite`, call `store.Insert`
- If `--detect`, pass records through `detect.Detector` and print anomalies to stderr

**Public Interface:**
```go
package cmd

import "github.com/spf13/cobra"

// TailCmd returns the configured 'tail' subcommand.
func TailCmd() *cobra.Command
```

---

### cmd/query.go

**Responsibilities:**
- Define the `logstream query` Cobra command
- Accept flags: `--db`, `--from`, `--to` (RFC3339 timestamps)
- Accept positional argument: DSL query string
- Load records from store via `store.QueryRange`
- Apply DSL filter/aggregation and print results to stdout

**Public Interface:**
```go
package cmd

// QueryCmd returns the configured 'query' subcommand.
func QueryCmd() *cobra.Command
```

---

### cmd/replay.go

**Responsibilities:**
- Define the `logstream replay` Cobra command
- Accept flags: `--db`, `--from`, `--to`, `--detect` (bool), `--threshold`, `--window`
- Load time-range records from SQLite, optionally re-run anomaly detection on historical data

**Public Interface:**
```go
package cmd

// ReplayCmd returns the configured 'replay' subcommand.
func ReplayCmd() *cobra.Command
```

---

### main.go

**Responsibilities:**
- Initialize Cobra root command (`logstream`)
- Register `TailCmd()`, `QueryCmd()`, `ReplayCmd()` as subcommands
- Call `rootCmd.Execute()` and exit with code 1 on error

**Public Interface:**
```go
package main

func main()
```

## Dependency Contracts (Read-Only)

### From task-1: internal/parser/types.go

```go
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

### From task-2: internal/parser/parser.go

```go
func Parse(raw string) (LogRecord, error)
```

### From task-2: internal/store/store.go

```go
func Open(path string) (*Store, error)
func (s *Store) Close() error
func (s *Store) Insert(record parser.LogRecord) error
func (s *Store) QueryRange(from, to time.Time) ([]parser.LogRecord, error)
```

### From task-3: internal/ingest/ingest.go

```go
type Config struct {
    PollInterval time.Duration
    ChannelBuf   int
    DropOnFull   bool
}
func TailFile(ctx context.Context, path string, cfg Config) (<-chan parser.LogRecord, error)
func ReadReader(ctx context.Context, r io.Reader, cfg Config) <-chan parser.LogRecord
func PollHTTP(ctx context.Context, url string, cfg Config) <-chan parser.LogRecord
```

### From task-3: internal/detect/detect.go

```go
type Config struct {
    WindowSize int
    Threshold  float64
}
type Anomaly struct {
    Record    parser.LogRecord
    ErrorRate float64
    Baseline  float64
    StdDev    float64
    ZScore    float64
}
type Detector struct { /* unexported */ }
func NewDetector(cfg Config) *Detector
func (d *Detector) Add(record parser.LogRecord) *Anomaly
```

## Test Expectations

### Unit Tests — dsl

- [ ] `test_parse_single_filter`: `Parse("level=error")` returns `Query{Filter: non-nil, GroupBy: ""}` with no error
- [ ] `test_parse_filter_and`: `Parse("level=error AND service~auth")` parses to a compound AND filter
- [ ] `test_parse_filter_or`: `Parse("level=error OR level=warn")` parses to a compound OR filter
- [ ] `test_parse_with_aggregation`: `Parse("level=error | count by host")` returns `Query{GroupBy: "host"}`
- [ ] `test_parse_empty_query`: `Parse("")` returns `Query{Filter: nil, GroupBy: ""}` (match-all, no group)
- [ ] `test_parse_invalid_syntax`: `Parse("level=error AND | count")` returns non-nil error
- [ ] `test_filter_exact_match`: Records with `Level=LevelError` pass `level=error` filter; `Level=LevelInfo` records do not
- [ ] `test_filter_substring_match`: Record with `Service="auth-service"` passes `service~"auth"` filter; `Service="billing"` does not
- [ ] `test_filter_and_compound`: Only records satisfying BOTH conditions pass an AND filter
- [ ] `test_filter_or_compound`: Records satisfying EITHER condition pass an OR filter
- [ ] `test_filter_nil_returns_all`: Query with nil filter returns all records unchanged
- [ ] `test_aggregate_count_by_host`: Given 5 records (3 on "node-1", 2 on "node-2"), `Aggregate` returns `[{host, node-1, 3}, {host, node-2, 2}]` sorted descending
- [ ] `test_aggregate_no_group_returns_nil`: `Aggregate` with empty `GroupBy` returns nil
- [ ] `test_filter_quoted_value`: `level=error AND service~"auth service"` (quoted with space) parses and matches correctly

### Unit Tests — cmd (integration-style, no real I/O)

- [ ] `test_tail_cmd_exists`: `TailCmd()` returns a `*cobra.Command` with Use == "tail"
- [ ] `test_query_cmd_exists`: `QueryCmd()` returns a `*cobra.Command` with Use == "query"
- [ ] `test_replay_cmd_exists`: `ReplayCmd()` returns a `*cobra.Command` with Use == "replay"
- [ ] `test_query_cmd_dsl_integration`: Execute `QueryCmd` against in-memory store with 3 pre-inserted records, DSL filter `level=error`, output contains only matching records

### Test Data Requirements
- DSL filter test records: mix of `LevelError`/`LevelInfo`/`LevelWarn`, services `"auth"`, `"billing"`, hosts `"node-1"`, `"node-2"`
- Aggregate test: 5 records with service field set to two distinct values

### Mocking Requirements
- cmd tests: use `store.Open(":memory:")` for database; redirect stdout to `bytes.Buffer` to capture output
- No HTTP mocking needed for DSL tests
