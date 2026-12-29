package daemon

import (
	"context"
	"time"

	"wg-out-change/internal/state"
)

// Serve keeps the session alive until ctx is canceled, handling automatic
// rotation (FR-007) and the rotate control channel (FR-008) concurrently, then
// stops cleanly (FR-005).
func (d *Daemon) Serve(ctx context.Context) error {
	interval := time.Duration(d.cfg.IntervalSeconds) * time.Second
	gen, successAt, readyAt := d.rotationState()
	appliedGen := gen
	var (
		timerC    <-chan time.Time
		deadline  time.Time
		controlCh chan controlResult
		busy      bool
	)
	if interval > 0 {
		base := readyAt
		if gen > 0 {
			base = successAt
		}
		deadline = base.Add(interval)
		timerC = d.after(remainingUntil(deadline, d.now()))
	}

	poll := time.NewTicker(d.controlPoll)
	defer poll.Stop()

	applyReset := func() bool {
		g, at, _ := d.rotationState()
		if g == appliedGen {
			return false
		}
		appliedGen = g
		if interval > 0 {
			deadline = at.Add(interval)
			timerC = d.after(remainingUntil(deadline, d.now()))
		}
		return true
	}

	for {
		if ctx.Err() != nil {
			d.rejectShuttingDown()
			return d.Stop(ctx)
		}
		select {
		case <-ctx.Done():
			d.rejectShuttingDown()
			return d.Stop(ctx)
		case <-d.rotationReset:
			applyReset()
		case res := <-controlCh:
			controlCh = nil
			busy = false
			d.writeControlResult(res)
			applyReset()
		case <-poll.C:
			if ctx.Err() == nil {
				controlCh, busy = d.pollControl(ctx, controlCh, busy)
			}
		case <-timerC:
			timerC = nil
			if applyReset() {
				continue
			}
			if ctx.Err() != nil {
				continue
			}
			err := d.Rotate(ctx, state.RotationAuto)
			if err == nil {
				applyReset()
			} else if interval > 0 {
				// Failed auto rotation keeps the original schedule (FR-007 AC4).
				deadline = deadline.Add(interval)
				timerC = d.after(remainingUntil(deadline, d.now()))
			}
		}
	}
}

func (d *Daemon) rotationState() (gen uint64, successAt, readyAt time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.rotationGen, d.rotationSuccessAt, d.readyAt
}

func remainingUntil(deadline, now time.Time) time.Duration {
	if d := deadline.Sub(now); d > 0 {
		return d
	}
	return 0
}
