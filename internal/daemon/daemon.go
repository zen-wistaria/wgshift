// Package daemon implements the background `start` session: preflight, stale
// session reconciliation, write-ahead session, route/address application with
// rollback, rotation, and clean shutdown (FR-003, FR-004, FR-005, FR-011).
package daemon

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"strconv"
	"sync"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

const defaultOpTimeout = 5 * time.Second

// Options holds the dependencies and configuration for one session.
// The CLI checks admin rights and loads/validates config before calling Run.
type Options struct {
	Pick    func(uint64) uint64
	DataDir string
	Config  config.Config
	Runner  runner.Runner
	// Out receives structured event lines when Emit is nil. Defaults to
	// io.Discard; the CLI should pass stdout.
	Out io.Writer
	// Emit overrides event output, e.g. an adapter around cli.WriteEvent for
	// TTY color rules.
	Emit      EmitFunc
	Now       func() time.Time
	PID       int
	OpTimeout time.Duration
	// After schedules a one-shot timer; nil uses time.After. Tests inject a
	// fake clock/timer to drive automatic rotation without sleeping.
	After func(time.Duration) <-chan time.Time
	// ControlPollInterval overrides the 250 ms control channel poll interval.
	ControlPollInterval time.Duration
	// TokenUsage returns today's OpenCode token total. Nil runs
	// `opencode stats --days 1 --json`; tests inject a stub.
	TokenUsage func(context.Context) (uint64, error)
}

// Daemon owns one background session.
type Daemon struct {
	reconnectGuard string
	pick           func(uint64) uint64
	cfg            config.Config
	pool           pool.Pool
	runner         runner.Runner
	dnsProxy       io.Closer
	domains        *domainRoutes
	dataDir        string
	statePath      string
	sessionPath    string
	lockPath       string
	emit           EmitFunc
	now            func() time.Time
	pid            int
	opTimeout      time.Duration
	after          func(time.Duration) <-chan time.Time

	controlReqPath   string
	controlRespPath  string
	controlClaimPath string
	controlPoll      time.Duration
	tokenUsage       func(context.Context) (uint64, error)

	rotationReset     chan struct{}
	readyAt           time.Time
	rotationGen       uint64
	rotationSuccessAt time.Time

	mu        sync.Mutex
	lock      *state.Lock
	poolState state.PoolState
	session   state.RunSession
	active    netip.Prefix
	running   bool
}

