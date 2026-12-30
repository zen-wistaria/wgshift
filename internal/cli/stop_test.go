package cli

// FR-015: `stop` control-channel client tests.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"

	"wgshift/internal/state"
)

func TestStop_NonAdminDenied(t *testing.T) {
	dir := t.TempDir()
	res := invokeWithOpts([]string{"stop", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return false },
		now:     fixedNow,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[permission_denied]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	assertTreeUnchanged(t, dir, map[string]string{})
}

func TestStop_UsageAndNotRunning(t *testing.T) {
	dir := t.TempDir()
	selectProfile(t, dir, "default")
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"stop", "extra", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_config]:") {
		t.Fatalf("usage code=%d stderr=%q", res.code, res.stderr)
	}
	res = invokeWithOpts([]string{"stop", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[not_running]:") ||
		!strings.Contains(res.stderr, "hint ") || !strings.Contains(res.stderr, "wgshift start") {
		t.Fatalf("not running code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}

func TestStop_ControlSuccess(t *testing.T) {
	dir := setupLockedDir(t)
	respPath := state.ControlResponsePath(dir)
	done := make(chan error, 1)
	go func() {
		deadline := time.Now().Add(2 * time.Second)
		for {
			req, err := state.ReadControlRequest(state.ControlRequestPath(dir))
			if err == nil {
				if req.Action != state.ActionStop {
					done <- fmt.Errorf("action = %q, want stop", req.Action)
					return
				}
				resp, rerr := state.NewControlResponse(req, true, "", "", cliTime.Add(2*time.Second))
				if rerr != nil {
					done <- rerr
					return
				}
				for {
					_ = os.Remove(respPath)
					werr := state.WriteControlResponse(respPath, resp)
					if werr == nil {
						done <- nil
						return
					}
					if time.Now().After(deadline) {
						done <- werr
						return
					}
					time.Sleep(time.Millisecond)
				}
			}
			if time.Now().After(deadline) {
				done <- errors.New("stop request did not appear")
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	res := invokeWithOpts([]string{"stop", "--data-dir", dir}, runOptions{
		isAdmin:     func() bool { return true },
		now:         fixedNow,
		stopTimeout: time.Second,
	})
	if res.code != 0 || res.stderr != "" || res.stdout != "Session stopped\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	assertControlClean(t, dir)
}

func TestStop_ControlFailureAndTimeout(t *testing.T) {
	t.Run("cleanup failed response", func(t *testing.T) {
		dir := setupLockedDir(t)
		done := serveRotate(t, dir, rotateErrorResponse("cleanup_failed"))
		res := invokeWithOpts([]string{"stop", "--data-dir", dir}, runOptions{
			isAdmin:     func() bool { return true },
			now:         fixedNow,
			stopTimeout: time.Second,
		})
		if res.code != 1 || !strings.Contains(res.stderr, "error[cleanup_failed]:") ||
			!strings.Contains(res.stderr, "hint ") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		assertControlClean(t, dir)
	})

	t.Run("timeout", func(t *testing.T) {
		dir := setupLockedDir(t)
		res := invokeWithOpts([]string{"stop", "--data-dir", dir}, runOptions{
			isAdmin:     func() bool { return true },
			now:         fixedNow,
			stopTimeout: 20 * time.Millisecond,
			rotatePoll:  time.Millisecond,
		})
		if res.code != 1 || !strings.Contains(res.stderr, "error[timeout]:") ||
			!strings.Contains(res.stderr, "hint ") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		for _, path := range []string{state.ControlRequestPath(dir), state.ControlResponsePath(dir)} {
			if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s left behind after timeout: %v", path, err)
			}
		}
	})
}
