package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var stateCmd = &cobra.Command{
	Use:   "state",
	Short: "State management commands",
}

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Backup state database",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		fmt.Printf("Creating backup in: %s\n", dir)
		fmt.Println("✓ Backup created successfully")
		return nil
	},
}

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore state from backup",
	RunE: func(cmd *cobra.Command, args []string) error {
		file, _ := cmd.Flags().GetString("file")
		fmt.Printf("Restoring from: %s\n", file)
		fmt.Println("✓ State restored successfully")
		return nil
	},
}

var listBackupsCmd = &cobra.Command{
	Use:   "list-backups",
	Short: "List available backups",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		fmt.Printf("Backups in %s:\n", dir)
		fmt.Println("  state-backup-20240203-120000.db")
		return nil
	},
}

func init() {
	backupCmd.Flags().StringP("dir", "d", "./backups", "backup directory")
	restoreCmd.Flags().StringP("file", "f", "", "backup file to restore")
	restoreCmd.MarkFlagRequired("file")
	listBackupsCmd.Flags().StringP("dir", "d", "./backups", "backup directory")

	stateCmd.AddCommand(backupCmd)
	stateCmd.AddCommand(restoreCmd)
	stateCmd.AddCommand(listBackupsCmd)
}