// New validates options and builds a Daemon without touching the OS or files.
func New(opts Options) (*Daemon, error) {
	if opts.DataDir == "" {
		return nil, errors.New("data dir is required")
	}
	if opts.Runner == nil {
		return nil, errors.New("runner is required")
	}
	if err := opts.Config.Validate(); err != nil {
		return nil, err
	}
	p, err := pool.New(opts.Config.Prefix, opts.Config.LoopbackPrefixLen)
	if err != nil {
		return nil, err
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	pid := opts.PID
	if pid <= 0 {
		pid = os.Getpid()
	}
	opTimeout := opts.OpTimeout
	if opTimeout <= 0 {
		opTimeout = defaultOpTimeout
	}
	after := opts.After
	if after == nil {
		after = time.After
	}
	controlPoll := opts.ControlPollInterval
	if controlPoll <= 0 {
		controlPoll = defaultControlPollInterval
	}
	tokenUsage := opts.TokenUsage
	if tokenUsage == nil {
		tokenUsage = openCodeTokenUsage
	}
	d := &Daemon{
		pick:             opts.Pick,
		cfg:              opts.Config,
		pool:             p,
		runner:           opts.Runner,
		dataDir:          opts.DataDir,
		statePath:        state.StatePath(opts.DataDir),
		sessionPath:      state.SessionPath(opts.DataDir),
		lockPath:         state.LockPath(opts.DataDir),
		emit:             opts.Emit,
		now:              now,
		pid:              pid,
		opTimeout:        opTimeout,
		after:            after,
		controlReqPath:   state.ControlRequestPath(opts.DataDir),
		controlRespPath:  state.ControlResponsePath(opts.DataDir),
		controlClaimPath: controlClaimPath(opts.DataDir),
		controlPoll:      controlPoll,
		tokenUsage:       tokenUsage,
		rotationReset:    make(chan struct{}, 1),
	}
	if d.emit == nil {
		w := opts.Out
		if w == nil {
			w = io.Discard
		}
		d.emit = func(at time.Time, level Level, event string, fields ...Field) error {
			return writeEvent(w, at, level, event, fields...)
		}
	}
	return d, nil
}

// Run executes a session until ctx is canceled, then performs clean shutdown.
// Signal handling (SIGTERM) is the caller's responsibility.
func Run(ctx context.Context, opts Options) error {
	d, err := New(opts)
	if err != nil {
		return err
	}
	if err := d.Start(ctx); err != nil {
		return err
	}
	return d.Serve(ctx)
}

// Start acquires the session lock, runs preflight and reconciliation, applies
// routes and the first pool address, and leaves the session running.
// T-101 extends Serve with the rotation timer.
func (d *Daemon) Start(ctx context.Context) (err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.running {
		return &Error{Code: state.CodeRunActive, Message: "another session is active"}
	}
	lock := state.NewLock(d.lockPath)
	if err := lock.Acquire(); err != nil {
		return err
	}
	d.lock = lock
	defer func() {
		if err != nil {
			_ = d.releaseLockLocked()
		}
	}()
	_ = d.cleanupControl()

	if err := d.cfg.RequireWireGuard(); err != nil {
		return err
	}

	ps, err := state.LoadPoolStateFor(d.statePath, d.pool)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			ps = state.NewPoolState(d.pool.Fingerprint(), d.now())
		} else {
			return err
		}
	}
	// CheckFingerprint allows a stale fingerprint while next_index is 0; adopt
	// the current one before this start advances next_index.
	ps.ConfigFingerprint = d.pool.Fingerprint()
	d.poolState = ps
	d.event(LevelInfo, EventSessionStarted,
		Field{"pid", strconv.Itoa(d.pid)},
		Field{"prefix", d.cfg.Prefix})

	if err := d.reconcile(ctx); err != nil {
		return err
	}
	// Commit a missed reset together with the successful startup allocation.
	missed := d.missedDailyReset(d.now())
	if missed {
		resetUsage(&d.poolState, d.now())
	}
	var alloc pool.Allocation
	reuse := false
	if d.poolState.ActiveAddress != nil {
		if d.poolState.NextIndex == 0 {
			return &Error{Code: state.CodeInvalidState, Message: "active_address present with next_index 0"}
		}
		index := d.poolState.ActiveIndex()
		want, err := d.pool.Address(index)
		if err != nil {
			return err
		}
		subnet, err := d.pool.Subnet(index)
		if err != nil {
			return err
		}
		addr, err := netip.ParsePrefix(*d.poolState.ActiveAddress)
		if err != nil || (addr.String() != want.String() &&
			addr.String() != legacySubnetAddress(subnet).String()) {
			return &Error{Code: state.CodeInvalidState,
				Message: fmt.Sprintf("active_address %q does not match pool index %d", *d.poolState.ActiveAddress, index)}
		}
		alloc = pool.Allocation{Index: index, Subnet: subnet, Address: addr}
		reuse = true
	} else {
		alloc, _, err = d.poolState.Draw(d.pool, d.cfg.Features.Blacklist, false, d.pick)
		if err != nil {
			return err
		}
	}
	if err := d.beginSession(ctx, alloc, reuse); err != nil {
		return err
	}
	if missed {
		d.event(LevelInfo, "pool_reset", Field{"reason", "catch_up"})
	}
	return nil
}

func (d *Daemon) interfaceError(action string, err error) error {
	if code := runner.ErrorCode(err); code != "" {
		return err
	}
	return &Error{Code: CodeInterfaceMissing, Message: fmt.Sprintf("%s: %v", action, err)}
}

