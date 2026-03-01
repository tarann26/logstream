package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/logstream/logstream/internal/detect"
	"github.com/logstream/logstream/internal/ingest"
	"github.com/logstream/logstream/internal/parser"
	"github.com/logstream/logstream/internal/store"
	"github.com/spf13/cobra"
)

// TailCmd returns the configured 'tail' subcommand.
func TailCmd() *cobra.Command {
	var (
		file       string
		fromStdin  bool
		url        string
		sink       string
		db         string
		out        string
		detectFlag bool
		threshold  float64
		window     int
	)

	cmd := &cobra.Command{
		Use:   "tail",
		Short: "Tail a log source and stream records",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			cfg := ingest.Config{
				PollInterval: 500 * time.Millisecond,
				ChannelBuf:   256,
			}

			var ch <-chan parser.LogRecord

			switch {
			case file != "":
				var err error
				ch, err = ingest.TailFile(ctx, file, cfg)
				if err != nil {
					return err
				}
			case url != "":
				ch = ingest.PollHTTP(ctx, url, cfg)
			default:
				// includes --stdin or no source flag
				ch = ingest.ReadReader(ctx, os.Stdin, cfg)
			}

			// Set up output sink
			var s *store.Store
			var outFile *os.File

			switch sink {
			case "sqlite":
				var err error
				s, err = store.Open(db)
				if err != nil {
					return fmt.Errorf("open database: %w", err)
				}
				defer s.Close()
			case "file":
				if out == "" {
					return fmt.Errorf("--out required when --sink=file")
				}
				var err error
				outFile, err = os.Create(out)
				if err != nil {
					return fmt.Errorf("create output file: %w", err)
				}
				defer outFile.Close()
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

			for record := range ch {
				// Anomaly detection
				if det != nil {
					if anomaly := det.Add(record); anomaly != nil {
						fmt.Fprintf(os.Stderr, "ANOMALY z=%.2f rate=%.2f level=%s msg=%s\n",
							anomaly.ZScore, anomaly.ErrorRate, record.Level, record.Message)
					}
				}

				// Output to sink
				switch sink {
				case "sqlite":
					if err := s.Insert(record); err != nil {
						fmt.Fprintf(os.Stderr, "insert error: %v\n", err)
					}
				case "file":
					data, _ := json.Marshal(record)
					outFile.Write(data)
					outFile.WriteString("\n")
				default:
					data, _ := json.Marshal(record)
					fmt.Fprintln(w, string(data))
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&file, "file", "", "log file to tail")
	cmd.Flags().BoolVar(&fromStdin, "stdin", false, "read from stdin")
	cmd.Flags().StringVar(&url, "url", "", "HTTP URL to poll")
	cmd.Flags().StringVar(&sink, "sink", "stdout", "output sink: stdout, file, or sqlite")
	cmd.Flags().StringVar(&db, "db", "logstream.db", "SQLite database path (for --sink sqlite)")
	cmd.Flags().StringVar(&out, "out", "", "output file path (for --sink file)")
	cmd.Flags().BoolVar(&detectFlag, "detect", false, "enable anomaly detection")
	cmd.Flags().Float64Var(&threshold, "threshold", 3.0, "anomaly detection z-score threshold")
	cmd.Flags().IntVar(&window, "window", 100, "anomaly detection window size")

	return cmd
}
