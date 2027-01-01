package daemon

import (
	"testing"
	"time"
	_ "time/tzdata"
)

// FR-022: both timers use the original HH:MM in the system clock's location.
func TestLocalSchedule_FR022(t *testing.T) {
	cfg := testConfig()
	cfg.Features.Schedule = "00:00"
	cfg.Features.ResetSchedule = "00:00"
	f := newFixture(t, cfg)
	f.now = time.Date(2027, 1, 1, 23, 59, 0, 0, time.FixedZone("WIB", 7*3600))
	h := newServeHarness(t, f)
	h.start()
	h.waitAfter(time.Minute)
	h.fc.Advance(time.Minute)
	h.waitEvent("pool_reset")
	h.waitEvent(EventRotationSucceeded)
	if ps := f.loadState(); ps.UpdatedAt != "2027-01-01T17:00:00Z" || ps.NextIndex != 2 {
		t.Fatal(ps)
	}
	h.stop()
}

func TestDailyCalendar_FR022(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		now, clock string
		want       time.Duration
	}{
		{"2026-03-07 09:00", "09:00", 23 * time.Hour},
		{"2026-11-01 00:00", "00:00", 25 * time.Hour},
		{"2026-03-08 01:59", "02:30", time.Minute},
		{"2026-11-01 01:30", "01:30", 25 * time.Hour},
	} {
		now, err := time.ParseInLocation("2006-01-02 15:04", tt.now, loc)
		if err != nil {
			t.Fatal(err)
		}
		if got := NextDaily(now, tt.clock); got != tt.want {
			t.Errorf("%s to %s: got %v, want %v", tt.now, tt.clock, got, tt.want)
		}
	}
	cfg := testConfig()
	cfg.Features.ResetSchedule = "09:00"
	f := newFixture(t, cfg)
	d := f.newDaemon()
	d.poolState.NextIndex = 3
	// At 08:30 EDT, yesterday's slot was 14:00 UTC, not 13:00 UTC.
	now := time.Date(2026, 3, 8, 8, 30, 0, 0, loc)
	d.cfg.UpdatedAt = "2026-03-01T00:00:00Z"
	d.poolState.UpdatedAt = "2026-03-07T13:30:00Z"
	if !d.missedDailyReset(now) {
		t.Fatal("missed local reset not detected")
	}
	d.poolState.UpdatedAt = "2026-03-07T14:00:00Z"
	if d.missedDailyReset(now) {
		t.Fatal("reset repeated")
	}
}