// legacySubnetAddress reproduces the old subnet::1 address accepted for
// PoolState files written before full-width host variants (FR-003).
func legacySubnetAddress(subnet netip.Prefix) netip.Prefix {
	raw := subnet.Addr().As16()
	raw[15] |= 1
	return netip.PrefixFrom(netip.AddrFrom16(raw), subnet.Bits())
}

// addressInterface returns the interface that carries the active address.
// New sessions attach it to Config.Interface; legacy sessions without
// active_address_dev attached it to loopback (FR-004, FR-011).
func (d *Daemon) addressInterface() string {
	if d.session.ActiveAddressDev != "" {
		return d.session.ActiveAddressDev
	}
	return d.cfg.Interface
}

func (d *Daemon) sessionAddressDev(sess state.RunSession) (string, error) {
	if sess.ActiveAddressDev != "" {
		return sess.ActiveAddressDev, nil
	}
	loopback, err := d.runner.LoopbackInterface()
	if err != nil {
		return "", d.interfaceError("find loopback interface", err)
	}
	return loopback, nil
}

func (d *Daemon) beginSession(ctx context.Context, alloc pool.Allocation, reuse bool) error {
	// FR-018: persist intent before creating the service. No pool address
	// is recorded until the tunnel is ready.
	d.session = state.NewRunSession(d.pid, d.now())
	d.session.OwnedTunnel = d.cfg.Interface
	resumingGuard := d.reconnectGuard != ""
	if resumingGuard {
		d.session.GuardID = d.reconnectGuard
		d.session.Protected = d.cfg.Features.Protect
		d.reconnectGuard = ""
	}
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		return err
	}
	if d.cfg.HasDNSRules() {
		proxy, err := d.runner.StartDNS(d.cfg)
		if err != nil {
			d.session.OwnedTunnel = ""
			return d.abortStartup(ctx, &Error{Code: CodeHostBlockFailed, Message: fmt.Sprintf("start local DNS: %v", err)}, false)
		}
		d.dnsProxy = proxy
	}
	upCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	owned, err := d.runner.TunnelUp(upCtx, d.dataDir, d.cfg.Interface, d.cfg.TunnelConfig())
	cancel()
	if err != nil {
		if !owned {
			d.session.OwnedTunnel = ""
		}
		if ErrorCode(err) == "" {
			err = &Error{Code: CodeStartFailed, Message: "could not start WireGuard"}
		}
		return d.abortStartup(ctx, err, false)
	}
	// Remove any pre-existing default route on the WireGuard interface so only
	// configured routes use the tunnel; if ::/0 is configured it is added and
	// owned below. WireGuard on Windows installs ::/1 and 8000::/1 instead of
	// ::/0 to override the physical default route, so clear all three.
	for _, dst := range []string{"::/0", "::/1", "8000::/1"} {
		route := runner.Route{Dst: netip.MustParsePrefix(dst), Dev: d.cfg.Interface}
		if err := d.deleteRoute(ctx, route); err != nil {
			return d.abortStartup(ctx, &Error{
				Code:    CodeRouteRemoveFailed,
				Message: fmt.Sprintf("remove existing default route %s dev %s: %v", dst, d.cfg.Interface, err),
			}, false)
		}
	}
	addrStr := alloc.Address.String()
	if err := d.session.SetActiveAddressOn(addrStr, d.cfg.Interface); err != nil {
		return d.abortStartup(ctx, err, false)
	}
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		return d.abortStartup(ctx, err, false)
	}

	for _, rc := range d.staticRoutes() {
		if err := d.addSessionRoute(ctx, rc); err != nil {
			return d.abortStartup(ctx, err, false)
		}

	}

	if resumingGuard {
		if err := runner.ReattachGuard(d.session.GuardID, d.cfg.Interface); err != nil {
			return d.abortStartup(ctx, &Error{Code: CodeStartFailed, Message: "cannot restore protected routes"}, false)
		}
	} else if len(d.cfg.Features.Protect) > 0 {
		d.session.GuardID = "wgshift-" + rand.Text()
		d.session.Protected = d.cfg.Features.Protect
		if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
			d.session.GuardID = ""
			d.session.Protected = nil
			return d.abortStartup(ctx, err, false)
		}
		if err := runner.Guard(ctx, d.session.GuardID, d.cfg.Interface, d.session.Protected, true); err != nil {
			return d.abortStartup(ctx, &Error{Code: CodeStartFailed, Message: "cannot activate protected IPv6 routes: " + err.Error()}, false)
		}
	}
	if err := d.addAddress(ctx, d.cfg.Interface, alloc.Address); err != nil {
		primary := &Error{
			Code:    CodeAddrAddFailed,
			Message: fmt.Sprintf("attach address %s on %s: %v", addrStr, d.cfg.Interface, err),
		}
		return d.abortStartup(ctx, primary, false)
	}

	d.setDNSSource(alloc.Address.Addr())
	if err := d.startDomains(ctx); err != nil {
		return d.abortStartup(ctx, &Error{Code: CodeRouteAddFailed, Message: err.Error()}, true)
	}
	if err := d.enableDNS(ctx); err != nil {
		return d.abortStartup(ctx, err, true)
	}
	// Session becomes running before PoolState advances: a crash between the
	// two leaves a stale session pointing at the new address while next_index
	// is still unchanged, so reconciliation removes it and reuses the index.
	if err := d.session.Transition(state.SessionRunning); err != nil {
		return d.abortStartup(ctx, err, true)
	}
	d.session.LastRotationAt = state.FormatTime(d.now())
	d.session.LastRotationReason = state.RotationStartup
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		return d.abortStartup(ctx, persistedError("save running session", err), true)
	}

	updated := d.poolState
	if !reuse {
		updated.Record(alloc, false, "startup", d.now())
	}
	updated.ActiveAddress = &addrStr
	updated.UpdatedAt = state.FormatTime(d.now())
	if err := state.SavePoolState(d.statePath, updated); err != nil {
		return d.abortStartup(ctx, persistedError("save pool state", err), true)
	}
	d.poolState = updated
	d.active = alloc.Address
	d.running = true
	d.rotationGen = 0
	d.rotationSuccessAt = time.Time{}
	select {
	case <-d.rotationReset:
	default:
	}
	d.readyAt = d.now()
	if d.domains != nil {
		d.refreshDomains(d.domains)
		go d.runDomains(d.domains)
	}
	d.event(LevelInfo, EventSessionReady,
		Field{"active_address", addrStr},
		Field{"prefix_len", strconv.Itoa(alloc.Address.Bits())},
		Field{"used_count", strconv.FormatUint(updated.NextIndex, 10)},
		Field{"pool_size", strconv.FormatUint(d.pool.Size(), 10)})
	return nil
}

