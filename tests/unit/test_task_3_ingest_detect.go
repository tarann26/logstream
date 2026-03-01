package unit

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/logstream/logstream/internal/detect"
	"github.com/logstream/logstream/internal/ingest"
	"github.com/logstream/logstream/internal/parser"
)

// makeRecord creates a minimal LogRecord with the given level.
func makeRecord(level parser.LogLevel) parser.LogRecord {
	return parser.LogRecord{
		Timestamp: time.Now(),
		Level:     level,
		Message:   fmt.Sprintf("test record level=%s", level),
		Raw:       fmt.Sprintf("level=%s msg=test", strings.ToLower(string(level))),
	}
}

// collectWithTimeout reads all records from a channel until closed or timeout.
func collectWithTimeout(ch <-chan parser.LogRecord, timeout time.Duration) []parser.LogRecord {
	var records []parser.LogRecord
	deadline := time.After(timeout)
	for {
		select {
		case r, ok := <-ch:
			if !ok {
				return records
			}
			records = append(records, r)
		case <-deadline:
			return records
		}
	}
}

// ---- ingest tests ----

func TestReadReaderEmitsLines(t *testing.T) {
	lines := "level=info msg=one\nlevel=warn msg=two\nlevel=error msg=three\n"
	r := strings.NewReader(lines)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := ingest.ReadReader(ctx, r, ingest.Config{ChannelBuf: 16})
	records := collectWithTimeout(ch, 2*time.Second)

	if len(records) != 3 {
		t.Errorf("expected 3 records, got %d", len(records))
	}
}

func TestReadReaderEmptyInput(t *testing.T) {
	r := strings.NewReader("")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := ingest.ReadReader(ctx, r, ingest.Config{ChannelBuf: 16})
	records := collectWithTimeout(ch, 500*time.Millisecond)

	if len(records) != 0 {
		t.Errorf("expected 0 records for empty reader, got %d", len(records))
	}

	// Channel should be closed
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected channel to be closed after empty reader")
		}
	case <-time.After(500 * time.Millisecond):
		t.Error("channel not closed after empty reader within timeout")
	}
}

func TestReadReaderRespectsContextCancel(t *testing.T) {
	// Use a pipe so reading blocks until we cancel
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer pw.Close()
	defer pr.Close()

	ctx, cancel := context.WithCancel(context.Background())

	ch := ingest.ReadReader(ctx, pr, ingest.Config{ChannelBuf: 16})

	// Cancel immediately
	cancel()

	// Channel should close shortly after cancel
	select {
	case _, ok := <-ch:
		if ok {
			// Might receive a record, just ensure channel closes
		}
	case <-time.After(2 * time.Second):
		t.Error("channel did not close after context cancellation")
	}
}

func TestTailFileReadsExistingContent(t *testing.T) {
	f, err := os.CreateTemp("", "tail_test_*.log")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	defer os.Remove(f.Name())

	lines := "level=info msg=line1\nlevel=warn msg=line2\nlevel=error msg=line3\n"
	if _, err := f.WriteString(lines); err != nil {
		t.Fatalf("WriteString: %v", err)
	}
	f.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	ch, err := ingest.TailFile(ctx, f.Name(), ingest.Config{
		PollInterval: 50 * time.Millisecond,
		ChannelBuf:   16,
	})
	if err != nil {
		t.Fatalf("TailFile error: %v", err)
	}

	records := collectWithTimeout(ch, 2*time.Second)

	if len(records) != 3 {
		t.Errorf("expected 3 records from pre-populated file, got %d", len(records))
	}
}

func TestTailFileErrorOnMissing(t *testing.T) {
	ctx := context.Background()
	_, err := ingest.TailFile(ctx, "/nonexistent/path/that/does/not/exist.log", ingest.Config{})
	if err == nil {
		t.Error("expected error for non-existent file, got nil")
	}
}

