package daemon

import (
	"context"
	"fmt"
	"time"

	"wgshift/internal/pool"
	"wgshift/internal/state"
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

	tokenEnabled := d.cfg.AutoRotateTokens && d.cfg.TokenThresholdTokens() > 0
	var (
		tokenC             <-chan time.Time
		tokenResultCh      chan tokenResult
		tokenHasTier       bool
		tokenTier          uint64
		tokenDay           string
		tokenPoolExhausted bool
	)
	d.mu.Lock()
	tokenDay = d.poolState.TokenDay
	if d.poolState.TokenTier != nil {
		tokenHasTier = true
		tokenTier = *d.poolState.TokenTier
	}
	d.mu.Unlock()
	if tokenEnabled && !d.poolExhausted() {
		tokenC = d.after(0)
	}

	var daily, resetTimer, health <-chan time.Time
	resetClock := d.cfg.Features.ResetSchedule
	// A shared deadline must always reset before it rotates.
	shared := resetClock != "" && resetClock == d.cfg.Features.Schedule
	if resetClock != "" && !shared {
		resetTimer = d.after(nextDaily(d.now(), resetClock))
	}
	resetPool := func() {
		if d.resetDailyPool() && tokenEnabled {
			tokenPoolExhausted = false
			if tokenC == nil && tokenResultCh == nil {
				tokenC = d.after(0)
			}
		}
	}
	var budget recoveryBudget
	if d.cfg.Features.Schedule != "" {
		daily = d.after(nextDaily(d.now(), d.cfg.Features.Schedule))
	}
	healthInterval := time.Duration(d.cfg.Features.Health) * time.Second
	if healthInterval > 0 {
		health = d.after(healthInterval)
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
		case <-resetTimer:
			resetPool()
			resetTimer = d.after(nextDaily(d.now(), resetClock))
		case <-daily:
			if shared {
				resetPool()
			}
			_ = d.Rotate(ctx, state.RotationSchedule)
			daily = d.after(nextDaily(d.now(), d.cfg.Features.Schedule))
		case <-health:
			if !busy {
				if err := d.monitor(ctx, &budget); err != nil {
					d.mu.Lock()
					d.finishLock()
					d.mu.Unlock()
					return err
				}
			}
			health = d.after(healthInterval)
		case <-d.rotationReset:
			applyReset()
		case <-tokenC:
			tokenC = nil
			if tokenResultCh != nil || ctx.Err() != nil {
				continue
			}
			ch := make(chan tokenResult, 1)
			tokenResultCh = ch
			go func() {
				callCtx, cancel := context.WithTimeout(ctx, d.opTimeout)
				defer cancel()
				usage, err := d.tokenUsage(callCtx)
				ch <- tokenResult{usage: usage, err: err}
			}()
		case res := <-tokenResultCh:
			tokenResultCh = nil
			if ctx.Err() != nil {
				continue
			}
			if res.err != nil {
				d.event(LevelWarn, EventTokenStatsFailed,
					Field{"error_code", CodeTokenStatsFailed},
					Field{"message", res.err.Error()})
			} else {
				threshold := d.cfg.TokenThresholdTokens()
				targetTier := res.usage / threshold
				today := d.now().Format("2006-01-02")
				if !tokenHasTier {
					tokenHasTier = true
					tokenTier = targetTier
				} else {
					if (tokenDay != "" && tokenDay != today) || targetTier < tokenTier {
						tokenTier = 0
					}
					for tokenTier < targetTier && !tokenPoolExhausted {
						if err := d.Rotate(ctx, state.RotationToken); err != nil {
							if ErrorCode(err) == pool.CodePoolExhausted && !d.cfg.Features.Recycle {
								tokenPoolExhausted = true
							}
							break
						}
						tokenTier++
						if d.poolExhausted() {
							tokenPoolExhausted = true
						}
					}
				}
				tokenDay = today
				if err := d.setTokenProgress(tokenDay, tokenTier); err != nil {
					d.event(LevelWarn, EventTokenStatsFailed,
						Field{"error_code", CodeTokenStatsFailed},
						Field{"message", fmt.Sprintf("persist token progress: %v", err)})
				}
			}
			if tokenEnabled && !tokenPoolExhausted && d.poolExhausted() {
				tokenPoolExhausted = true
			}
			if tokenEnabled && !tokenPoolExhausted && ctx.Err() == nil {
				tokenC = d.after(defaultTokenPollInterval)
			}
		case res := <-controlCh:
			controlCh = nil
			busy = false
			d.writeControlResult(res)
			applyReset()
		case <-poll.C:
			if ctx.Err() == nil {
				var stopReq *state.ControlMessage
				controlCh, busy, stopReq = d.pollControl(ctx, controlCh, busy)
				if stopReq != nil {
					err := d.Stop(ctx)
					d.writeStopResult(*stopReq, err)
					return err
				}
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
