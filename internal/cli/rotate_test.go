package cli

// T-102 / FR-008: `rotate` control-channel client tests.

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"

	"wgshift/internal/state"
)

func setupLockedDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 1, "2001:db8:abcd:1200::1/64")
	acquireLock(t, dir)
	return dir
}

func rotateOKResponse(addr string) func(state.ControlMessage) (state.ControlMessage, error) {
	return func(req state.ControlMessage) (state.ControlMessage, error) {
		return state.NewControlResponse(req, true, addr, "", cliTime.Add(2*time.Second))
	}
}

func rotateErrorResponse(code string) func(state.ControlMessage) (state.ControlMessage, error) {
	return func(req state.ControlMessage) (state.ControlMessage, error) {
		return state.NewControlResponse(req, false, "", code, cliTime.Add(2*time.Second))
	}
}

func serveRotate(t *testing.T, dir string, respond func(state.ControlMessage) (state.ControlMessage, error)) <-chan error {
	t.Helper()
	reqPath := state.ControlRequestPath(dir)
	respPath := state.ControlResponsePath(dir)
	done := make(chan error, 1)
	go func() {
		deadline := time.Now().Add(2 * time.Second)
		var lastErr error
		for {
			req, err := state.ReadControlRequest(reqPath)
			if err == nil {
				resp, rerr := respond(req)
				if rerr != nil {
					done <- rerr
					return
				}
				// Windows can refuse to replace response.json while the client
				// is reading a stale copy; retry like a transient OS error.
				for {
					_ = os.Remove(respPath)
					werr := state.WriteControlResponse(respPath, resp)
					if werr == nil {
						done <- nil
						return
					}
					lastErr = werr
					if time.Now().After(deadline) {
						done <- lastErr
						return
					}
					time.Sleep(time.Millisecond)
				}
			}
			// Missing files and transient Windows sharing violations are retried.
			lastErr = err
			if time.Now().After(deadline) {
				done <- fmt.Errorf("server: request did not appear: %w", lastErr)
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	return done
}

func assertControlClean(t *testing.T, dir string) {
	t.Helper()
	for _, path := range []string{state.ControlRequestPath(dir), state.ControlResponsePath(dir)} {
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s still exists after rotate: %v", path, err)
		}
	}
}

func TestRotate_NonAdminDenied(t *testing.T) {
	dir := t.TempDir()
	res := invokeWithOpts([]string{"rotate", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return false },
		now:     fixedNow,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[permission_denied]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	assertTreeUnchanged(t, dir, map[string]string{})
}

func TestRotate_NotRunning(t *testing.T) {
	dir := t.TempDir()
	selectProfile(t, dir, "default")
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"rotate", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[not_running]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}

func TestRotate_InProgress(t *testing.T) {
	dir := setupLockedDir(t)
	req, err := state.NewControlRequest(cliTime)
	if err != nil {
		t.Fatalf("NewControlRequest: %v", err)
	}
	if err := state.WriteControlRequest(state.ControlRequestPath(dir), req); err != nil {
		t.Fatalf("WriteControlRequest: %v", err)
	}
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"rotate", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[rotate_in_progress]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}

func TestRotate_TimeoutCleansControl(t *testing.T) {
	dir := t.TempDir()
	selectProfile(t, dir, "default")
	acquireLock(t, dir)
	res := invokeWithOpts([]string{"rotate", "--data-dir", dir}, runOptions{
		isAdmin:       func() bool { return true },
		now:           fixedNow,
		rotateTimeout: 30 * time.Millisecond,
		rotatePoll:    2 * time.Millisecond,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[timeout]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty (piped wait line suppressed)", res.stdout)
	}
	assertControlClean(t, dir)
}

func TestRotate_SuccessPipeAndTTY(t *testing.T) {
	const (
		oldAddr = "2001:db8:abcd:1200::1/64"
		newAddr = "2001:db8:abcd:1201::1/64"
	)
	wantResult := "Rotation complete: " + newAddr + " (used 2/16, next_index=2)\n"

	t.Run("pipe prints result only", func(t *testing.T) {
		dir := t.TempDir()
		cfg := baseConfig()
		saveConfig(t, dir, cfg)
		savePoolState(t, dir, cfg, 2, newAddr)
		acquireLock(t, dir)
		done := serveRotate(t, dir, rotateOKResponse(newAddr))
		res := invokeWithOpts([]string{"rotate", "--data-dir", dir}, runOptions{
			isAdmin:       func() bool { return true },
			now:           fixedNow,
			rotateTimeout: time.Second,
			rotatePoll:    2 * time.Millisecond,
		})
		if err := <-done; err != nil {
			t.Fatalf("server: %v", err)
		}
		if res.code != 0 || res.stderr != "" {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		if res.stdout != wantResult {
			t.Errorf("stdout = %q, want %q", res.stdout, wantResult)
		}
		if strings.ContainsRune(res.stdout, '\x1b') {
			t.Errorf("pipe output has ANSI: %q", res.stdout)
		}
		assertControlClean(t, dir)
	})

	t.Run("tty prints wait line then result", func(t *testing.T) {
		dir := t.TempDir()
		cfg := baseConfig()
		saveConfig(t, dir, cfg)
		savePoolState(t, dir, cfg, 2, newAddr)
		acquireLock(t, dir)
		plainTTY := testEnvStyle(true, map[string]string{"NO_COLOR": "1"})
		done := serveRotate(t, dir, rotateOKResponse(newAddr))
		res := invokeWithOpts([]string{"rotate", "--data-dir", dir}, runOptions{
			isAdmin:       func() bool { return true },
			now:           fixedNow,
			rotateTimeout: time.Second,
			rotatePoll:    2 * time.Millisecond,
			stdoutStyle:   func(io.Writer) Style { return plainTTY },
		})
		if err := <-done; err != nil {
			t.Fatalf("server: %v", err)
		}
		if res.code != 0 || res.stderr != "" {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		want := "INFO waiting for rotate response (max 10s)\n" + wantResult
		if res.stdout != want {
			t.Errorf("stdout = %q, want %q", res.stdout, want)
		}
		assertControlClean(t, dir)
	})

	t.Run("ignores stale mismatched response", func(t *testing.T) {
		dir := t.TempDir()
		cfg := baseConfig()
		saveConfig(t, dir, cfg)
		savePoolState(t, dir, cfg, 2, newAddr)
		acquireLock(t, dir)
		otherReq, err := state.NewControlRequest(cliTime)
		if err != nil {
			t.Fatalf("NewControlRequest: %v", err)
		}
		stale, err := state.NewControlResponse(otherReq, true, "2001:db8:abcd:1202::1/64", "", cliTime)
		if err != nil {
			t.Fatalf("NewControlResponse: %v", err)
		}
		if err := state.WriteControlResponse(state.ControlResponsePath(dir), stale); err != nil {
			t.Fatalf("WriteControlResponse: %v", err)
		}
		done := serveRotate(t, dir, rotateOKResponse(newAddr))
		res := invokeWithOpts([]string{"rotate", "--data-dir", dir}, runOptions{
			isAdmin:       func() bool { return true },
			now:           fixedNow,
			rotateTimeout: time.Second,
			rotatePoll:    2 * time.Millisecond,
		})
		if err := <-done; err != nil {
			t.Fatalf("server: %v", err)
		}
		if res.code != 0 || res.stderr != "" || res.stdout != wantResult {
			t.Fatalf("code=%d stderr=%q stdout=%q", res.code, res.stderr, res.stdout)
		}
		assertControlClean(t, dir)
	})
}

func TestRotate_ErrorResponses(t *testing.T) {
	codes := []string{"pool_exhausted", "shutting_down", "not_running", "rotate_in_progress"}
	for _, code := range codes {
		t.Run(code, func(t *testing.T) {
			dir := t.TempDir()
			selectProfile(t, dir, "default")
			acquireLock(t, dir)
			done := serveRotate(t, dir, rotateErrorResponse(code))
			res := invokeWithOpts([]string{"rotate", "--data-dir", dir}, runOptions{
				isAdmin:       func() bool { return true },
				now:           fixedNow,
				rotateTimeout: time.Second,
				rotatePoll:    2 * time.Millisecond,
			})
			if err := <-done; err != nil {
				t.Fatalf("server: %v", err)
			}
			if res.code != 1 || !strings.Contains(res.stderr, "error["+code+"]:") ||
				!strings.Contains(res.stderr, "hint ") {
				t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, want empty", res.stdout)
			}
			assertControlClean(t, dir)
		})
	}
}

func TestRotate_UsageError(t *testing.T) {
	dir := t.TempDir()
	res := invokeWithOpts([]string{"rotate", "--bogus", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_config]:") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	assertTreeUnchanged(t, dir, map[string]string{})
}
