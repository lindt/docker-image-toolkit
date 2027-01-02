//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Paths are variables so tests can point them at fixtures.
var (
	procSelfMaps = "/proc/self/maps"
	procPID1Exe  = "/proc/1/exe"
)

// emulators are user-mode translators. ptrace under them hangs or drops threads.
var emulators = []string{
	"qemu-x86_64",
	"qemu-aarch64",
	"qemu-arm",
	"qemu-i386",
	"rosetta",
}

func rejectForeignTrace(path string) error {
	if name := emulationName(); name != "" {
		return fmt.Errorf("this linux/%s toolkit is running under %s, so ptrace cannot trace this image. Build linux/amd64 on a native amd64 runner and linux/arm64 on a native arm64 runner", runtime.GOARCH, name)
	}
	arch, ok, err := programArch(path)
	if err != nil || !ok || arch == runtime.GOARCH {
		return err
	}
	return fmt.Errorf("%q is linux/%s and this toolkit is linux/%s. ptrace only works when they match. Build linux/amd64 on a native amd64 runner and linux/arm64 on a native arm64 runner", path, arch, runtime.GOARCH)
}

func emulationName() string {
	text := ""
	if target, err := os.Readlink(procPID1Exe); err == nil {
		text = target + "\n"
	}
	if maps, err := os.ReadFile(procSelfMaps); err == nil {
		text += string(maps)
	}
	text = strings.ToLower(text)
	for _, name := range emulators {
		if strings.Contains(text, name) {
			return name
		}
	}
	return ""
}

func programArch(path string) (string, bool, error) {
	arch, ok, err := elfArch(path)
	if err != nil || ok {
		return arch, ok, err
	}
	interp, ok := shebangInterpreter(path)
	if !ok {
		return "", false, nil
	}
	return elfArch(resolveProgram(interp))
}

func shebangInterpreter(path string) (string, bool) {
	file, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer file.Close()
	buf := make([]byte, 256)
	n, _ := file.Read(buf)
	text := string(buf[:n])
	if !strings.HasPrefix(text, "#!") {
		return "", false
	}
	line, _, _ := strings.Cut(text, "\n")
	interp, arg, ok := parseShebang(line)
	if !ok {
		return "", false
	}
	if filepath.Base(interp) == "env" {
		if program := programAfterEnvOptions(arg); program != "" {
			return program, true
		}
	}
	return interp, true
}

func elfArch(path string) (string, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer file.Close()
	var hdr [20]byte
	if _, err := io.ReadFull(file, hdr[:]); err != nil {
		return "", false, nil
	}
	if hdr[0] != 0x7f || hdr[1] != 'E' || hdr[2] != 'L' || hdr[3] != 'F' {
		return "", false, nil
	}
	var machine uint16
	switch hdr[5] {
	case 1:
		machine = binary.LittleEndian.Uint16(hdr[18:20])
	case 2:
		machine = binary.BigEndian.Uint16(hdr[18:20])
	default:
		return "", false, nil
	}
	switch machine {
	case 62:
		return "amd64", true, nil
	case 183:
		return "arm64", true, nil
	case 3:
		return "386", true, nil
	case 40:
		return "arm", true, nil
	default:
		return "", false, nil
	}
}
