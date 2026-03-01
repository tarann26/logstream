package unit

import (
	"reflect"
	"testing"
	"time"

	"github.com/logstream/logstream/internal/parser"
	"github.com/logstream/logstream/internal/store"
)

// Fixed timestamp for test data
var fixedTime = time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)

// ---- Parser tests ----

func TestParseJSONFull(t *testing.T) {
	raw := `{"level":"error","msg":"db down","service":"api","host":"h1","ts":1709000000}`
	record, err := parser.ParseJSON(raw)
	if err != nil {
		t.Fatalf("ParseJSON returned error: %v", err)
	}
	if record.Level != parser.LevelError {
		t.Errorf("expected Level=ERROR, got %q", record.Level)
	}
	if record.Message != "db down" {
		t.Errorf("expected Message='db down', got %q", record.Message)
	}
	if record.Service != "api" {
		t.Errorf("expected Service='api', got %q", record.Service)
	}
	if record.Host != "h1" {
		t.Errorf("expected Host='h1', got %q", record.Host)
	}
}

func TestParseJSONLevelVariants(t *testing.T) {
	tests := []struct {
		raw   string
		level parser.LogLevel
	}{
		{`{"level":"error","msg":"x"}`, parser.LevelError},
		{`{"lvl":"warn","msg":"x"}`, parser.LevelWarn},
		{`{"severity":"info","msg":"x"}`, parser.LevelInfo},
	}
	for _, tt := range tests {
		record, err := parser.ParseJSON(tt.raw)
		if err != nil {
			t.Fatalf("ParseJSON(%q) error: %v", tt.raw, err)
		}
		if record.Level != tt.level {
			t.Errorf("ParseJSON(%q): expected Level=%q, got %q", tt.raw, tt.level, record.Level)
		}
	}
}

func TestParseJSONTimestampVariants(t *testing.T) {
	tests := []struct {
		raw string
		key string
	}{
		{`{"ts":1709000000,"msg":"x"}`, "ts"},
		{`{"time":1709000000,"msg":"x"}`, "time"},
		{`{"timestamp":1709000000,"msg":"x"}`, "timestamp"},
		{`{"@timestamp":1709000000,"msg":"x"}`, "@timestamp"},
	}
	for _, tt := range tests {
		record, err := parser.ParseJSON(tt.raw)
		if err != nil {
			t.Fatalf("ParseJSON(%q) error: %v", tt.raw, err)
		}
		expected := time.Unix(1709000000, 0)
		if record.Timestamp.Unix() != expected.Unix() {
			t.Errorf("ParseJSON(%q) key=%q: expected Timestamp=%v, got %v", tt.raw, tt.key, expected, record.Timestamp)
		}
	}
}

func TestParseJSONFallbackTimestamp(t *testing.T) {
	before := time.Now().Add(-2 * time.Second)
	record, err := parser.ParseJSON(`{"msg":"no timestamp here"}`)
	after := time.Now().Add(2 * time.Second)
	if err != nil {
		t.Fatalf("ParseJSON returned error: %v", err)
	}
	if record.Timestamp.Before(before) || record.Timestamp.After(after) {
		t.Errorf("expected Timestamp close to now, got %v", record.Timestamp)
	}
}

func TestParseLogfmtBasic(t *testing.T) {
	raw := `level=warn msg="slow query" service=db`
	record, err := parser.ParseLogfmt(raw)
	if err != nil {
		t.Fatalf("ParseLogfmt returned error: %v", err)
	}
	if record.Level != parser.LevelWarn {
		t.Errorf("expected Level=WARN, got %q", record.Level)
	}
	if record.Message != "slow query" {
		t.Errorf("expected Message='slow query', got %q", record.Message)
	}
	if record.Service != "db" {
		t.Errorf("expected Service='db', got %q", record.Service)
	}
}

func TestParsePlaintextError(t *testing.T) {
	record := parser.ParsePlaintext("ERROR: disk full")
	if record.Level != parser.LevelError {
		t.Errorf("expected Level=ERROR, got %q", record.Level)
	}
	if record.Message != "ERROR: disk full" {
		t.Errorf("expected Message='ERROR: disk full', got %q", record.Message)
	}
}

func TestParsePlaintextInfo(t *testing.T) {
	record := parser.ParsePlaintext("INFO starting server")
	if record.Level != parser.LevelInfo {
		t.Errorf("expected Level=INFO, got %q", record.Level)
	}
}

func TestParsePlaintextUnknown(t *testing.T) {
	record := parser.ParsePlaintext("some random text")
	if record.Level != parser.LevelUnknown {
		t.Errorf("expected Level=UNKNOWN, got %q", record.Level)
	}
}

func TestParseAutoDetectJSON(t *testing.T) {
	record, err := parser.Parse(`{"level":"info","msg":"ok"}`)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if record.Level != parser.LevelInfo {
		t.Errorf("expected Level=INFO, got %q", record.Level)
	}
	if record.Message != "ok" {
		t.Errorf("expected Message='ok', got %q", record.Message)
	}
}

func TestParseAutoDetectLogfmt(t *testing.T) {
	record, err := parser.Parse("level=info msg=ok")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if record.Level != parser.LevelInfo {
		t.Errorf("expected Level=INFO, got %q", record.Level)
	}
}

