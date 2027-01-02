//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/u-root/u-root/pkg/ldd"
	"github.com/u-root/u-root/pkg/strace"
	"golang.org/x/sys/unix"
)

var exportPath string = "/export"
var binaries []string
var directories []string
var probes []string
var configs []string
var verbose bool = false
var seenBinaries = map[string]struct{}{}
var seenConfigs = map[string]struct{}{}
var seenReads = map[string]struct{}{}
var seenWriteOnly = map[string]struct{}{}
var seenPrivilegedPorts = map[int]struct{}{}
var suppressVolumeReport bool
var includeRuntime bool
var reportOmissions bool
var tracedPIDs sync.Map

var InfoLogger *log.Logger = log.New(os.Stderr, "INFO: ", log.Ldate|log.Ltime)
var WarningLogger *log.Logger = log.New(os.Stderr, "WARNING: ", log.Ldate|log.Ltime)
var ErrorLogger *log.Logger = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime)

var exportCmd = &cobra.Command{
	Use:   "export [flags] -- command [arguments]",
	Short: "Copy the files a command needs",
	Long: `Run a command and copy the binaries, libraries, and files it uses
into --path. Copy that directory into a scratch image.
A file opened only for writing is not copied. Its directory is printed as a volume.
A file opened for reading and writing under /tmp, /var/tmp, /run, /var/run, /var/log, or /var/cache is left out the same way.
--runtime also copies certificates, zoneinfo, and name lookup files when they are installed.
--probe is retried until it exits 0, so a server can finish starting.`,
	Example: `  docker-image-toolkit export --path /export -- /usr/bin/my-program

  docker-image-toolkit export --path /export --binary /bin/sh --config /etc/myapp -- /usr/bin/my-program`,
	SilenceUsage: true,
	RunE:         runExport,
}

// traceGiveUp is how long a command may run without --probe before export stops it.
var traceGiveUp = 30 * time.Second

// probeGiveUp is how long --probe is retried while the server starts.
var probeGiveUp = 30 * time.Second
var probePause = 200 * time.Millisecond

func CopyRecursive(src, dst string) (err error) {
	sfi, err := os.Stat(src)
	if verbose {
		InfoLogger.Printf("huhu: %s\n", sfi)
	}
	if err != nil {
		// A traced command can create a file and delete it before we copy,
		// for example the JVM hsperfdata file.
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("cannot copy %q: %s. Pass --config for a file to keep, and --path to a writable directory", src, err)
	}
	target := filepath.Join(dst, src)
	if sfi.Mode().IsRegular() {
		os.MkdirAll(path.Dir(target), os.ModePerm)
		if err := CopyFile(src, target); err != nil {
			return fmt.Errorf("cannot copy %q: %s. Pass --path to a writable directory", src, err)
		}
		return nil
	} else if sfi.Mode().IsDir() {
		if err := CopyDirectory(src, target); err != nil {
			return fmt.Errorf("cannot copy %q: %s. Pass --config with a directory, and --path to a writable directory", src, err)
		}
		return nil
	}
	return fmt.Errorf("cannot copy %q: not a regular file or directory. Pass --config with a file or directory", src)
}

func CopyFile(src, dst string) (err error) {
	if verbose {
		InfoLogger.Printf("copy %s to %s\n", src, dst)
	}
	sfi, err := os.Stat(src)
	if err != nil {
		return
	}
	if !sfi.Mode().IsRegular() {
		// cannot copy non-regular files (e.g., directories,
		// symlinks, devices, etc.)
		return fmt.Errorf("CopyFile: non-regular source file %s (%q)", sfi.Name(), sfi.Mode().String())
	}
	dfi, err := os.Stat(dst)
	if err != nil {
		if !os.IsNotExist(err) {
			return
		}
	} else {
		if !(dfi.Mode().IsRegular()) {
			return fmt.Errorf("CopyFile: non-regular destination file %s (%q)", dfi.Name(), dfi.Mode().String())
		}
		if os.SameFile(sfi, dfi) {
			return
		}
	}
	if err = os.Link(src, dst); err == nil {
		return nil
	}
	if err = copyFileContents(src, dst); err != nil {
		return err
	}
	// A content copy does not keep the source mode. Overlay mounts reject
	// the hardlink above, which would otherwise leave executables unrunnable.
	if info, statErr := os.Stat(src); statErr == nil {
		return os.Chmod(dst, info.Mode().Perm())
	}
	return nil
}

