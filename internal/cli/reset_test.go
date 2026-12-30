package cli

// T-104 / FR-010 / FR-011: `reset` confirmation, stale cleanup and pool reset tests.

import (
	"context"
	"errors"
	"io/fs"
	"net/netip"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"wgshift/internal/pool"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

type ctxSpyRunner struct {
	*runner.Fake
	addrDeadlines  []bool
	routeDeadlines []bool
}

func (r *ctxSpyRunner) DeleteAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	_, ok := ctx.Deadline()
	r.addrDeadlines = append(r.addrDeadlines, ok)
	return r.Fake.DeleteAddress(ctx, iface, addr)
}

func (r *ctxSpyRunner) DeleteRoute(ctx context.Context, route runner.Route) error {
	_, ok := ctx.Deadline()
	r.routeDeadlines = append(r.routeDeadlines, ok)
	return r.Fake.DeleteRoute(ctx, route)
}

func TestReset_NonAdminDeniedBeforeReads(t *testing.T) {
	dir := t.TempDir()
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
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

func TestReset_UsageError(t *testing.T) {
	for _, args := range [][]string{
		{"--bogus"},
		{"--yes", "extra"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			dir := t.TempDir()
			res := invokeWithOpts(append([]string{"reset", "--data-dir", dir}, args...), runOptions{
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
			assertTreeUnchanged(t, dir, map[string]string{})
		})
	}
}

func TestReset_RunActive(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 3, "2001:db8:abcd:1202::1/64")
	saveSession(t, dir, newTestSession(t, 4821, "2001:db8:abcd:1202::1/64"))
	acquireLock(t, dir)
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
		newRunner: func() runner.Runner {
			t.Fatal("runner must not be created while run active")
			return nil
		},
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[run_active]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}

func TestReset_NonTTYRequiresConfirmation(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 3, "")
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"reset", "--data-dir", dir}, runOptions{
		isAdmin:    func() bool { return true },
		now:        fixedNow,
		stdin:      strings.NewReader("y\n"),
		stdinIsTTY: func() bool { return false },
		newRunner: func() runner.Runner {
			t.Fatal("runner must not be created without confirmation")
			return nil
		},
	})
	if res.code != 2 || !strings.Contains(res.stderr, "error[confirmation_required]:") ||
		!strings.Contains(res.stderr, "--yes") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}

func TestReset_PromptAnswers(t *testing.T) {
	tests := []struct {
		name   string
		answer string
		accept bool
	}{
		{"lowercase y", "y\n", true},
		{"uppercase y", "Y\n", true},
		{"yes", "yes\n", true},
		{"n cancels", "n\n", false},
		{"uppercase n", "N\n", false},
		{"empty defaults n", "\n", false},
		{"ya is not accepted", "ya\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := baseConfig()
			saveConfig(t, dir, cfg)
			savePoolState(t, dir, cfg, 3, "")
			res := invokeWithOpts([]string{"reset", "--data-dir", dir}, runOptions{
				isAdmin:    func() bool { return true },
				now:        fixedNow,
				stdin:      strings.NewReader(tt.answer),
				stdinIsTTY: func() bool { return true },
				newRunner: func() runner.Runner {
					t.Fatal("no stale session: runner must not be created")
					return nil
				},
			})
			if res.code != 0 || res.stderr != "" {
				t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
			}
			prompt := "Reset pool 3/16 used? All usage marks will be cleared. [y/N] "
			if !strings.HasPrefix(res.stdout, prompt) {
				t.Fatalf("stdout missing prompt %q: %q", prompt, res.stdout)
			}
			ps, err := state.LoadPoolState(state.StatePath(dir))
			if err != nil {
				t.Fatalf("LoadPoolState: %v", err)
			}
			if tt.accept {
				want := prompt + "\nPool reset: 0/16 used, next_index=0\n"
				if res.stdout != want {
					t.Errorf("stdout = %q, want %q", res.stdout, want)
				}
				if ps.NextIndex != 0 || ps.ActiveAddress != nil {
					t.Errorf("pool state = %+v, want next_index=0 active=nil", ps)
				}
				if ps.ConfigFingerprint != poolFor(t, cfg).Fingerprint() || ps.UpdatedAt != "2026-12-29T10:15:30Z" {
					t.Errorf("pool state metadata = %+v", ps)
				}
			} else {
				want := prompt + "\nReset cancelled; pool remains 3/16\n"
				if res.stdout != want {
					t.Errorf("stdout = %q, want %q", res.stdout, want)
				}
				if ps.NextIndex != 3 {
					t.Errorf("next_index = %d, want 3 (unchanged)", ps.NextIndex)
				}
			}
		})
	}
}

