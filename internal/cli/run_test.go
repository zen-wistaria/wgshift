package cli

// T-007 / FR-003..FR-006 / FR-011 / FR-015: `start` and background child wiring tests.

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/daemon"
	"wgshift/internal/pool"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

func canceledSignalContext() func(context.Context, ...os.Signal) (context.Context, context.CancelFunc) {
	return func(context.Context, ...os.Signal) (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx, func() {}
	}
}

func TestStart_NonAdminDeniedBeforeState(t *testing.T) {
	dir := t.TempDir()
	res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return false },
		now:     fixedNow,
		newRunner: func() runner.Runner {
			t.Fatal("runner must not be created for non-admin")
			return nil
		},
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[permission_denied]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, map[string]string{})
}

func TestStart_PreflightErrors(t *testing.T) {
	t.Run("usage error", func(t *testing.T) {
		dir := t.TempDir()
		res := invokeWithOpts([]string{"start", "extra", "--data-dir", dir}, runOptions{
			isAdmin: func() bool { return true },
			now:     fixedNow,
			newRunner: func() runner.Runner {
				t.Fatal("runner must not be created on usage error")
				return nil
			},
		})
		if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_config]:") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
	})

	t.Run("config missing", func(t *testing.T) {
		dir := t.TempDir()
		selectProfile(t, dir, config.DefaultProfile)
		before := snapshotTree(t, dir)
		res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
			isAdmin: func() bool { return true },
			now:     fixedNow,
			newRunner: func() runner.Runner {
				t.Fatal("runner must not be created without config")
				return nil
			},
		})
		if res.code != 1 || !strings.Contains(res.stderr, "error[config_missing]:") ||
			!strings.Contains(res.stderr, "config set") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		assertTreeUnchanged(t, dir, before)
	})

	t.Run("state mismatch", func(t *testing.T) {
		dir := t.TempDir()
		cfg := importedConfig()
		saveConfig(t, dir, cfg)
		other, err := pool.New("2001:db8:aaaa::/60", 64)
		if err != nil {
			t.Fatalf("pool.New other: %v", err)
		}
		ps := state.NewPoolState(other.Fingerprint(), cliTime)
		ps.NextIndex = 1
		if err := state.SavePoolState(state.StatePath(dir), ps); err != nil {
			t.Fatalf("SavePoolState: %v", err)
		}
		before := snapshotTree(t, dir)
		res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
			isAdmin: func() bool { return true },
			now:     fixedNow,
			newRunner: func() runner.Runner {
				t.Fatal("runner must not be created on state mismatch")
				return nil
			},
		})
		if res.code != 1 || !strings.Contains(res.stderr, "error[state_mismatch]:") ||
			!strings.Contains(res.stderr, "hint ") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		assertTreeUnchanged(t, dir, before)
	})

	t.Run("invalid state", func(t *testing.T) {
		dir := t.TempDir()
		saveConfig(t, dir, importedConfig())
		if err := os.WriteFile(state.StatePath(dir), []byte("{"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
			isAdmin: func() bool { return true },
			now:     fixedNow,
			newRunner: func() runner.Runner {
				t.Fatal("runner must not be created on invalid state")
				return nil
			},
		})
		if res.code != 1 || !strings.Contains(res.stderr, "error[invalid_state]:") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
	})
}

func TestStart_ImportRequiredAndPrivilege_FR018(t *testing.T) {
	t.Run("legacy profile", func(t *testing.T) {
		dir := t.TempDir()
		saveConfig(t, dir, baseConfig())
		res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
			isAdmin:         func() bool { return true },
			spawnBackground: func(string, []string, string) error { t.Fatal("spawn without import"); return nil },
		})
		if res.code != 2 || !strings.Contains(res.stderr, "--wg-config") {
			t.Fatalf("code=%d stderr=%s", res.code, res.stderr)
		}
	})

	t.Run("runner privilege denied", func(t *testing.T) {
		dir := t.TempDir()
		saveConfig(t, dir, importedConfig())
		fake := &runner.Fake{}
		res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
			isAdmin: func() bool { return true },
			now:     fixedNow,
			newRunner: func() runner.Runner {
				return fake
			},
			checkPrivilege: func() error {
				return &runner.Error{Code: runner.CodePermissionDenied, Message: "butuh hak administrator"}
			},
		})
		if res.code != 1 || !strings.Contains(res.stderr, "error[permission_denied]:") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		if _, err := os.Stat(state.LockPath(dir)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("lock created before privilege check: %v", err)
		}
		if calls := fake.Calls(); len(calls) != 0 {
			t.Errorf("runner calls = %+v, want none before privilege check", calls)
		}
	})
}

