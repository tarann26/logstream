package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/logstream/logstream/internal/dsl"
	"github.com/logstream/logstream/internal/store"
	"github.com/spf13/cobra"
)

// QueryCmd returns the configured 'query' subcommand.
func QueryCmd() *cobra.Command {
	var (
		db   string
		from string
		to   string
	)

	cmd := &cobra.Command{
		Use:   "query [DSL query string]",
		Short: "Query stored log records using DSL filter",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Parse time range
			fromTime := time.Time{}
			toTime := time.Now().Add(24 * time.Hour * 365 * 10) // 10 years in future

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

			// Parse DSL query
			queryStr := ""
			if len(args) > 0 {
				queryStr = args[0]
			}

			q, err := dsl.Parse(queryStr)
			if err != nil {
				return fmt.Errorf("parse query: %w", err)
			}

			w := cmd.OutOrStdout()

			// Aggregation mode
			if q.GroupBy != "" {
				results := q.Aggregate(records)
				for _, r := range results {
					fmt.Fprintf(w, "%s=%s count=%d\n", r.Field, r.Value, r.Count)
				}
				return nil
			}

			// Filter mode
			filtered := q.Filter(records)
			for _, r := range filtered {
				data, _ := json.Marshal(r)
				fmt.Fprintln(w, string(data))
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&db, "db", "logstream.db", "SQLite database path")
	cmd.Flags().StringVar(&from, "from", "", "start time (RFC3339)")
	cmd.Flags().StringVar(&to, "to", "", "end time (RFC3339)")

	return cmd
}
