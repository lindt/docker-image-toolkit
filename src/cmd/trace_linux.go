//go:build linux

/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os/exec"
	"runtime"
	"syscall"

	"github.com/u-root/u-root/pkg/strace"
	"golang.org/x/sys/unix"
)

const traceOptions = unix.PTRACE_O_TRACEEXEC |
	unix.PTRACE_O_TRACESYSGOOD |
	unix.PTRACE_O_EXITKILL |
	unix.PTRACE_O_TRACECLONE |
	unix.PTRACE_O_TRACEFORK |
	unix.PTRACE_O_TRACEVFORK

// tracedTask reads memory from a stopped tracee.
type tracedTask struct {
	pid int
}

func (t *tracedTask) Name() string {
	return fmt.Sprintf("[pid %d]", t.pid)
}

func (t *tracedTask) Read(addr strace.Addr, v any) (int, error) {
	size := binary.Size(v)
	if size <= 0 {
		return 0, fmt.Errorf("cannot read %T", v)
	}
	buf := make([]byte, size)
	n, err := unix.PtracePeekData(t.pid, uintptr(addr), buf)
	if n == 0 {
		return 0, err
	}
	if readErr := binary.Read(bytes.NewReader(buf[:n]), binary.NativeEndian, v); readErr != nil {
		return n, readErr
	}
	return n, err
}

type taskState struct {
	task              *tracedTask
	expectEnter       bool
	expectInitialStop bool
}

type cmdTracer struct {
	tasks    map[int]*taskState
	pending  map[int]unix.WaitStatus
	callback strace.EventCallback
}

func traceCmd(cmd *exec.Cmd, callback strace.EventCallback) error {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Ptrace = true

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := cmd.Start(); err != nil {
		return err
	}
	// Record the leader before the first syscall, so a timeout can stop it.
	tracedPIDs.Store(cmd.Process.Pid, struct{}{})

	pid, status, err := waitAny()
	if err != nil {
		return err
	}
	if pid != cmd.Process.Pid || status.TrapCause() != 0 {
		return fmt.Errorf("wait(pid=%d): got %v, want stopped process", pid, status)
	}
	if err := unix.PtraceSetOptions(pid, traceOptions); err != nil {
		return err
	}

	tracer := &cmdTracer{
		tasks:    map[int]*taskState{},
		pending:  map[int]unix.WaitStatus{},
		callback: callback,
	}
	tracer.tasks[pid] = &taskState{
		task:        &tracedTask{pid: pid},
		expectEnter: true,
	}
	if err := unix.PtraceSyscall(pid, 0); err != nil {
		return err
	}

	for {
		pid, status, err := waitAny()
		if err == unix.ECHILD {
			return nil
		}
		if err != nil {
			return err
		}
		if err := tracer.handle(pid, status); err != nil {
			return err
		}
	}
}

func waitAny() (int, unix.WaitStatus, error) {
	var status unix.WaitStatus
	pid, err := unix.Wait4(-1, &status, unix.WALL, nil)
	return pid, status, err
}

func (t *cmdTracer) handle(pid int, status unix.WaitStatus) error {
	state, ok := t.tasks[pid]
	if !ok {
		// A new thread can stop before the parent's clone event names it.
		if status.Stopped() {
			t.pending[pid] = status
		}
		return nil
	}

	var inject unix.Signal
	rec := &strace.TraceRecord{PID: pid}

	switch {
	case status.Exited() || status.Signaled():
		delete(t.tasks, pid)
		return nil
	case status.Stopped() && status.StopSignal() == syscall.SIGTRAP|0x80:
		event := &strace.SyscallEvent{}
		if err := unix.PtraceGetRegs(pid, &event.Regs); err != nil {
			return err
		}
		event.FillArgs()
		rec.Syscall = event
		if state.expectEnter {
			rec.Event = strace.SyscallEnter
			state.expectEnter = false
		} else {
			event.FillRet()
			rec.Event = strace.SyscallExit
			state.expectEnter = true
		}
	case status.Stopped() && status.StopSignal() == syscall.SIGTRAP &&
		(status.TrapCause() == unix.PTRACE_EVENT_CLONE ||
			status.TrapCause() == unix.PTRACE_EVENT_FORK ||
			status.TrapCause() == unix.PTRACE_EVENT_VFORK):
		child, err := unix.PtraceGetEventMsg(pid)
		if err != nil {
			return err
		}
		rec.Event = strace.NewChild
		rec.NewChild = &strace.NewChildEvent{PID: int(child)}
		t.addChild(int(child))
	case status.Stopped() && status.StopSignal() == syscall.SIGSTOP && state.expectInitialStop:
		// The kernel stops a new tracee with SIGSTOP. Injecting it group-stops
		// every thread in a JVM, so the first stop is continued with no signal.
		state.expectInitialStop = false
	case status.Stopped():
		inject = status.StopSignal()
	}

	if rec.Event != 0 && t.callback != nil {
		if err := t.callback(state.task, rec); err != nil {
			return err
		}
	}
	if _, still := t.tasks[pid]; !still {
		return nil
	}
	if err := unix.PtraceSyscall(pid, int(inject)); err != nil && err != unix.ESRCH {
		return err
	}
	return nil
}

func (t *cmdTracer) addChild(pid int) {
	if _, ok := t.tasks[pid]; ok {
		return
	}
	t.tasks[pid] = &taskState{
		task:              &tracedTask{pid: pid},
		expectEnter:       true,
		expectInitialStop: true,
	}
	_ = unix.PtraceSetOptions(pid, traceOptions)
	if status, ok := t.pending[pid]; ok {
		delete(t.pending, pid)
		_ = t.handle(pid, status)
	}
}
