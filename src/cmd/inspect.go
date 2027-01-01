/*
Copyright © 2025 Manitaro

*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// inspectCmd represents the inspect command
var inspectCmd = &cobra.Command{
	Use:          "inspect",
	Short:        "inspects a docker container for unused files",
	Hidden:       true,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("inspect is not implemented yet")
	},
}

func init() {
	rootCmd.AddCommand(inspectCmd)
}
