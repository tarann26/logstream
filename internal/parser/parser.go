package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-logfmt/logfmt"
)

// Parse takes a raw log line and returns a normalized LogRecord.
// It auto-detects the format (JSON, logfmt, plaintext).
func Parse(raw string) (LogRecord, error) {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "{") {
		return ParseJSON(raw)
	}
	if isLogfmt(trimmed) {
		return ParseLogfmt(raw)
	}
	return ParsePlaintext(raw), nil
}

// isLogfmt returns true if the string looks like logfmt (contains at least one key=value pair).
func isLogfmt(s string) bool {
	dec := logfmt.NewDecoder(bytes.NewBufferString(s))
	if dec.ScanRecord() {
		for dec.ScanKeyval() {
			if dec.Key() != nil {
				return true
			}
		}
	}
	return false
}

// ParseJSON parses a JSON-encoded log line.
func ParseJSON(raw string) (LogRecord, error) {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return LogRecord{}, err
	}

	record := LogRecord{
		Raw:    raw,
		Fields: make(map[string]string),
	}

	// Extract level from multiple field name variants
	for _, k := range []string{"level", "lvl", "severity"} {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok {
				record.Level = NormalizeLevel(s)
				delete(m, k)
				break
			}
		}
	}
	if record.Level == "" {
		record.Level = LevelUnknown
	}

	// Extract message
	for _, k := range []string{"msg", "message", "text"} {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok {
				record.Message = s
				delete(m, k)
				break
			}
		}
	}

	// Extract service
	if v, ok := m["service"]; ok {
		if s, ok := v.(string); ok {
			record.Service = s
			delete(m, "service")
		}
	}

	// Extract host
	if v, ok := m["host"]; ok {
		if s, ok := v.(string); ok {
			record.Host = s
			delete(m, "host")
		}
	}

	// Extract timestamp from multiple field name variants
	record.Timestamp = time.Now()
	for _, k := range []string{"ts", "time", "timestamp", "@timestamp"} {
		if v, ok := m[k]; ok {
			if t := parseTimestampValue(v); !t.IsZero() {
				record.Timestamp = t
				delete(m, k)
				break
			}
		}
	}

	// Remaining fields go into Fields map
	for k, v := range m {
		switch vt := v.(type) {
		case string:
			record.Fields[k] = vt
		case float64:
			if vt == float64(int64(vt)) {
				record.Fields[k] = strconv.FormatInt(int64(vt), 10)
			} else {
				record.Fields[k] = strconv.FormatFloat(vt, 'f', -1, 64)
			}
		default:
			b, _ := json.Marshal(v)
			record.Fields[k] = string(b)
		}
	}

	if len(record.Fields) == 0 {
		record.Fields = nil
	}

	return record, nil
}

// parseTimestampValue tries to parse a timestamp from various value types.
// Accepts float64 (from JSON numbers), string (from logfmt or JSON strings).
func parseTimestampValue(v interface{}) time.Time {
	switch vt := v.(type) {
	case float64:
		return parseUnixFloat(vt)
	case string:
		// Try numeric first
		if f, err := strconv.ParseFloat(vt, 64); err == nil {
			return parseUnixFloat(f)
		}
		// Try time format strings
		for _, f := range []string{
			time.RFC3339Nano,
			time.RFC3339,
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05",
		} {
			if t, err := time.Parse(f, vt); err == nil {
				return t
			}
		}
	}
	return time.Time{}
}

// parseUnixFloat converts a float64 Unix timestamp (seconds, ms, or ns) to time.Time.
func parseUnixFloat(f float64) time.Time {
	if f <= 0 {
		return time.Time{}
	}
	if f > 1e18 {
		// Nanoseconds
		return time.Unix(0, int64(f))
	}
	if f > 1e12 {
		// Milliseconds
		return time.Unix(0, int64(f)*int64(time.Millisecond))
	}
	// Seconds
	return time.Unix(int64(f), 0)
}

// ParseLogfmt parses a logfmt-encoded log line.
func ParseLogfmt(raw string) (LogRecord, error) {
	record := LogRecord{
		Raw:    raw,
		Fields: make(map[string]string),
	}

	dec := logfmt.NewDecoder(bytes.NewBufferString(raw))
	dec.ScanRecord()

	record.Timestamp = time.Now()
	timestampSet := false

	for dec.ScanKeyval() {
		k := string(dec.Key())
		v := string(dec.Value())

		switch k {
		case "level", "lvl", "severity":
			record.Level = NormalizeLevel(v)
		case "msg", "message", "text":
			record.Message = v
		case "service":
			record.Service = v
		case "host":
			record.Host = v
		case "ts", "time", "timestamp", "@timestamp":
			if !timestampSet {
				if t := parseTimestampValue(v); !t.IsZero() {
					record.Timestamp = t
					timestampSet = true
				}
			}
		default:
			record.Fields[k] = v
		}
	}

	if err := dec.Err(); err != nil {
		return LogRecord{}, fmt.Errorf("logfmt decode: %w", err)
	}

	if record.Level == "" {
		record.Level = LevelUnknown
	}

	if len(record.Fields) == 0 {
		record.Fields = nil
	}

	return record, nil
}

// ParsePlaintext wraps a raw plaintext line in a LogRecord with heuristic level detection.
func ParsePlaintext(raw string) LogRecord {
	return LogRecord{
		Raw:       raw,
		Message:   raw,
		Timestamp: time.Now(),
		Level:     detectLevelFromText(raw),
	}
}

// detectLevelFromText uses heuristics to detect log level from plaintext.
func detectLevelFromText(s string) LogLevel {
	upper := strings.ToUpper(s)

	// Check prefix patterns: "ERROR:", "ERROR ", "[ERROR]", or exact match
	type prefixEntry struct {
		prefix string
		level  LogLevel
	}
	prefixes := []prefixEntry{
		{"ERROR", LevelError},
		{"ERR", LevelError},
		{"WARN", LevelWarn},
		{"WARNING", LevelWarn},
		{"INFO", LevelInfo},
		{"DEBUG", LevelDebug},
		{"DBG", LevelDebug},
	}

	for _, p := range prefixes {
		if strings.HasPrefix(upper, p.prefix+":") ||
			strings.HasPrefix(upper, p.prefix+" ") ||
			strings.HasPrefix(upper, "["+p.prefix+"]") ||
			upper == p.prefix {
			return p.level
		}
	}

	return LevelUnknown
}

// NormalizeLevel converts a raw level string to a LogLevel constant.
func NormalizeLevel(raw string) LogLevel {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "DEBUG", "DBG", "TRACE":
		return LevelDebug
	case "INFO", "INFORMATION":
		return LevelInfo
	case "WARN", "WARNING":
		return LevelWarn
	case "ERROR", "ERR":
		return LevelError
	default:
		return LevelUnknown
	}
}
