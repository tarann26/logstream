package detect

import (
	"math"

	"github.com/logstream/logstream/internal/parser"
)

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
type Detector struct {
	cfg         Config
	window      []parser.LogRecord // ring buffer of size cfg.WindowSize
	head        int                // index of oldest element in window
	count       int                // number of records currently in window (0..WindowSize)
	errorCount  int                // errors in current window
	rateHistory []float64          // error rates recorded after each add (once window is full)
}

// NewDetector creates a Detector with the given configuration.
func NewDetector(cfg Config) *Detector {
	if cfg.WindowSize <= 0 {
		cfg.WindowSize = 100
	}
	if cfg.Threshold <= 0 {
		cfg.Threshold = 3.0
	}
	return &Detector{
		cfg:    cfg,
		window: make([]parser.LogRecord, cfg.WindowSize),
	}
}

// Add adds a single LogRecord to the detector's window and returns an Anomaly
// if the current error rate exceeds the threshold, or nil otherwise.
func (d *Detector) Add(record parser.LogRecord) *Anomaly {
	if d.count < d.cfg.WindowSize {
		// Window filling up
		d.window[d.count] = record
		if record.Level == parser.LevelError {
			d.errorCount++
		}
		d.count++
		// Record rate the moment window first fills
		if d.count == d.cfg.WindowSize {
			rate := float64(d.errorCount) / float64(d.cfg.WindowSize)
			d.rateHistory = append(d.rateHistory, rate)
		}
		return nil
	}

	// Window is full — evict oldest record
	oldest := d.window[d.head]
	if oldest.Level == parser.LevelError {
		d.errorCount--
	}
	d.window[d.head] = record
	d.head = (d.head + 1) % d.cfg.WindowSize

	if record.Level == parser.LevelError {
		d.errorCount++
	}

	rate := float64(d.errorCount) / float64(d.cfg.WindowSize)
	d.rateHistory = append(d.rateHistory, rate)

	return d.checkAnomaly(record, rate)
}

func (d *Detector) checkAnomaly(record parser.LogRecord, currentRate float64) *Anomaly {
	n := len(d.rateHistory)
	// Need at least 2 baseline points (all but last) + 1 current
	if n < 3 {
		return nil
	}

	// Baseline = all entries except the last (current)
	baseline := d.rateHistory[:n-1]
	if len(baseline) < 2 {
		return nil
	}

	mean := computeMean(baseline)
	stddev := computeStddev(baseline, mean)

	if stddev == 0 {
		return nil
	}

	zscore := (currentRate - mean) / stddev
	if zscore > d.cfg.Threshold {
		return &Anomaly{
			Record:    record,
			ErrorRate: currentRate,
			Baseline:  mean,
			StdDev:    stddev,
			ZScore:    zscore,
		}
	}

	return nil
}

// ErrorRate returns the current error rate (errors / window records) in [0, 1].
func (d *Detector) ErrorRate() float64 {
	if d.count == 0 {
		return 0.0
	}
	return float64(d.errorCount) / float64(d.count)
}

// Reset clears all window and baseline state.
func (d *Detector) Reset() {
	d.window = make([]parser.LogRecord, d.cfg.WindowSize)
	d.head = 0
	d.count = 0
	d.errorCount = 0
	d.rateHistory = nil
}

func computeMean(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

func computeStddev(data []float64, mean float64) float64 {
	if len(data) < 2 {
		return 0
	}
	variance := 0.0
	for _, v := range data {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(len(data))
	return math.Sqrt(variance)
}
