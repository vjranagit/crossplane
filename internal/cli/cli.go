package cli

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "provider",
	Short: "Infrastructure provisioning tool with enhanced reliability features",
	Long: `A CLI tool for provisioning cloud infrastructure with backup, validation, and drift detection.

Features:
  - State backup and restore
  - Drift detection
  - Config validation
  - AWS and Helm providers`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(stateCmd)
	rootCmd.AddCommand(driftCmd)
}
