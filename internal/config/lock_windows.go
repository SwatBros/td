//go:build windows

package config

import (
	"golang.org/x/sys/windows"
)

func lock(fd int) error {
	h := windows.Handle(fd)
	ol := new(windows.Overlapped)
	return windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, ol)
}

func unlock(fd int) error {
	h := windows.Handle(fd)
	ol := new(windows.Overlapped)
	return windows.UnlockFileEx(h, 0, 1, 0, ol)
}
