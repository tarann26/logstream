package unit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/logstream/logstream/cmd"
	"github.com/logstream/logstream/internal/dsl"
	"github.com/logstream/logstream/internal/parser"
	"github.com/logstream/logstream/internal/store"
)

// ---- DSL Parse Tests ----

func TestParseSingleFilter(t *testing.T) {
	q, err := dsl.Parse("level=error")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q == nil {
		t.Fatal("expected non-nil Query")
	}
	if q.Expr == nil {
		t.Error("expected non-nil Filter")
	}
	if q.GroupBy != "" {
		t.Errorf("expected empty GroupBy, got %q", q.GroupBy)
	}
}

func TestParseFilterAnd(t *testing.T) {
	q, err := dsl.Parse("level=error AND service~auth")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Expr == nil {
		t.Fatal("expected non-nil Filter for compound AND query")
	}
	// Verify it actually filters with AND semantics
	records := []parser.LogRecord{
		{Level: parser.LevelError, Service: "auth-service"},
		{Level: parser.LevelError, Service: "billing"},
		{Level: parser.LevelInfo, Service: "auth-service"},
	}
	filtered := q.Filter(records)
	if len(filtered) != 1 {
		t.Errorf("expected 1 record from AND filter, got %d", len(filtered))
	}
	if len(filtered) > 0 && filtered[0].Service != "auth-service" {
		t.Errorf("expected auth-service, got %s", filtered[0].Service)
	}
}

func TestParseFilterOr(t *testing.T) {
	q, err := dsl.Parse("level=error OR level=warn")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Expr == nil {
		t.Fatal("expected non-nil Filter for compound OR query")
	}
	records := []parser.LogRecord{
		{Level: parser.LevelError},
		{Level: parser.LevelWarn},
		{Level: parser.LevelInfo},
	}
	filtered := q.Filter(records)
	if len(filtered) != 2 {
		t.Errorf("expected 2 records from OR filter, got %d", len(filtered))
	}
}

func TestParseWithAggregation(t *testing.T) {
	q, err := dsl.Parse("level=error | count by host")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.GroupBy != "host" {
		t.Errorf("expected GroupBy='host', got %q", q.GroupBy)
	}
}

func TestParseEmptyQuery(t *testing.T) {
	q, err := dsl.Parse("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Expr != nil {
		t.Error("expected nil Filter for empty query")
	}
	if q.GroupBy != "" {
		t.Errorf("expected empty GroupBy, got %q", q.GroupBy)
	}
}

func TestParseInvalidSyntax(t *testing.T) {
	_, err := dsl.Parse("level=error AND | count")
	if err == nil {
		t.Error("expected error for invalid syntax 'level=error AND | count'")
	}
}

func TestFilterExactMatch(t *testing.T) {
	q, err := dsl.Parse("level=error")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	records := []parser.LogRecord{
		{Level: parser.LevelError, Message: "error msg"},
		{Level: parser.LevelInfo, Message: "info msg"},
		{Level: parser.LevelWarn, Message: "warn msg"},
	}

	filtered := q.Filter(records)
	if len(filtered) != 1 {
		t.Errorf("expected 1 matching record, got %d", len(filtered))
	}
	if len(filtered) > 0 && filtered[0].Level != parser.LevelError {
		t.Errorf("expected LevelError, got %s", filtered[0].Level)
	}
}

