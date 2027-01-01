//go:build linux && amd64

/*
Copyright © 2025 Manitaro
*/
package cmd

import "golang.org/x/sys/unix"

func openSyscall(sysno int) (pathArg, flagsArg int, ok bool) {
	switch sysno {
	case unix.SYS_OPEN:
		return 0, 1, true
	case unix.SYS_OPENAT:
		return 1, 2, true
	default:
		return 0, 0, false
	}
}

func statSyscall(sysno int) (pathArg int, ok bool) {
	switch sysno {
	case unix.SYS_STAT:
		return 0, true
	case unix.SYS_NEWFSTATAT:
		return 1, true
	default:
		return 0, false
	}
}

func accessSyscall(sysno int) (pathArg int, ok bool) {
	switch sysno {
	case unix.SYS_ACCESS:
		return 0, true
	case unix.SYS_FACCESSAT:
		return 1, true
	default:
		return 0, false
	}
}