// copyFileContents copies the contents of the file named src to the file named
// by dst. The file will be created if it does not already exist. If the
// destination file exists, all it's contents will be replaced by the contents
// of the source file.
func copyFileContents(src, dst string) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return
	}
	defer func() {
		cerr := out.Close()
		if err == nil {
			err = cerr
		}
	}()
	if _, err = io.Copy(out, in); err != nil {
		return
	}
	err = out.Sync()
	return
}

func runExport(cmd *cobra.Command, args []string) error {
	if len(args) == 0 && len(binaries) == 0 && len(configs) == 0 {
		return fmt.Errorf("nothing to export: pass a command after --, or set --binary or --config")
	}
	if os.Getenv(reportOmissionsEnv) == "1" {
		reportOmissions = true
	}
	return exeee(args)
}

func exeee(args []string) error {

	if verbose {
		InfoLogger.Printf("parameters (binaries: %v, directories: %v, configs: %v, remains: %v, probes: %v, verbose: %v)\n",
			strings.Join(binaries, ", "), strings.Join(directories, ", "), strings.Join(configs, ", "), strings.Join(args, ", "), strings.Join(probes, ", "), verbose)
	}

	err := os.MkdirAll(exportPath, os.ModePerm)
	if err != nil {
		return fmt.Errorf("cannot create %q: %s. Pass --path to a writable directory", exportPath, err)
	}

	requested := map[string]struct{}{}
	for _, pp := range configs {
		requested[pp] = struct{}{}
	}
	seenReads = map[string]struct{}{}
	seenWriteOnly = map[string]struct{}{}
	seenPrivilegedPorts = map[int]struct{}{}

	if len(args) > 0 {
		if len(probes) > len(args) {
			return fmt.Errorf("passed %d --probe values for %d arguments. Pass one --probe for each command after --", len(probes), len(args))
		}
		for index, command := range splitByDelimiter(args, "--") {
			if len(command) == 0 {
				return fmt.Errorf("missing command after --. Pass the program after --, for example -- /usr/bin/my-program")
			}

			var probe string = ""
			if index < len(probes) {
				probe = probes[index]
			}

			wg, errCh := startTrace(command, false)
			stopped := false
			if probe != "" {
				if err := runProbeUntilReady(probe); err != nil {
					waitUntil(wg, 0)
					<-errCh
					return err
				}
				// A probe exercises a long-running server. Once it finishes, give
				// the server a moment to exit on its own, then stop it so export can finish.
				stopped = waitUntil(wg, 2*time.Second)
			} else {
				stopped = waitUntil(wg, traceGiveUp)
			}
			traceErr := <-errCh
			if probe == "" && stopped {
				return fmt.Errorf("%q is still running. Pass --probe with a shell command that exercises it, for example --probe 'curl --fail http://127.0.0.1/'", command[0])
			}
			if traceErr != nil {
				return traceErr
			}
		}
	}

	dropWriteOnlyCopies(requested)
	if includeRuntime {
		addRuntime()
	}
	for _, pp := range configs {
		if err := CopyRecursive(pp, exportPath); err != nil {
			return err
		}
	}

	for _, pp := range binaries {
		copyBinary(pp, exportPath)
	}

	for _, pp := range directories {
		os.MkdirAll(filepath.Join(exportPath, pp), os.ModePerm)
	}
	if err := publishVolumes(); err != nil {
		return err
	}
	if reportOmissions {
		if err := printOmissions(); err != nil {
			return err
		}
	}
	if os.Getenv(imageUserEnv) != "" {
		fmt.Fprint(os.Stdout, userNotes())
	}
	return nil
}

