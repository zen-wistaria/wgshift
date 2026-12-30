package daemon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

var testNow = time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

type recordedEvent struct {
	at     time.Time
	level  Level
	name   string
	fields map[string]string
	line   string
}

type fixture struct {
	t      *testing.T
	dir    string
	cfg    config.Config
	p      pool.Pool
	fake   *runner.Fake
	now    time.Time
	mu     sync.Mutex
	events []recordedEvent
	out    bytes.Buffer
}

func newFixture(t *testing.T, cfg config.Config) *fixture {
	t.Helper()
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		t.Fatalf("pool.New: %v", err)
	}
	return &fixture{t: t, dir: t.TempDir(), cfg: cfg, p: p, fake: &runner.Fake{}, now: testNow}
}

func testConfig(routes ...config.RouteConfig) config.Config {
	return config.Config{
		Version:           config.ConfigVersion,
		Prefix:            "2001:db8:abcd:1200::/60",
		LoopbackPrefixLen: 64,
		Interface:         "wg0",
		WireGuardConfig:   "[Interface]\nPrivateKey = " + strings.Repeat("A", 43) + "=\n[Peer]\nPublicKey = " + strings.Repeat("B", 43) + "=\n",
		IntervalSeconds:   0,
		Routes:            routes,
		UpdatedAt:         "2026-12-29T00:00:00Z",
	}
}

func testRoute(dst string) config.RouteConfig {
	return config.RouteConfig{Dst: dst, Via: "fe80::1", Metric: 100}
}

func (f *fixture) emit(at time.Time, level Level, event string, fields ...Field) error {
	var b bytes.Buffer
	if err := writeEvent(&b, at, level, event, fields...); err != nil {
		return err
	}
	m := make(map[string]string, len(fields))
	for _, field := range fields {
		m[field.Key] = field.Value
	}
	rec := recordedEvent{at: at, level: level, name: event, fields: m, line: b.String()}
	f.mu.Lock()
	f.events = append(f.events, rec)
	f.out.WriteString(b.String())
	f.mu.Unlock()
	return nil
}

func (f *fixture) options() Options {
	return Options{
		Pick:    func(uint64) uint64 { return 0 },
		DataDir: f.dir,
		Config:  f.cfg,
		Runner:  f.fake,
		Out:     &f.out,
		Now:     func() time.Time { return f.now },
		PID:     4242,
		Emit:    f.emit,
	}
}

func (f *fixture) newDaemon() *Daemon {
	f.t.Helper()
	d, err := New(f.options())
	if err != nil {
		f.t.Fatalf("New: %v", err)
	}
	return d
}

func (f *fixture) eventNames() []string {
	f.t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	names := make([]string, len(f.events))
	for i, e := range f.events {
		names[i] = e.name
	}
	return names
}

func (f *fixture) findEvent(name string) (recordedEvent, bool) {
	f.t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, e := range f.events {
		if e.name == name {
			return e, true
		}
	}
	return recordedEvent{}, false
}

func (f *fixture) output() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.out.String()
}

func (f *fixture) eventsSnapshot() []recordedEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recordedEvent(nil), f.events...)
}

func (f *fixture) statePath() string   { return state.StatePath(f.dir) }
func (f *fixture) sessionPath() string { return state.SessionPath(f.dir) }

func (f *fixture) saveState(next uint64, active string) {
	f.t.Helper()
	ps := state.PoolState{
		Version:           state.StateVersion,
		ConfigFingerprint: f.p.Fingerprint(),
		NextIndex:         next,
		UpdatedAt:         state.FormatTime(testNow),
	}
	if active != "" {
		a := active
		ps.ActiveAddress = &a
	}
	if err := state.SavePoolState(f.statePath(), ps); err != nil {
		f.t.Fatalf("SavePoolState: %v", err)
	}
}

func (f *fixture) saveStaleSession(active string, routes ...state.OwnedRoute) {
	f.t.Helper()
	sess := state.NewRunSession(999, testNow)
	if active != "" {
		if err := sess.SetActiveAddress(active); err != nil {
			f.t.Fatalf("SetActiveAddress: %v", err)
		}
	}
	for _, r := range routes {
		if err := sess.AddOwnedRoute(r); err != nil {
			f.t.Fatalf("AddOwnedRoute: %v", err)
		}
	}
	if err := sess.Transition(state.SessionRunning); err != nil {
		f.t.Fatalf("Transition: %v", err)
	}
	if err := state.SaveRunSession(f.sessionPath(), sess); err != nil {
		f.t.Fatalf("SaveRunSession: %v", err)
	}
}

func (f *fixture) loadSession() state.RunSession {
	f.t.Helper()
	sess, err := state.LoadRunSession(f.sessionPath())
	if err != nil {
		f.t.Fatalf("LoadRunSession: %v", err)
	}
	return sess
}

func (f *fixture) loadState() state.PoolState {
	f.t.Helper()
	ps, err := state.LoadPoolStateFor(f.statePath(), f.p)
	if err != nil {
		f.t.Fatalf("LoadPoolStateFor: %v", err)
	}
	return ps
}

func (f *fixture) assertNoSession() {
	f.t.Helper()
	if _, err := os.Stat(f.sessionPath()); !errors.Is(err, fs.ErrNotExist) {
		f.t.Fatalf("session file still exists: %v", err)
	}
}

