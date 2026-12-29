package state

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// FR-004 AC3: the session lock rejects a second holder and succeeds after release.
func TestLock_FR004_RejectsSecondHolder(t *testing.T) {
	dir := t.TempDir()
	path := LockPath(dir)
	if path != filepath.Join(dir, "run.lock") {
		t.Fatalf("LockPath = %q, want %q", path, filepath.Join(dir, "run.lock"))
	}

	l1 := NewLock(path)
	l2 := NewLock(path)

	// Held probes read-only and must not create run.lock (status stays read-only).
	held, err := l1.Held()
	if err != nil || held {
		t.Fatalf("Held before Acquire = (%v, %v), want (false, nil)", held, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Held created lock file: %v", err)
	}

	if err := l1.Acquire(); err != nil {
		t.Fatalf("l1.Acquire: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("Acquire did not create lock file: %v", err)
	}
	if held, err := l1.Held(); err != nil || !held {
		t.Fatalf("l1.Held while held = (%v, %v), want (true, nil)", held, err)
	}
	if held, err := l2.Held(); err != nil || !held {
		t.Fatalf("l2.Held while l1 holds = (%v, %v), want (true, nil)", held, err)
	}

	err = l2.Acquire()
	if got := ErrorCode(err); got != CodeRunActive {
		t.Fatalf("l2.Acquire err code = %q, want %q (err=%v)", got, CodeRunActive, err)
	}
	if held, err := l1.Held(); err != nil || !held {
		t.Fatalf("l1 lost lock after rejected l2: (%v, %v)", held, err)
	}

	if err := l1.Release(); err != nil {
		t.Fatalf("l1.Release: %v", err)
	}
	if held, err := l2.Held(); err != nil || held {
		t.Fatalf("l2.Held after release = (%v, %v), want (false, nil)", held, err)
	}
	if err := l2.Acquire(); err != nil {
		t.Fatalf("l2.Acquire after release: %v", err)
	}
	if err := l2.Release(); err != nil {
		t.Fatalf("l2.Release: %v", err)
	}
	if err := l2.Release(); err != nil {
		t.Fatalf("idempotent Release: %v", err)
	}
	if l2.Path() != path {
		t.Fatalf("l2.Path() = %q, want %q", l2.Path(), path)
	}
}