func startTrace(command []string, forwardOutput bool) (*sync.WaitGroup, <-chan error) {
	var wg sync.WaitGroup
	wg.Add(1)
	errCh := make(chan error, 1)
	clearTracedPIDs()
	go func() {
		defer wg.Done()
		errCh <- traceCommand(command, forwardOutput)
	}()
	return &wg, errCh
}

// runProbeUntilReady runs the probe until it exits 0. A server is often still
// binding its port when the first attempt runs, and that attempt's files are
// not the ones the next request opens.
func runProbeUntilReady(probe string) error {
	if _, err := os.Stat("/bin/sh"); err != nil {
		return fmt.Errorf("cannot run the probe. This image has no /bin/sh. Pass --probe on an image that can run a shell command")
	}
	deadline := time.Now().Add(probeGiveUp)
	var last bytes.Buffer
	for {
		last.Reset()
		cmd := exec.Command("/bin/sh", "-c", probe)
		cmd.Stdout = &last
		cmd.Stderr = &last
		err := cmd.Run()
		if err == nil {
			_, _ = os.Stdout.Write(last.Bytes())
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("probe did not succeed. Pass --probe with a command that exits 0 once the server is up, for example --probe 'curl --fail http://127.0.0.1/'")
		}
		time.Sleep(probePause)
	}
}

// waitUntil waits for the trace to finish. After limit it stops the traced
// processes and reports that it had to stop them.
func waitUntil(wg *sync.WaitGroup, limit time.Duration) bool {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return false
	case <-time.After(limit):
		stopTracedProcesses()
		<-done
		return true
	}
}

func clearTracedPIDs() {
	tracedPIDs.Range(func(key, _ any) bool {
		tracedPIDs.Delete(key)
		return true
	})
}

func stopTracedProcesses() {
	tracedPIDs.Range(func(key, _ any) bool {
		pid, ok := key.(int)
		if !ok || pid <= 0 {
			return true
		}
		// The tracee is usually stopped inside ptrace. SIGTERM stays queued
		// until the tracer continues it, so kill the task directly.
		_ = syscall.Kill(-pid, syscall.SIGKILL)
		_ = syscall.Kill(pid, syscall.SIGKILL)
		return true
	})
}

func traceCommand(command []string, forwardOutput bool) error {
	if verbose {
		InfoLogger.Printf("execute %v\n", strings.Join(command, " "))
	}
	path, err := exec.LookPath(command[0])
	if err != nil {
		return fmt.Errorf("could not find %q. Pass a command that exists after --", command[0])
	}
	if err := rejectForeignTrace(path); err != nil {
		return err
	}
	appendBinary(path)
	includeShebang(path)
	cmd := exec.Command(command[0], command[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	cmd.Stdin = os.Stdin
	if verbose || forwardOutput {
		cmd.Stderr = os.Stderr
		cmd.Stdout = os.Stdout
	}
	if err := runAndCollectTrace(cmd); err != nil {
		return fmt.Errorf("tracing %q failed: %s. Pass the program after -- on the same machine, or pass --probe when it stays running", command[0], err)
	}
	return nil
}

func CopyDirectory(scrDir, dest string) error {
	entries, err := os.ReadDir(scrDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		sourcePath := filepath.Join(scrDir, entry.Name())
		destPath := filepath.Join(dest, entry.Name())

		fileInfo, err := os.Stat(sourcePath)
		if err != nil {
			return err
		}

		stat, ok := fileInfo.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("failed to get raw syscall.Stat_t data for '%s'", sourcePath)
		}

		switch fileInfo.Mode() & os.ModeType {
		case os.ModeDir:
			if err := CreateIfNotExists(destPath, 0755); err != nil {
				return err
			}
			if err := CopyDirectory(sourcePath, destPath); err != nil {
				return err
			}
		case os.ModeSymlink:
			if err := CopySymLink(sourcePath, destPath); err != nil {
				return err
			}
		default:
			os.MkdirAll(path.Dir(destPath), os.ModePerm)
			if err := Copy(sourcePath, destPath); err != nil {
				return err
			}
		}

		// A non-root copy cannot keep root's owner. The bytes and mode are
		// already in place, which is what the scratch image needs.
		if err := os.Lchown(destPath, int(stat.Uid), int(stat.Gid)); err != nil && !ownershipDenied(err) {
			return err
		}

		isSymlink := entry.Type()&os.ModeSymlink != 0
		if !isSymlink {
			if err := os.Chmod(destPath, fileInfo.Mode()); err != nil {
				return err
			}
		}
	}
	return nil
}

func ownershipDenied(err error) bool {
	return errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES)
}

