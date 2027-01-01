/*
Copyright © 2025 Manitaro

*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "docker-image-toolkit",
	Short: "Minimize a container to the files one command needs",
	Long: `Trace a command and copy just the files it needs into a directory.
Copy that directory into a scratch image.

  docker-image-toolkit export --path /export -- /usr/bin/my-program`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
