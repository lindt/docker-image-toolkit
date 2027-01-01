/*
Copyright © 2025 Manitaro

*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// scanCmd represents the scan command
var scanCmd = &cobra.Command{
	Use:          "scan",
	Short:        "Scans a docker image for vulnerabilities / bad practices",
	Hidden:       true,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("scan is not implemented yet")
	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
}