func (f *fixture) assertLockFree() {
	f.t.Helper()
	held, err := state.NewLock(state.LockPath(f.dir)).Held()
	if err != nil || held {
		f.t.Fatalf("lock still held: held=%v err=%v", held, err)
	}
}

func (f *fixture) assertLockHeld() {
	f.t.Helper()
	held, err := state.NewLock(state.LockPath(f.dir)).Held()
	if err != nil || !held {
		f.t.Fatalf("lock not held: held=%v err=%v", held, err)
	}
}

func runnerRoute(dst, dev, via string, metric int) runner.Route {
	p := netip.MustParsePrefix(dst)
	var a netip.Addr
	if via != "" {
		a = netip.MustParseAddr(via)
	}
	return runner.Route{Dst: p, Dev: dev, Via: a, Metric: metric}
}

func countOp(calls []runner.Call, op runner.Op) int {
	n := 0
	for _, c := range calls {
		if c.Op == op {
			n++
		}
	}
	return n
}

func ops(calls []runner.Call) []runner.Op {
	out := make([]runner.Op, len(calls))
	for i, c := range calls {
		out[i] = c.Op
	}
	return out
}

// FR-004 AC1, FR-003 AC1, FR-004 write-ahead, PRD §15 events.
func TestRun_StartAndApply(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	wantRoute := runnerRoute("::/0", "wg0", "fe80::1", 100)

	var seenStarting, seenPlanned, stateAbsentAtRoute, stateAbsentAtAddr bool
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		switch op {
		case runner.OpAddRoute:
			sess, err := state.LoadRunSession(f.sessionPath())
			if err == nil {
				seenStarting = sess.State == state.SessionStarting
				seenPlanned = sess.ActiveAddress != nil && *sess.ActiveAddress == "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" &&
					sess.ActiveAddressDev == "wg0"
			}
			_, err = os.Stat(f.statePath())
			stateAbsentAtRoute = errors.Is(err, fs.ErrNotExist)
		case runner.OpAddAddress:
			_, err := os.Stat(f.statePath())
			stateAbsentAtAddr = errors.Is(err, fs.ErrNotExist)
		}
		return nil
	}

	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.assertLockHeld()

	calls := f.fake.Calls()
	wantOps := []runner.Op{
		runner.OpTunnelUp,
		runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpDeleteRoute,
		runner.OpAddRoute, runner.OpAddAddress,
	}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	for i, dst := range []string{"::/0", "::/1", "8000::/1"} {
		if calls[1+i].Route != runnerRoute(dst, "wg0", "", 0) {
			t.Fatalf("default DeleteRoute[%s] = %+v", dst, calls[1+i].Route)
		}
	}
	if calls[4].Route != wantRoute {
		t.Fatalf("AddRoute = %+v, want %+v", calls[4].Route, wantRoute)
	}
	if calls[5].Iface != "wg0" || calls[5].Addr.String() != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("AddAddress = iface %q addr %s", calls[5].Iface, calls[5].Addr)
	}
	if !seenStarting || !seenPlanned {
		t.Fatalf("session write-ahead before AddRoute = state starting %v, planned addr %v", seenStarting, seenPlanned)
	}
	if !stateAbsentAtRoute || !stateAbsentAtAddr {
		t.Fatalf("state.json written before address attached: at route %v, at addr %v", stateAbsentAtRoute, stateAbsentAtAddr)
	}

	sess := f.loadSession()
	if sess.State != state.SessionRunning || sess.PID != 4242 {
		t.Fatalf("session state=%s pid=%d", sess.State, sess.PID)
	}
	if sess.ActiveAddress == nil || *sess.ActiveAddress != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" ||
		sess.ActiveAddressDev != "wg0" {
		t.Fatalf("session active_address = %v dev = %q", sess.ActiveAddress, sess.ActiveAddressDev)
	}
	if len(sess.OwnedRoutes) != 1 || sess.OwnedRoutes[0].Dst != "::/0" || sess.OwnedRoutes[0].Dev != "wg0" ||
		sess.OwnedRoutes[0].Via != "fe80::1" || sess.OwnedRoutes[0].Metric != 100 {
		t.Fatalf("session owned_routes = %+v", sess.OwnedRoutes)
	}
	if sess.LastRotationReason != state.RotationStartup || sess.LastRotationAt != "2026-12-29T10:00:00Z" {
		t.Fatalf("session rotation metadata = %q %q", sess.LastRotationAt, sess.LastRotationReason)
	}

	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("pool state = %+v", ps)
	}

	names := f.eventNames()
	if fmt.Sprint(names) != fmt.Sprint([]string{EventSessionStarted, EventSessionReady}) {
		t.Fatalf("events = %v", names)
	}
	started, _ := f.findEvent(EventSessionStarted)
	if started.level != LevelInfo || started.fields["pid"] != "4242" ||
		started.fields["prefix"] != "2001:db8:abcd:1200::/60" {
		t.Fatalf("session_started = %+v", started)
	}
	ready, _ := f.findEvent(EventSessionReady)
	if ready.level != LevelInfo ||
		ready.fields["active_address"] != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" ||
		ready.fields["prefix_len"] != "64" ||
		ready.fields["used_count"] != "1" ||
		ready.fields["pool_size"] != "16" {
		t.Fatalf("session_ready = %+v", ready)
	}
	if !strings.Contains(f.output(), "time=2026-12-29T10:00:00Z level=INFO event=session_ready ") {
		t.Fatalf("output = %q", f.output())
	}
	if !strings.HasSuffix(ready.line, "active_address=2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64 pool_size=16 prefix_len=64 used_count=1\n") {
		t.Fatalf("session_ready line = %q", ready.line)
	}

	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	f.assertLockFree()
}

