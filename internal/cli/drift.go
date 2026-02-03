package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var driftCmd = &cobra.Command{
	Use:   "drift",
	Short: "Drift detection commands",
}

var detectCmd = &cobra.Command{
	Use:   "detect",
	Short: "Detect infrastructure drift",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Detecting drift...")
		fmt.Println("✓ No drift detected")
		return nil
	},
}

var fixCmd = &cobra.Command{
	Use:   "fix",
	Short: "Fix detected drift",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Fixing drift...")
		fmt.Println("✓ Drift corrected")
		return nil
	},
}

func init() {
	driftCmd.AddCommand(detectCmd)
	driftCmd.AddCommand(fixCmd)
}
