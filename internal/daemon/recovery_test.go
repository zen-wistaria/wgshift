package daemon

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"testing"

	"wgshift/internal/runner"
	"wgshift/internal/state"
)

// FR-011 AC2: crash after the new address was attached and recorded in the
// stale session but before PoolState advanced; reconciliation removes the
// recorded address and the unrecorded index is reused without duplicates.
func TestRecovery_CrashDuringRotationReusesIndex(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	newAddr := "2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64"
	oldRoute := state.OwnedRoute{Dst: "2001:db8:ffff::/48", Dev: "wg0", Via: "fe80::1", Metric: 100}
	// State still points at index 0 used; session already recorded index 1.
	f.saveState(1, oldAddr)
	f.saveStaleSession(newAddr, oldRoute)

	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{
		runner.OpInterfaceExists, runner.OpLoopback,
		runner.OpDeleteAddress, runner.OpDeleteRoute,
		runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpDeleteRoute,
		runner.OpAddRoute, runner.OpAddAddress,
	}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	if calls[2].Addr.String() != newAddr {
		t.Fatalf("DeleteAddress stale = %v, want %s", calls[2].Addr, newAddr)
	}
	if calls[3].Route != runnerRoute("2001:db8:ffff::/48", "wg0", "fe80::1", 100) {
		t.Fatalf("DeleteRoute stale = %+v", calls[3].Route)
	}
	if calls[8].Addr.String() != oldAddr {
		t.Fatalf("active address after recovery = %v, want previous active %s", calls[8].Addr, oldAddr)
	}
	if countOp(calls, runner.OpAddAddress) != 1 {
		t.Fatalf("duplicate address attached: %v", ops(calls))
	}
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != oldAddr {
		t.Fatalf("state = %+v, want active address reused", ps)
	}
	f.fake.Reset()
	if err := d.Rotate(context.Background(), state.RotationManual); err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	if got := f.fake.Calls(); len(got) != 2 || got[1].Op != runner.OpAddAddress || got[1].Addr.String() != newAddr {
		t.Fatalf("rotation calls = %+v, want unrecorded index 1 (%s) allocated", got, newAddr)
	}
	ps = f.loadState()
	if ps.NextIndex != 2 || ps.ActiveAddress == nil || *ps.ActiveAddress != newAddr {
		t.Fatalf("state after rotation = %+v", ps)
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	f.assertNoSession()
	f.assertLockFree()
}

// FR-011 AC2 already-absent branch: crash after the old address was removed
// but before the session was updated; delete reports fs.ErrNotExist and counts
// clean, then the same index is reused.
func TestRecovery_CrashDuringRotationAlreadyAbsent(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	f.saveState(0, "")
	f.saveStaleSession(oldAddr)
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpDeleteAddress {
			return fmt.Errorf("address already absent: %w", fs.ErrNotExist)
		}
		return nil
	}

	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if ev, ok := f.findEvent(EventReconciliationCompleted); !ok ||
		ev.fields["removed_address"] != oldAddr || ev.fields["removed_routes"] != "0" {
		t.Fatalf("reconciliation_completed = %+v (ok=%v)", ev, ok)
	}
	if ps := f.loadState(); ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != oldAddr {
		t.Fatalf("state = %+v, want index 0 reused", ps)
	}
	f.fake.ErrFunc = nil
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}