func Copy(srcFile, dstFile string) error {
	out, err := os.Create(dstFile)
	if err != nil {
		return err
	}

	defer out.Close()

	in, err := os.Open(srcFile)
	if err != nil {
		return err
	}
	defer in.Close()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}
	if info, statErr := os.Stat(srcFile); statErr == nil {
		return os.Chmod(dstFile, info.Mode().Perm())
	}
	return nil
}

func Exists(filePath string) bool {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return false
	}

	return true
}

func CreateIfNotExists(dir string, perm os.FileMode) error {
	if Exists(dir) {
		return nil
	}

	if err := os.MkdirAll(dir, perm); err != nil {
		return fmt.Errorf("failed to create directory: '%s', error: '%s'", dir, err.Error())
	}

	return nil
}

func CopySymLink(source, dest string) error {
	link, err := os.Readlink(source)
	if err != nil {
		return err
	}
	return os.Symlink(link, dest)
}

func isReading(val uint64) bool {
	v := val & syscall.O_ACCMODE
	return v == syscall.O_RDONLY || v == syscall.O_RDWR
}

func isWriteOnly(val uint64) bool {
	return val&syscall.O_ACCMODE == syscall.O_WRONLY
}

// scratchReadWrite is a read-write open under a directory that exists to be
// written at runtime. The bytes from this run are not part of the program.
func scratchReadWrite(flags uint64, path string) bool {
	if flags&syscall.O_ACCMODE != syscall.O_RDWR {
		return false
	}
	clean := filepath.Clean(path)
	for _, dir := range []string{"/tmp", "/var/tmp", "/run", "/var/run", "/var/log", "/var/cache"} {
		if clean == dir || strings.HasPrefix(clean, dir+"/") {
			return true
		}
	}
	return false
}

func isDirectory(val uint64) bool {
	return val&uint64(syscall.O_DIRECTORY) != 0
}

// RecordSysCallTraces collects files opened or executed by the traced process.
// Reads that fail are skipped: after execve the previous address space is gone,
// and short-lived paths may already have disappeared.
func RecordSysCallTraces() strace.EventCallback {
	return func(t strace.Task, record *strace.TraceRecord) error {
		if record.PID > 0 {
			tracedPIDs.Store(record.PID, struct{}{})
		}
		if record.NewChild != nil && record.NewChild.PID > 0 {
			tracedPIDs.Store(record.NewChild.PID, struct{}{})
		}
		if record.Syscall == nil {
			return nil
		}
		switch record.Event {
		case strace.SyscallEnter:
			if record.Syscall.Sysno == unix.SYS_EXECVE {
				recordExec(t, record)
			}
		case strace.SyscallExit:
			sysno := record.Syscall.Sysno
			if pathArg, flagsArg, ok := openSyscall(sysno); ok {
				recordOpen(t, record, pathArg, flagsArg)
			} else if pathArg, ok := accessSyscall(sysno); ok {
				recordAccess(t, record, pathArg)
			} else if pathArg, ok := statSyscall(sysno); ok {
				recordExistingFile(t, record, pathArg)
			} else if sysno == unix.SYS_BIND {
				recordBind(t, record)
			}
		}
		return nil
	}
}