func persistedError(action string, err error) error {
	if code := ErrorCode(err); code != "" {
		return err
	}
	return &Error{Code: CodeCleanupFailed, Message: fmt.Sprintf("%s: %v", action, err)}
}

// FR-012: remove the recorded OS rule on stop, rollback and crash recovery.
func (d *Daemon) stopDNS(ctx context.Context, sess *state.RunSession) int {
	if d.domains != nil {
		d.domains.cancel()
		d.domains = nil
	}
	var err error
	if sess.OwnedDNS != "" {
		cleanup, cancel := context.WithTimeout(ctx, d.opTimeout)
		defer cancel()
		err = d.runner.RemoveDNS(cleanup, sess.OwnedDNS, sess.OwnedTunnel)
	}
	if d.dnsProxy != nil {
		err = errors.Join(err, d.dnsProxy.Close())
		d.dnsProxy = nil
	}
	if err != nil {
		return 1
	}
	sess.OwnedDNS = ""
	return 0
}

// Stop the tunnel only after all wgshift resources have been released.
// Keep ownership on failure so stale-session recovery can retry (FR-018).
func (d *Daemon) stopTunnel(ctx context.Context, sess *state.RunSession) error {
	if sess.GuardID != "" && d.reconnectGuard == "" {
		if err := runner.Guard(ctx, sess.GuardID, sess.OwnedTunnel, sess.Protected, false); err != nil {
			return err
		}
		sess.GuardID = ""
		sess.Protected = nil
	}
	if sess.OwnedTunnel == "" {
		return nil
	}
	downCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := d.runner.TunnelDown(downCtx, d.dataDir, sess.OwnedTunnel); err != nil {
		return err
	}
	sess.OwnedTunnel = ""
	return nil
}

