//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"
)

var unusedWithin string

var unusedCmd = &cobra.Command{
	Use:   "unused [flags] -- command [arguments]",
	Short: "List files a command did not use",
	Long: `Run a command and print files under --within that it did not open.
The command's own output is printed first.`,
	Example:      `  docker-image-toolkit unused --within /app -- /start.sh`,
	SilenceUsage: true,
	RunE:         runUnused,
}

func runUnused(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("nothing to trace: pass a command after --")
	}
	if unusedWithin == "" {
		return fmt.Errorf("set --within to the directory that should be scanned")
	}
	within, err := filepath.Abs(unusedWithin)
	if err != nil {
		return err
	}
	wg, errCh := startTrace(args, true)
	stopped := waitUntil(wg, traceGiveUp)
	traceErr := <-errCh
	if stopped {
		return fmt.Errorf("%q is still running. Pass a command that exits after --", args[0])
	}
	if traceErr != nil {
		return traceErr
	}

	used := map[string]struct{}{}
	for _, path := range binaries {
		used[path] = struct{}{}
	}
	for _, path := range configs {
		used[path] = struct{}{}
	}

	var unused []string
	err = filepath.Walk(within, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info == nil || !info.Mode().IsRegular() {
			return nil
		}
		if _, ok := used[path]; !ok {
			unused = append(unused, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(unused)
	for _, path := range unused {
		fmt.Println(path)
	}
	return nil
}

func init() {
	rootCmd.AddCommand(unusedCmd)
	unusedCmd.Flags().StringVar(&unusedWithin, "within", "", "directory to scan for files the command did not open")
}
