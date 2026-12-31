package daemon

import (
	"context"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"wgshift/internal/pool"
	"wgshift/internal/state"
)

// Rotate performs one safe rotation for the active session (FR-003, FR-007,
// FR-008). Pool exhaustion leaves the active address and next_index untouched.
// Otherwise the old address is removed before the new one is attached; any
// attach or persistence failure re-attaches the old address and restores the
// session and pool state so next_index and active_address stay unchanged.
func (d *Daemon) Rotate(ctx context.Context, reason state.RotationReason) error {
	_, err := d.rotate(ctx, reason)
	return err
}

func (d *Daemon) rotate(ctx context.Context, reason state.RotationReason) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.running || d.session.State != state.SessionRunning || !d.active.IsValid() {
		return "", &Error{Code: CodeNotRunning, Message: "no active session"}
	}
	start := d.now()
	oldAddr := d.active
	oldStr := oldAddr.String()
	oldNext := d.poolState.NextIndex
	failed := func(code string, err error) error {
		d.event(LevelWarn, EventRotationFailed,
			Field{"reason", string(reason)},
			Field{"error_code", code},
			Field{"active_address", oldStr},
			Field{"next_index", strconv.FormatUint(oldNext, 10)},
			Field{"duration_ms", strconv.FormatInt(durationMillis(start, d.now()), 10)})
		return err
	}
	recycle := d.cfg.Features.Recycle
	if recycle && d.cfg.Features.RecycleAfter != "" {
		delay, _ := time.ParseDuration(d.cfg.Features.RecycleAfter)
		last := d.poolState.UpdatedAt
		if len(d.poolState.History) > 0 {
			last = d.poolState.History[len(d.poolState.History)-1].At
		}
		at, _ := time.Parse(time.RFC3339, last)
		recycle = !start.Before(at.Add(delay))
	}
	alloc, cycle, err := d.poolState.Draw(d.pool, d.cfg.Features.Blacklist, recycle, d.pick)
	if err != nil {
		code := pool.ErrorCode(err)
		if code == "" {
			code = CodeCleanupFailed
		}
		return "", failed(code, err)
	}
	newAddr := alloc.Address
	newStr := newAddr.String()
	prevSession := cloneRunSession(d.session)
	dev := d.addressInterface()

	// FR-003 note: the old address is removed before the new one is attached.
	if err := d.deleteAddress(ctx, dev, oldAddr); err != nil {
		primary := &Error{
			Code:    CodeCleanupFailed,
			Message: fmt.Sprintf("detach old address %s: %v", oldStr, err),
		}
		return "", failed(CodeCleanupFailed, primary)
	}
	if err := d.session.SetActiveAddressOn(newStr, dev); err != nil {
		primary := &Error{Code: CodeCleanupFailed, Message: err.Error()}
		d.rollbackRotation(ctx, nil, oldAddr, prevSession, primary)
		return "", failed(CodeCleanupFailed, primary)
	}
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		primary := &Error{
			Code:    CodeCleanupFailed,
			Message: fmt.Sprintf("record new address %s in session: %v", newStr, err),
		}
		d.rollbackRotation(ctx, nil, oldAddr, prevSession, primary)
		return "", failed(CodeCleanupFailed, primary)
	}
	if err := d.addAddress(ctx, dev, newAddr); err != nil {
		primary := &Error{
			Code:    CodeAddrAddFailed,
			Message: fmt.Sprintf("attach new address %s on %s: %v", newStr, dev, err),
		}
		d.rollbackRotation(ctx, nil, oldAddr, prevSession, primary)
		return "", failed(CodeAddrAddFailed, primary)
	}
	successAt := d.now()
	d.session.LastRotationAt = state.FormatTime(successAt)
	d.session.LastRotationReason = reason
	d.session.LastError = ""
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		primary := &Error{
			Code:    CodeCleanupFailed,
			Message: fmt.Sprintf("save rotation session: %v", err),
		}
		d.rollbackRotation(ctx, &newAddr, oldAddr, prevSession, primary)
		return "", failed(CodeCleanupFailed, primary)
	}

	updated := d.poolState
	updated.Record(alloc, cycle, string(reason), successAt)
	updated.ActiveAddress = &newStr
	updated.UpdatedAt = state.FormatTime(d.now())
	if err := state.SavePoolState(d.statePath, updated); err != nil {
		primary := &Error{
			Code:    CodeCleanupFailed,
			Message: fmt.Sprintf("save rotation pool state: %v", err),
		}
		d.rollbackRotation(ctx, &newAddr, oldAddr, prevSession, primary)
		return "", failed(CodeCleanupFailed, primary)
	}
	d.poolState = updated
	d.active = newAddr
	d.setDNSSource(newAddr.Addr())
	d.rotationGen++
	d.rotationSuccessAt = successAt
	select {
	case d.rotationReset <- struct{}{}:
	default:
	}
	d.event(LevelInfo, EventRotationSucceeded,
		Field{"reason", string(reason)},
		Field{"old_address", oldStr},
		Field{"new_address", newStr},
		Field{"next_index", strconv.FormatUint(updated.NextIndex, 10)},
		Field{"duration_ms", strconv.FormatInt(durationMillis(start, d.now()), 10)})
	return newStr, nil
}

// rollbackRotation restores the OS address (re-adding oldAddr and deleting
// newAddr when it was attached) and the previous session snapshot. Rollback
// errors are appended to primary so the operator sees both failures.
func (d *Daemon) rollbackRotation(ctx context.Context, newAddr *netip.Prefix, oldAddr netip.Prefix, prev state.RunSession, primary *Error) error {
	rollbackCtx := context.WithoutCancel(ctx)
	dev := d.addressInterface()
	var errs []string
	if newAddr != nil {
		if err := d.deleteAddress(rollbackCtx, dev, *newAddr); err != nil {
			errs = append(errs, fmt.Sprintf("detach new address %s: %v", *newAddr, err))
		}
	}
	if err := d.addAddress(rollbackCtx, dev, oldAddr); err != nil {
		errs = append(errs, fmt.Sprintf("reattach old address %s: %v", oldAddr, err))
	}
	d.session = cloneRunSession(prev)
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		errs = append(errs, fmt.Sprintf("restore session: %v", err))
	}
	if len(errs) > 0 {
		primary.Message = fmt.Sprintf("%s; rollback: %s", primary.Message, strings.Join(errs, "; "))
	}
	return primary
}