// abortStartup rolls back the address (when applied) and all owned routes.
// A clean rollback deletes the session file and returns primary; leftovers
// persist cleanup_failed and return error[cleanup_failed].
func (d *Daemon) abortStartup(ctx context.Context, primary error, addressApplied bool) error {
	rollbackCtx := context.WithoutCancel(ctx)
	remaining := d.stopDNS(rollbackCtx, &d.session)
	if addressApplied && d.session.ActiveAddress != nil {
		addrStr := *d.session.ActiveAddress
		p, err := netip.ParsePrefix(addrStr)
		if err != nil || d.deleteAddress(rollbackCtx, d.addressInterface(), p) != nil {
			remaining++
		} else {
			d.session.ClearActiveAddress()
		}
	} else {
		// The address was planned for write-ahead but never installed.
		d.session.ClearActiveAddress()
	}
	routesRemaining, _ := d.rollbackRoutes(rollbackCtx)
	remaining += routesRemaining

	if remaining == 0 && d.stopTunnel(rollbackCtx, &d.session) != nil {
		remaining++
	}
	if remaining > 0 {
		d.markCleanupFailed(remaining)
		return &Error{
			Code:    CodeCleanupFailed,
			Message: fmt.Sprintf("rollback failed; %d items remain: %v", remaining, primary),
		}
	}
	if err := state.DeleteRunSession(d.sessionPath); err != nil {
		d.markCleanupFailed(0)
		return &Error{
			Code:    CodeCleanupFailed,
			Message: fmt.Sprintf("delete session after rollback: %v (%v)", err, primary),
		}
	}
	return primary
}

