package cli

import "github.com/spf13/cobra"

// Version is injected via ldflags at release time.
var Version = "dev"

var rootCmd = &cobra.Command{
	Use:     "shepherd",
	Short:   "Multi-agent GitHub issue orchestrator on herdr + Claude Code",
	Version: Version,
}

func Execute() error {
	rootCmd.AddCommand(newCmd)
	return rootCmd.Execute()
}
