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

func TestScanReportsRiskyFiles(t *testing.T) {
	root := t.TempDir()
	key := filepath.Join(root, "id_rsa")
	if err := os.WriteFile(key, []byte("-----BEGIN OPENSSH PRIVATE KEY-----\nsecret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	open := filepath.Join(root, "public.txt")
	if err := os.WriteFile(open, []byte("data\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(open, 0o666); err != nil {
		t.Fatal(err)
	}
	suid := filepath.Join(root, "su")
	if err := os.WriteFile(suid, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(suid, os.ModeSetuid|0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "etc"), 0o755); err != nil {
		t.Fatal(err)
	}
	shadow := "root:$6$hash:19000:0:99999:7:::\nlocked:!:19000:0:99999:7:::\n"
	if err := os.WriteFile(filepath.Join(root, "etc", "shadow"), []byte(shadow), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tmpfile"), []byte("ok\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	findings, err := scanFindings(root)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(findings, "\n")
	for _, want := range []string{
		"private-key: " + key,
		"setuid: " + suid,
		"unlocked-account: root",
		"world-writable: " + open,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %q", want, got)
		}
	}
	if strings.Contains(got, "unlocked-account: locked") || strings.Contains(got, "tmpfile") {
		t.Fatalf("findings = %q", got)
	}
}

func TestScanSkipsContainerTemp(t *testing.T) {
	for _, dir := range []string{"/tmp", "/var/tmp", "/run", "/var/run", "/dev", "/proc", "/sys"} {
		if !expectedWritable("/", dir) || !expectedWritable("/", filepath.Join(dir, "scratch")) {
			t.Fatalf("a scan of / should skip %s", dir)
		}
		inside := filepath.Join(dir, "work")
		if expectedWritable(inside, filepath.Join(inside, "file")) {
			t.Fatalf("a scan rooted in %s should still report files there", dir)
		}
	}
	if expectedWritable("/", "/home/app") {
		t.Fatal("a home directory is not a container temp path")
	}
}

func TestScanNamesWhatToPass(t *testing.T) {
	old := scanPath
	t.Cleanup(func() { scanPath = old })
	scanPath = filepath.Join(t.TempDir(), "missing")
	err := runScan(nil, nil)
	if err == nil || !strings.Contains(err.Error(), "Pass --path") {
		t.Fatalf("error = %v", err)
	}
}
