package daemon

import (
	"time"

	"wgshift/internal/state"
)

// FR-021: retain the actual active index, including legacy sequential pools.
// A scheduled reset changes neither the tunnel nor the token baseline.
func resetUsage(ps *state.PoolState, now time.Time) {
	if ps.ActiveAddress != nil {
		ps.Draws = []uint64{ps.ActiveIndex()}
		ps.NextIndex = 1
	} else {
		ps.Draws = nil
		ps.NextIndex = 0
	}
	ps.UpdatedAt = state.FormatTime(now)
}

// Ignore slots before the latest configuration edit. A newly enabled schedule
// must not clear a previously used pool just because the old state is stale.
func (d *Daemon) missedDailyReset(now time.Time) bool {
	clock := d.cfg.Features.ResetSchedule
	if clock == "" || d.poolState.NextIndex == 0 {
		return false
	}
	last := dailySlot(now, clock, 0)
	if last.After(now) {
		last = dailySlot(now, clock, -1)
	}
	saved, _ := time.Parse(time.RFC3339, d.poolState.UpdatedAt)
	configured, _ := time.Parse(time.RFC3339, d.cfg.UpdatedAt)
	return saved.Before(last) && configured.Before(last)
}

func (d *Daemon) resetDailyPool() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.running || d.session.State != state.SessionRunning {
		return false
	}
	updated := d.poolState
	resetUsage(&updated, d.now())
	if err := state.SavePoolState(d.statePath, updated); err != nil {
		d.event(LevelWarn, "pool_reset_failed", Field{"message", err.Error()})
		return false
	}
	d.poolState = updated
	d.event(LevelInfo, "pool_reset", Field{"reason", "schedule"})
	return true
}