// FR-003: a PoolState active_address written before full-width host
// variants (subnet::1) is still accepted and reused on start.
func TestRun_LegacyActiveAddressReused(t *testing.T) {
	const legacy = "2001:db8:abcd:1200::1/64"
	cfg := testConfig()
	f := newFixture(t, cfg)
	f.saveState(1, legacy)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start with legacy active_address: %v", err)
	}
	defer func() {
		if err := d.Stop(context.Background()); err != nil {
			t.Errorf("Stop: %v", err)
		}
	}()
	var added string
	for _, c := range f.fake.Calls() {
		if c.Op == runner.OpAddAddress {
			added = c.Addr.String()
		}
	}
	if added != legacy {
		t.Fatalf("reused address = %q, want legacy %q", added, legacy)
	}
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != legacy {
		t.Fatalf("pool state = %+v, want legacy active %q", ps, legacy)
	}
}

// FR-002/FR-004: routes follow Config.Interface at run time.
func TestRun_RouteFollowsConfigInterface(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	cfg.Interface = "wg1"
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	var route runner.Route
	found := false
	addrIface := ""
	for _, call := range f.fake.Calls() {
		if call.Op == runner.OpAddRoute {
			route = call.Route
			found = true
		}
		if call.Op == runner.OpAddAddress {
			addrIface = call.Iface
		}
	}
	if !found || route.Dev != "wg1" {
		t.Fatalf("AddRoute = %+v (found %v), want dev wg1", route, found)
	}
	if addrIface != "wg1" {
		t.Fatalf("AddAddress iface = %q, want wg1 so outbound source uses prefix address", addrIface)
	}
	sess := f.loadSession()
	if len(sess.OwnedRoutes) != 1 || sess.OwnedRoutes[0].Dev != "wg1" || sess.ActiveAddressDev != "wg1" {
		t.Fatalf("session owned_routes = %+v active_address_dev = %q, want wg1", sess.OwnedRoutes, sess.ActiveAddressDev)
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}

// FR-004 AC3: a second session is rejected with run_active before any OS call.
func TestRun_RejectsSecondSession(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	d1 := f.newDaemon()
	if err := d1.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer func() { _ = d1.Stop(context.Background()) }()

	fake2 := &runner.Fake{}
	opts := f.options()
	opts.Runner = fake2
	d2, err := New(opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = d2.Start(context.Background())
	if got := ErrorCode(err); got != state.CodeRunActive {
		t.Fatalf("second Start err code = %q, want %q (err=%v)", got, state.CodeRunActive, err)
	}
	if len(fake2.Calls()) != 0 {
		t.Fatalf("second Start made OS calls: %v", fake2.Calls())
	}
	f.assertLockHeld()
}

func TestRun_InterfaceMissing(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	cfg.Interface = "wg9"
	f := newFixture(t, cfg)
	f.fake.Interfaces = map[string]bool{"wg9": false}
	d := f.newDaemon()
	err := d.Start(context.Background())
	if got := ErrorCode(err); got != CodeInterfaceMissing {
		t.Fatalf("Start err code = %q, want %q (err=%v)", got, CodeInterfaceMissing, err)
	}
	calls := f.fake.Calls()
	if len(calls) != 2 || calls[0].Op != runner.OpTunnelUp || calls[1].Op != runner.OpTunnelDown {
		t.Fatalf("calls = %v, want only tunnel start and rollback", ops(calls))
	}
	f.assertNoSession()
	f.assertLockFree()
}

func TestRun_AdoptsFingerprintWhenNextIndexZero(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	oldPool, err := pool.New("2001:db8:ffff::/60", 64)
	if err != nil {
		t.Fatalf("pool.New: %v", err)
	}
	if err := state.SavePoolState(f.statePath(), state.NewPoolState(oldPool.Fingerprint(), testNow)); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	got, err := state.LoadPoolState(f.statePath())
	if err != nil {
		t.Fatalf("LoadPoolState: %v", err)
	}
	if got.ConfigFingerprint != f.p.Fingerprint() || got.NextIndex != 1 {
		t.Fatalf("state after start = %+v, want fingerprint %s next_index 1", got, f.p.Fingerprint())
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	d2 := f.newDaemon()
	if err := d2.Start(context.Background()); err != nil {
		t.Fatalf("restart Start: %v", err)
	}
	defer func() { _ = d2.Stop(context.Background()) }()
}

func TestRun_StateMismatch(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	ps := state.PoolState{
		Version:           state.StateVersion,
		ConfigFingerprint: strings.Repeat("a", 64),
		NextIndex:         2,
		UpdatedAt:         state.FormatTime(testNow),
	}
	if err := state.SavePoolState(f.statePath(), ps); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	d := f.newDaemon()
	err := d.Start(context.Background())
	if got := ErrorCode(err); got != state.CodeStateMismatch {
		t.Fatalf("Start err code = %q, want %q (err=%v)", got, state.CodeStateMismatch, err)
	}
	for _, c := range f.fake.Calls() {
		if c.Op != runner.OpInterfaceExists && c.Op != runner.OpLoopback {
			t.Fatalf("unexpected OS mutation on state_mismatch: %v", c)
		}
	}
	f.assertNoSession()
	f.assertLockFree()
	got, err := state.LoadPoolState(f.statePath())
	if err != nil {
		t.Fatalf("LoadPoolState: %v", err)
	}
	if got.NextIndex != 2 {
		t.Fatalf("state next_index changed: %d", got.NextIndex)
	}
}

// FR-004 AC2: second route failure rolls back the first route only.
func TestRun_RollbackOnRouteFailure(t *testing.T) {
	r1 := testRoute("::/0")
	r2 := testRoute("2001:db8:ffff::/48")
	f := newFixture(t, testConfig(r1, r2))
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpAddRoute && n == 2 {
			return errors.New("route already exists")
		}
		return nil
	}
	d := f.newDaemon()
	err := d.Start(context.Background())
	if got := ErrorCode(err); got != CodeRouteAddFailed {
		t.Fatalf("Start err code = %q, want %q (err=%v)", got, CodeRouteAddFailed, err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{
		runner.OpTunnelUp,
		runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpDeleteRoute,
		runner.OpAddRoute, runner.OpAddRoute,
		runner.OpDeleteRoute, runner.OpTunnelDown,
	}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	wantR1 := runnerRoute("::/0", "wg0", "fe80::1", 100)
	if calls[6].Route != wantR1 {
		t.Fatalf("DeleteRoute = %+v, want %+v", calls[6].Route, wantR1)
	}
	if countOp(calls, runner.OpAddAddress) != 0 || countOp(calls, runner.OpDeleteAddress) != 0 {
		t.Fatalf("address operations on route failure: %v", ops(calls))
	}
	f.assertNoSession()
	f.assertLockFree()
	if _, err := os.Stat(f.statePath()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("state.json created despite route failure: %v", err)
	}
	if _, ok := f.findEvent(EventSessionReady); ok {
		t.Fatal("session_ready emitted on failed start")
	}
}

// FR-003 AC4: address attach failure rolls back routes and leaves next_index unchanged.
func TestRun_AddrAddFailedRollback(t *testing.T) {
	f := newFixture(t, testConfig(testRoute("::/0"), testRoute("2001:db8:ffff::/48")))
	f.fake.AddAddressErr = errors.New("address rejected")
	d := f.newDaemon()
	err := d.Start(context.Background())
	if got := ErrorCode(err); got != CodeAddrAddFailed {
		t.Fatalf("Start err code = %q, want %q (err=%v)", got, CodeAddrAddFailed, err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{
		runner.OpTunnelUp,
		runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpDeleteRoute,
		runner.OpAddRoute, runner.OpAddRoute, runner.OpAddAddress,
		runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpTunnelDown,
	}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	if countOp(calls, runner.OpDeleteAddress) != 0 {
		t.Fatal("DeleteAddress called for never-attached address")
	}
	f.assertNoSession()
	f.assertLockFree()
	if _, err := os.Stat(f.statePath()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("state.json created despite addr failure: %v", err)
	}
}

// FR-005 AC1/AC4, M-3: clean stop removes only owned address/routes, keeps
// next_index, deletes session, releases lock, emits cleanup_completed.
func TestRun_CleanShutdown(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.fake.Reset()
	f.fake.ErrFunc = nil

	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{runner.OpDeleteAddress, runner.OpDeleteRoute, runner.OpTunnelDown}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	if calls[0].Iface != "wg0" || calls[0].Addr.String() != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("DeleteAddress = %+v", calls[0])
	}
	if calls[1].Route != runnerRoute("::/0", "wg0", "fe80::1", 100) {
		t.Fatalf("DeleteRoute = %+v", calls[1].Route)
	}
	f.assertNoSession()
	f.assertLockFree()
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("state after stop = %+v, want active address preserved for reuse", ps)
	}
	ev, ok := f.findEvent(EventCleanupCompleted)
	if !ok {
		t.Fatalf("cleanup_completed missing; events=%v", f.eventNames())
	}
	if ev.level != LevelInfo ||
		ev.fields["removed_address"] != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" ||
		ev.fields["removed_routes"] != "1" ||
		ev.fields["remaining_routes"] != "0" {
		t.Fatalf("cleanup_completed = %+v", ev)
	}

	// Idempotent Stop when already stopped.
	f.fake.Reset()
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("second Stop: %v", err)
	}
	if len(f.fake.Calls()) != 0 {
		t.Fatalf("second Stop made calls: %v", f.fake.Calls())
	}
}

// FR-005 AC1: context cancellation (Ctrl+C/SIGTERM stand-in) stops cleanly.
func TestRun_ContextCancel(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	opts := f.options()
	inner := opts.Emit
	ready := make(chan struct{})
	var once sync.Once
	opts.Emit = func(at time.Time, level Level, event string, fields ...Field) error {
		err := inner(at, level, event, fields...)
		if event == EventSessionReady {
			once.Do(func() { close(ready) })
		}
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- Run(ctx, opts) }()
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("session did not become ready")
	}
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run after cancel: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop within 5s after cancel")
	}
	f.assertNoSession()
	f.assertLockFree()
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("state after cancel = %+v, want active address preserved", ps)
	}
	calls := f.fake.Calls()
	if countOp(calls, runner.OpDeleteAddress) != 1 || countOp(calls, runner.OpDeleteRoute) != 4 {
		t.Fatalf("cleanup calls = %v", ops(calls))
	}
	if _, ok := f.findEvent(EventCleanupCompleted); !ok {
		t.Fatalf("cleanup_completed missing; events=%v", f.eventNames())
	}
}