func TestReset_YesNonTTYNoPrompt(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 3, "")
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin:    func() bool { return true },
		now:        fixedNow,
		stdin:      strings.NewReader("n\n"),
		stdinIsTTY: func() bool { return false },
		newRunner: func() runner.Runner {
			t.Fatal("no stale session: runner must not be created")
			return nil
		},
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	want := "Pool reset: 0/16 used, next_index=0\n"
	if res.stdout != want {
		t.Errorf("stdout = %q, want %q", res.stdout, want)
	}
	ps, err := state.LoadPoolState(state.StatePath(dir))
	if err != nil {
		t.Fatalf("LoadPoolState: %v", err)
	}
	if ps.NextIndex != 0 || ps.ActiveAddress != nil {
		t.Errorf("pool state = %+v, want empty", ps)
	}
}

func TestReset_NoConfig(t *testing.T) {
	dir := t.TempDir()
	selectProfile(t, dir, "default")
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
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
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}

func TestReset_StaleSessionCleanup(t *testing.T) {
	const (
		active   = "2001:db8:abcd:1203::1/64"
		loopback = "Loopback Pseudo-Interface 1"
	)
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 3, active)
	routes := []state.OwnedRoute{
		{Dst: "::/0", Dev: "wg0", Via: "fe80::1", Metric: 100},
		{Dst: "2001:db8:ffff::/48", Dev: "wg0"},
	}
	saveSession(t, dir, newTestSession(t, 5150, active, routes...))
	fake := &ctxSpyRunner{Fake: &runner.Fake{LoopbackName: loopback}}
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
		newRunner: func() runner.Runner {
			return fake
		},
		cleanupTimeout: 2 * time.Second,
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	wantOut := "Pool reset: 0/16 used, next_index=0\n"
	if res.stdout != wantOut {
		t.Errorf("stdout = %q, want %q", res.stdout, wantOut)
	}
	wantCalls := []runner.Call{
		{Op: runner.OpLoopback},
		{Op: runner.OpDeleteAddress, Iface: loopback, Addr: netip.MustParsePrefix(active)},
		{Op: runner.OpDeleteRoute, Route: runner.Route{
			Dst: netip.MustParsePrefix("::/0"), Dev: "wg0",
			Via: netip.MustParseAddr("fe80::1"), Metric: 100,
		}},
		{Op: runner.OpDeleteRoute, Route: runner.Route{
			Dst: netip.MustParsePrefix("2001:db8:ffff::/48"), Dev: "wg0",
		}},
	}
	if got := fake.Calls(); !reflect.DeepEqual(got, wantCalls) {
		t.Errorf("runner calls = %+v, want %+v", got, wantCalls)
	}
	if len(fake.addrDeadlines) != 1 || !fake.addrDeadlines[0] {
		t.Errorf("DeleteAddress deadlines = %v, want [true]", fake.addrDeadlines)
	}
	if len(fake.routeDeadlines) != 2 || !fake.routeDeadlines[0] || !fake.routeDeadlines[1] {
		t.Errorf("DeleteRoute deadlines = %v, want [true true]", fake.routeDeadlines)
	}
	if _, err := os.Stat(state.SessionPath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("session file still exists: %v", err)
	}
	ps, err := state.LoadPoolStateFor(state.StatePath(dir), poolFor(t, cfg))
	if err != nil {
		t.Fatalf("LoadPoolStateFor: %v", err)
	}
	if ps.NextIndex != 0 || ps.ActiveAddress != nil {
		t.Errorf("pool state = %+v, want cleared", ps)
	}
}

