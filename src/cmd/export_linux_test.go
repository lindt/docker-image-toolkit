//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func isolateExport(t *testing.T) {
	t.Helper()
	oldPath := exportPath
	oldBinaries := binaries
	oldConfigs := configs
	oldProbes := probes
	oldDirectories := directories
	oldSeenBinaries := seenBinaries
	oldSeenConfigs := seenConfigs
	oldSeenReads := seenReads
	oldSeenWriteOnly := seenWriteOnly
	oldSuppress := suppressVolumeReport
	oldGiveUp := traceGiveUp
	t.Cleanup(func() {
		exportPath = oldPath
		binaries = oldBinaries
		configs = oldConfigs
		probes = oldProbes
		directories = oldDirectories
		seenBinaries = oldSeenBinaries
		seenConfigs = oldSeenConfigs
		seenReads = oldSeenReads
		seenWriteOnly = oldSeenWriteOnly
		suppressVolumeReport = oldSuppress
		traceGiveUp = oldGiveUp
	})
	exportPath = t.TempDir()
	binaries = nil
	configs = nil
	probes = nil
	directories = nil
	seenBinaries = map[string]struct{}{}
	seenConfigs = map[string]struct{}{}
	seenReads = map[string]struct{}{}
	seenWriteOnly = map[string]struct{}{}
	suppressVolumeReport = false
}

func TestMissingCommandNamesWhatToPass(t *testing.T) {
	isolateExport(t)
	err := exeee([]string{"/no/such"})
	if err == nil || !strings.Contains(err.Error(), "Pass a command that exists after --") {
		t.Fatalf("error = %v", err)
	}
}

func TestCopyOfDeviceNamesWhatToPass(t *testing.T) {
	isolateExport(t)
	err := CopyRecursive("/dev/null", exportPath)
	if err == nil || !strings.Contains(err.Error(), "Pass --config with a file or directory") {
		t.Fatalf("error = %v", err)
	}
}

func TestTraceFailureNamesWhatToPass(t *testing.T) {
	isolateExport(t)
	program := filepath.Join(t.TempDir(), "bad")
	if err := os.WriteFile(program, []byte("not a binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := traceCommand([]string{program}, false)
	if err == nil || !strings.Contains(err.Error(), "Pass the program after --") {
		t.Fatalf("error = %v", err)
	}
}

func TestEmulatedTraceNamesNativeRunners(t *testing.T) {
	dir := t.TempDir()
	maps := filepath.Join(dir, "maps")
	if err := os.WriteFile(maps, []byte("7f0000-7f1000 r-xp 00000000 00:01 1 /usr/bin/qemu-x86_64\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldMaps, oldExe := procSelfMaps, procPID1Exe
	t.Cleanup(func() {
		procSelfMaps = oldMaps
		procPID1Exe = oldExe
	})
	procSelfMaps = maps
	procPID1Exe = filepath.Join(dir, "missing")
	err := rejectForeignTrace("/bin/true")
	if err == nil || !strings.Contains(err.Error(), "native amd64 runner") || !strings.Contains(err.Error(), "qemu-x86_64") {
		t.Fatalf("error = %v", err)
	}
}

func TestForeignELFNamesNativeRunners(t *testing.T) {
	isolateExport(t)
	other := map[string]uint16{"amd64": 183, "arm64": 62}[runtime.GOARCH]
	if other == 0 {
		t.Skip("unsupported GOARCH")
	}
	program := filepath.Join(t.TempDir(), "foreign")
	hdr := make([]byte, 64)
	hdr[0], hdr[1], hdr[2], hdr[3], hdr[4], hdr[5] = 0x7f, 'E', 'L', 'F', 2, 1
	binary.LittleEndian.PutUint16(hdr[18:], other)
	if err := os.WriteFile(program, hdr, 0o755); err != nil {
		t.Fatal(err)
	}
	err := rejectForeignTrace(program)
	want := "linux/amd64"
	if runtime.GOARCH == "amd64" {
		want = "linux/arm64"
	}
	if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "native amd64 runner") {
		t.Fatalf("error = %v", err)
	}
}

func TestNativeProgramCanBeTraced(t *testing.T) {
	err := rejectForeignTrace("/bin/echo")
	if err != nil {
		t.Fatal(err)
	}
}

func TestVolumeDirectoriesCollapseToParents(t *testing.T) {
	got := volumeDirectories(map[string]struct{}{
		"/var/log/nginx/access.log": {},
		"/var/log/nginx/error.log":  {},
		"/var/log/other":            {},
		"/run/nginx.pid":            {},
		"/tmp/nested/file":          {},
		"/dev/null":                 {},
	})
	want := []string{"/run", "/tmp/nested", "/var/log"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("volumes = %v", got)
	}
}

func TestDropWriteOnlyKeepsRequestedConfig(t *testing.T) {
	isolateExport(t)
	configs = []string{"/keep", "/traced"}
	seenWriteOnly = map[string]struct{}{
		"/keep":   {},
		"/traced": {},
	}
	dropWriteOnlyCopies(map[string]struct{}{"/keep": {}})
	if len(configs) != 1 || configs[0] != "/keep" {
		t.Fatalf("configs = %v", configs)
	}
}

func TestWriteOnlyFileBecomesVolume(t *testing.T) {
	isolateExport(t)
	root := t.TempDir()
	readPath := filepath.Join(root, "read.txt")
	if err := os.WriteFile(readPath, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	logDir := filepath.Join(root, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writePath := filepath.Join(logDir, "out")
	script := filepath.Join(root, "run.sh")
	body := "#!/bin/sh\ncat " + readPath + " >/dev/null\necho out > " + writePath + "\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	out := captureStdout(t, func() error {
		return exeee([]string{script})
	})
	if _, err := os.Stat(filepath.Join(exportPath, writePath)); !os.IsNotExist(err) {
		t.Fatalf("write-only file was copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(exportPath, readPath)); err != nil {
		t.Fatalf("read file missing: %v", err)
	}
	info, err := os.Stat(filepath.Join(exportPath, logDir))
	if err != nil || !info.IsDir() {
		t.Fatalf("volume dir: %v", err)
	}
	if !strings.Contains(out, "volumes:\n"+logDir+"\n") {
		t.Fatalf("output = %q", out)
	}
	if strings.Contains(out, "/dev") {
		t.Fatalf("output = %q", out)
	}
}

func TestServerWithoutProbeNamesWhatToPass(t *testing.T) {
	isolateExport(t)
	traceGiveUp = 200 * time.Millisecond
	err := exeee([]string{"sleep", "30"})
	if err == nil || !strings.Contains(err.Error(), "Pass --probe") {
		t.Fatalf("error = %v", err)
	}
}