// FR-005 AC2: failed route delete releases the address, keeps the failed route
// in the session as cleanup_failed, and returns error[cleanup_failed].
func TestRun_CleanupFailure(t *testing.T) {
	cfg := testConfig(testRoute("::/0"), testRoute("2001:db8:ffff::/48"))
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.fake.Reset()
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpDeleteRoute && n == 2 {
			return errors.New("route delete failed")
		}
		return nil
	}
	err := d.Stop(context.Background())
	if got := ErrorCode(err); got != CodeCleanupFailed {
		t.Fatalf("Stop err code = %q, want %q (err=%v)", got, CodeCleanupFailed, err)
	}
	calls := f.fake.Calls()
	if countOp(calls, runner.OpDeleteAddress) != 1 || countOp(calls, runner.OpDeleteRoute) != 2 {
		t.Fatalf("ops = %v", ops(calls))
	}
	sess := f.loadSession()
	if sess.State != state.SessionCleanupFailed || sess.LastError != CodeCleanupFailed {
		t.Fatalf("session state=%s last_error=%q", sess.State, sess.LastError)
	}
	if sess.ActiveAddress != nil {
		t.Fatalf("address not released: %v", *sess.ActiveAddress)
	}
	if len(sess.OwnedRoutes) != 1 || sess.OwnedRoutes[0].Dst != "2001:db8:ffff::/48" {
		t.Fatalf("remaining owned routes = %+v", sess.OwnedRoutes)
	}
	f.assertLockFree()
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("state after cleanup failure = %+v, want active address preserved", ps)
	}
	ev, ok := f.findEvent(EventCleanupFailed)
	if !ok {
		t.Fatalf("cleanup_failed missing; events=%v", f.eventNames())
	}
	if ev.level != LevelErr || ev.fields["error_code"] != CodeCleanupFailed || ev.fields["remaining_items"] != "1" {
		t.Fatalf("cleanup_failed = %+v", ev)
	}
	if _, ok := f.findEvent(EventCleanupCompleted); ok {
		t.Fatal("cleanup_completed emitted on cleanup failure")
	}
}

