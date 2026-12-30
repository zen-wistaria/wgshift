package cli

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

func TestBlockHost_AddListRemove_FR012(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)

	res := runCLI(t, []string{"config", "block", "add", "--host", "fb.com", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("block add code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "Profile: default\nHost blocked: fb.com\n" {
		t.Errorf("block add stdout = %q", res.stdout)
	}

	res = runCLI(t, []string{"config", "block", "list", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("block list code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "Profile: default\n\nHOST\nfb.com\n" {
		t.Errorf("block list stdout = %q", res.stdout)
	}

	res = runCLI(t, []string{"config", "show", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 || !strings.Contains(res.stdout, "  blocked hosts     1\n") {
		t.Errorf("config show missing blocked hosts count: code=%d stdout=%q", res.code, res.stdout)
	}

	res = runCLI(t, []string{"config", "block", "remove", "--host", "fb.com", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("block remove code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "Profile: default\nHost unblocked: fb.com\n" {
		t.Errorf("block remove stdout = %q", res.stdout)
	}
	cfg, err := config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.BlockedHosts) != 0 {
		t.Errorf("BlockedHosts = %v, want empty", cfg.BlockedHosts)
	}
}

func TestBlockHost_AddCommaList_FR012(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	configPath := config.ConfigPath(dir)

	res := runCLI(t, []string{
		"config", "block", "add", "--host", "fb.com, abc.com", "--data-dir", dir,
	}, true, cliTime2)
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("block add list: code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "Profile: default\nHosts blocked: fb.com, abc.com\n" {
		t.Errorf("block add list stdout = %q", res.stdout)
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := strings.Join(cfg.BlockedHosts, ","); got != "fb.com,abc.com" {
		t.Errorf("BlockedHosts = %q", got)
	}

	before := snapshotFile(t, configPath)
	for _, tt := range []struct {
		name string
		host string
		code int
		err  string
	}{
		{"one invalid", "x.com,FB.com", 2, "error[invalid_host]:"},
		{"trailing comma", "x.com,", 2, "error[invalid_host]:"},
		{"duplicate in list", "x.com,x.com", 1, "error[host_exists]:"},
		{"duplicate existing", "x.com,fb.com", 1, "error[host_exists]:"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := runCLI(t, []string{
				"config", "block", "add", "--host", tt.host, "--data-dir", dir,
			}, true, cliTime2)
			if res.code != tt.code || !strings.Contains(res.stderr, tt.err) {
				t.Fatalf("code=%d stderr=%q, want %d %q", res.code, res.stderr, tt.code, tt.err)
			}
			if after := snapshotFile(t, configPath); !bytes.Equal(before, after) {
				t.Errorf("config.json changed after rejected host list")
			}
		})
	}
}

func TestBlockHost_ErrorsAndPermissions_FR012(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	before := snapshotFile(t, config.ConfigPath(dir))

	res := runCLI(t, []string{"config", "block", "add", "--host", "FB.com", "--data-dir", dir}, true, cliTime2)
	if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_host]:") || res.stdout != "" {
		t.Fatalf("invalid host: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	res = runCLI(t, []string{"config", "block", "add", "--data-dir", dir}, true, cliTime2)
	if res.code != 2 || !strings.Contains(res.stderr, "flag --host is required") {
		t.Fatalf("missing host: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"config", "block", "remove", "--host", "fb.com", "--data-dir", dir}, true, cliTime2)
	if res.code != 1 || !strings.Contains(res.stderr, "error[host_not_found]:") {
		t.Fatalf("remove missing: code=%d stderr=%q", res.code, res.stderr)
	}
	if after := snapshotFile(t, config.ConfigPath(dir)); !bytes.Equal(before, after) {
		t.Errorf("config changed after rejected commands")
	}

	if res := runCLI(t, []string{"config", "block", "add", "--host", "fb.com", "--data-dir", dir}, true, cliTime2); res.code != 0 {
		t.Fatalf("block add: %+v", res)
	}
	res = runCLI(t, []string{"config", "block", "add", "--host", "fb.com", "--data-dir", dir}, true, cliTime2)
	if res.code != 1 || !strings.Contains(res.stderr, "error[host_exists]:") {
		t.Fatalf("duplicate host: code=%d stderr=%q", res.code, res.stderr)
	}

	for _, args := range [][]string{
		{"config", "block", "add", "--host", "fb.com"},
		{"config", "block", "remove", "--host", "fb.com"},
		{"config", "block", "list"},
	} {
		full := append(append([]string{}, args...), "--data-dir", dir)
		res := runCLI(t, full, false, cliTime2)
		if res.code != 1 || !strings.Contains(res.stderr, "error[permission_denied]:") {
			t.Errorf("non-admin %v: code=%d stderr=%q", args, res.code, res.stderr)
		}
	}
}

func TestReset_CleansStaleOwnedHosts_FR012(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	cfg.BlockedHosts = []string{"fb.com"}
	saveConfig(t, dir, cfg)
	p := poolFor(t, cfg)
	if err := state.SavePoolState(state.StatePath(dir), state.NewPoolState(p.Fingerprint(), cliTime)); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	sess := state.NewRunSession(777, cliTime)
	if err := sess.AddOwnedHost("fb.com"); err != nil {
		t.Fatalf("AddOwnedHost: %v", err)
	}
	if err := sess.Transition(state.SessionRunning); err != nil {
		t.Fatalf("Transition: %v", err)
	}
	if err := state.SaveRunSession(state.SessionPath(dir), sess); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}
	fake := &runner.Fake{}
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin:   func() bool { return true },
		now:       func() time.Time { return cliTime2 },
		newRunner: func() runner.Runner { return fake },
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("reset code=%d stderr=%q", res.code, res.stderr)
	}
	found := false
	for _, c := range fake.Calls() {
		if c.Op == runner.OpUnblockHost && c.Host == "fb.com" {
			found = true
		}
	}
	if !found {
		t.Fatalf("reset did not unblock stale host; calls=%+v", fake.Calls())
	}
	if _, err := os.Stat(state.SessionPath(dir)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("session file still exists after reset cleanup: %v", err)
	}
}

func TestReset_StaleHostCleanupFailure_FR012(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	p := poolFor(t, cfg)
	if err := state.SavePoolState(state.StatePath(dir), state.NewPoolState(p.Fingerprint(), cliTime)); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	sess := state.NewRunSession(777, cliTime)
	if err := sess.AddOwnedHost("fb.com"); err != nil {
		t.Fatalf("AddOwnedHost: %v", err)
	}
	if err := sess.Transition(state.SessionRunning); err != nil {
		t.Fatalf("Transition: %v", err)
	}
	if err := state.SaveRunSession(state.SessionPath(dir), sess); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}
	fake := &runner.Fake{UnblockHostErr: errors.New("hosts busy")}
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin:   func() bool { return true },
		now:       func() time.Time { return cliTime2 },
		newRunner: func() runner.Runner { return fake },
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[cleanup_failed]:") {
		t.Fatalf("reset code=%d stderr=%q", res.code, res.stderr)
	}
	if _, err := os.Stat(state.SessionPath(dir)); err != nil {
		t.Errorf("stale session removed despite cleanup failure: %v", err)
	}
}
