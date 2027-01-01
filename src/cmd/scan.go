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

var scanPath = "/"

var scanCmd = &cobra.Command{
	Use:   "scan [flags]",
	Short: "Report risky files in a filesystem",
	Long: `Report setuid and setgid binaries, world-writable paths, private keys,
and unlocked /etc/shadow accounts. This is not a vulnerability database.`,
	Example:      `  docker-image-toolkit scan --path /`,
	SilenceUsage: true,
	RunE:         runScan,
}

func runScan(cmd *cobra.Command, args []string) error {
	info, err := os.Stat(scanPath)
	if err != nil || !info.IsDir() {
		if err == nil {
			return fmt.Errorf("cannot read %q: not a directory. Pass --path to the image root or the directory export wrote", scanPath)
		}
		return fmt.Errorf("cannot read %q: %s. Pass --path to the image root or the directory export wrote", scanPath, err)
	}
	findings, err := scanFindings(scanPath)
	if err != nil {
		return err
	}
	for _, finding := range findings {
		fmt.Fprintln(os.Stdout, finding)
	}
	return nil
}

func scanFindings(root string) ([]string, error) {
	root = filepath.Clean(root)
	var findings []string
	writableDirs := map[string]struct{}{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info == nil {
			return nil
		}
		if info.IsDir() {
			if path != root && skipInspectDir(path) {
				return filepath.SkipDir
			}
			if worldWritable(info) && !expectedWritable(root, path) && !underWritable(path, writableDirs) {
				findings = append(findings, "world-writable: "+path)
				writableDirs[path] = struct{}{}
			}
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return nil
		}
		if info.Mode()&os.ModeSetuid != 0 {
			findings = append(findings, "setuid: "+path)
		}
		if info.Mode()&os.ModeSetgid != 0 {
			findings = append(findings, "setgid: "+path)
		}
		if worldWritable(info) && !expectedWritable(root, path) && !underWritable(path, writableDirs) {
			findings = append(findings, "world-writable: "+path)
		}
		if privateKey(path, info) {
			findings = append(findings, "private-key: "+path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	findings = append(findings, unlockedAccounts(filepath.Join(root, "etc", "shadow"))...)
	sort.Strings(findings)
	return findings, nil
}

func worldWritable(info os.FileInfo) bool {
	return info.Mode().Perm()&0o002 != 0
}

func expectedWritable(root, path string) bool {
	clean := filepath.Clean(path)
	root = filepath.Clean(root)
	for _, dir := range []string{"/tmp", "/var/tmp", "/run", "/var/run", "/dev", "/proc", "/sys"} {
		if clean != dir && !strings.HasPrefix(clean, dir+"/") {
			continue
		}
		// A scan of a directory inside /tmp still reports what it finds there.
		if root != dir && strings.HasPrefix(root, dir+"/") {
			return false
		}
		return true
	}
	return false
}

func underWritable(path string, dirs map[string]struct{}) bool {
	for dir := range dirs {
		if path != dir && strings.HasPrefix(path, dir+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func privateKey(path string, info os.FileInfo) bool {
	if info.Size() == 0 || info.Size() > 2<<20 {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	buf := make([]byte, 8192)
	n, _ := file.Read(buf)
	return strings.Contains(string(buf[:n]), "PRIVATE KEY")
}

func unlockedAccounts(path string) []string {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var accounts []string
	for _, line := range strings.Split(string(text), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) < 2 || fields[0] == "" {
			continue
		}
		pass := fields[1]
		if pass == "" || strings.HasPrefix(pass, "$") {
			accounts = append(accounts, "unlocked-account: "+fields[0])
		}
	}
	return accounts
}

func init() {
	rootCmd.AddCommand(scanCmd)
	scanCmd.Flags().StringVar(&scanPath, "path", "/", "filesystem to scan")
}
