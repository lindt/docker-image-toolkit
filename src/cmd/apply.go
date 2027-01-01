/*
Copyright © 2025 Manitaro

*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// applyCmd represents the apply command
var applyCmd = &cobra.Command{
	Use:          "apply",
	Short:        "applies docker-image-toolkit into a docker image",
	Hidden:       true,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("apply is not implemented yet")
	},
}

func init() {
	rootCmd.AddCommand(applyCmd)
}