func TestFilterSubstringMatch(t *testing.T) {
	q, err := dsl.Parse(`service~"auth"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	records := []parser.LogRecord{
		{Service: "auth-service"},
		{Service: "billing"},
		{Service: "auth"},
	}

	filtered := q.Filter(records)
	if len(filtered) != 2 {
		t.Errorf("expected 2 matching records (auth-service, auth), got %d", len(filtered))
	}
	for _, r := range filtered {
		if !strings.Contains(r.Service, "auth") {
			t.Errorf("expected service containing 'auth', got %q", r.Service)
		}
	}
}

func TestFilterAndCompound(t *testing.T) {
	q, err := dsl.Parse("level=error AND service~auth")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	records := []parser.LogRecord{
		{Level: parser.LevelError, Service: "auth"},   // matches both
		{Level: parser.LevelError, Service: "billing"}, // matches level only
		{Level: parser.LevelInfo, Service: "auth"},    // matches service only
		{Level: parser.LevelInfo, Service: "billing"}, // matches neither
	}

	filtered := q.Filter(records)
	if len(filtered) != 1 {
		t.Errorf("expected 1 record satisfying AND, got %d", len(filtered))
	}
}

func TestFilterOrCompound(t *testing.T) {
	q, err := dsl.Parse("level=error OR service~auth")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	records := []parser.LogRecord{
		{Level: parser.LevelError, Service: "billing"}, // matches level
		{Level: parser.LevelInfo, Service: "auth"},     // matches service
		{Level: parser.LevelInfo, Service: "billing"},  // matches neither
	}

	filtered := q.Filter(records)
	if len(filtered) != 2 {
		t.Errorf("expected 2 records satisfying OR, got %d", len(filtered))
	}
}

func TestFilterNilReturnsAll(t *testing.T) {
	q, err := dsl.Parse("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	records := []parser.LogRecord{
		{Level: parser.LevelError},
		{Level: parser.LevelInfo},
		{Level: parser.LevelWarn},
	}

	filtered := q.Filter(records)
	if len(filtered) != len(records) {
		t.Errorf("expected all %d records returned by nil filter, got %d", len(records), len(filtered))
	}
}

func TestAggregateCountByHost(t *testing.T) {
	q, err := dsl.Parse("level=error | count by host")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	records := []parser.LogRecord{
		{Level: parser.LevelError, Host: "node-1"},
		{Level: parser.LevelError, Host: "node-1"},
		{Level: parser.LevelError, Host: "node-1"},
		{Level: parser.LevelError, Host: "node-2"},
		{Level: parser.LevelError, Host: "node-2"},
	}

	results := q.Aggregate(records)
	if len(results) != 2 {
		t.Fatalf("expected 2 aggregate results, got %d", len(results))
	}

	// Results should be sorted descending by count
	if results[0].Field != "host" {
		t.Errorf("expected Field='host', got %q", results[0].Field)
	}
	if results[0].Value != "node-1" || results[0].Count != 3 {
		t.Errorf("expected {host, node-1, 3}, got {%s, %s, %d}", results[0].Field, results[0].Value, results[0].Count)
	}
	if results[1].Value != "node-2" || results[1].Count != 2 {
		t.Errorf("expected {host, node-2, 2}, got {%s, %s, %d}", results[1].Field, results[1].Value, results[1].Count)
	}
}

func TestAggregateNoGroupReturnsNil(t *testing.T) {
	q, err := dsl.Parse("level=error")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	records := []parser.LogRecord{
		{Level: parser.LevelError},
	}

	results := q.Aggregate(records)
	if results != nil {
		t.Errorf("expected nil for Aggregate with no GroupBy, got %v", results)
	}
}

func TestFilterQuotedValue(t *testing.T) {
	q, err := dsl.Parse(`level=error AND service~"auth service"`)
	if err != nil {
		t.Fatalf("unexpected error parsing quoted value: %v", err)
	}
	if q.Expr == nil {
		t.Fatal("expected non-nil Filter")
	}

	records := []parser.LogRecord{
		{Level: parser.LevelError, Service: "auth service backend"},
		{Level: parser.LevelError, Service: "billing service"},
		{Level: parser.LevelInfo, Service: "auth service backend"},
	}

	filtered := q.Filter(records)
	if len(filtered) != 1 {
		t.Errorf("expected 1 record matching quoted value, got %d", len(filtered))
	}
	if len(filtered) > 0 && filtered[0].Service != "auth service backend" {
		t.Errorf("unexpected service: %q", filtered[0].Service)
	}
}

// ---- CMD Tests ----

func TestTailCmdExists(t *testing.T) {
	c := cmd.TailCmd()
	if c == nil {
		t.Fatal("TailCmd() returned nil")
	}
	if c.Use != "tail" {
		t.Errorf("expected Use='tail', got %q", c.Use)
	}
}

func TestQueryCmdExists(t *testing.T) {
	c := cmd.QueryCmd()
	if c == nil {
		t.Fatal("QueryCmd() returned nil")
	}
	if c.Use != "query [DSL query string]" {
		// Allow any Use that starts with "query"
		if !strings.HasPrefix(c.Use, "query") {
			t.Errorf("expected Use starting with 'query', got %q", c.Use)
		}
	}
}

func TestReplayCmdExists(t *testing.T) {
	c := cmd.ReplayCmd()
	if c == nil {
		t.Fatal("ReplayCmd() returned nil")
	}
	if c.Use != "replay" {
		t.Errorf("expected Use='replay', got %q", c.Use)
	}
}

func TestQueryCmdDSLIntegration(t *testing.T) {
	// Create a temp SQLite database
	tmpFile, err := os.CreateTemp("", "logstream-test-*.db")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	// Open store and insert test records
	s, err := store.Open(tmpFile.Name())
	if err != nil {
		t.Fatalf("failed to open store: %v", err)
	}

	baseTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	testRecords := []parser.LogRecord{
		{Timestamp: baseTime, Level: parser.LevelError, Message: "connection refused", Service: "auth", Raw: "raw1"},
		{Timestamp: baseTime.Add(time.Second), Level: parser.LevelInfo, Message: "server started", Service: "api", Raw: "raw2"},
		{Timestamp: baseTime.Add(2 * time.Second), Level: parser.LevelError, Message: "disk full", Service: "storage", Raw: "raw3"},
	}

	for _, r := range testRecords {
		if err := s.Insert(r); err != nil {
			t.Fatalf("failed to insert record: %v", err)
		}
	}
	s.Close()

	// Execute QueryCmd with DSL filter level=error
	queryCmdInstance := cmd.QueryCmd()
	buf := &bytes.Buffer{}
	queryCmdInstance.SetOut(buf)
	queryCmdInstance.SetErr(&bytes.Buffer{})

	queryCmdInstance.SetArgs([]string{
		"--db", tmpFile.Name(),
		"level=error",
	})

	if err := queryCmdInstance.Execute(); err != nil {
		t.Fatalf("QueryCmd.Execute() returned error: %v", err)
	}

	output := buf.String()
	if output == "" {
		t.Fatal("expected non-empty output from query")
	}

	// Verify only error-level records are in output
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 error records in output, got %d lines: %s", len(lines), output)
	}

	for _, line := range lines {
		if line == "" {
			continue
		}
		var r parser.LogRecord
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Errorf("failed to unmarshal output line: %v\nline: %s", err, line)
			continue
		}
		if r.Level != parser.LevelError {
			t.Errorf("expected LevelError in output, got %s", r.Level)
		}
	}

	// Verify info record is not in output
	if strings.Contains(output, "server started") {
		t.Error("info record should not be in error-filtered output")
	}
}

// ---- Helper for verifying aggregate output ----

func makeDSLRecord(level parser.LogLevel, service, host string) parser.LogRecord {
	return parser.LogRecord{
		Timestamp: time.Now(),
		Level:     level,
		Service:   service,
		Host:      host,
		Message:   fmt.Sprintf("test message from %s", service),
		Raw:       "raw",
	}
}
