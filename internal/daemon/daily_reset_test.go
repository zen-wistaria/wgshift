package daemon

import (
	"testing"
	"time"

	"wgshift/internal/state"
)

func TestDailyReset_FR021(t *testing.T) {
	cfg := testConfig()
	cfg.Features.ResetSchedule = "10:01"
	f := newFixture(t, cfg)
	active, _ := f.p.Address(f.p.Size() - 1)
	f.saveState(f.p.Size(), active.String())
	h := newServeHarness(t, f)
	h.start()
	h.waitAfter(time.Minute)
	h.fc.Advance(time.Minute)
	h.waitEvent("pool_reset")
	h.waitAfter(24 * time.Hour)
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveIndex() != f.p.Size()-1 || *ps.ActiveAddress != active.String() {
		t.Fatal(ps)
	}
	if err := h.d.Rotate(t.Context(), state.RotationManual); err != nil {
		t.Fatal(err)
	}
	if ps := f.loadState(); ps.NextIndex != 2 || ps.ActiveIndex() != 0 {
		t.Fatal(ps)
	}
	h.fc.Advance(24 * time.Hour)
	h.waitEvent("pool_reset")
	if ps := f.loadState(); ps.NextIndex != 1 || ps.ActiveIndex() != 0 || len(ps.History) != 1 {
		t.Fatal(ps)
	}
	h.stop()
}

func TestResetBeforeScheduledRotation_FR021(t *testing.T) {
	cfg := testConfig()
	cfg.Features.ResetSchedule = "10:01"
	cfg.Features.Schedule = "10:01"
	f := newFixture(t, cfg)
	active, _ := f.p.Address(3)
	f.saveState(4, active.String())
	h := newServeHarness(t, f)
	h.start()
	h.waitAfter(time.Minute)
	h.fc.Advance(time.Minute)
	h.waitEvent("pool_reset")
	h.waitEvent(EventRotationSucceeded)
	if ps := f.loadState(); ps.NextIndex != 2 || ps.ActiveIndex() != 0 || ps.Draws[0] != 3 {
		t.Fatal(ps)
	}
	h.stop()
}

func TestDailyResetAfterDowntime_FR021(t *testing.T) {
	cfg := testConfig()
	cfg.Features.ResetSchedule = "10:01"
	f := newFixture(t, cfg)
	active, _ := f.p.Address(3)
	f.saveState(4, active.String())
	f.now = testNow.Add(48 * time.Hour)
	d := f.newDaemon()
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if ps := f.loadState(); ps.NextIndex != 1 || ps.ActiveIndex() != 3 {
		t.Fatal(ps)
	}
	if err := d.Rotate(t.Context(), state.RotationManual); err != nil {
		t.Fatal(err)
	}
	if err := d.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
	d = f.newDaemon()
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if ps := f.loadState(); ps.NextIndex != 2 {
		t.Fatal(ps)
	}
	if err := d.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestDailyResetRestartsTokenPolling_FR021(t *testing.T) {
	cfg := tokenTestConfig()
	cfg.Features.ResetSchedule = "10:01"
	f := newFixture(t, cfg)
	active, _ := f.p.Address(f.p.Size() - 1)
	f.saveState(f.p.Size(), active.String())
	stub := &tokenStub{}
	h := newServeHarness(t, f)
	h.opts.TokenUsage = stub.fn
	h.start()
	h.waitAfter(time.Minute)
	h.fc.Advance(time.Minute)
	h.waitEvent("pool_reset")
	h.waitAfter(defaultTokenPollInterval)
	stub.set(cfg.TokenThresholdTokens(), nil)
	h.fc.Advance(defaultTokenPollInterval)
	h.waitEvent(EventRotationSucceeded)
	if ps := f.loadState(); ps.NextIndex != 2 {
		t.Fatal(ps)
	}
	h.stop()
}

func TestDailyResetSaveFailure_FR021(t *testing.T) {
	f := newFixture(t, testConfig())
	d := f.newDaemon()
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := d.Rotate(t.Context(), state.RotationManual); err != nil {
		t.Fatal(err)
	}
	d.statePath = f.dir
	if d.resetDailyPool() || d.poolState.NextIndex != 2 || f.loadState().NextIndex != 2 {
		t.Fatal("failed save changed usage")
	}
	d.statePath = f.statePath()
	if err := d.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
}
