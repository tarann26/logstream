package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/logstream/logstream/internal/detect"
	"github.com/logstream/logstream/internal/store"
	"github.com/spf13/cobra"
)

// ReplayCmd returns the configured 'replay' subcommand.
func ReplayCmd() *cobra.Command {
	var (
		db         string
		from       string
		to         string
		detectFlag bool
		threshold  float64
		window     int
	)

	cmd := &cobra.Command{
		Use:   "replay",
		Short: "Replay stored log records and optionally re-run anomaly detection",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Parse time range
			fromTime := time.Time{}
			toTime := time.Now().Add(24 * time.Hour * 365 * 10)

			if from != "" {
				t, err := time.Parse(time.RFC3339, from)
				if err != nil {
					return fmt.Errorf("invalid --from timestamp: %w", err)
				}
				fromTime = t
			}
			if to != "" {
				t, err := time.Parse(time.RFC3339, to)
				if err != nil {
					return fmt.Errorf("invalid --to timestamp: %w", err)
				}
				toTime = t
			}

			// Open store
			s, err := store.Open(db)
			if err != nil {
				return fmt.Errorf("open database: %w", err)
			}
			defer s.Close()

			// Load records
			records, err := s.QueryRange(fromTime, toTime)
			if err != nil {
				return fmt.Errorf("query records: %w", err)
			}

			// Set up anomaly detector
			var det *detect.Detector
			if detectFlag {
				det = detect.NewDetector(detect.Config{
					WindowSize: window,
					Threshold:  threshold,
				})
			}

			w := cmd.OutOrStdout()

			for _, record := range records {
				if det != nil {
					if anomaly := det.Add(record); anomaly != nil {
						fmt.Fprintf(os.Stderr, "ANOMALY z=%.2f rate=%.2f level=%s msg=%s\n",
							anomaly.ZScore, anomaly.ErrorRate, record.Level, record.Message)
					}
				}
				fmt.Fprintf(w, "[%s] %s %s\n",
					record.Timestamp.Format(time.RFC3339),
					record.Level,
					record.Message)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&db, "db", "logstream.db", "SQLite database path")
	cmd.Flags().StringVar(&from, "from", "", "start time (RFC3339)")
	cmd.Flags().StringVar(&to, "to", "", "end time (RFC3339)")
	cmd.Flags().BoolVar(&detectFlag, "detect", false, "enable anomaly detection")
	cmd.Flags().Float64Var(&threshold, "threshold", 3.0, "anomaly detection z-score threshold")
	cmd.Flags().IntVar(&window, "window", 100, "anomaly detection window size")

	return cmd
}
