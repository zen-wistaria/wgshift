package daemon

import (
	"context"
	"fmt"
	"net/netip"
	"time"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

func nextDaily(now time.Time, clock string) time.Duration {
	v, _ := time.Parse("15:04", clock)
	today := now.UTC()
	next := time.Date(today.Year(), today.Month(), today.Day(), v.Hour(), v.Minute(), 0, 0, time.UTC)
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	return next.Sub(now)
}

type recoveryBudget struct{ failures, attempts int }

func (b *recoveryBudget) trigger(failed bool) bool {
	if !failed {
		*b = recoveryBudget{}
		return false
	}
	b.failures++
	if b.failures < 3 || b.attempts >= 3 {
		return false
	}
	b.attempts++
	b.failures = 0
	return true
}

// FR-022. Keep the profile lock across reconnect and restore the same address.
func (d *Daemon) monitor(ctx context.Context, b *recoveryBudget) error {
	d.mu.Lock()
	addr := d.active
	d.mu.Unlock()
	checks := runner.Health(ctx, d.cfg, addr.Addr(), d.cfg.Features.Probe)
	failed := false
	for _, check := range checks {
		if check.Failed {
			failed = true
			d.event(LevelWarn, "health_failed", Field{"check", check.Name})
		}
	}
	if !failed {
		d.event(LevelInfo, "health_ok")
	}
	if !b.trigger(failed) {
		return nil
	}
	if d.cfg.Features.Reconnect {
		if err := d.reconnect(ctx, addr, b.attempts); err != nil {
			return err
		}
	}
	if d.cfg.Features.RotateFailure {
		_ = d.Rotate(ctx, state.RotationFailure)
	}
	return nil
}
func (d *Daemon) reconnect(ctx context.Context, addr netip.Prefix, attempt int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.running || d.active != addr {
		return nil
	}
	a, err := d.pool.Allocate(d.poolState.ActiveIndex())
	if err != nil {
		return err
	}
	a.Address = addr
	d.event(LevelWarn, "reconnecting", Field{"attempt", fmt.Sprint(attempt)})
	d.reconnectGuard = d.session.GuardID
	defer func() { d.reconnectGuard = "" }()
	if err := d.reconcileSession(ctx, cloneRunSession(d.session)); err != nil {
		return err
	}
	d.running = false
	d.active = addr
	if err := d.beginSession(ctx, a, true); err != nil {
		return err
	}
	return nil
}
