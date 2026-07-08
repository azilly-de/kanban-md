//go:build windows

package filelock

import (
	"os"
	"time"

	"golang.org/x/sys/windows"
)

const lockRetryInterval = 50 * time.Millisecond

func lockFile(f *os.File) error {
	return lockFileRetry(f)
}

// lockFileNB tries once and returns immediately. On Windows this is
// the same as lockFileRetry (LockFileEx with LOCKFILE_FAIL_IMMEDIATELY
// never blocks the calling thread).
func lockFileNB(f *os.File) error {
	return lockFileRetry(f)
}

func lockFileRetry(f *os.File) error {
	ol := new(windows.Overlapped)
	for {
		err := windows.LockFileEx(
			windows.Handle(f.Fd()),
			windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
			0, // reserved
			1, // lock 1 byte
			0, // high word
			ol,
		)
		if err == nil {
			return nil
		}
		if err != windows.ERROR_LOCK_VIOLATION {
			return err
		}
		time.Sleep(lockRetryInterval)
	}
}

func unlockFile(f *os.File) error {
	ol := new(windows.Overlapped)
	return windows.UnlockFileEx(
		windows.Handle(f.Fd()),
		0, // reserved
		1, // unlock 1 byte
		0, // high word
		ol,
	)
}

func isBlockingError(err error) bool {
	return err == windows.ERROR_LOCK_VIOLATION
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
			return nil, lErr
		}
		if time.Now().After(deadline) {
			_ = f.Close()
			return nil, ErrLockTimeout
		}
		time.Sleep(lockRetryInterval)
	}
}
