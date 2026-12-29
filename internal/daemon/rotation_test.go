package daemon

import (
	"context"
	"testing"
	"time"

	"wgshift/internal/pool"
	"wgshift/internal/state"
)

// FR-007 AC1: interval 5s, session 12s -> auto rotations at 5s and 10s,
// active address index 2.
func TestRun_AutoRotate_IntervalRotatesOnSchedule(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	cfg.IntervalSeconds = 5
	f := newFixture(t, cfg)
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(5 * time.Second)

	if ps := f.loadState(); ps.NextIndex != 1 {
		t.Fatalf("next_index awal = %d, want 1", ps.NextIndex)
	}
	h.fc.Advance(5 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(5 * time.Second)
	ev, _ := f.findEvent(EventRotationSucceeded)
	if ev.fields["reason"] != "auto" || ev.fields["next_index"] != "2" ||
		ev.fields["old_address"] != "2001:db8:abcd:1200::1/64" ||
		ev.fields["new_address"] != "2001:db8:abcd:1201::1/64" {
		t.Fatalf("rotation pertama = %+v", ev)
	}

	h.fc.Advance(5 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(5 * time.Second)
	ps := f.loadState()
	want2, err := f.p.Address(2)
	if err != nil {
		t.Fatalf("Address(2): %v", err)
	}
	if ps.NextIndex != 3 || ps.ActiveAddress == nil || *ps.ActiveAddress != want2.String() {
		t.Fatalf("state setelah 2 rotasi = %+v, want index 2 (%s)", ps, want2)
	}
	if n := len(f.eventsWithName(EventRotationSucceeded)); n != 2 {
		t.Fatalf("rotation_succeeded count = %d, want 2", n)
	}

	// Advancing only to 12s must not trigger a third rotation.
	h.fc.Advance(2 * time.Second)
	select {
	case ev := <-h.events:
		if ev == EventRotationSucceeded {
			t.Fatal("rotasi ketiga terjadi sebelum interval berikutnya")
		}
	default:
	}
	if ps := f.loadState(); ps.NextIndex != 3 {
		t.Fatalf("next_index berubah di t=12s: %d", ps.NextIndex)
	}
	h.stop()
	f.assertNoSession()
	f.assertLockFree()
}

// FR-007 AC2: interval 0 disables auto rotation; manual rotate still works.
func TestRun_AutoRotate_ZeroIntervalDisabled(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	f := newFixture(t, cfg)
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)

	select {
	case d := <-h.afterCalls:
		t.Fatalf("interval 0 menjadwalkan timer %v", d)
	default:
	}
	h.fc.Advance(15 * time.Second)
	if evs := f.eventsWithName(EventRotationSucceeded); len(evs) != 0 {
		t.Fatalf("rotasi otomatis terjadi saat interval 0: %v", evs)
	}
	if err := h.d.Rotate(context.Background(), state.RotationManual); err != nil {
		t.Fatalf("Rotate manual: %v", err)
	}
	if evs := f.eventsWithName(EventRotationSucceeded); len(evs) != 1 {
		t.Fatalf("rotation_succeeded count = %d, want 1", len(evs))
	}
	if ps := f.loadState(); ps.NextIndex != 2 {
		t.Fatalf("next_index = %d, want 2", ps.NextIndex)
	}
	h.stop()
}

// FR-007 AC3: interval 10s, manual rotation succeeds at 4s -> next auto at 14s.
func TestRun_AutoRotate_ManualSuccessResetsTimer(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	cfg.IntervalSeconds = 10
	f := newFixture(t, cfg)
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(10 * time.Second)

	h.fc.Advance(4 * time.Second)
	if err := h.d.Rotate(context.Background(), state.RotationManual); err != nil {
		t.Fatalf("Rotate manual: %v", err)
	}
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(10 * time.Second)

	// t=10s: old timer fires into the abandoned channel, no auto rotation.
	h.fc.Advance(6 * time.Second)
	waitFor(t, "tidak ada rotasi otomatis di t=10s", func() bool {
		return len(f.eventsWithName(EventRotationSucceeded)) == 1
	})
	if ps := f.loadState(); ps.NextIndex != 2 {
		t.Fatalf("next_index di t=10s = %d, want 2", ps.NextIndex)
	}
	select {
	case ev := <-h.events:
		if ev == EventRotationSucceeded {
			t.Fatal("rotasi otomatis terjadi di t=10s, seharusnya t=14s")
		}
	default:
	}

	h.fc.Advance(4 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(10 * time.Second)
	evs := f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 2 || evs[1].fields["reason"] != "auto" || evs[1].fields["next_index"] != "3" {
		t.Fatalf("events rotation_succeeded = %+v", evs)
	}
	h.stop()
}

// FR-007 AC4: auto rotation with exhausted pool logs rotation_failed with
// pool_exhausted, keeps address/session running, and preserves the interval.
func TestRun_AutoRotate_PoolExhaustedKeepsRunning(t *testing.T) {
	cfg := testConfig(testRoute("::/0", "wg0"))
	cfg.IntervalSeconds = 5
	f := newFixture(t, cfg)
	f.saveState(f.p.Size()-1, "")
	h := newServeHarness(t, f)
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(5 * time.Second)

	ps := f.loadState()
	if ps.NextIndex != f.p.Size() || ps.ActiveAddress == nil {
		t.Fatalf("state awal = %+v", ps)
	}
	active := *ps.ActiveAddress

	h.fc.Advance(5 * time.Second)
	h.waitEvent(EventRotationFailed)
	h.waitAfter(5 * time.Second)
	ev, _ := f.findEvent(EventRotationFailed)
	if ev.level != LevelWarn || ev.fields["reason"] != "auto" ||
		ev.fields["error_code"] != pool.CodePoolExhausted ||
		ev.fields["active_address"] != active ||
		ev.fields["next_index"] != "16" {
		t.Fatalf("rotation_failed = %+v", ev)
	}
	sess := f.loadSession()
	if sess.State != state.SessionRunning || sess.ActiveAddress == nil || *sess.ActiveAddress != active {
		t.Fatalf("session setelah gagal = %+v", sess)
	}

	h.fc.Advance(5 * time.Second)
	h.waitEvent(EventRotationFailed)
	h.waitAfter(5 * time.Second)
	if n := len(f.eventsWithName(EventRotationFailed)); n != 2 {
		t.Fatalf("rotation_failed count = %d, want 2", n)
	}
	h.stop()
	f.assertNoSession()
	f.assertLockFree()
	ps = f.loadState()
	if ps.NextIndex != 16 || ps.ActiveAddress == nil || *ps.ActiveAddress != active {
		t.Fatalf("state setelah stop = %+v, want active address preserved", ps)
	}
}