func TestPollHTTPEmitsResponseLines(t *testing.T) {
	body := "level=info msg=first\nlevel=error msg=second\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, body)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := ingest.Config{
		PollInterval: 50 * time.Millisecond,
		ChannelBuf:   32,
	}
	ch := ingest.PollHTTP(ctx, srv.URL, cfg)

	// Wait for 2 poll intervals to ensure at least one poll completes
	var records []parser.LogRecord
	deadline := time.After(500 * time.Millisecond)
	for {
		select {
		case r, ok := <-ch:
			if !ok {
				goto done
			}
			records = append(records, r)
			if len(records) >= 2 {
				goto done
			}
		case <-deadline:
			goto done
		}
	}
done:

	if len(records) < 2 {
		t.Errorf("expected at least 2 records within 2 poll intervals, got %d", len(records))
	}
}

func TestPollHTTPHandlesServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	cfg := ingest.Config{
		PollInterval: 50 * time.Millisecond,
		ChannelBuf:   16,
	}
	ch := ingest.PollHTTP(ctx, srv.URL, cfg)

	records := collectWithTimeout(ch, 300*time.Millisecond)
	if len(records) != 0 {
		t.Errorf("expected 0 records from 500 server, got %d", len(records))
	}
}

func TestPollHTTPRespectsContextCancel(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		fmt.Fprintln(w, "level=info msg=ok")
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())

	cfg := ingest.Config{
		PollInterval: 50 * time.Millisecond,
		ChannelBuf:   16,
	}
	ch := ingest.PollHTTP(ctx, srv.URL, cfg)

	// Let it run for a couple polls then cancel
	time.Sleep(120 * time.Millisecond)
	cancel()

	// Drain the channel
	for range ch {
	}

	countAfterCancel := callCount
	time.Sleep(150 * time.Millisecond)

	if callCount > countAfterCancel+1 {
		t.Errorf("expected no more HTTP calls after cancel, but count went from %d to %d",
			countAfterCancel, callCount)
	}
}

// ---- detect tests ----

func TestDetectorNoAnomalyBelowThreshold(t *testing.T) {
	// WindowSize=100, after exactly 100 records the baseline has 1 sample → no anomaly
	d := detect.NewDetector(detect.Config{WindowSize: 100, Threshold: 3.0})

	// 5% error rate: 5 errors, 95 non-errors
	for i := 0; i < 95; i++ {
		a := d.Add(makeRecord(parser.LevelInfo))
		if a != nil {
			t.Errorf("unexpected anomaly on record %d (non-error)", i)
		}
	}
	for i := 0; i < 5; i++ {
		a := d.Add(makeRecord(parser.LevelError))
		if a != nil {
			t.Errorf("unexpected anomaly on error record %d (baseline too short)", i)
		}
	}
}

func TestDetectorAnomalyOnSpike(t *testing.T) {
	// Use small window to build baseline quickly
	d := detect.NewDetector(detect.Config{WindowSize: 10, Threshold: 2.0})

	// Establish baseline: 100 records with ~5% error rate (1 error per 20)
	for i := 0; i < 100; i++ {
		if i%20 == 0 {
			d.Add(makeRecord(parser.LevelError))
		} else {
			d.Add(makeRecord(parser.LevelInfo))
		}
	}

	// Now spike with 50 consecutive errors
	var anomaly *detect.Anomaly
	for i := 0; i < 50; i++ {
		if a := d.Add(makeRecord(parser.LevelError)); a != nil {
			anomaly = a
			break
		}
	}

	if anomaly == nil {
		t.Error("expected an Anomaly to be returned during error spike, got nil")
	}
}

