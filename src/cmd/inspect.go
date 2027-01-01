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
	"strings"

	"github.com/spf13/cobra"
)

var inspectWithin = "/"

var inspectCmd = &cobra.Command{
	Use:   "inspect [flags] -- command [arguments]",
	Short: "List unused files in this container",
	Long: `Run a command and print files and directories it did not open.
A directory is printed once when every file under it was unused.`,
	Example:      `  docker-image-toolkit inspect --within /app -- /start.sh`,
	SilenceUsage: true,
	RunE:         runInspect,
}

func runInspect(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("nothing to inspect. Pass a command after --")
	}
	within, err := filepath.Abs(inspectWithin)
	if err != nil {
		return fmt.Errorf("cannot read %q: %s. Pass --within to a directory in this container", inspectWithin, err)
	}
	info, err := os.Stat(within)
	if err != nil || !info.IsDir() {
		if err == nil {
			return fmt.Errorf("cannot read %q: not a directory. Pass --within to a directory in this container", within)
		}
		return fmt.Errorf("cannot read %q: %s. Pass --within to a directory in this container", within, err)
	}

	binaries = nil
	configs = nil
	directories = nil
	seenBinaries = map[string]struct{}{}
	seenConfigs = map[string]struct{}{}
	seenReads = map[string]struct{}{}
	seenWriteOnly = map[string]struct{}{}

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
	files, err := filesUnder(within)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, "unused:")
	for _, path := range unusedPaths(within, files, used) {
		fmt.Fprintln(os.Stdout, path)
	}
	return nil
}

func filesUnder(root string) ([]string, error) {
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info == nil {
			return nil
		}
		if info.IsDir() {
			if path != root && skipInspectDir(path) {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func skipInspectDir(path string) bool {
	switch filepath.Clean(path) {
	case "/proc", "/sys", "/dev":
		return true
	default:
		return false
	}
}

// unusedPaths lists unused files, collapsing a directory when every file
// under it was unused. The highest such directory is printed once.
func unusedPaths(root string, files []string, used map[string]struct{}) []string {
	root = filepath.Clean(root)
	fileSet := map[string]struct{}{}
	unused := map[string]struct{}{}
	for _, file := range files {
		file = filepath.Clean(file)
		fileSet[file] = struct{}{}
		if _, ok := used[file]; !ok {
			unused[file] = struct{}{}
		}
	}
	fully := map[string]bool{}
	isFullyUnused := func(dir string) bool {
		if known, ok := fully[dir]; ok {
			return known
		}
		count := 0
		for file := range fileSet {
			if file == dir || strings.HasPrefix(file, dir+string(filepath.Separator)) {
				count++
				if _, ok := unused[file]; !ok {
					fully[dir] = false
					return false
				}
			}
		}
		fully[dir] = count > 0
		return fully[dir]
	}

	seen := map[string]struct{}{}
	var reported []string
	for file := range unused {
		best := ""
		for dir := filepath.Dir(file); dir == root || strings.HasPrefix(dir, root+string(filepath.Separator)); dir = filepath.Dir(dir) {
			if !isFullyUnused(dir) {
				break
			}
			best = dir
			if dir == root || dir == "/" {
				break
			}
		}
		if best != "" {
			if _, ok := seen[best]; !ok {
				seen[best] = struct{}{}
				reported = append(reported, best)
			}
			continue
		}
		reported = append(reported, file)
	}
	sort.Strings(reported)
	return reported
}

func init() {
	rootCmd.AddCommand(inspectCmd)
	inspectCmd.Flags().StringVar(&inspectWithin, "within", "/", "directory to scan for files the command did not open")
}
