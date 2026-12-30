package daemon

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"testing"

	"wgshift/internal/config"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

func hostsTestConfig(hosts ...string) config.Config {
	cfg := testConfig(testRoute("2001:db8:ffff::/48"))
	cfg.BlockedHosts = hosts
	return cfg
}

func TestDNSLifecycle_FR012(t *testing.T) {
	for _, mapsOnly := range []bool{false, true} {
		cfg := hostsTestConfig("fb.com")
		if mapsOnly {
			cfg.BlockedHosts = nil
			cfg.HostMaps = []config.HostMap{{Host: "app.example", IP: "::1"}}
		}
		f := newFixture(t, cfg)
		f.fake.ErrFunc = func(op runner.Op, n int) error {
			if op == runner.OpDNSApply && f.loadSession().OwnedDNS == "" {
				t.Fatal("missing write-ahead DNS record")
			}
			return nil
		}
		d := f.newDaemon()
		if err := d.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		if len(f.loadSession().OwnedHosts) != 0 {
			t.Fatal("new sessions must not edit hosts")
		}
		if err := d.Stop(t.Context()); err != nil {
			t.Fatal(err)
		}
		want := []runner.Op{runner.OpDNSStart, runner.OpTunnelUp, runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpAddRoute, runner.OpAddAddress, runner.OpDNSApply, runner.OpDNSRemove, runner.OpDeleteAddress, runner.OpDeleteRoute, runner.OpTunnelDown}
		if got := ops(f.fake.Calls()); !reflect.DeepEqual(want, got) {
			t.Fatalf("ops=%v", got)
		}
		f.assertNoSession()
	}
}

func TestDNSPortBusy_FR012(t *testing.T) {
	f := newFixture(t, hostsTestConfig("fb.com"))
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpDNSStart {
			return errors.New("port busy")
		}
		return nil
	}
	if err := f.newDaemon().Start(t.Context()); ErrorCode(err) != CodeHostBlockFailed || len(f.fake.Calls()) != 1 {
		t.Fatalf("unexpected changes on listener failure: %v %v", err, ops(f.fake.Calls()))
	}
	f.assertNoSession()
	f.assertLockFree()
}

func TestDNSRollback_FR012(t *testing.T) {
	f := newFixture(t, hostsTestConfig("fb.com"))
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpDNSApply {
			return errors.New("port busy")
		}
		return nil
	}
	if err := f.newDaemon().Start(t.Context()); ErrorCode(err) != CodeHostBlockFailed {
		t.Fatalf("start: %v", err)
	}
	for _, op := range []runner.Op{runner.OpDNSRemove, runner.OpDeleteAddress, runner.OpTunnelDown} {
		if countOp(f.fake.Calls(), op) != 1 {
			t.Fatal("missing rollback", op)
		}
	}
	f.assertNoSession()
	f.assertLockFree()
	if _, err := os.Stat(f.statePath()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("pool advanced")
	}
}

func TestDNSRecovery_FR012(t *testing.T) {
	f := newFixture(t, hostsTestConfig("fb.com"))
	d := f.newDaemon()
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpDNSRemove {
			return errors.New("resolver busy")
		}
		return nil
	}
	if err := d.Stop(t.Context()); ErrorCode(err) != CodeCleanupFailed {
		t.Fatal(err)
	}
	if sess := f.loadSession(); sess.OwnedDNS == "" || sess.State != state.SessionCleanupFailed {
		t.Fatal("lost DNS intent")
	}
	f.fake.ErrFunc = nil
	f.fake.Reset()
	if err := CleanupStale(t.Context(), f.options()); err != nil {
		t.Fatal(err)
	}
	if countOp(f.fake.Calls(), runner.OpDNSRemove) != 1 {
		t.Fatal("missing retry")
	}
	f.assertNoSession()
}

func TestRecovery_RemovesStaleOwnedHosts_FR012(t *testing.T) {
	cfg := hostsTestConfig()
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	f.saveState(1, oldAddr)
	sess := state.NewRunSession(999, testNow)
	if err := sess.SetActiveAddressOn(oldAddr, "wg0"); err != nil {
		t.Fatalf("SetActiveAddressOn: %v", err)
	}
	if err := sess.AddOwnedHost("fb.com"); err != nil {
		t.Fatalf("AddOwnedHost: %v", err)
	}
	if err := sess.Transition(state.SessionRunning); err != nil {
		t.Fatalf("Transition: %v", err)
	}
	if err := state.SaveRunSession(f.sessionPath(), sess); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}

	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	calls := f.fake.Calls()
	foundUnblock := false
	for _, c := range calls {
		if c.Op == runner.OpUnblockHost && c.Host == "fb.com" {
			foundUnblock = true
		}
	}
	if !foundUnblock {
		t.Fatalf("stale owned host not unblocked during reconciliation: %+v", calls)
	}
	ev, ok := f.findEvent(EventReconciliationCompleted)
	if !ok {
		t.Fatalf("reconciliation_completed missing; events=%v", f.eventNames())
	}
	if ev.fields["removed_hosts"] != "1" {
		t.Fatalf("reconciliation_completed = %+v", ev)
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}

func TestRecovery_UnblockHostFailureBlocksStart_FR012(t *testing.T) {
	cfg := hostsTestConfig()
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	f.saveState(1, oldAddr)
	sess := state.NewRunSession(999, testNow)
	if err := sess.SetActiveAddressOn(oldAddr, "wg0"); err != nil {
		t.Fatalf("SetActiveAddressOn: %v", err)
	}
	if err := sess.AddOwnedHost("fb.com"); err != nil {
		t.Fatalf("AddOwnedHost: %v", err)
	}
	if err := sess.Transition(state.SessionRunning); err != nil {
		t.Fatalf("Transition: %v", err)
	}
	if err := state.SaveRunSession(f.sessionPath(), sess); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}
	f.fake.UnblockHostErr = errors.New("hosts file busy")
	err := f.newDaemon().Start(context.Background())
	if ErrorCode(err) != CodeCleanupFailed {
		t.Fatalf("Start err = %v, code = %q; want %s", err, ErrorCode(err), CodeCleanupFailed)
	}
	saved := f.loadSession()
	if !reflect.DeepEqual(saved.OwnedHosts, []string{"fb.com"}) {
		t.Fatalf("stale session hosts = %v, want preserved", saved.OwnedHosts)
	}
	f.assertLockFree()
}