func TestRun_CleanupFailureAddressKept(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.fake.Reset()
	f.fake.DeleteAddressErr = errors.New("address could not be removed")
	err := d.Stop(context.Background())
	if got := ErrorCode(err); got != CodeCleanupFailed {
		t.Fatalf("Stop err code = %q, want %q (err=%v)", got, CodeCleanupFailed, err)
	}
	sess := f.loadSession()
	if sess.State != state.SessionCleanupFailed || sess.ActiveAddress == nil {
		t.Fatalf("session = %+v", sess)
	}
	if len(sess.OwnedRoutes) != 0 {
		t.Fatalf("routes not cleaned: %+v", sess.OwnedRoutes)
	}
	ps := f.loadState()
	if ps.ActiveAddress == nil || ps.NextIndex != 1 {
		t.Fatalf("state = %+v", ps)
	}
	f.assertLockFree()
}

// PRD R-4: already-absent address/route on cleanup counts as clean.
func TestRun_CleanupAlreadyAbsentTolerated(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.fake.Reset()
	f.fake.DeleteAddressErr = fmt.Errorf("already absent: %w", fs.ErrNotExist)
	f.fake.DeleteRouteErr = fmt.Errorf("already absent: %w", fs.ErrNotExist)
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	f.assertNoSession()
	f.assertLockFree()
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("state = %+v, want active address preserved", ps)
	}
	if _, ok := f.findEvent(EventCleanupCompleted); !ok {
		t.Fatalf("cleanup_completed missing; events=%v", f.eventNames())
	}
}