func TestReset_StaleRouteOnly(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 2, "")
	saveSession(t, dir, newTestSession(t, 5252, "",
		state.OwnedRoute{Dst: "::/0", Dev: "wg0"}))
	fake := &runner.Fake{LoopbackErr: errors.New("loopback must not be called")}
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
		newRunner: func() runner.Runner {
			return fake
		},
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	wantCalls := []runner.Call{{
		Op:    runner.OpDeleteRoute,
		Route: runner.Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0"},
	}}
	if got := fake.Calls(); !reflect.DeepEqual(got, wantCalls) {
		t.Errorf("runner calls = %+v, want %+v", got, wantCalls)
	}
	if _, err := os.Stat(state.SessionPath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("session file still exists: %v", err)
	}
	ps, err := state.LoadPoolState(state.StatePath(dir))
	if err != nil {
		t.Fatalf("LoadPoolState: %v", err)
	}
	if ps.NextIndex != 0 {
		t.Errorf("next_index = %d, want 0", ps.NextIndex)
	}
}

func TestReset_StaleCleanupNotFoundIgnored(t *testing.T) {
	const active = "2001:db8:abcd:1204::1/64"
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 4, active)
	saveSession(t, dir, newTestSession(t, 6161, active,
		state.OwnedRoute{Dst: "::/0", Dev: "wg0"}))
	notFound := &fs.PathError{Op: "delete", Path: "x", Err: fs.ErrNotExist}
	fake := &runner.Fake{DeleteAddressErr: notFound, DeleteRouteErr: notFound}
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
		newRunner: func() runner.Runner {
			return fake
		},
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if _, err := os.Stat(state.SessionPath(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("session file still exists: %v", err)
	}
	ps, err := state.LoadPoolState(state.StatePath(dir))
	if err != nil {
		t.Fatalf("LoadPoolState: %v", err)
	}
	if ps.NextIndex != 0 || ps.ActiveAddress != nil {
		t.Errorf("pool state = %+v, want cleared", ps)
	}
}

func TestReset_StaleCleanupFailureLeavesPoolAndSession(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*runner.Fake)
	}{
		{
			name:  "loopback lookup fails",
			setup: func(f *runner.Fake) { f.LoopbackErr = errors.New("loopback failed") },
		},
		{
			name:  "delete address fails",
			setup: func(f *runner.Fake) { f.DeleteAddressErr = errors.New("address still in use") },
		},
		{
			name:  "delete route fails",
			setup: func(f *runner.Fake) { f.DeleteRouteErr = errors.New("route still in use") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const active = "2001:db8:abcd:1205::1/64"
			dir := t.TempDir()
			cfg := baseConfig()
			saveConfig(t, dir, cfg)
			savePoolState(t, dir, cfg, 5, active)
			sess := newTestSession(t, 7171, active, state.OwnedRoute{Dst: "::/0", Dev: "wg0"})
			saveSession(t, dir, sess)
			fake := &runner.Fake{}
			tt.setup(fake)
			before := snapshotTree(t, dir)
			res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
				isAdmin: func() bool { return true },
				now:     fixedNow,
				newRunner: func() runner.Runner {
					return fake
				},
			})
			if res.code != 1 || !strings.Contains(res.stderr, "error[cleanup_failed]:") ||
				!strings.Contains(res.stderr, "hint ") {
				t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, want empty", res.stdout)
			}
			assertTreeUnchanged(t, dir, before)
			ps, err := state.LoadPoolState(state.StatePath(dir))
			if err != nil {
				t.Fatalf("LoadPoolState: %v", err)
			}
			if ps.NextIndex != 5 {
				t.Errorf("next_index = %d, want 5 (unchanged)", ps.NextIndex)
			}
			if _, err := state.LoadRunSession(state.SessionPath(dir)); err != nil {
				t.Errorf("stale session removed after failure: %v", err)
			}
		})
	}
}

func TestReset_CorruptStateOrSession(t *testing.T) {
	tests := []struct {
		name     string
		corrupt  func(string) string
		wantCode string
	}{
		{name: "corrupt state", corrupt: state.StatePath, wantCode: "invalid_state"},
		{name: "corrupt session", corrupt: state.SessionPath, wantCode: "invalid_state"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := baseConfig()
			saveConfig(t, dir, cfg)
			savePoolState(t, dir, cfg, 3, "2001:db8:abcd:1206::1/64")
			saveSession(t, dir, newTestSession(t, 8181, "2001:db8:abcd:1206::1/64"))
			path := tt.corrupt(dir)
			if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			before := snapshotTree(t, dir)
			res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
				isAdmin: func() bool { return true },
				now:     fixedNow,
				newRunner: func() runner.Runner {
					return &runner.Fake{}
				},
			})
			if res.code != 1 || !strings.Contains(res.stderr, "error["+tt.wantCode+"]:") ||
				!strings.Contains(res.stderr, "hint ") {
				t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, want empty", res.stdout)
			}
			assertTreeUnchanged(t, dir, before)
		})
	}
}

func TestReset_StateMismatchRepaired(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	other, err := pool.New("2001:db8:aaaa::/60", 64)
	if err != nil {
		t.Fatalf("pool.New: %v", err)
	}
	ps := state.NewPoolState(other.Fingerprint(), cliTime)
	ps.NextIndex = 3
	if err := state.SavePoolState(state.StatePath(dir), ps); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	got, err := state.LoadPoolStateFor(state.StatePath(dir), poolFor(t, cfg))
	if err != nil {
		t.Fatalf("LoadPoolStateFor after reset: %v", err)
	}
	if got.NextIndex != 0 || got.ActiveAddress != nil || got.ConfigFingerprint != poolFor(t, cfg).Fingerprint() {
		t.Errorf("pool state = %+v, want cleared with current fingerprint", got)
	}
}

func TestReset_StateNextIndexExceedsPool(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	ps := state.NewPoolState(poolFor(t, cfg).Fingerprint(), cliTime)
	ps.NextIndex = 99
	if err := state.SavePoolState(state.StatePath(dir), ps); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[invalid_state]:") ||
		!strings.Contains(res.stderr, "hint ") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}

// FR-010 AC3: reset after 3 used subnets makes the next run allocate index 0.
func TestReset_NextRunStartsAtIndexZero(t *testing.T) {
	dir := t.TempDir()
	cfg := importedConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 3, "")
	res := invokeWithOpts([]string{"reset", "--yes", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return true },
		now:     fixedNow,
	})
	if res.code != 0 {
		t.Fatalf("reset code=%d stderr=%q", res.code, res.stderr)
	}
	fake := &runner.Fake{}
	res = invokeWithOpts([]string{"--data-dir", dir, backgroundDaemonArg}, runOptions{
		isAdmin:        func() bool { return true },
		now:            fixedNow,
		newRunner:      func() runner.Runner { return fake },
		checkPrivilege: func() error { return nil },
		signalContext:  canceledSignalContext(),
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("run code=%d stderr=%q", res.code, res.stderr)
	}
	saved, err := state.LoadPoolStateFor(state.StatePath(dir), poolFor(t, cfg))
	if err != nil || len(saved.Draws) != 1 {
		t.Fatal(saved, err)
	}
	expected, err := poolFor(t, cfg).Address(saved.ActiveIndex())
	if err != nil {
		t.Fatal(err)
	}
	wantAddr := expected.String()
	added := false
	for _, call := range fake.Calls() {
		if call.Op == runner.OpAddAddress && call.Addr.String() == wantAddr {
			added = true
		}
	}
	if !added {
		t.Errorf("run did not add %s; calls = %+v", wantAddr, fake.Calls())
	}
	ps, err := state.LoadPoolStateFor(state.StatePath(dir), poolFor(t, cfg))
	if err != nil {
		t.Fatalf("LoadPoolStateFor: %v", err)
	}
	if ps.NextIndex != 1 {
		t.Errorf("next_index = %d, want 1", ps.NextIndex)
	}
}
