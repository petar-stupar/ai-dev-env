//go:build !windows

package config

import (
	"errors"
	"os"
	"syscall"
)

// lockFile takes an exclusive flock on f. With wait false it does not block
// and reports busy when another process holds the lock.
func lockFile(f *os.File, wait bool) (busy bool, err error) {
	how := syscall.LOCK_EX
	if !wait {
		how |= syscall.LOCK_NB
	}
	err = syscall.Flock(int(f.Fd()), how)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return true, nil
	}
	return false, err
}

func unlockFile(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }
