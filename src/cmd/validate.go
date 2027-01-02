//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

const reportOmissionsEnv = "DOCKER_IMAGE_TOOLKIT_REPORT"

var validatePath = "/export"

// omissionSource is the tree compared with the export. Tests point it at a
// fixture so they do not walk the machine running the test.
var omissionSource = "/"

var validateCmd = &cobra.Command{
	Use:   "validate [flags] -- command [arguments]",
	Short: "Prove the minimized filesystem still runs",
	Long: `Print the files in --path, then certificates, zoneinfo, locales, and
templates that were not copied. Run the command inside --path, which is
the filesystem the scratch image will contain.`,
	Example:      `  docker-image-toolkit validate --path /export -- /usr/bin/my-program`,
	SilenceUsage: true,
	RunE:         runValidate,
}

func runValidate(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("nothing to prove: pass a command to run inside --path after --")
	}
	info, err := os.Stat(validatePath)
	if err != nil || !info.IsDir() {
		if err == nil {
			return fmt.Errorf("cannot read %q: not a directory. Pass --path to the directory export wrote", validatePath)
		}
		return fmt.Errorf("cannot read %q: %s. Pass --path to the directory export wrote", validatePath, err)
	}
	copied, err := copiedPaths(validatePath)
	if err != nil {
		return err
	}
	omitted, err := omittedPaths("/", validatePath, pathSet(copied))
	if err != nil {
		return err
	}
	writeReport(os.Stdout, copied, omitted)
	return probeExport(validatePath, args)
}

func printOmissions() error {
	omitted, err := omissionLines(exportPath)
	if err != nil {
		return err
	}
	fmt.Fprint(os.Stdout, formatOmissions(omitted))
	return nil
}

func omissionLines(export string) ([]string, error) {
	copied, err := copiedPaths(export)
	if err != nil {
		return nil, err
	}
	return omittedPaths(omissionSource, export, pathSet(copied))
}

func formatOmissions(lines []string) string {
	var b strings.Builder
	b.WriteString("not copied:\n")
	for _, line := range lines {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

func writeReport(out *os.File, copied, omitted []string) {
	fmt.Fprintln(out, "copied:")
	for _, path := range copied {
		fmt.Fprintln(out, path)
	}
	fmt.Fprintln(out, "not copied:")
	for _, path := range omitted {
		fmt.Fprintln(out, path)
	}
}

func copiedPaths(export string) ([]string, error) {
	var paths []string
	err := filepath.Walk(export, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info == nil || info.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 {
			return nil
		}
		rel, err := filepath.Rel(export, path)
		if err != nil || rel == "." {
			return nil
		}
		paths = append(paths, "/"+filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(paths)
	return paths, err
}

type omissionSet struct {
	all     int
	missing []string
}

func omittedPaths(source, export string, copied map[string]struct{}) ([]string, error) {
	exportAbs, err := filepath.Abs(export)
	if err != nil {
		return nil, err
	}
	groups := map[string]*omissionSet{}
	err = filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info == nil {
			return nil
		}
		if info.IsDir() {
			if skipValidateDir(path, exportAbs) {
				return filepath.SkipDir
			}
			return nil
		}
		if !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 {
			return nil
		}
		rel, err := filepath.Rel(source, path)
		if err != nil || rel == "." {
			return nil
		}
		result := "/" + filepath.ToSlash(rel)
		group := omissionGroup(result)
		if group == "" {
			return nil
		}
		set := groups[group]
		if set == nil {
			set = &omissionSet{}
			groups[group] = set
		}
		set.all++
		if _, ok := copied[result]; !ok {
			set.missing = append(set.missing, result)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var omitted []string
	for key, set := range groups {
		if len(set.missing) == 0 {
			continue
		}
		if len(set.missing) == set.all {
			omitted = append(omitted, key)
			continue
		}
		omitted = append(omitted, set.missing...)
	}
	sort.Strings(omitted)
	return omitted, nil
}

func skipValidateDir(path, exportAbs string) bool {
	switch path {
	case "/proc", "/sys", "/dev", "/run", "/tmp", "/var/run", "/var/tmp":
		return true
	}
	abs, err := filepath.Abs(path)
	return err == nil && abs == exportAbs
}

func omissionGroup(result string) string {
	roots := []string{
		"/etc/ssl",
		"/etc/pki",
		"/etc/ca-certificates",
		"/usr/share/ca-certificates",
		"/usr/share/zoneinfo",
		"/usr/share/locale",
		"/usr/lib/locale",
		"/usr/share/i18n",
	}
	for _, root := range roots {
		if result == root || strings.HasPrefix(result, root+"/") {
			return root
		}
	}
	parts := strings.Split(result, "/")
	for i, part := range parts {
		if part == "templates" || part == "template" {
			return strings.Join(parts[:i+1], "/")
		}
	}
	base := parts[len(parts)-1]
	if strings.HasSuffix(base, ".tmpl") || strings.HasSuffix(base, ".template") || strings.HasSuffix(base, ".tpl") {
		return result
	}
	return ""
}

func pathSet(paths []string) map[string]struct{} {
	set := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		set[path] = struct{}{}
	}
	return set
}

func probeExport(root string, args []string) error {
	program := args[0]
	if !filepath.IsAbs(program) {
		return fmt.Errorf("%q is not absolute. Pass a program inside --path, for example -- /usr/bin/my-program", program)
	}
	if _, err := os.Stat(filepath.Join(root, program)); err != nil {
		return fmt.Errorf("could not find %q in %q. Pass a program that exists in the minimized filesystem", program, root)
	}
	cleanup := mountContainerRuntime(root)
	defer cleanup()

	cmd := exec.Command(program, args[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Chroot: root}
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("probe %q failed: %s. Pass --config during export for a certificate, zoneinfo, locale, or template this command needs", strings.Join(args, " "), err)
	}
	fmt.Printf("probe passed: %s\n", strings.Join(args, " "))
	return nil
}

// mountContainerRuntime mounts proc, sys, and dev when the build allows it.
// A normal docker build can chroot without those mounts, so a failure is ignored.
func mountContainerRuntime(root string) func() {
	type spec struct {
		source string
		name   string
		fstype string
		flags  uintptr
	}
	specs := []spec{
		{source: "proc", name: "proc", fstype: "proc"},
		{source: "sysfs", name: "sys", fstype: "sysfs"},
		{source: "/dev", name: "dev", flags: syscall.MS_BIND | syscall.MS_REC},
	}
	var mounted []string
	var created []string
	for _, spec := range specs {
		dest := filepath.Join(root, spec.name)
		_, statErr := os.Lstat(dest)
		made := false
		if os.IsNotExist(statErr) {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				continue
			}
			made = true
		}
		if err := syscall.Mount(spec.source, dest, spec.fstype, spec.flags, ""); err != nil {
			if made {
				_ = os.Remove(dest)
			}
			continue
		}
		mounted = append(mounted, dest)
		if made {
			created = append(created, dest)
		}
	}
	return func() {
		for i := len(mounted) - 1; i >= 0; i-- {
			_ = syscall.Unmount(mounted[i], syscall.MNT_DETACH)
		}
		for i := len(created) - 1; i >= 0; i-- {
			_ = os.Remove(created[i])
		}
	}
}

func init() {
	rootCmd.AddCommand(validateCmd)
	validateCmd.Flags().StringVar(&validatePath, "path", "/export", "minimized filesystem that export wrote")
}