func recordBind(t strace.Task, record *strace.TraceRecord) {
	if int64(record.Syscall.Ret[0].Int()) != 0 {
		return
	}
	var buf [4]byte
	if _, err := t.Read(record.Syscall.Args[1].Pointer(), &buf); err != nil {
		return
	}
	family, port, ok := portFromSockaddr(buf[:])
	if !ok {
		return
	}
	noteBind(family, port)
}

// portFromSockaddr reads sockaddr_in and sockaddr_in6. The family is host
// order and the port is network order.
func portFromSockaddr(buf []byte) (family, port uint16, ok bool) {
	if len(buf) < 4 {
		return 0, 0, false
	}
	return binary.LittleEndian.Uint16(buf[0:2]), binary.BigEndian.Uint16(buf[2:4]), true
}

func noteBind(family, port uint16) {
	if family != unix.AF_INET && family != unix.AF_INET6 {
		return
	}
	if port > 0 && port < 1024 {
		seenPrivilegedPorts[int(port)] = struct{}{}
	}
}

func userNotes() string {
	var b strings.Builder
	ports := make([]int, 0, len(seenPrivilegedPorts))
	for port := range seenPrivilegedPorts {
		ports = append(ports, port)
	}
	sort.Ints(ports)
	for _, port := range ports {
		fmt.Fprintf(&b, "port %d is below 1024. Use a higher port, or add --cap-add NET_BIND_SERVICE to the run command.\n", port)
	}
	for _, line := range setuidCopies(exportPath) {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

func setuidCopies(root string) []string {
	var found []string
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || !info.Mode().IsRegular() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil || rel == "." {
			return nil
		}
		name := "/" + filepath.ToSlash(rel)
		if info.Mode()&os.ModeSetuid != 0 {
			found = append(found, "setuid file "+name+" is still in the image. The run command keeps it from changing user.")
		}
		if info.Mode()&os.ModeSetgid != 0 {
			found = append(found, "setgid file "+name+" is still in the image. The run command keeps it from changing user.")
		}
		return nil
	})
	sort.Strings(found)
	return found
}

func readUserPath(t strace.Task, addr strace.Addr) (string, bool) {
	path, err := strace.ReadString(t, addr, unix.PathMax)
	if err != nil || path == "" || path == "<nil>" {
		return "", false
	}
	return path, true
}

func resolveTracedPath(pid int, path string) string {
	if !strings.HasPrefix(path, "/") {
		if found, err := exec.LookPath(path); err == nil {
			path = found
		} else if cwd, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid)); err == nil {
			path = filepath.Join(cwd, path)
		}
	}
	return path
}

func recordExec(t strace.Task, record *strace.TraceRecord) {
	path, ok := readUserPath(t, record.Syscall.Args[0].Pointer())
	if !ok {
		return
	}
	path = resolveTracedPath(record.PID, path)
	if _, err := os.Stat(path); err != nil {
		return
	}
	appendBinary(path)
	includeShebang(path)
}

func recordOpen(t strace.Task, record *strace.TraceRecord, pathArg, flagsArg int) {
	ret := int64(record.Syscall.Ret[0].Int())
	flags := uint64(record.Syscall.Args[flagsArg].Uint64())
	if ret <= 0 || isDirectory(flags) {
		return
	}
	path, ok := readUserPath(t, record.Syscall.Args[pathArg].Pointer())
	if !ok {
		return
	}
	path = resolveTracedPath(record.PID, path)
	if isWriteOnly(flags) || scratchReadWrite(flags, path) {
		noteWriteOnly(path)
		return
	}
	if !isReading(flags) {
		return
	}
	noteRead(path)
	rememberFile(path)
}

func recordAccess(t strace.Task, record *strace.TraceRecord, pathArg int) {
	recordExistingFile(t, record, pathArg)
}

func recordExistingFile(t strace.Task, record *strace.TraceRecord, pathArg int) {
	if int64(record.Syscall.Ret[0].Int()) != 0 {
		return
	}
	path, ok := readUserPath(t, record.Syscall.Args[pathArg].Pointer())
	if !ok {
		return
	}
	rememberFile(resolveTracedPath(record.PID, path))
}

