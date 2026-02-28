# Task 3: Ingestion and Anomaly Detection

## System Overview

This task implements two internal packages that form the real-time processing pipeline. The ingest package provides three source readers — file tail (inotify-style polling), stdin line reader, and HTTP endpoint poller — each emitting `LogRecord` values over a Go channel. The detect package implements a configurable sliding-window anomaly detector that tracks error rates over a rolling window and flags spikes beyond a standard-deviation threshold. Both packages are consumed by the CLI commands defined in task-4.

## Files to Implement

### internal/ingest/ingest.go

**Responsibilities:**
- Read a file continuously from its current end (tail -f semantics) and emit new lines as `LogRecord` via channel
- Read lines from `io.Reader` (stdin) and emit as `LogRecord`
- Poll an HTTP URL at a configurable interval and emit returned log lines as `LogRecord`
- Apply backpressure by using a buffered channel; drop or block when full (configurable)
- Parse each raw line via `parser.Parse` before emitting
- Respect a `context.Context` for graceful shutdown

**Public Interface:**
```go
package ingest

import (
    "context"
    "io"
    "time"
    "logstream/internal/parser"
)

// Config holds options shared across all source readers.
type Config struct {
    PollInterval time.Duration // for HTTP and file polling; default 500ms
    ChannelBuf   int           // output channel buffer size; default 256
    DropOnFull   bool          // if true, drop records when channel full; else block
}

// TailFile tails the file at path, emitting parsed LogRecords to the returned channel.
// Closes the channel when ctx is cancelled.
func TailFile(ctx context.Context, path string, cfg Config) (<-chan parser.LogRecord, error)

// ReadReader reads lines from r until EOF or ctx cancellation, emitting parsed LogRecords.
func ReadReader(ctx context.Context, r io.Reader, cfg Config) <-chan parser.LogRecord

// PollHTTP polls url at cfg.PollInterval, treating each response body line as a log record.
func PollHTTP(ctx context.Context, url string, cfg Config) <-chan parser.LogRecord
```

**Dependencies:**
- `logstream/internal/parser` — `Parse(raw string) (LogRecord, error)` from task-2
- Standard library: `bufio`, `context`, `net/http`, `os`, `time`

**Example Usage:**
```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

cfg := ingest.Config{PollInterval: 200 * time.Millisecond, ChannelBuf: 64}
ch, err := ingest.TailFile(ctx, "/var/log/app.log", cfg)
if err != nil { log.Fatal(err) }

for record := range ch {
    fmt.Println(record.Level, record.Message)
}
```

---

### internal/detect/detect.go

**Responsibilities:**
- Maintain a circular/sliding window of recent `LogRecord` entries
- Compute the error rate (errors per window) over the window
- Track a rolling baseline mean and standard deviation of error rates
- Emit an `Anomaly` event when the current error rate exceeds `baseline_mean + N * baseline_stddev`
- Support configurable window size (number of records) and threshold multiplier (N)
- Be safe for sequential (single-goroutine) use

**Public Interface:**
```go
package detect

import "logstream/internal/parser"

// Config holds anomaly detection parameters.
type Config struct {
    WindowSize int     // number of records in the sliding window; default 100
    Threshold  float64 // standard deviations above baseline to flag; default 3.0
}

// Anomaly describes a detected spike event.
type Anomaly struct {
    Record    parser.LogRecord
    ErrorRate float64 // errors / window_size at time of detection
    Baseline  float64 // mean error rate at time of detection
    StdDev    float64 // standard deviation of error rate history
    ZScore    float64 // (error_rate - baseline) / stddev
}

// Detector maintains state for sliding-window anomaly detection.
type Detector struct { /* unexported fields */ }

// NewDetector creates a Detector with the given configuration.
func NewDetector(cfg Config) *Detector

// Add adds a single LogRecord to the detector's window and returns an Anomaly
// if the current error rate exceeds the threshold, or nil otherwise.
func (d *Detector) Add(record parser.LogRecord) *Anomaly

// ErrorRate returns the current error rate (errors / window_size) in [0, 1].
func (d *Detector) ErrorRate() float64

// Reset clears all window and baseline state.
func (d *Detector) Reset()
```

**Dependencies:**
- `logstream/internal/parser` — `LogRecord`, `LevelError` from task-1/task-2

**Example Usage:**
```go
d := detect.NewDetector(detect.Config{WindowSize: 50, Threshold: 2.0})

for _, record := range records {
    if anomaly := d.Add(record); anomaly != nil {
        fmt.Printf("ANOMALY z=%.2f rate=%.2f\n", anomaly.ZScore, anomaly.ErrorRate)
    }
}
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

### From task-2: internal/parser/parser.go

```go
func Parse(raw string) (LogRecord, error)
```

## Test Expectations

### Unit Tests — ingest

- [ ] `test_read_reader_emits_lines`: Given an `io.Reader` with 3 log lines, `ReadReader` emits exactly 3 `LogRecord` values before channel closes
- [ ] `test_read_reader_empty_input`: Given an empty `io.Reader`, channel closes immediately with 0 records
- [ ] `test_read_reader_respects_context_cancel`: Cancelling `ctx` before reading a slow reader causes channel to close
- [ ] `test_tail_file_reads_existing_content`: A file pre-populated with 3 lines emits all 3 records when tailed (reads from beginning on first open)
- [ ] `test_tail_file_error_on_missing`: `TailFile` with a non-existent path returns a non-nil error
- [ ] `test_poll_http_emits_response_lines`: HTTP server returning 2 log lines → channel receives 2 records within 2 poll intervals
- [ ] `test_poll_http_handles_server_error`: HTTP server returning 500 → no records emitted, no panic
- [ ] `test_poll_http_respects_context_cancel`: After ctx cancel, no further HTTP requests are made

### Unit Tests — detect

- [ ] `test_detector_no_anomaly_below_threshold`: Feed 100 records with 5% error rate, no anomaly emitted (baseline too short / rate stable)
- [ ] `test_detector_anomaly_on_spike`: Establish baseline of 100 records with 5% error rate, then add 50 error records → `Add` returns non-nil `Anomaly`
- [ ] `test_detector_anomaly_fields`: Returned `Anomaly` has `ErrorRate > 0`, `ZScore > Threshold`, and `Record` matching the triggering record
- [ ] `test_detector_error_rate_zero_on_empty`: `ErrorRate()` returns `0.0` on a new detector with no records
- [ ] `test_detector_error_rate_calculation`: Window of 10 records with 3 errors → `ErrorRate()` returns `0.3`
- [ ] `test_detector_window_eviction`: After adding `WindowSize+10` records, only the last `WindowSize` records are considered
- [ ] `test_detector_reset_clears_state`: After `Reset()`, `ErrorRate()` returns 0.0 and no anomaly is flagged for the same spike input
- [ ] `test_detector_no_stddev_with_few_samples`: With fewer than 2 window samples, no anomaly is emitted (avoid division by zero)

### Test Data Requirements
- For ingest tests: use `strings.NewReader(...)` for stdin-style tests; use `httptest.NewServer` for HTTP tests; use `os.CreateTemp` for file tail tests
- For detect tests: helper `makeRecord(level)` returns a minimal `LogRecord` with the given level

### Mocking Requirements
- HTTP server: use `net/http/httptest.NewServer` (no real network calls)
- File tail: create real temp files with `os.CreateTemp`
- No mocks needed for detect (pure in-memory state machine)
