/*
Copyright © 2025 Manitaro

*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:          "validate",
	Short:        "validates a docker image if docker-image-toolkit is applied correct",
	Hidden:       true,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("validate is not implemented yet")
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
