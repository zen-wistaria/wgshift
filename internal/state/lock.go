package state

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/gofrs/flock"
)

// Lock wraps the advisory session lock (run.lock). The lock being held, not
// the file contents, determines whether a session is active (E-04, FR-004,
// FR-011).
type Lock struct {
	path string
	fl   *flock.Flock
}

// NewLock returns a Lock backed by the lock file at path. The path is chosen
// by the caller.
func NewLock(path string) *Lock {
	return &Lock{path: path, fl: flock.New(path)}
}

// Path returns the lock file path.
func (l *Lock) Path() string { return l.path }

// Acquire takes the exclusive session lock without blocking. It returns
// error[run_active] when another holder already owns it (FR-004 AC3).
func (l *Lock) Acquire() error {
	ok, err := l.fl.TryLock()
	if err != nil {
		return fmt.Errorf("acquire session lock %s: %w", l.path, err)
	}
	if !ok {
		return errf(CodeRunActive, "another run session is active")
	}
	return nil
}

// Release releases the session lock. It is safe to call when not held.
func (l *Lock) Release() error {
	if err := l.fl.Unlock(); err != nil {
		return fmt.Errorf("release session lock %s: %w", l.path, err)
	}
	return nil
}

// Held reports whether the session lock is currently held by this Lock or by
// another holder. It probes without creating the lock file, so read-only
// callers such as status do not touch the data directory.
func (l *Lock) Held() (bool, error) {
	if l.fl.Locked() {
		return true, nil
	}
	probe := flock.New(l.path, flock.SetFlag(os.O_RDONLY))
	ok, err := probe.TryLock()
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("check session lock %s: %w", l.path, err)
	}
	if !ok {
		return true, nil
	}
	if err := probe.Unlock(); err != nil {
		return false, fmt.Errorf("release probe session lock %s: %w", l.path, err)
	}
	return false, nil
}
