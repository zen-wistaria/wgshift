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

func TestRun_BlockHostsStopCleanup_FR012(t *testing.T) {
	cfg := hostsTestConfig("fb.com", "www.example.com")
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	sess := f.loadSession()
	if !reflect.DeepEqual(sess.OwnedHosts, []string{"fb.com", "www.example.com"}) {
		t.Fatalf("session OwnedHosts = %v", sess.OwnedHosts)
	}
	calls := f.fake.Calls()
	blocked := 0
	for _, c := range calls {
		if c.Op == runner.OpBlockHost {
			blocked++
		}
	}
	if blocked != 2 {
		t.Fatalf("BlockHost calls = %d, want 2; calls=%+v", blocked, calls)
	}

	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	calls = f.fake.Calls()
	var unblocked []string
	for _, c := range calls {
		if c.Op == runner.OpUnblockHost {
			unblocked = append(unblocked, c.Host)
		}
	}
	if !reflect.DeepEqual(unblocked, []string{"fb.com", "www.example.com"}) {
		t.Fatalf("UnblockHost calls = %v", unblocked)
	}
	ev, ok := f.findEvent(EventCleanupCompleted)
	if !ok {
		t.Fatalf("cleanup_completed missing; events=%v", f.eventNames())
	}
	if ev.fields["removed_hosts"] != "2" {
		t.Fatalf("cleanup_completed = %+v", ev)
	}
	f.assertNoSession()
	f.assertLockFree()
}

func TestRun_BlockHostFailureRollsBack_FR012(t *testing.T) {
	cfg := hostsTestConfig("a.example", "b.example", "c.example")
	f := newFixture(t, cfg)
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpBlockHost && n == 2 {
			return errors.New("hosts file is locked")
		}
		return nil
	}
	d := f.newDaemon()
	err := d.Start(context.Background())
	if ErrorCode(err) != CodeHostBlockFailed {
		t.Fatalf("Start err = %v, code = %q; want %s", err, ErrorCode(err), CodeHostBlockFailed)
	}
	calls := f.fake.Calls()
	var unblocked []string
	for _, c := range calls {
		if c.Op == runner.OpUnblockHost {
			unblocked = append(unblocked, c.Host)
		}
		if c.Op == runner.OpAddRoute || c.Op == runner.OpAddAddress {
			t.Fatalf("unexpected op after host block failure: %+v", c)
		}
	}
	if !reflect.DeepEqual(unblocked, []string{"a.example"}) {
		t.Fatalf("rollback UnblockHost = %v, want [a.example]", unblocked)
	}
	f.assertNoSession()
	f.assertLockFree()
	if _, err := os.Stat(f.statePath()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("pool state created despite failed startup: %v", err)
	}
}

func TestStop_UnblockHostFailureCleanupFailed_FR012(t *testing.T) {
	cfg := hostsTestConfig("fb.com")
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.fake.UnblockHostErr = errors.New("hosts file busy")
	err := d.Stop(context.Background())
	if ErrorCode(err) != CodeCleanupFailed {
		t.Fatalf("Stop err = %v, code = %q; want %s", err, ErrorCode(err), CodeCleanupFailed)
	}
	sess := f.loadSession()
	if !reflect.DeepEqual(sess.OwnedHosts, []string{"fb.com"}) {
		t.Fatalf("session OwnedHosts after failed cleanup = %v", sess.OwnedHosts)
	}
	if sess.State != state.SessionCleanupFailed {
		t.Fatalf("session state = %q, want %q", sess.State, state.SessionCleanupFailed)
	}
	ev, ok := f.findEvent(EventCleanupFailed)
	if !ok || ev.fields["remaining_items"] != "1" {
		t.Fatalf("cleanup_failed event = %+v ok=%v", ev, ok)
	}
	f.assertLockFree()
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