func TestNormalizeLevelCaseInsensitive(t *testing.T) {
	cases := []string{"ERROR", "error", "Error"}
	for _, c := range cases {
		got := parser.NormalizeLevel(c)
		if got != parser.LevelError {
			t.Errorf("NormalizeLevel(%q) = %q, want LevelError", c, got)
		}
	}
}

func TestNormalizeLevelUnknown(t *testing.T) {
	got := parser.NormalizeLevel("fatal")
	if got != parser.LevelUnknown {
		t.Errorf("NormalizeLevel('fatal') = %q, want LevelUnknown", got)
	}
}

// ---- Store tests ----

func TestStoreOpenCreatesDB(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("Open(':memory:') returned error: %v", err)
	}
	if s == nil {
		t.Fatal("Open(':memory:') returned nil Store")
	}
	defer s.Close()
}

func TestStoreInsertAndQuery(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer s.Close()

	record := parser.LogRecord{
		Timestamp: fixedTime,
		Level:     parser.LevelInfo,
		Message:   "test message",
		Raw:       "raw line",
	}

	if err := s.Insert(record); err != nil {
		t.Fatalf("Insert error: %v", err)
	}

	from := fixedTime.Add(-1 * time.Second)
	to := fixedTime.Add(1 * time.Second)
	records, err := s.QueryRange(from, to)
	if err != nil {
		t.Fatalf("QueryRange error: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].Message != "test message" {
		t.Errorf("expected Message='test message', got %q", records[0].Message)
	}
	if records[0].Level != parser.LevelInfo {
		t.Errorf("expected Level=INFO, got %q", records[0].Level)
	}
}

func TestStoreQueryRangeEmpty(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer s.Close()

	// Query a range far in the past, no records inserted
	from := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)
	records, err := s.QueryRange(from, to)
	if err != nil {
		t.Fatalf("QueryRange error: %v", err)
	}
	if records == nil {
		t.Fatal("expected empty slice, got nil")
	}
	if len(records) != 0 {
		t.Errorf("expected 0 records, got %d", len(records))
	}
}

func TestStoreQueryRangeBoundary(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer s.Close()

	atFrom := parser.LogRecord{
		Timestamp: fixedTime,
		Level:     parser.LevelInfo,
		Message:   "at boundary",
		Raw:       "raw",
	}
	before := parser.LogRecord{
		Timestamp: fixedTime.Add(-1 * time.Second),
		Level:     parser.LevelInfo,
		Message:   "before boundary",
		Raw:       "raw",
	}

	if err := s.Insert(atFrom); err != nil {
		t.Fatalf("Insert error: %v", err)
	}
	if err := s.Insert(before); err != nil {
		t.Fatalf("Insert error: %v", err)
	}

	// Query from exactly fixedTime — should include atFrom, exclude before
	records, err := s.QueryRange(fixedTime, fixedTime.Add(1*time.Hour))
	if err != nil {
		t.Fatalf("QueryRange error: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].Message != "at boundary" {
		t.Errorf("expected 'at boundary', got %q", records[0].Message)
	}
}

func TestStoreInsertMultiple(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer s.Close()

	// T, T+10s, T+20s, T+30s, T+1h
	timestamps := []time.Time{
		fixedTime,
		fixedTime.Add(10 * time.Second),
		fixedTime.Add(20 * time.Second),
		fixedTime.Add(30 * time.Second),
		fixedTime.Add(1 * time.Hour),
	}

	for i, ts := range timestamps {
		r := parser.LogRecord{
			Timestamp: ts,
			Level:     parser.LevelInfo,
			Message:   "record",
			Raw:       "raw",
		}
		_ = i
		if err := s.Insert(r); err != nil {
			t.Fatalf("Insert error: %v", err)
		}
	}

	from := fixedTime.Add(-1 * time.Second)
	to := fixedTime.Add(2 * time.Hour)
	records, err := s.QueryRange(from, to)
	if err != nil {
		t.Fatalf("QueryRange error: %v", err)
	}

	if len(records) != 5 {
		t.Fatalf("expected 5 records, got %d", len(records))
	}

	// Verify ascending order
	for i := 1; i < len(records); i++ {
		if records[i].Timestamp.Before(records[i-1].Timestamp) {
			t.Errorf("records not in ascending order at index %d", i)
		}
	}
}

func TestStoreFieldsRoundtrip(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	defer s.Close()

	fields := map[string]string{"code": "500", "path": "/api"}
	record := parser.LogRecord{
		Timestamp: fixedTime,
		Level:     parser.LevelError,
		Message:   "request failed",
		Fields:    fields,
		Raw:       "raw",
	}

	if err := s.Insert(record); err != nil {
		t.Fatalf("Insert error: %v", err)
	}

	records, err := s.QueryRange(fixedTime.Add(-1*time.Second), fixedTime.Add(1*time.Second))
	if err != nil {
		t.Fatalf("QueryRange error: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}

	if !reflect.DeepEqual(records[0].Fields, fields) {
		t.Errorf("Fields mismatch: expected %v, got %v", fields, records[0].Fields)
	}
}

func TestStoreCloseIdempotent(t *testing.T) {
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}

	// Should not panic on double close
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Close() panicked: %v", r)
		}
	}()

	s.Close()
	s.Close()
}
