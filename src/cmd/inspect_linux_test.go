//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnusedPathsCollapseDirectories(t *testing.T) {
	files := []string{
		"/app/keep/used",
		"/app/skip/a",
		"/app/skip/b",
		"/app/other/drop",
	}
	used := map[string]struct{}{"/app/keep/used": {}}
	got := unusedPaths("/app", files, used)
	want := "/app/other\n/app/skip"
	if strings.Join(got, "\n") != want {
		t.Fatalf("unused = %v", got)
	}
}

func TestInspectNamesWhatToPass(t *testing.T) {
	err := runInspect(nil, nil)
	if err == nil || !strings.Contains(err.Error(), "Pass a command after --") {
		t.Fatalf("error = %v", err)
	}
}

func TestInspectReportsUnusedDirectory(t *testing.T) {
	isolateExport(t)
	root := t.TempDir()
	keep := filepath.Join(root, "keep")
	skip := filepath.Join(root, "skip")
	if err := os.MkdirAll(keep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(skip, 0o755); err != nil {
		t.Fatal(err)
	}
	usedFile := filepath.Join(keep, "used")
	if err := os.WriteFile(usedFile, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skip, "a"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "run.sh")
	body := "#!/bin/sh\nread line < " + usedFile + "\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	inspectWithin = root
	out := captureStdout(t, func() error {
		return runInspect(nil, []string{script})
	})
	if !strings.Contains(out, "unused:\n"+skip+"\n") {
		t.Fatalf("output = %q", out)
	}
	if strings.Contains(out, usedFile) {
		t.Fatalf("used file listed: %q", out)
	}
}
