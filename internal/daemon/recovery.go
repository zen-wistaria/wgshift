package daemon

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"wg-out-change/internal/state"
)

// CleanupStale removes the address and owned routes recorded in a stale
// RunSession (FR-011). It acquires the session lock without blocking, so an
// active session yields error[run_active]; callers must not already hold the
// lock. It sends no network command when no session file exists and does not
// touch PoolState so the caller (e.g. reset) can decide how to update it.
func CleanupStale(ctx context.Context, opts Options) (retErr error) {
	d, err := New(opts)
	if err != nil {
		return err
	}
	lock := state.NewLock(d.lockPath)
	if err := lock.Acquire(); err != nil {
		return err
	}
	defer func() {
		if err := lock.Release(); err != nil && retErr == nil {
			retErr = &Error{
				Code:    CodeCleanupFailed,
				Message: fmt.Sprintf("lepas lock sesi: %v", err),
			}
		}
	}()

	sess, err := state.LoadRunSession(d.sessionPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	if sess.ActiveAddress != nil {
		loopback, err := d.runner.LoopbackInterface()
		if err != nil {
			return d.interfaceError("cari interface loopback", err)
		}
		d.loopback = loopback
	}
	return d.reconcileSession(ctx, sess)
}
