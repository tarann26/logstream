package ingest

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/logstream/logstream/internal/parser"
)

// Config holds options shared across all source readers.
type Config struct {
	PollInterval time.Duration // for HTTP and file polling; default 500ms
	ChannelBuf   int           // output channel buffer size; default 256
	DropOnFull   bool          // if true, drop records when channel full; else block
}

func applyDefaults(cfg *Config) {
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 500 * time.Millisecond
	}
	if cfg.ChannelBuf <= 0 {
		cfg.ChannelBuf = 256
	}
}

func sendRecord(ctx context.Context, ch chan<- parser.LogRecord, record parser.LogRecord, dropOnFull bool) bool {
	if dropOnFull {
		select {
		case ch <- record:
		default:
		}
		return true
	}
	select {
	case ch <- record:
	case <-ctx.Done():
		return false
	}
	return true
}

// TailFile tails the file at path, emitting parsed LogRecords to the returned channel.
// Reads from the beginning of the file on first open.
// Closes the channel when ctx is cancelled.
func TailFile(ctx context.Context, path string, cfg Config) (<-chan parser.LogRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	applyDefaults(&cfg)
	ch := make(chan parser.LogRecord, cfg.ChannelBuf)

	go func() {
		defer close(ch)
		defer f.Close()

		scanner := bufio.NewScanner(f)
		for {
			// Read all available lines
			for scanner.Scan() {
				line := scanner.Text()
				if line == "" {
					continue
				}
				record, err := parser.Parse(line)
				if err != nil {
					continue
				}
				if !sendRecord(ctx, ch, record, cfg.DropOnFull) {
					return
				}
			}

			// EOF reached — check context or wait before polling again
			select {
			case <-ctx.Done():
				return
			case <-time.After(cfg.PollInterval):
				// Get current position and reset scanner for new content
				pos, err := f.Seek(0, io.SeekCurrent)
				if err != nil {
					return
				}
				if _, err := f.Seek(pos, io.SeekStart); err != nil {
					return
				}
				scanner = bufio.NewScanner(f)
			}
		}
	}()

	return ch, nil
}

// ReadReader reads lines from r until EOF or ctx cancellation, emitting parsed LogRecords.
func ReadReader(ctx context.Context, r io.Reader, cfg Config) <-chan parser.LogRecord {
	applyDefaults(&cfg)
	ch := make(chan parser.LogRecord, cfg.ChannelBuf)

	go func() {
		defer close(ch)

		scanner := bufio.NewScanner(r)
		for {
			// Check context before each scan attempt
			select {
			case <-ctx.Done():
				return
			default:
			}

			if !scanner.Scan() {
				return // EOF or error
			}

			line := scanner.Text()
			if line == "" {
				continue
			}

			record, err := parser.Parse(line)
			if err != nil {
				continue
			}

			if !sendRecord(ctx, ch, record, cfg.DropOnFull) {
				return
			}
		}
	}()

	return ch
}

// PollHTTP polls url at cfg.PollInterval, treating each response body line as a log record.
func PollHTTP(ctx context.Context, url string, cfg Config) <-chan parser.LogRecord {
	applyDefaults(&cfg)
	ch := make(chan parser.LogRecord, cfg.ChannelBuf)

	go func() {
		defer close(ch)

		client := &http.Client{Timeout: 10 * time.Second}
		ticker := time.NewTicker(cfg.PollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				resp, err := client.Get(url)
				if err != nil {
					continue
				}
				if resp.StatusCode != http.StatusOK {
					resp.Body.Close()
					continue
				}

				scanner := bufio.NewScanner(resp.Body)
				for scanner.Scan() {
					line := scanner.Text()
					if line == "" {
						continue
					}
					record, err := parser.Parse(line)
					if err != nil {
						continue
					}

					select {
					case <-ctx.Done():
						resp.Body.Close()
						return
					default:
					}

					if !sendRecord(ctx, ch, record, cfg.DropOnFull) {
						resp.Body.Close()
						return
					}
				}
				resp.Body.Close()
			}
		}
	}()

	return ch
}
