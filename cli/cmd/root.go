package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "elocode",
	Short: "EloCode — push code to the competitive review arena from your terminal",
	Long: `EloCode CLI

Share a focused code block without leaving your terminal. The EloCode server
redacts secrets and masks names before anyone else can see the code, then
routes it to reviewers by language and Elo.

Quick start:
  elocode login
  elocode push main.go --lines 45-90 --title "Goroutine leak" --bounty 50`,
	SilenceUsage:  true,
	SilenceErrors: false,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(loginCmd, logoutCmd, whoamiCmd, pushCmd, listCmd, fixCmd)
}
