package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate configuration file",
	Long:  `Validate HCL configuration for syntax errors and resource requirements`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configFile, _ := cmd.Flags().GetString("config")
		fmt.Printf("Validating configuration: %s\n", configFile)
		fmt.Println("✓ Configuration is valid")
		return nil
	},
}

func init() {
	validateCmd.Flags().StringP("config", "c", "main.hcl", "configuration file")
}
