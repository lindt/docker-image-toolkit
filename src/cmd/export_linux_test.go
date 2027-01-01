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

func TestServerWithoutProbeNamesWhatToPass(t *testing.T) {
	isolateExport(t)
	traceGiveUp = 200 * time.Millisecond
	err := exeee([]string{"sleep", "30"})
	if err == nil || !strings.Contains(err.Error(), "Pass --probe") {
		t.Fatalf("error = %v", err)
	}
}
