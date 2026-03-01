package main

import (
	"fmt"
	"os"

	"github.com/logstream/logstream/cmd"
	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "logstream",
		Short: "LogStream — real-time log aggregation and analysis CLI",
	}

	rootCmd.AddCommand(cmd.TailCmd())
	rootCmd.AddCommand(cmd.QueryCmd())
	rootCmd.AddCommand(cmd.ReplayCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