func (d *Daemon) rollbackRoutes(ctx context.Context) (int, error) {
	remaining := 0
	var firstErr error
	for _, r := range append([]state.OwnedRoute(nil), d.session.OwnedRoutes...) {
		rr, err := runnerRouteFromOwned(r)
		if err == nil {
			err = d.deleteRoute(ctx, rr)
		}
		if err != nil {
			remaining++
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		d.session.RemoveOwnedRoute(r.Dst, r.Dev)
	}
	return remaining, firstErr
}

func (d *Daemon) markCleanupFailed(remaining int) {
	if err := d.session.Transition(state.SessionCleanupFailed); err != nil {
		// Same-state transition is allowed; other invalid transitions leave
		// the existing state on disk.
	}
	d.session.LastError = CodeCleanupFailed
	_ = state.SaveRunSession(d.sessionPath, d.session)
	d.event(LevelErr, EventCleanupFailed,
		Field{"error_code", CodeCleanupFailed},
		Field{"remaining_items", strconv.Itoa(remaining)})
}

// reconcile cleans a stale RunSession left when the lock was free (FR-011).
func (d *Daemon) reconcile(ctx context.Context) error {
	sess, err := state.LoadRunSession(d.sessionPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return d.reconcileSession(ctx, sess)
}

func (d *Daemon) reconcileSession(ctx context.Context, sess state.RunSession) error {
	removedAddr := "-"
	removedRoutes := 0
	removedHosts := 0
	remaining := d.stopDNS(ctx, &sess)
	if sess.ActiveAddress != nil {
		addrStr := *sess.ActiveAddress
		p, err := netip.ParsePrefix(addrStr)
		dev, devErr := d.sessionAddressDev(sess)
		if err != nil || devErr != nil || d.deleteAddress(ctx, dev, p) != nil {
			remaining++
		} else {
			removedAddr = addrStr
			sess.ClearActiveAddress()
		}
	}
	for _, r := range append([]state.OwnedRoute(nil), sess.OwnedRoutes...) {
		rr, err := runnerRouteFromOwned(r)
		if err == nil {
			err = d.deleteRoute(ctx, rr)
		}
		if err != nil {
			remaining++
			continue
		}
		sess.RemoveOwnedRoute(r.Dst, r.Dev)
		removedRoutes++
	}
	for _, host := range append([]string(nil), sess.OwnedHosts...) {
		if err := d.unblockHost(ctx, host); err != nil {
			remaining++
			continue
		}
		sess.RemoveOwnedHost(host)
		removedHosts++
	}
	if remaining == 0 && d.stopTunnel(ctx, &sess) != nil {
		remaining++
	}
	if remaining > 0 {
		if err := sess.Transition(state.SessionCleanupFailed); err == nil {
			sess.LastError = CodeCleanupFailed
		}
		_ = state.SaveRunSession(d.sessionPath, sess)
		d.event(LevelErr, EventCleanupFailed,
			Field{"error_code", CodeCleanupFailed},
			Field{"remaining_items", strconv.Itoa(remaining)})
		return &Error{
			Code:    CodeCleanupFailed,
			Message: fmt.Sprintf("stale session reconciliation failed; %d items remain", remaining),
		}
	}
	if d.reconnectGuard != "" {
		// Preserve guard ownership even if the process exits during reconnect.
		sess.OwnedTunnel = d.cfg.Interface
		return state.SaveRunSession(d.sessionPath, sess)
	}
	if err := state.DeleteRunSession(d.sessionPath); err != nil {
		if err := sess.Transition(state.SessionCleanupFailed); err == nil {
			sess.LastError = CodeCleanupFailed
		}
		_ = state.SaveRunSession(d.sessionPath, sess)
		d.event(LevelErr, EventCleanupFailed,
			Field{"error_code", CodeCleanupFailed},
			Field{"remaining_items", "0"})
		return &Error{Code: CodeCleanupFailed, Message: fmt.Sprintf("delete stale session: %v", err)}
	}
	d.event(LevelInfo, EventReconciliationCompleted,
		Field{"removed_address", removedAddr},
		Field{"removed_routes", strconv.Itoa(removedRoutes)},
		Field{"removed_hosts", strconv.Itoa(removedHosts)})
	return nil
}

// Stop releases the active address and owned routes, preserves next_index and
// active_address for reuse on the next start, deletes the session file on
// clean cleanup, and releases the lock (FR-005).
func (d *Daemon) Stop(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.running && d.lock == nil {
		return nil
	}
	d.rejectShuttingDown()
	_ = d.cleanupControl()
	stopCtx := context.WithoutCancel(ctx)
	if err := d.session.Transition(state.SessionStopping); err == nil {
		_ = state.SaveRunSession(d.sessionPath, d.session)
	}

	removedAddr := "-"
	remaining := d.stopDNS(stopCtx, &d.session)
	if d.session.ActiveAddress != nil {
		addrStr := *d.session.ActiveAddress
		p, err := netip.ParsePrefix(addrStr)
		if err != nil {
			remaining++
		} else if err := d.deleteAddress(stopCtx, d.addressInterface(), p); err != nil {
			remaining++
		} else {
			removedAddr = addrStr
			d.session.ClearActiveAddress()
		}
	}
	removedRoutes := 0
	for _, r := range append([]state.OwnedRoute(nil), d.session.OwnedRoutes...) {
		rr, err := runnerRouteFromOwned(r)
		if err == nil {
			err = d.deleteRoute(stopCtx, rr)
		}
		if err != nil {
			remaining++
			continue
		}
		d.session.RemoveOwnedRoute(r.Dst, r.Dev)
		removedRoutes++
	}
	removedHosts := 0
	for _, host := range append([]string(nil), d.session.OwnedHosts...) {
		if err := d.unblockHost(stopCtx, host); err != nil {
			remaining++
			continue
		}
		d.session.RemoveOwnedHost(host)
		removedHosts++
	}

	if remaining == 0 && d.stopTunnel(stopCtx, &d.session) != nil {
		remaining++
	}
	if remaining > 0 {
		d.markCleanupFailed(remaining)
		d.finishLock()
		msg := fmt.Sprintf("cleanup failed; %d items remain", remaining)
		return &Error{Code: CodeCleanupFailed, Message: msg}
	}
	if err := state.DeleteRunSession(d.sessionPath); err != nil {
		d.markCleanupFailed(0)
		d.finishLock()
		return &Error{
			Code:    CodeCleanupFailed,
			Message: fmt.Sprintf("delete session after cleanup: %v", err),
		}
	}
	d.event(LevelInfo, EventCleanupCompleted,
		Field{"removed_address", removedAddr},
		Field{"removed_routes", strconv.Itoa(removedRoutes)},
		Field{"removed_hosts", strconv.Itoa(removedHosts)},
		Field{"remaining_routes", "0"})
	_ = d.cleanupControl()
	if err := d.releaseLockLocked(); err != nil {
		d.finishLock()
		return &Error{Code: CodeCleanupFailed, Message: fmt.Sprintf("release session lock: %v", err)}
	}
	d.running = false
	d.active = netip.Prefix{}
	return nil
}

func (d *Daemon) finishLock() {
	if d.lock != nil {
		_ = d.lock.Release()
		d.lock = nil
	}
	d.running = false
	d.active = netip.Prefix{}
}

func (d *Daemon) releaseLockLocked() error {
	if d.lock == nil {
		return nil
	}
	err := d.lock.Release()
	d.lock = nil
	return err
}

// FR-004, FR-029: both startup and live edits persist intent before OS changes.
func (d *Daemon) addSessionRoute(ctx context.Context, rc config.RouteConfig) error {
	owned := ownedRouteFromConfig(d.cfg.Interface, rc)
	rr, err := runnerRouteFromOwned(owned)
	if err != nil {
		return &Error{Code: CodeRouteAddFailed, Message: err.Error()}
	}
	if d.cfg.IsDirectDNSRoute(rc) {
		exists, err := d.runner.RouteExists(rr)
		if err != nil {
			return &Error{Code: CodeRouteAddFailed, Message: err.Error()}
		}
		if exists {
			return nil
		}
	}
	if err := d.session.AddOwnedRoute(owned); err != nil {
		return &Error{Code: CodeRouteAddFailed, Message: err.Error()}
	}
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		d.session.RemoveOwnedRoute(owned.Dst, owned.Dev)
		return &Error{Code: CodeRouteAddFailed, Message: fmt.Sprintf("record route %s dev %s: %v", owned.Dst, owned.Dev, err)}
	}
	if err := d.addRoute(ctx, rr); err != nil {
		d.session.RemoveOwnedRoute(owned.Dst, owned.Dev)
		return &Error{Code: CodeRouteAddFailed, Message: fmt.Sprintf("add route %s dev %s: %v", owned.Dst, owned.Dev, err)}
	}
	return nil
}

func (d *Daemon) enableDNS(ctx context.Context) error {
	// FR-012/019: only redirect DNS once upstream routes are ready.
	if runner.NeedsDNS(d.cfg) {
		d.session.OwnedDNS = "wgshift-" + rand.Text()
		if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
			d.session.OwnedDNS = ""
			return err
		}
		if err := d.runner.ApplyDNS(ctx, d.session.OwnedDNS, d.cfg); err != nil {
			return &Error{Code: CodeHostBlockFailed, Message: fmt.Sprintf("activate local DNS: %v", err)}
		}
	}
	return nil
}