func TestStart_LaunchesBackgroundAndReportsSuccess(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, importedConfig(config.RouteConfig{Dst: "::/0"}))
	var gotExe string
	var gotArgs []string
	var gotLog string
	res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
		isAdmin:        func() bool { return true },
		now:            fixedNow,
		newRunner:      func() runner.Runner { return &runner.Fake{} },
		checkPrivilege: func() error { return nil },
		spawnBackground: func(exe string, args []string, logPath string) error {
			gotExe, gotArgs, gotLog = exe, append([]string(nil), args...), logPath
			return state.WriteStartResult(state.StartResultPath(dir), state.StartResult{OK: true})
		},
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if gotExe == "" {
		t.Error("spawnBackground got empty executable")
	}
	wantArgs := []string{"--data-dir", dir, backgroundDaemonArg}
	if strings.Join(gotArgs, "|") != strings.Join(wantArgs, "|") {
		t.Errorf("spawn args = %q, want %q", gotArgs, wantArgs)
	}
	if gotLog != state.LogPath(dir) {
		t.Errorf("log path = %q, want %q", gotLog, state.LogPath(dir))
	}
	if !strings.Contains(res.stdout, "Session started in background") ||
		!strings.Contains(res.stdout, "Log: "+state.LogPath(dir)) {
		t.Errorf("stdout = %q", res.stdout)
	}
	if _, err := os.Stat(state.StartResultPath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("start result left behind: %v", err)
	}
}

func TestStart_BackgroundFailureResult(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, importedConfig())
	res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
		isAdmin:        func() bool { return true },
		now:            fixedNow,
		newRunner:      func() runner.Runner { return &runner.Fake{} },
		checkPrivilege: func() error { return nil },
		spawnBackground: func(string, []string, string) error {
			return state.WriteStartResult(state.StartResultPath(dir), state.StartResult{
				OK:        false,
				ErrorCode: daemon.CodeInterfaceMissing,
				Message:   "interface wg0 not found",
			})
		},
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[interface_missing]: interface wg0 not found") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
}

func TestStart_SpawnFailureAndTimeout(t *testing.T) {
	t.Run("spawn failure", func(t *testing.T) {
		dir := t.TempDir()
		saveConfig(t, dir, importedConfig())
		res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
			isAdmin:        func() bool { return true },
			newRunner:      func() runner.Runner { return &runner.Fake{} },
			checkPrivilege: func() error { return nil },
			spawnBackground: func(string, []string, string) error {
				return errors.New("exec denied")
			},
		})
		if res.code != 1 || !strings.Contains(res.stderr, "error[start_failed]:") ||
			!strings.Contains(res.stderr, "hint ") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		dir := t.TempDir()
		saveConfig(t, dir, importedConfig())
		res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
			isAdmin:        func() bool { return true },
			newRunner:      func() runner.Runner { return &runner.Fake{} },
			checkPrivilege: func() error { return nil },
			startTimeout:   20 * time.Millisecond,
			startPoll:      time.Millisecond,
			spawnBackground: func(string, []string, string) error {
				return nil
			},
		})
		if res.code != 1 || !strings.Contains(res.stderr, "error[timeout]:") ||
			!strings.Contains(res.stderr, "hint ") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		if _, err := os.Stat(state.StartResultPath(dir)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("start result left behind: %v", err)
		}
	})
}

