package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/logstream/logstream/internal/parser"
	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS logs (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp INTEGER NOT NULL,
    level     TEXT    NOT NULL,
    message   TEXT    NOT NULL,
    service   TEXT,
    host      TEXT,
    fields    TEXT,
    raw       TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_logs_timestamp ON logs(timestamp);
`

// Store wraps a SQLite database connection.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at the given path and
// ensures the schema is initialized. Returns error on failure.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("store: open database: %w", err)
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: initialize schema: %w", err)
	}

	return &Store{db: db}, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

// Insert persists a single LogRecord to the database.
func (s *Store) Insert(record parser.LogRecord) error {
	var fieldsJSON *string
	if len(record.Fields) > 0 {
		b, err := json.Marshal(record.Fields)
		if err != nil {
			return fmt.Errorf("store: marshal fields: %w", err)
		}
		s := string(b)
		fieldsJSON = &s
	}

	_, err := s.db.Exec(
		`INSERT INTO logs (timestamp, level, message, service, host, fields, raw) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		record.Timestamp.UnixNano(),
		string(record.Level),
		record.Message,
		record.Service,
		record.Host,
		fieldsJSON,
		record.Raw,
	)
	if err != nil {
		return fmt.Errorf("store: insert record: %w", err)
	}
	return nil
}

// QueryRange returns all LogRecords with Timestamp in [from, to].
// Returns empty slice (not nil) when no records match.
func (s *Store) QueryRange(from, to time.Time) ([]parser.LogRecord, error) {
	rows, err := s.db.Query(
		`SELECT timestamp, level, message, service, host, fields, raw FROM logs WHERE timestamp >= ? AND timestamp <= ? ORDER BY timestamp ASC`,
		from.UnixNano(),
		to.UnixNano(),
	)
	if err != nil {
		return nil, fmt.Errorf("store: query range: %w", err)
	}
	defer rows.Close()

	records := []parser.LogRecord{}
	for rows.Next() {
		var (
			tsNano     int64
			level      string
			message    string
			service    sql.NullString
			host       sql.NullString
			fieldsJSON sql.NullString
			raw        string
		)

		if err := rows.Scan(&tsNano, &level, &message, &service, &host, &fieldsJSON, &raw); err != nil {
			return nil, fmt.Errorf("store: scan row: %w", err)
		}

		record := parser.LogRecord{
			Timestamp: time.Unix(0, tsNano),
			Level:     parser.LogLevel(level),
			Message:   message,
			Raw:       raw,
		}

		if service.Valid {
			record.Service = service.String
		}
		if host.Valid {
			record.Host = host.String
		}
		if fieldsJSON.Valid && fieldsJSON.String != "" {
			var fields map[string]string
			if err := json.Unmarshal([]byte(fieldsJSON.String), &fields); err != nil {
				return nil, fmt.Errorf("store: unmarshal fields: %w", err)
			}
			record.Fields = fields
		}

		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: rows error: %w", err)
	}

	return records, nil
}
