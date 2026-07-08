//go:build !windows

package filelock

import (
	"errors"
	"os"
	"syscall"
	"time"
)

const lockRetryInterval = 50 * time.Millisecond

func lockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
}

func lockFileNB(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

func unlockFile(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}

// LockWithTimeout acquires the lock like Lock, but gives up after d
// and returns ErrLockTimeout.
func LockWithTimeout(path string, d time.Duration) (unlock func() error, err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, lockFileMode) //nolint:gosec // lock file path from trusted source
	if err != nil {
		return nil, err
	}

	deadline := time.Now().Add(d)
	for {
		lErr := lockFileNB(f)
		if lErr == nil {
			return unlockCloser(f), nil
		}
		if !isBlockingError(lErr) {
			_ = f.Close()
			return nil, err
		}
		if time.Now().After(deadline) {
			_ = f.Close()
			return nil, ErrLockTimeout
		}
		time.Sleep(lockRetryInterval)
	}
}

func isBlockingError(err error) bool {
	return errors.Is(err, syscall.EAGAIN)
}