// FR-011 AC1/AC3: stale session is cleaned before new routes/address and the
// next allocation continues from state.next_index.
func TestRun_StaleReconciliationSuccess(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	oldAddr := "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64"
	oldRoute := state.OwnedRoute{Dst: "2001:db8:ffff::/48", Dev: "wg0", Via: "fe80::1", Metric: 100}
	f.saveState(1, oldAddr)
	f.saveStaleSession(oldAddr, oldRoute)

	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{
		runner.OpLoopback,
		runner.OpDeleteAddress, runner.OpDeleteRoute, runner.OpTunnelUp,
		runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpDeleteRoute,
		runner.OpAddRoute, runner.OpAddAddress,
	}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	if calls[1].Addr.String() != oldAddr {
		t.Fatalf("stale DeleteAddress = %v", calls[1].Addr)
	}
	if calls[2].Route != runnerRoute("2001:db8:ffff::/48", "wg0", "fe80::1", 100) {
		t.Fatalf("stale DeleteRoute = %+v", calls[2].Route)
	}
	if calls[8].Addr.String() != oldAddr {
		t.Fatalf("reattached address = %v, want reused active address %s", calls[8].Addr, oldAddr)
	}
	names := f.eventNames()
	if fmt.Sprint(names) != fmt.Sprint([]string{EventSessionStarted, EventReconciliationCompleted, EventSessionReady}) {
		t.Fatalf("events = %v", names)
	}
	ev, _ := f.findEvent(EventReconciliationCompleted)
	if ev.level != LevelInfo || ev.fields["removed_address"] != oldAddr || ev.fields["removed_routes"] != "1" {
		t.Fatalf("reconciliation_completed = %+v", ev)
	}
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != oldAddr {
		t.Fatalf("state = %+v, want active address reused", ps)
	}
	sess := f.loadSession()
	if sess.State != state.SessionRunning || len(sess.OwnedRoutes) != 1 || sess.OwnedRoutes[0].Dst != "::/0" {
		t.Fatalf("session = %+v", sess)
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}

// FR-011 AC4: reconciliation failure stops before adding route/address.
func TestRun_ReconciliationFailure(t *testing.T) {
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
	wantOps := []runner.Op{
		runner.OpLoopback,
		runner.OpDeleteAddress, runner.OpDeleteRoute,
	}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	f.assertLockFree()
	sess := f.loadSession()
	if sess.State != state.SessionCleanupFailed || sess.LastError != CodeCleanupFailed {
		t.Fatalf("session state=%s last_error=%q", sess.State, sess.LastError)
	}
	if sess.ActiveAddress != nil {
		t.Fatalf("address was removed but still recorded: %v", *sess.ActiveAddress)
	}
	if len(sess.OwnedRoutes) != 1 || sess.OwnedRoutes[0].Dst != oldRoute.Dst {
		t.Fatalf("remaining routes = %+v", sess.OwnedRoutes)
	}
	if ps := f.loadState(); ps.NextIndex != 1 {
		t.Fatalf("next_index changed: %d", ps.NextIndex)
	}
	ev, ok := f.findEvent(EventCleanupFailed)
	if !ok {
		t.Fatalf("cleanup_failed missing; events=%v", f.eventNames())
	}
	if ev.level != LevelErr || ev.fields["error_code"] != CodeCleanupFailed || ev.fields["remaining_items"] != "1" {
		t.Fatalf("cleanup_failed = %+v", ev)
	}
	if _, ok := f.findEvent(EventSessionReady); ok {
		t.Fatal("session_ready emitted after reconciliation failure")
	}
}

// FR-003 AC3: initial allocation from an exhausted pool reports pool_exhausted
// with no OS mutation, no session file, and lock released.
func TestRun_PoolExhaustedInitial(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	f.saveState(f.p.Size(), "")
	d := f.newDaemon()
	err := d.Start(context.Background())
	if got := ErrorCode(err); got != pool.CodePoolExhausted {
		t.Fatalf("Start err code = %q, want %q (err=%v)", got, pool.CodePoolExhausted, err)
	}
	calls := f.fake.Calls()
	for _, c := range calls {
		if c.Op != runner.OpInterfaceExists && c.Op != runner.OpLoopback {
			t.Fatalf("unexpected OS mutation on pool_exhausted: %v", c)
		}
	}
	f.assertNoSession()
	f.assertLockFree()
	ps := f.loadState()
	if ps.NextIndex != f.p.Size() || ps.ActiveAddress != nil {
		t.Fatalf("state changed: %+v", ps)
	}
	if _, ok := f.findEvent(EventSessionReady); ok {
		t.Fatal("session_ready emitted on pool_exhausted")
	}
}

func TestRotate_SuccessAndShutdown(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.fake.Reset()
	if err := d.Rotate(context.Background(), state.RotationManual); err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{runner.OpDeleteAddress, runner.OpAddAddress}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want old deleted before new attached", got)
	}
	if calls[0].Addr.String() != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" || calls[1].Addr.String() != "2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64" {
		t.Fatalf("addresses = %v -> %v", calls[0].Addr, calls[1].Addr)
	}
	ps := f.loadState()
	if ps.NextIndex != 2 || ps.ActiveAddress == nil || *ps.ActiveAddress != "2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64" {
		t.Fatalf("state = %+v, want active address rotated to index 1", ps)
	}
	sess := f.loadSession()
	if sess.State != state.SessionRunning || sess.ActiveAddress == nil ||
		*sess.ActiveAddress != "2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64" ||
		sess.LastRotationReason != state.RotationManual ||
		sess.LastRotationAt != "2026-12-29T10:00:00Z" {
		t.Fatalf("session = %+v", sess)
	}
	ev, ok := f.findEvent(EventRotationSucceeded)
	if !ok {
		t.Fatalf("rotation_succeeded missing; events=%v", f.eventNames())
	}
	if ev.level != LevelInfo ||
		ev.fields["reason"] != "manual" ||
		ev.fields["old_address"] != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" ||
		ev.fields["new_address"] != "2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64" ||
		ev.fields["next_index"] != "2" ||
		ev.fields["duration_ms"] != "0" {
		t.Fatalf("rotation_succeeded = %+v", ev)
	}

	f.fake.Reset()
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	calls = f.fake.Calls()
	if len(calls) != 3 || calls[2].Op != runner.OpTunnelDown || calls[0].Op != runner.OpDeleteAddress ||
		calls[0].Addr.String() != "2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64" || calls[1].Op != runner.OpDeleteRoute {
		t.Fatalf("stop calls = %+v", calls)
	}
	ps = f.loadState()
	if ps.NextIndex != 2 || ps.ActiveAddress == nil || *ps.ActiveAddress != "2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64" {
		t.Fatalf("state after stop = %+v, want active address preserved", ps)
	}
	f.assertNoSession()
	f.assertLockFree()
}

