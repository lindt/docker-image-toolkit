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
	oldGiveUp := traceGiveUp
	t.Cleanup(func() {
		exportPath = oldPath
		binaries = oldBinaries
		configs = oldConfigs
		probes = oldProbes
		directories = oldDirectories
		seenBinaries = oldSeenBinaries
		seenConfigs = oldSeenConfigs
		traceGiveUp = oldGiveUp
	})
	exportPath = t.TempDir()
	binaries = nil
	configs = nil
	probes = nil
	directories = nil
	seenBinaries = map[string]struct{}{}
	seenConfigs = map[string]struct{}{}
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

func TestServerWithoutProbeNamesWhatToPass(t *testing.T) {
	isolateExport(t)
	traceGiveUp = 200 * time.Millisecond
	err := exeee([]string{"sleep", "30"})
	if err == nil || !strings.Contains(err.Error(), "Pass --probe") {
		t.Fatalf("error = %v", err)
	}
}