func TestBackgroundSession_SuccessEventsAndCleanStop(t *testing.T) {
	dir := t.TempDir()
	cfg := importedConfig(config.RouteConfig{Dst: "::/0", Via: "fe80::1", Metric: 100})
	saveConfig(t, dir, cfg)
	fake := &runner.Fake{}
	res := invokeWithOpts([]string{"--data-dir", dir, backgroundDaemonArg}, runOptions{
		isAdmin:        func() bool { return true },
		now:            fixedNow,
		newRunner:      func() runner.Runner { return fake },
		checkPrivilege: func() error { return nil },
		signalContext:  canceledSignalContext(),
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	result, err := state.ReadStartResult(state.StartResultPath(dir))
	if err != nil || !result.OK {
		t.Fatalf("start result = %+v, err = %v", result, err)
	}
	_ = os.Remove(state.StartResultPath(dir))
	if strings.ContainsRune(res.stdout, '') {
		t.Errorf("stdout contains ANSI escape: %q", res.stdout)
	}
	saved, err := state.LoadPoolStateFor(state.StatePath(dir), poolFor(t, cfg))
	if err != nil || len(saved.Draws) != 1 {
		t.Fatal(saved, err)
	}
	expected, err := poolFor(t, cfg).Address(saved.ActiveIndex())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"time=2026-12-29T10:15:30Z level=INFO event=session_started",
		"prefix=2001:db8:abcd:1200::/60",
		"event=session_ready",
		"active_address=" + expected.String(),
		"used_count=1",
		"pool_size=16",
		"event=cleanup_completed",
		"removed_address=" + expected.String(),
	} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("stdout missing %q:\n%s", want, res.stdout)
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(res.stdout), "\n") {
		if !strings.HasPrefix(line, "time=") || !strings.Contains(line, " level=") || !strings.Contains(line, " event=") {
			t.Errorf("event line not in DESIGN §9 format: %q", line)
		}
	}
	ps, err := state.LoadPoolState(state.StatePath(dir))
	if err != nil {
		t.Fatalf("LoadPoolState: %v", err)
	}
	if ps.NextIndex != 1 {
		t.Errorf("next_index = %d, want 1 (preserved after clean stop)", ps.NextIndex)
	}
	if ps.ActiveAddress == nil || *ps.ActiveAddress != expected.String() {
		t.Errorf("active_address = %v, want preserved for reuse after clean stop", ps.ActiveAddress)
	}
	if _, err := os.Stat(state.SessionPath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("session file exists after clean stop: %v", err)
	}
	held, err := state.NewLock(state.LockPath(dir)).Held()
	if err != nil || held {
		t.Errorf("lock held after clean stop = (%v, %v), want (false, nil)", held, err)
	}
	var ops []runner.Op
	for _, call := range fake.Calls() {
		ops = append(ops, call.Op)
	}
	for _, want := range []runner.Op{runner.OpAddRoute, runner.OpAddAddress, runner.OpDeleteAddress, runner.OpDeleteRoute} {
		found := false
		for _, op := range ops {
			if op == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("fake ops missing %s: %v", want, ops)
		}
	}
}

func TestBackgroundSession_FailureWritesResult(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, importedConfig(config.RouteConfig{Dst: "::/0"}))
	fake := &runner.Fake{AddRouteErr: errors.New("route already exists")}
	res := invokeWithOpts([]string{"--data-dir", dir, backgroundDaemonArg}, runOptions{
		isAdmin:        func() bool { return true },
		now:            fixedNow,
		newRunner:      func() runner.Runner { return fake },
		checkPrivilege: func() error { return nil },
		signalContext:  canceledSignalContext(),
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[route_add_failed]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	result, err := state.ReadStartResult(state.StartResultPath(dir))
	if err != nil || result.OK || result.ErrorCode != daemon.CodeRouteAddFailed {
		t.Fatalf("start result = %+v, err = %v", result, err)
	}
	_ = os.Remove(state.StartResultPath(dir))
	if !strings.Contains(res.stdout, "event=session_started") {
		t.Errorf("stdout missing session_started event: %q", res.stdout)
	}
	if _, err := os.Stat(state.SessionPath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("session file left behind after failed startup: %v", err)
	}
}

func TestStart_ConfigMissingDoesNotCreateDataDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 2 || !strings.Contains(res.stderr, "error[profile_required]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("data dir created before profile selection: %v", err)
	}
}

func TestStartDomainHint_FR025(t *testing.T) {
	for _, tc := range []struct{ code, hint string }{{"domain_lookup_failed", "AllowedIPs"}, {"domain_no_aaaa", "config domain list"}} {
		dir := t.TempDir()
		saveConfig(t, dir, importedConfig())
		var log strings.Builder
		res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
			isAdmin: func() bool { return true }, checkPrivilege: func() error { return nil },
			spawnBackground: func(string, []string, string) error {
				failBackgroundStart(commandContext{dataDir: dir, stderr: &log}, &daemon.Error{Code: tc.code, Message: "AAAA lookup failed", Domain: "test.example.com"})
				return nil
			},
		})
		if res.code != 1 || !strings.Contains(res.stderr, "test.example.com") || !strings.Contains(res.stderr, tc.hint) || strings.Contains(res.stderr, "OS routing table") || strings.Contains(log.String(), "test.example.com") {
			t.Fatalf("result=%+v log=%s", res, log.String())
		}
	}
}