// FR-003 AC4: failed attach re-adds the old address and leaves state unchanged.
func TestRotate_AttachFailureRestoresOld(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.fake.Reset()
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpAddAddress && n == 1 {
			return errors.New("new address rejected")
		}
		return nil
	}
	err := d.Rotate(context.Background(), state.RotationManual)
	if got := ErrorCode(err); got != CodeAddrAddFailed {
		t.Fatalf("Rotate err code = %q, want %q (err=%v)", got, CodeAddrAddFailed, err)
	}
	calls := f.fake.Calls()
	wantOps := []runner.Op{runner.OpDeleteAddress, runner.OpAddAddress, runner.OpAddAddress}
	if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
		t.Fatalf("ops = %v, want %v", got, wantOps)
	}
	if calls[0].Addr.String() != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" ||
		calls[1].Addr.String() != "2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64" ||
		calls[2].Addr.String() != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("address order = %+v", calls)
	}
	ps := f.loadState()
	if ps.NextIndex != 1 || ps.ActiveAddress == nil || *ps.ActiveAddress != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" {
		t.Fatalf("state changed after failed rotation: %+v", ps)
	}
	sess := f.loadSession()
	if sess.State != state.SessionRunning || sess.ActiveAddress == nil ||
		*sess.ActiveAddress != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" ||
		sess.LastRotationReason != state.RotationStartup {
		t.Fatalf("session = %+v", sess)
	}
	ev, ok := f.findEvent(EventRotationFailed)
	if !ok {
		t.Fatalf("rotation_failed missing; events=%v", f.eventNames())
	}
	if ev.level != LevelWarn ||
		ev.fields["reason"] != "manual" ||
		ev.fields["error_code"] != CodeAddrAddFailed ||
		ev.fields["active_address"] != "2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64" ||
		ev.fields["next_index"] != "1" ||
		ev.fields["duration_ms"] != "0" {
		t.Fatalf("rotation_failed = %+v", ev)
	}
	if _, ok := f.findEvent(EventRotationSucceeded); ok {
		t.Fatal("rotation_succeeded emitted on failed rotation")
	}

	f.fake.ErrFunc = nil
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
}