// FR-011 AC3: without a stale session, reconciliation issues no network
// command and CleanupStale performs no runner calls at all.
func TestRecovery_NoStaleSessionNoNetworkOps(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	f.fake.Reset()
	if err := CleanupStale(context.Background(), f.options()); err != nil {
		t.Fatalf("CleanupStale without a session: %v", err)
	}
	if calls := f.fake.Calls(); len(calls) != 0 {
		t.Fatalf("CleanupStale ran OS commands without a stale session: %v", ops(calls))
	}
	f.assertLockFree()

	f2 := newFixture(t, cfg)
	d := f2.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, c := range f2.fake.Calls() {
		if c.Op == runner.OpDeleteAddress {
			t.Fatalf("reconciliation deleted without a stale session: %v", c)
		}
		if c.Op == runner.OpDeleteRoute {
			switch c.Route.Dst.String() {
			case "::/0", "::/1", "8000::/1":
			default:
				t.Fatalf("reconciliation deleted without a stale session: %v", c)
			}
		}
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}

// FR-011 AC4: cleanup failure stops before adding route/address, returns
// error[cleanup_failed], and leaves the session as cleanup_failed.
func TestRecovery_CleanupFailureStopsBeforeApply(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	oldRoute := state.OwnedRoute{Dst: "2001:db8:ffff::/48", Dev: "wg0", Via: "fe80::1", Metric: 100}
	f.saveState(1, oldAddr)
	f.saveStaleSession(oldAddr, oldRoute)
	f.fake.DeleteRouteErr = errors.New("route could not be deleted")

	d := f.newDaemon()
	err := d.Start(context.Background())
	if got := ErrorCode(err); got != CodeCleanupFailed {
		t.Fatalf("Start err code = %q, want %q (err=%v)", got, CodeCleanupFailed, err)
	}
	calls := f.fake.Calls()
	if countOp(calls, runner.OpAddRoute) != 0 || countOp(calls, runner.OpAddAddress) != 0 {
		t.Fatalf("added route/address after reconciliation failure: %v", ops(calls))
	}
	sess := f.loadSession()
	if sess.State != state.SessionCleanupFailed || sess.LastError != CodeCleanupFailed {
		t.Fatalf("session state=%s last_error=%q", sess.State, sess.LastError)
	}
	if len(sess.OwnedRoutes) != 1 || sess.ActiveAddress != nil {
		t.Fatalf("session sisa = %+v", sess)
	}
	f.assertLockFree()
	if ps := f.loadState(); ps.NextIndex != 1 {
		t.Fatalf("next_index berubah: %d", ps.NextIndex)
	}
}

// FR-011 AC1 / T-105: 20 crash cycles leave no application address or route
// behind; each cycle reconciles the previous stale session before applying.
func TestRecovery_RepeatedCrashCycles(t *testing.T) {
	const cycles = 20
	cfg := testConfig(testRoute("::/0"))
	cfg.Prefix = "2001:db8:abcd:1200::/60"
	cfg.LoopbackPrefixLen = 64
	f := newFixture(t, cfg)

	var applied []string
	for i := 0; i < cycles; i++ {
		d := f.newDaemon()
		if err := d.Start(context.Background()); err != nil {
			t.Fatalf("cycle %d Start: %v", i, err)
		}
		ps := f.loadState()
		if ps.ActiveAddress == nil {
			t.Fatalf("cycle %d has no active_address", i)
		}
		applied = append(applied, *ps.ActiveAddress)
		// Simulate a forced kill: release the lock without cleanup, leaving
		// the session and applied address/route behind.
		d.finishLock()
		f.assertLockFree()
		_ = f.loadSession()
	}

	// The active address is reused across crash restarts until a rotate.
	for i, addr := range applied {
		if addr != applied[0] {
			t.Fatalf("cycle %d used %s, want reused %s", i, addr, applied[0])
		}
	}

	// Final run reconciles the last crashed session, then stops cleanly.
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("final Start: %v", err)
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("final Stop: %v", err)
	}
	f.assertNoSession()
	f.assertLockFree()
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != applied[0] {
		t.Fatalf("final state = %+v, want next_index 1 with reused active_address", ps)
	}

	// Every crashed session and the final stop removes the applied address.
	deleted := map[string]int{}
	for _, c := range f.fake.Calls() {
		if c.Op == runner.OpDeleteAddress {
			deleted[c.Addr.String()]++
		}
	}
	if deleted[applied[0]] != cycles+1 {
		t.Fatalf("address %s deleted %d times, want %d", applied[0], deleted[applied[0]], cycles+1)
	}
	if n := len(f.eventsWithName(EventReconciliationCompleted)); n != cycles {
		t.Fatalf("reconciliation_completed count = %d, want %d", n, cycles)
	}
}

