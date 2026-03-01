package unit

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/logstream/logstream/internal/parser"
)

// TestLogRecordFields verifies LogRecord can be constructed with all fields and all values are retrievable.
func TestLogRecordFields(t *testing.T) {
	ts := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	rec := parser.LogRecord{
		Timestamp: ts,
		Level:     parser.LevelError,
		Message:   "test error",
		Service:   "svc",
		Host:      "h1",
		Fields:    map[string]string{"k": "v"},
		Raw:       "raw line",
	}

	if rec.Timestamp != ts {
		t.Errorf("expected Timestamp %v, got %v", ts, rec.Timestamp)
	}
	if rec.Level != parser.LevelError {
		t.Errorf("expected Level %v, got %v", parser.LevelError, rec.Level)
	}
	if rec.Message != "test error" {
		t.Errorf("expected Message 'test error', got %q", rec.Message)
	}
	if rec.Service != "svc" {
		t.Errorf("expected Service 'svc', got %q", rec.Service)
	}
	if rec.Host != "h1" {
		t.Errorf("expected Host 'h1', got %q", rec.Host)
	}
	if rec.Fields["k"] != "v" {
		t.Errorf("expected Fields[k]='v', got %q", rec.Fields["k"])
	}
	if rec.Raw != "raw line" {
		t.Errorf("expected Raw 'raw line', got %q", rec.Raw)
	}
}

// TestLogLevelConstants verifies each LogLevel constant has the correct string value.
func TestLogLevelConstants(t *testing.T) {
	cases := []struct {
		level    parser.LogLevel
		expected string
	}{
		{parser.LevelDebug, "DEBUG"},
		{parser.LevelInfo, "INFO"},
		{parser.LevelWarn, "WARN"},
		{parser.LevelError, "ERROR"},
		{parser.LevelUnknown, "UNKNOWN"},
	}

	for _, tc := range cases {
		if string(tc.level) != tc.expected {
			t.Errorf("expected LogLevel %q, got %q", tc.expected, string(tc.level))
		}
	}
}

// TestLogRecordJSONSerialization verifies LogRecord marshals to JSON with correct field names and types.
func TestLogRecordJSONSerialization(t *testing.T) {
	ts := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	rec := parser.LogRecord{
		Timestamp: ts,
		Level:     parser.LevelError,
		Message:   "test error",
		Service:   "svc",
		Host:      "h1",
		Fields:    map[string]string{"k": "v"},
		Raw:       "raw line",
	}

	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if m["level"] != "ERROR" {
		t.Errorf("expected level 'ERROR', got %v", m["level"])
	}
	if m["message"] != "test error" {
		t.Errorf("expected message 'test error', got %v", m["message"])
	}
	if m["service"] != "svc" {
		t.Errorf("expected service 'svc', got %v", m["service"])
	}
	if m["host"] != "h1" {
		t.Errorf("expected host 'h1', got %v", m["host"])
	}
	if m["raw"] != "raw line" {
		t.Errorf("expected raw 'raw line', got %v", m["raw"])
	}
	if _, ok := m["timestamp"]; !ok {
		t.Error("expected timestamp key in JSON output")
	}

	fields, ok := m["fields"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected fields to be a map, got %T", m["fields"])
	}
	if fields["k"] != "v" {
		t.Errorf("expected fields.k='v', got %v", fields["k"])
	}
}

// TestLogRecordJSONDeserialization verifies a JSON blob deserializes into a LogRecord with matching values.
func TestLogRecordJSONDeserialization(t *testing.T) {
	jsonStr := `{"timestamp":"2024-01-15T12:00:00Z","level":"ERROR","message":"test error","service":"svc","host":"h1","fields":{"k":"v"},"raw":"raw line"}`

	var rec parser.LogRecord
	if err := json.Unmarshal([]byte(jsonStr), &rec); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if rec.Level != parser.LevelError {
		t.Errorf("expected Level ERROR, got %v", rec.Level)
	}
	if rec.Message != "test error" {
		t.Errorf("expected Message 'test error', got %q", rec.Message)
	}
	if rec.Service != "svc" {
		t.Errorf("expected Service 'svc', got %q", rec.Service)
	}
	if rec.Host != "h1" {
		t.Errorf("expected Host 'h1', got %q", rec.Host)
	}
	if rec.Raw != "raw line" {
		t.Errorf("expected Raw 'raw line', got %q", rec.Raw)
	}
	if rec.Fields["k"] != "v" {
		t.Errorf("expected Fields[k]='v', got %q", rec.Fields["k"])
	}

	expectedTS := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	if !rec.Timestamp.Equal(expectedTS) {
		t.Errorf("expected Timestamp %v, got %v", expectedTS, rec.Timestamp)
	}
}

// TestLogRecordOptionalFields verifies LogRecord with empty Service and Host marshals without those keys (omitempty).
func TestLogRecordOptionalFields(t *testing.T) {
	ts := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	rec := parser.LogRecord{
		Timestamp: ts,
		Level:     parser.LevelInfo,
		Message:   "no optional fields",
		Raw:       "raw",
	}

	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if _, ok := m["service"]; ok {
		t.Error("expected 'service' key to be omitted when empty")
	}
	if _, ok := m["host"]; ok {
		t.Error("expected 'host' key to be omitted when empty")
	}
	if _, ok := m["fields"]; ok {
		t.Error("expected 'fields' key to be omitted when nil")
	}
}

// TestLogRecordFieldsMap verifies Fields map stores and retrieves arbitrary key-value pairs.
func TestLogRecordFieldsMap(t *testing.T) {
	rec := parser.LogRecord{
		Timestamp: time.Now(),
		Level:     parser.LevelDebug,
		Message:   "fields test",
		Raw:       "raw",
		Fields: map[string]string{
			"foo":    "bar",
			"number": "42",
			"empty":  "",
		},
	}

	if rec.Fields["foo"] != "bar" {
		t.Errorf("expected Fields[foo]='bar', got %q", rec.Fields["foo"])
	}
	if rec.Fields["number"] != "42" {
		t.Errorf("expected Fields[number]='42', got %q", rec.Fields["number"])
	}
	if rec.Fields["empty"] != "" {
		t.Errorf("expected Fields[empty]='', got %q", rec.Fields["empty"])
	}
	if len(rec.Fields) != 3 {
		t.Errorf("expected 3 fields, got %d", len(rec.Fields))
	}
}