func isPidRuntimePath(path string) bool {
	base := filepath.Base(path)
	return strings.HasSuffix(base, ".pid") && (strings.HasPrefix(path, "/run/") || strings.HasPrefix(path, "/var/run/"))
}

func ignoredExportPath(path string) bool {
	base := filepath.Base(path)
	if strings.HasSuffix(base, ".pyc") || strings.HasSuffix(base, ".pyo") {
		return true
	}
	if strings.Contains(path, "/__pycache__/") {
		return true
	}
	return isPidRuntimePath(path)
}

func noteRead(path string) {
	seenReads[path] = struct{}{}
	delete(seenWriteOnly, path)
}

func noteWriteOnly(path string) {
	if path == "" || skipVolumePath(path) {
		return
	}
	if _, read := seenReads[path]; read {
		return
	}
	seenWriteOnly[path] = struct{}{}
}

func skipVolumePath(path string) bool {
	if path == "" || path == "/" {
		return true
	}
	for _, prefix := range []string{"/dev", "/proc", "/sys"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	root := strings.TrimRight(exportPath, "/")
	return root != "" && (path == root || strings.HasPrefix(path, root+"/"))
}

func rememberFile(path string) {
	if ignoredExportPath(path) {
		// A pid file is created for the run and must stay writable.
		if isPidRuntimePath(path) {
			seenWriteOnly[path] = struct{}{}
		}
		return
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return
	}
	if info.Mode().IsRegular() {
		appendPath(path)
	}
}

func runAndCollectTrace(cmd *exec.Cmd) error {
	if verbose {
		InfoLogger.Printf("running %v\n", cmd)
	}
	// Our loop, not u-root's Trace: a JVM clone can stop before its parent
	// event is delivered, and wait(2) without __WALL misses those threads.
	return traceCmd(cmd, RecordSysCallTraces())
}

// includeShebang copies the interpreter of a script. The kernel loads that
// interpreter without a second execve, so the trace never names it.
func includeShebang(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	buf := make([]byte, 256)
	n, _ := file.Read(buf)
	text := string(buf[:n])
	if !strings.HasPrefix(text, "#!") {
		return
	}
	line, _, _ := strings.Cut(text, "\n")
	interp, arg, ok := parseShebang(line)
	if !ok {
		return
	}
	appendBinary(resolveProgram(interp))
	if filepath.Base(interp) == "env" {
		if program := programAfterEnvOptions(arg); program != "" {
			appendBinary(resolveProgram(program))
		}
	}
}

// parseShebang matches the kernel. The first token is the interpreter.
// The rest of the line is one argument, and quotes are not special.
func parseShebang(line string) (interp, arg string, ok bool) {
	line = strings.TrimPrefix(line, "#!")
	line = strings.Trim(line, " \t\r\n")
	if line == "" {
		return "", "", false
	}
	i := strings.IndexAny(line, " \t")
	if i < 0 {
		return line, "", true
	}
	interp = line[:i]
	arg = strings.Trim(line[i+1:], " \t\r\n")
	return interp, arg, true
}

// programAfterEnvOptions is the program env will execute. A leading option
// such as -S is env's own flag, not the program.
func programAfterEnvOptions(arg string) string {
	for _, field := range strings.Fields(arg) {
		if strings.HasPrefix(field, "-") {
			continue
		}
		return field
	}
	return ""
}

func resolveProgram(program string) string {
	if strings.Contains(program, "/") {
		if abs, err := filepath.Abs(program); err == nil {
			return abs
		}
		return program
	}
	if found, err := exec.LookPath(program); err == nil {
		return found
	}
	return program
}

func appendBinary(path string) {
	if _, ok := seenBinaries[path]; ok {
		return
	}
	fileInfo, err := os.Stat(path)
	if err != nil {
		return
	}
	if fileInfo.IsDir() {
		seenBinaries[path] = struct{}{}
		directories = append(directories, path)
	} else if fileInfo.Mode().IsRegular() {
		seenBinaries[path] = struct{}{}
		binaries = append(binaries, path)
	}
}

func dropWriteOnlyCopies(requested map[string]struct{}) {
	kept := make([]string, 0, len(configs))
	for _, pp := range configs {
		if _, asked := requested[pp]; !asked {
			if _, writeOnly := seenWriteOnly[pp]; writeOnly {
				if _, read := seenReads[pp]; !read {
					continue
				}
			}
		}
		kept = append(kept, pp)
	}
	configs = kept
}

// volumeDirectories is the parent of each write-only file. A volume has to be
// a directory: mounting the file path itself makes Docker create a directory
// there, and the program then cannot write the file.
func volumeDirectories(files map[string]struct{}) []string {
	dirs := map[string]struct{}{}
	for file := range files {
		dir := filepath.Clean(filepath.Dir(file))
		if dir == "." || skipVolumePath(dir) {
			continue
		}
		dirs[dir] = struct{}{}
	}
	list := make([]string, 0, len(dirs))
	for dir := range dirs {
		covered := false
		for other := range dirs {
			if other != dir && strings.HasPrefix(dir, other+"/") {
				covered = true
				break
			}
		}
		if !covered {
			list = append(list, dir)
		}
	}
	sort.Strings(list)
	return list
}

func publishVolumes() error {
	volumes := volumeDirectories(seenWriteOnly)
	for _, dir := range volumes {
		dest := filepath.Join(exportPath, dir)
		if err := os.MkdirAll(dest, os.ModePerm); err != nil {
			return fmt.Errorf("cannot create %q: %s. Pass --path to a writable directory", dest, err)
		}
	}
	if len(volumes) == 0 || suppressVolumeReport {
		return nil
	}
	fmt.Fprintln(os.Stdout, "volumes:")
	for _, dir := range volumes {
		fmt.Fprintln(os.Stdout, dir)
	}
	return nil
}

func appendPath(path string) {
	if _, ok := seenConfigs[path]; ok {
		return
	}
	fileInfo, err := os.Stat(path)
	if err != nil {
		return
	}
	if fileInfo.IsDir() {
		seenConfigs[path] = struct{}{}
		directories = append(directories, path)
	} else if fileInfo.Mode().IsRegular() {
		seenConfigs[path] = struct{}{}
		configs = append(configs, path)
	}
}

// dependencyClosure returns src, any symlink targets, and shared libraries.
func dependencyClosure(src string) []string {
	seen := map[string]struct{}{}
	var ordered []string

	var add func(string)
	add = func(p string) {
		if p == "" {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		ordered = append(ordered, p)

		target, err := os.Readlink(p)
		if err == nil {
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(p), target)
			}
			add(target)
			return
		}

		deps, err := ldd.FList(p)
		if err != nil {
			WarningLogger.Printf("ldd failed, but continue: %s: %s\n", p, err)
			return
		}
		for _, dep := range deps {
			add(dep)
		}
	}

	add(src)
	return ordered
}

func copyBinary(src, dst string) {
	for _, name := range dependencyClosure(src) {
		copyFileEasy(name, dst)
	}
}

func copyFileEasy(src, pathbb string) {
	target := filepath.Join(pathbb, src)
	os.MkdirAll(path.Dir(target), os.ModePerm)
	CopyFile(src, target)
}

func init() {
	rootCmd.AddCommand(exportCmd)

	exportCmd.PersistentFlags().StringVar(&exportPath, "path", "/export", "directory that receives the minimized filesystem")
	exportCmd.PersistentFlags().StringArrayVarP(&binaries, "binary", "b", binaries, "executable to copy with its libraries")
	exportCmd.PersistentFlags().StringArrayVarP(&configs, "config", "c", configs, "file or directory to copy unchanged")
	exportCmd.PersistentFlags().StringArrayVarP(&probes, "probe", "", probes, "shell command to run while tracing, retried until it succeeds")
	exportCmd.PersistentFlags().BoolVar(&includeRuntime, "runtime", false, "copy certificates, zoneinfo, and name lookup files")
	exportCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "", false, "log every file copied")
}
