//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTreeFile(t *testing.T, root, rel string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReportNamesCopiedAndLeftOut(t *testing.T) {
	source := t.TempDir()
	export := t.TempDir()
	writeTreeFile(t, source, "bin/app")
	writeTreeFile(t, export, "bin/app")
	writeTreeFile(t, source, "etc/ssl/certs/ca.crt")
	writeTreeFile(t, source, "usr/share/zoneinfo/UTC")
	writeTreeFile(t, source, "usr/share/zoneinfo/Europe/Berlin")
	writeTreeFile(t, export, "usr/share/zoneinfo/UTC")
	writeTreeFile(t, source, "app/templates/home.html")
	writeTreeFile(t, source, "app/templates/away.html")
	writeTreeFile(t, source, "usr/bin/noise")
	writeTreeFile(t, source, "opt/page.tmpl")

	copied, err := copiedPaths(export)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(copied, "\n"); got != "/bin/app\n/usr/share/zoneinfo/UTC" {
		t.Fatalf("copied =\n%s", got)
	}
	omitted, err := omittedPaths(source, export, pathSet(copied))
	if err != nil {
		t.Fatal(err)
	}
	want := "/app/templates\n/etc/ssl\n/opt/page.tmpl\n/usr/share/zoneinfo/Europe/Berlin"
	if got := strings.Join(omitted, "\n"); got != want {
		t.Fatalf("omitted =\n%s", got)
	}
}

func TestValidateNamesWhatToPass(t *testing.T) {
	err := runValidate(nil, nil)
	if err == nil || !strings.Contains(err.Error(), "pass a command to run inside --path after --") {
		t.Fatalf("error = %v", err)
	}
	old := validatePath
	t.Cleanup(func() { validatePath = old })
	validatePath = filepath.Join(t.TempDir(), "missing")
	err = runValidate(nil, []string{"/bin/echo"})
	if err == nil || !strings.Contains(err.Error(), "Pass --path to the directory export wrote") {
		t.Fatalf("error = %v", err)
	}
}

func TestProbeRunsInsideExport(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("chroot requires root")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	copyFixture(t, "/bin/busybox", filepath.Join(root, "bin/busybox"))
	if err := os.Symlink("busybox", filepath.Join(root, "bin/sh")); err != nil {
		t.Fatal(err)
	}
	loaders, err := filepath.Glob("/lib/ld-musl-*.so.1")
	if err != nil || len(loaders) != 1 {
		t.Fatal(loaders, err)
	}
	copyFixture(t, loaders[0], filepath.Join(root, loaders[0]))
	script := filepath.Join(root, "start.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho hello\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	out := captureStdout(t, func() error {
		return probeExport(root, []string{"/start.sh"})
	})
	if out != "hello\nprobe passed: /start.sh\n" {
		t.Fatalf("output = %q", out)
	}

	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	err = probeExport(root, []string{"/start.sh"})
	if err == nil || !strings.Contains(err.Error(), "Pass --config during export") {
		t.Fatalf("error = %v", err)
	}
}

func copyFixture(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
}

func captureStdout(t *testing.T, fn func() error) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := fn()
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	if runErr != nil {
		t.Fatal(runErr)
	}
	return buf.String()
}
