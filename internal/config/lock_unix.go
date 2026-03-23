//go:build !windows

package config

import "syscall"

func lock(fd int) error {
	return syscall.Flock(fd, syscall.LOCK_EX)
}

func unlock(fd int) error {
	return syscall.Flock(fd, syscall.LOCK_UN)
}
