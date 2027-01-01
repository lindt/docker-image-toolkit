//go:build linux && !amd64

/*
Copyright © 2025 Manitaro
*/
package cmd

import "golang.org/x/sys/unix"

func openSyscall(sysno int) (pathArg, flagsArg int, ok bool) {
	if sysno == unix.SYS_OPENAT {
		return 1, 2, true
	}
	return 0, 0, false
}

func statSyscall(sysno int) (pathArg int, ok bool) {
	if sysno == unix.SYS_NEWFSTATAT {
		return 1, true
	}
	return 0, false
}

func accessSyscall(sysno int) (pathArg int, ok bool) {
	if sysno == unix.SYS_FACCESSAT {
		return 1, true
	}
	return 0, false
}