// FR-003 AC3, FR-007 AC4: pool exhaustion leaves the active address and
// next_index intact, logs rotation_failed, and keeps the session running.
func TestRotate_PoolExhausted(t *testing.T) {
	cfg := testConfig(testRoute("::/0"))
	f := newFixture(t, cfg)
	f.saveState(15, "")
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	ps := f.loadState()
	if ps.NextIndex != 16 || ps.ActiveAddress == nil {
		t.Fatalf("state after start = %+v", ps)
	}
	active := *ps.ActiveAddress
	f.fake.Reset()
	err := d.Rotate(context.Background(), state.RotationAuto)
	if got := ErrorCode(err); got != pool.CodePoolExhausted {
		t.Fatalf("Rotate err code = %q, want %q (err=%v)", got, pool.CodePoolExhausted, err)
	}
	if len(f.fake.Calls()) != 0 {
		t.Fatalf("OS calls on exhausted rotation: %v", ops(f.fake.Calls()))
	}
	ps = f.loadState()
	if ps.NextIndex != 16 || ps.ActiveAddress == nil || *ps.ActiveAddress != active {
		t.Fatalf("state changed on exhausted rotation: %+v", ps)
	}
	sess := f.loadSession()
	if sess.State != state.SessionRunning || sess.ActiveAddress == nil || *sess.ActiveAddress != active {
		t.Fatalf("session = %+v", sess)
	}
	ev, ok := f.findEvent(EventRotationFailed)
	if !ok {
		t.Fatalf("rotation_failed missing; events=%v", f.eventNames())
	}
	if ev.level != LevelWarn ||
		ev.fields["reason"] != "auto" ||
		ev.fields["error_code"] != pool.CodePoolExhausted ||
		ev.fields["active_address"] != active ||
		ev.fields["next_index"] != "16" {
		t.Fatalf("rotation_failed = %+v", ev)
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	f.assertNoSession()
	f.assertLockFree()
	ps = f.loadState()
	if ps.NextIndex != 16 || ps.ActiveAddress == nil || *ps.ActiveAddress != active {
		t.Fatalf("state after stop = %+v, want active address preserved", ps)
	}
}

func TestRotate_NotRunning(t *testing.T) {
	f := newFixture(t, testConfig(testRoute("::/0")))
	d := f.newDaemon()
	err := d.Rotate(context.Background(), state.RotationManual)
	if got := ErrorCode(err); got != CodeNotRunning {
		t.Fatalf("Rotate err code = %q, want %q (err=%v)", got, CodeNotRunning, err)
	}
}

// FR-004: existing default route on the WireGuard interface is removed so only
// configured routes use the tunnel; configuring ::/0 adds and owns it.
func TestRun_DefaultRouteAllowlist(t *testing.T) {
	t.Run("specific routes only", func(t *testing.T) {
		cfg := testConfig(testRoute("2001:db8:ffff::/48"))
		f := newFixture(t, cfg)
		d := f.newDaemon()
		if err := d.Start(context.Background()); err != nil {
			t.Fatalf("Start: %v", err)
		}
		calls := f.fake.Calls()
		wantOps := []runner.Op{
			runner.OpTunnelUp,
			runner.OpDeleteRoute, runner.OpDeleteRoute, runner.OpDeleteRoute,
			runner.OpAddRoute, runner.OpAddAddress,
		}
		if got := ops(calls); fmt.Sprint(got) != fmt.Sprint(wantOps) {
			t.Fatalf("ops = %v, want %v", got, wantOps)
		}
		for i, dst := range []string{"::/0", "::/1", "8000::/1"} {
			if calls[1+i].Route != runnerRoute(dst, "wg0", "", 0) {
				t.Fatalf("default DeleteRoute[%s] = %+v", dst, calls[1+i].Route)
			}
		}
		if calls[4].Route != runnerRoute("2001:db8:ffff::/48", "wg0", "fe80::1", 100) {
			t.Fatalf("AddRoute = %+v", calls[4].Route)
		}
		sess := f.loadSession()
		if len(sess.OwnedRoutes) != 1 || sess.OwnedRoutes[0].Dst != "2001:db8:ffff::/48" {
			t.Fatalf("owned_routes = %+v, want only configured route", sess.OwnedRoutes)
		}
		f.fake.Reset()
		if err := d.Stop(context.Background()); err != nil {
			t.Fatalf("Stop: %v", err)
		}
		calls = f.fake.Calls()
		if countOp(calls, runner.OpDeleteAddress) != 1 || countOp(calls, runner.OpDeleteRoute) != 1 ||
			calls[1].Route != runnerRoute("2001:db8:ffff::/48", "wg0", "fe80::1", 100) {
			t.Fatalf("stop calls = %v", ops(calls))
		}
	})

	t.Run("configured default route", func(t *testing.T) {
		cfg := testConfig(testRoute("::/0"), testRoute("2001:db8:ffff::/48"))
		f := newFixture(t, cfg)
		d := f.newDaemon()
		if err := d.Start(context.Background()); err != nil {
			t.Fatalf("Start: %v", err)
		}
		sess := f.loadSession()
		if len(sess.OwnedRoutes) != 2 || sess.OwnedRoutes[0].Dst != "::/0" {
			t.Fatalf("owned_routes = %+v, want configured ::/0 owned", sess.OwnedRoutes)
		}
		if err := d.Stop(context.Background()); err != nil {
			t.Fatalf("Stop: %v", err)
		}
		f.assertNoSession()
		f.assertLockFree()
	})
}

func TestRun_DefaultRouteRemoveFailure(t *testing.T) {
	f := newFixture(t, testConfig(testRoute("2001:db8:ffff::/48")))
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpDeleteRoute && n == 1 {
			return errors.New("default route removal denied")
		}
		return nil
	}
	d := f.newDaemon()
	err := d.Start(context.Background())
	if got := ErrorCode(err); got != CodeRouteRemoveFailed {
		t.Fatalf("Start err code = %q, want %q (err=%v)", got, CodeRouteRemoveFailed, err)
	}
	for _, c := range f.fake.Calls() {
		if c.Op == runner.OpAddRoute || c.Op == runner.OpAddAddress {
			t.Fatalf("OS mutation after default route removal failure: %v", c)
		}
	}
	f.assertNoSession()
	f.assertLockFree()
}

// FR-005/R-4: cleanup succeeds when the WireGuard interface is already gone.
func TestRun_CleanupMissingInterfaceTolerated(t *testing.T) {
	f := newFixture(t, testConfig(testRoute("2001:db8:ffff::/48")))
	d := f.newDaemon()
	if err := d.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.fake.Reset()
	missing := &runner.Error{Code: runner.CodeInterfaceMissing, Message: "interface removed"}
	f.fake.DeleteAddressErr = missing
	f.fake.DeleteRouteErr = missing
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	f.assertNoSession()
	f.assertLockFree()
	if _, ok := f.findEvent(EventCleanupCompleted); !ok {
		t.Fatalf("cleanup_completed missing; events=%v", f.eventNames())
	}
}

func TestNew_InvalidConfig(t *testing.T) {
	_, err := New(Options{DataDir: t.TempDir(), Config: config.Config{}, Runner: &runner.Fake{}})
	if got := ErrorCode(err); got != config.CodeInvalidConfig {
		t.Fatalf("New err code = %q, want %q (err=%v)", got, config.CodeInvalidConfig, err)
	}
	if _, err := New(Options{DataDir: t.TempDir(), Config: testConfig(), Runner: nil}); err == nil {
		t.Fatal("New accepted nil runner")
	}
}