func TestDetectorAnomalyFields(t *testing.T) {
	d := detect.NewDetector(detect.Config{WindowSize: 10, Threshold: 2.0})

	// Build baseline
	for i := 0; i < 100; i++ {
		if i%20 == 0 {
			d.Add(makeRecord(parser.LevelError))
		} else {
			d.Add(makeRecord(parser.LevelInfo))
		}
	}

	// Spike
	var anomaly *detect.Anomaly
	triggerRecord := makeRecord(parser.LevelError)
	for i := 0; i < 50; i++ {
		var rec parser.LogRecord
		if i == 49 {
			rec = triggerRecord
		} else {
			rec = makeRecord(parser.LevelError)
		}
		if a := d.Add(rec); a != nil {
			anomaly = a
			break
		}
	}

	if anomaly == nil {
		t.Fatal("expected anomaly during spike, got nil")
	}

	if anomaly.ErrorRate <= 0 {
		t.Errorf("expected ErrorRate > 0, got %f", anomaly.ErrorRate)
	}
	if anomaly.ZScore <= 2.0 {
		t.Errorf("expected ZScore > Threshold (2.0), got %f", anomaly.ZScore)
	}
}

func TestDetectorErrorRateZeroOnEmpty(t *testing.T) {
	d := detect.NewDetector(detect.Config{WindowSize: 10, Threshold: 3.0})
	if rate := d.ErrorRate(); rate != 0.0 {
		t.Errorf("expected ErrorRate=0.0 on empty detector, got %f", rate)
	}
}

func TestDetectorErrorRateCalculation(t *testing.T) {
	d := detect.NewDetector(detect.Config{WindowSize: 10, Threshold: 3.0})

	for i := 0; i < 7; i++ {
		d.Add(makeRecord(parser.LevelInfo))
	}
	for i := 0; i < 3; i++ {
		d.Add(makeRecord(parser.LevelError))
	}

	rate := d.ErrorRate()
	if math.Abs(rate-0.3) > 0.001 {
		t.Errorf("expected ErrorRate=0.3, got %f", rate)
	}
}

func TestDetectorWindowEviction(t *testing.T) {
	const windowSize = 10
	d := detect.NewDetector(detect.Config{WindowSize: windowSize, Threshold: 3.0})

	// Add 5 errors first
	for i := 0; i < 5; i++ {
		d.Add(makeRecord(parser.LevelError))
	}
	// Then fill window with non-errors to evict the errors
	for i := 0; i < windowSize; i++ {
		d.Add(makeRecord(parser.LevelInfo))
	}
	// Add 10 more non-errors to ensure all original errors are evicted
	for i := 0; i < 10; i++ {
		d.Add(makeRecord(parser.LevelInfo))
	}

	rate := d.ErrorRate()
	if rate != 0.0 {
		t.Errorf("expected ErrorRate=0.0 after errors evicted from window, got %f", rate)
	}
}

func TestDetectorResetClearsState(t *testing.T) {
	d := detect.NewDetector(detect.Config{WindowSize: 10, Threshold: 2.0})

	// Build baseline and spike
	for i := 0; i < 100; i++ {
		if i%20 == 0 {
			d.Add(makeRecord(parser.LevelError))
		} else {
			d.Add(makeRecord(parser.LevelInfo))
		}
	}

	d.Reset()

	if rate := d.ErrorRate(); rate != 0.0 {
		t.Errorf("expected ErrorRate=0.0 after Reset, got %f", rate)
	}

	// After reset, same spike should not produce anomaly (baseline too short again)
	var anomaly *detect.Anomaly
	for i := 0; i < 20; i++ {
		if a := d.Add(makeRecord(parser.LevelError)); a != nil {
			anomaly = a
			break
		}
	}
	if anomaly != nil {
		t.Errorf("expected no anomaly immediately after Reset (baseline too short), got anomaly z=%.2f", anomaly.ZScore)
	}
}

func TestDetectorNoStddevWithFewSamples(t *testing.T) {
	d := detect.NewDetector(detect.Config{WindowSize: 10, Threshold: 2.0})

	// Add fewer than 2 window samples (< WindowSize*2 records)
	for i := 0; i < 10; i++ {
		d.Add(makeRecord(parser.LevelError))
	}
	// Window just filled once = 1 rate sample, no anomaly possible
	// Add a few more to get exactly 1 baseline sample
	for i := 0; i < 5; i++ {
		a := d.Add(makeRecord(parser.LevelError))
		if a != nil {
			t.Errorf("expected no anomaly with few samples, got anomaly at record %d", 10+i)
		}
	}
}