// Exported CleanupStale: successful cleanup leaves PoolState untouched, and a
// held lock yields error[run_active] without touching the session.
func TestRecovery_CleanupStaleExported(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	oldRoute := state.OwnedRoute{Dst: "2001:db8:ffff::/48", Dev: "wg0", Via: "fe80::1", Metric: 100}
	f.saveState(1, oldAddr)
	f.saveStaleSession(oldAddr, oldRoute)

	if err := CleanupStale(context.Background(), f.options()); err != nil {
		t.Fatalf("CleanupStale: %v", err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{runner.OpLoopback, runner.OpDeleteAddress, runner.OpDeleteRoute}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	f.assertNoSession()
	f.assertLockFree()
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != oldAddr {
		t.Fatalf("CleanupStale changed state: %+v", ps)
	}

	// Active lock: CleanupStale rejects with run_active and leaves files.
	f2 := newFixture(t, cfg)
	f2.saveStaleSession(oldAddr)
	lock := state.NewLock(state.LockPath(f2.dir))
	if err := lock.Acquire(); err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	err := CleanupStale(context.Background(), f2.options())
	if got := ErrorCode(err); got != state.CodeRunActive {
		t.Fatalf("CleanupStale err = %q, want %q (err=%v)", got, state.CodeRunActive, err)
	}
	_ = f2.loadSession()
	if len(f2.fake.Calls()) != 0 {
		t.Fatalf("CleanupStale ran OS commands while run_active: %v", ops(f2.fake.Calls()))
	}
	if err := lock.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
}

// FR-004/FR-011: stale cleanup deletes the address from the interface recorded
// in the session, even after config interface changes.
func TestRecovery_CleanupUsesRecordedAddressDev(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	cfg.Interface = "wg1"
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	oldRoute := state.OwnedRoute{Dst: "2001:db8:ffff::/48", Dev: "wg0", Via: "fe80::1", Metric: 100}
	sess := state.NewRunSession(999, testNow)
	if err := sess.SetActiveAddressOn(oldAddr, "wg0"); err != nil {
		t.Fatalf("SetActiveAddressOn: %v", err)
	}
	if err := sess.AddOwnedRoute(oldRoute); err != nil {
		t.Fatalf("AddOwnedRoute: %v", err)
	}
	if err := sess.Transition(state.SessionRunning); err != nil {
		t.Fatalf("Transition: %v", err)
	}
	if err := state.SaveRunSession(f.sessionPath(), sess); err != nil {
		t.Fatalf("SaveRunSession: %v", err)
	}
	if err := CleanupStale(context.Background(), f.options()); err != nil {
		t.Fatalf("CleanupStale: %v", err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{runner.OpDeleteAddress, runner.OpDeleteRoute}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	if calls[0].Iface != "wg0" || calls[0].Addr.String() != oldAddr {
		t.Fatalf("DeleteAddress = %+v, want wg0 %s", calls[0], oldAddr)
	}
	if calls[1].Route.Dev != "wg0" {
		t.Fatalf("DeleteRoute dev = %q, want wg0", calls[1].Route.Dev)
	}
	f.assertNoSession()
}

// FR-011/R-4: a stale session whose interface was removed (WireGuard
// disconnected) reconciles as clean instead of blocking the next run.
func TestRecovery_CleanupMissingInterfaceTolerated(t *testing.T) {
	cfg := testConfig(testRoute("2001:db8:ffff::/48"))
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	oldRoute := state.OwnedRoute{Dst: "2001:db8:ffff::/48", Dev: "wg0", Via: "fe80::1", Metric: 100}
	f.saveState(1, oldAddr)
	f.saveStaleSession(oldAddr, oldRoute)
	missing := &runner.Error{Code: runner.CodeInterfaceMissing, Message: "interface removed"}
	f.fake.DeleteAddressErr = missing
	f.fake.DeleteRouteErr = missing

	if err := CleanupStale(context.Background(), f.options()); err != nil {
		t.Fatalf("CleanupStale: %v", err)
	}
	f.assertNoSession()
	f.assertLockFree()
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != oldAddr {
		t.Fatalf("CleanupStale changed state: %+v", ps)
	}
}
