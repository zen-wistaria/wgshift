package daemon

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/runner"
)

type tokenStub struct {
	mu    sync.Mutex
	usage uint64
	err   error
	calls int
}

func (s *tokenStub) set(usage uint64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.usage = usage
	s.err = err
}

func (s *tokenStub) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *tokenStub) fn(context.Context) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.err != nil {
		return 0, s.err
	}
	return s.usage, nil
}

func tokenTestConfig() config.Config {
	cfg := testConfig(testRoute("::/0"))
	cfg.IntervalSeconds = 0
	cfg.AutoRotateTokens = true
	cfg.TokenThresholdMillions = 15
	return cfg
}

// FR-013: token total comes from exact integers, including cache counters, so
// 1000m stays exactly 1,000,000,000 tokens and display rounding is irrelevant.
func TestParseOpenCodeTokenUsage_FR013(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    uint64
		wantErr bool
	}{
		{
			name: "over one billion exact",
			raw:  `{"tokens":{"input":700000000,"output":200000000,"reasoning":100000000,"cache":{"read":1000000000,"write":123456}}}`,
			want: 2_000_123_456,
		},
		{
			name: "12.2m remains exact",
			raw:  `{"tokens":{"input":2000000,"output":1000000,"reasoning":1000000,"cache":{"read":8200000,"write":0}}}`,
			want: 12_200_000,
		},
		{
			name:    "malformed json",
			raw:     `not json`,
			wantErr: true,
		},
		{
			name:    "negative counter",
			raw:     `{"tokens":{"input":-1}}`,
			wantErr: true,
		},
		{
			name:    "uint64 overflow",
			raw:     `{"tokens":{"input":18446744073709551615,"output":1}}`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOpenCodeTokenUsage([]byte(tt.raw))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseOpenCodeTokenUsage = %d, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseOpenCodeTokenUsage: %v", err)
			}
			if got != tt.want {
				t.Fatalf("parseOpenCodeTokenUsage = %d, want %d", got, tt.want)
			}
		})
	}
}

// FR-013 AC1/AC2: below threshold and exactly at 15m, then catch up for 30m
// and 45m crossings.
func TestRun_TokenRotate_Thresholds(t *testing.T) {
	f := newFixture(t, tokenTestConfig())
	stub := &tokenStub{}
	stub.set(0, nil)
	h := newServeHarness(t, f)
	h.opts.TokenUsage = stub.fn
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(30 * time.Second)
	if calls := stub.callCount(); calls != 1 {
		t.Fatalf("baseline token calls = %d, want 1", calls)
	}

	stub.set(14_999_999, nil)
	h.fc.Advance(30 * time.Second)
	h.waitAfter(30 * time.Second)
	if ps := f.loadState(); ps.NextIndex != 1 {
		t.Fatalf("next_index below 15m = %d, want 1", ps.NextIndex)
	}

	stub.set(15_000_000, nil)
	h.fc.Advance(30 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(30 * time.Second)
	evs := f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 1 || evs[0].fields["reason"] != "token" || evs[0].fields["next_index"] != "2" {
		t.Fatalf("rotation at 15m = %+v", evs)
	}

	stub.set(29_999_999, nil)
	h.fc.Advance(30 * time.Second)
	h.waitAfter(30 * time.Second)
	if ps := f.loadState(); ps.NextIndex != 2 {
		t.Fatalf("next_index below 30m = %d, want 2", ps.NextIndex)
	}

	stub.set(45_000_000, nil)
	h.fc.Advance(30 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(30 * time.Second)
	evs = f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 3 || evs[1].fields["reason"] != "token" ||
		evs[2].fields["reason"] != "token" || evs[2].fields["next_index"] != "4" {
		t.Fatalf("rotations after 45m jump = %+v", evs)
	}
	sess := f.loadSession()
	if sess.LastRotationReason != "token" {
		t.Fatalf("last_rotation_reason = %q, want token", sess.LastRotationReason)
	}
	h.stop()
	f.assertNoSession()
	f.assertLockFree()
}

// FR-013 AC3: usage already above a threshold at run start is baseline, not a
// burst of rotations; a daily stats reset starts tiers over.
func TestRun_TokenRotate_StartupBaselineAndDayRollover(t *testing.T) {
	f := newFixture(t, tokenTestConfig())
	stub := &tokenStub{}
	stub.set(32_000_000, nil)
	h := newServeHarness(t, f)
	h.opts.TokenUsage = stub.fn
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(30 * time.Second)
	if evs := f.eventsWithName(EventRotationSucceeded); len(evs) != 0 {
		t.Fatalf("startup baseline rotated: %+v", evs)
	}
	if ps := f.loadState(); ps.NextIndex != 1 {
		t.Fatalf("next_index after baseline = %d, want 1", ps.NextIndex)
	}

	stub.set(44_999_999, nil)
	h.fc.Advance(30 * time.Second)
	h.waitAfter(30 * time.Second)
	if ps := f.loadState(); ps.NextIndex != 1 {
		t.Fatalf("next_index below 45m = %d, want 1", ps.NextIndex)
	}

	stub.set(1_000_000, nil)
	h.fc.Advance(30 * time.Second)
	h.waitAfter(30 * time.Second)
	if evs := f.eventsWithName(EventRotationSucceeded); len(evs) != 0 {
		t.Fatalf("day rollover rotated: %+v", evs)
	}

	stub.set(15_000_000, nil)
	h.fc.Advance(30 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(30 * time.Second)
	evs := f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 1 || evs[0].fields["reason"] != "token" || evs[0].fields["next_index"] != "2" {
		t.Fatalf("rotation after rollover = %+v", evs)
	}
	h.stop()
}

// FR-013 AC4: stats failures log token_stats_failed and retry; the first
// successful poll becomes baseline rather than rotating immediately.
func TestRun_TokenRotate_StatsFailureRetries(t *testing.T) {
	f := newFixture(t, tokenTestConfig())
	stub := &tokenStub{}
	stub.set(0, errors.New("opencode unavailable"))
	h := newServeHarness(t, f)
	h.opts.TokenUsage = stub.fn
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitEvent(EventTokenStatsFailed)
	h.waitAfter(30 * time.Second)
	evs := f.eventsWithName(EventTokenStatsFailed)
	if len(evs) != 1 || evs[0].level != LevelWarn ||
		evs[0].fields["error_code"] != CodeTokenStatsFailed ||
		!strings.Contains(evs[0].fields["message"], "opencode unavailable") {
		t.Fatalf("token_stats_failed = %+v", evs)
	}

	stub.set(16_000_000, nil)
	h.fc.Advance(30 * time.Second)
	h.waitAfter(30 * time.Second)
	if ps := f.loadState(); ps.NextIndex != 1 {
		t.Fatalf("first successful poll rotated: next_index = %d", ps.NextIndex)
	}

	stub.set(30_000_000, nil)
	h.fc.Advance(30 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(30 * time.Second)
	evs = f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 1 || evs[0].fields["reason"] != "token" {
		t.Fatalf("rotations after recovery = %+v", evs)
	}
	h.stop()
}

// FR-013 AC5: keep rotating per threshold until the IPv6 pool is exhausted.
func TestRun_TokenRotate_StopsWhenPoolExhausted(t *testing.T) {
	cfg := tokenTestConfig()
	cfg.Prefix = "2001:db8:abcd:1200::/62"
	cfg.LoopbackPrefixLen = 64
	f := newFixture(t, cfg)
	if f.p.Size() != 4 {
		t.Fatalf("pool size = %d, want 4", f.p.Size())
	}
	stub := &tokenStub{}
	stub.set(0, nil)
	h := newServeHarness(t, f)
	h.opts.TokenUsage = stub.fn
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(30 * time.Second)

	stub.set(45_000_000, nil)
	h.fc.Advance(30 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitEvent(EventRotationSucceeded)
	h.waitEvent(EventRotationSucceeded)
	if ps := f.loadState(); ps.NextIndex != f.p.Size() {
		t.Fatalf("next_index after exhaustion = %d, want %d", ps.NextIndex, f.p.Size())
	}
	if n := len(f.eventsWithName(EventRotationSucceeded)); n != 3 {
		t.Fatalf("rotation_succeeded count = %d, want 3", n)
	}
	if n := len(f.eventsWithName(EventRotationFailed)); n != 0 {
		t.Fatalf("rotation_failed count = %d, want 0", n)
	}
	h.stop()
}

// FR-013 AC4: a rotation failure other than pool_exhausted does not consume the
// tier; the same threshold is retried on the next poll.
func TestRun_TokenRotate_RetriesAfterNonPoolFailure(t *testing.T) {
	f := newFixture(t, tokenTestConfig())
	stub := &tokenStub{}
	stub.set(0, nil)
	h := newServeHarness(t, f)
	h.opts.TokenUsage = stub.fn
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(30 * time.Second)

	fails := 0
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpAddAddress && fails == 0 {
			fails++
			return errors.New("new address rejected")
		}
		return nil
	}
	stub.set(15_000_000, nil)
	h.fc.Advance(30 * time.Second)
	h.waitEvent(EventRotationFailed)
	h.waitAfter(30 * time.Second)
	if ps := f.loadState(); ps.NextIndex != 1 {
		t.Fatalf("next_index after failed rotation = %d, want 1", ps.NextIndex)
	}

	h.fc.Advance(30 * time.Second)
	h.waitEvent(EventRotationSucceeded)
	h.waitAfter(30 * time.Second)
	evs := f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 1 || evs[0].fields["reason"] != "token" || evs[0].fields["next_index"] != "2" {
		t.Fatalf("retry rotation = %+v", evs)
	}
	if ps := f.loadState(); ps.NextIndex != 2 {
		t.Fatalf("next_index after retry = %d, want 2", ps.NextIndex)
	}
	h.stop()
	f.assertNoSession()
	f.assertLockFree()
}

// FR-013 AC3: token_tier persists across stop/start, so thresholds crossed
// while no session was running are caught up with rotations on start.
func TestRun_TokenRotate_CatchUpAfterRestart_FR013(t *testing.T) {
	f := newFixture(t, tokenTestConfig())
	stub := &tokenStub{}
	stub.set(0, nil)
	h := newServeHarness(t, f)
	h.opts.TokenUsage = stub.fn
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(30 * time.Second)
	if ps := f.loadState(); ps.TokenTier == nil || *ps.TokenTier != 0 || ps.TokenDay != "2026-12-29" {
		t.Fatalf("baseline token progress = day %q tier %v, want 2026-12-29 and 0", ps.TokenDay, ps.TokenTier)
	}
	h.stop()

	// While stopped, today's usage crosses two thresholds (2 * 15m).
	stub.set(32_000_000, nil)
	h2 := newServeHarness(t, f)
	h2.opts.TokenUsage = stub.fn
	h2.start()
	h2.waitEvent(EventSessionReady)
	h2.waitEvent(EventRotationSucceeded)
	h2.waitEvent(EventRotationSucceeded)
	h2.waitAfter(30 * time.Second)
	if ps := f.loadState(); ps.NextIndex != 3 || ps.TokenTier == nil || *ps.TokenTier != 2 {
		t.Fatalf("state after catch-up = next_index %d token_tier %v, want 3 and 2", ps.NextIndex, ps.TokenTier)
	}
	evs := f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 2 || evs[0].fields["reason"] != "token" || evs[1].fields["reason"] != "token" {
		t.Fatalf("catch-up rotations = %+v", evs)
	}
	if sess := f.loadSession(); sess.LastRotationReason != "token" {
		t.Fatalf("last_rotation_reason = %q, want token", sess.LastRotationReason)
	}
	h2.stop()
	f.assertNoSession()
	f.assertLockFree()
}

// FR-013 AC3: restarting before the next threshold keeps the saved tier, and
// restarting on a new day resets the tier before catching up to the target.
func TestRun_TokenRotate_RestartBeforeThresholdAndDayReset_FR013(t *testing.T) {
	f := newFixture(t, tokenTestConfig())
	stub := &tokenStub{}
	stub.set(10_000_000, nil)
	h := newServeHarness(t, f)
	h.opts.TokenUsage = stub.fn
	h.start()
	h.waitEvent(EventSessionReady)
	h.waitAfter(30 * time.Second)
	if evs := f.eventsWithName(EventRotationSucceeded); len(evs) != 0 {
		t.Fatalf("fresh baseline below threshold rotated: %+v", evs)
	}
	h.stop()

	stub.set(12_000_000, nil)
	h2 := newServeHarness(t, f)
	h2.opts.TokenUsage = stub.fn
	h2.start()
	h2.waitEvent(EventSessionReady)
	h2.waitAfter(30 * time.Second)
	if evs := f.eventsWithName(EventRotationSucceeded); len(evs) != 0 {
		t.Fatalf("restart below threshold rotated: %+v", evs)
	}
	stub.set(15_000_000, nil)
	h2.fc.Advance(30 * time.Second)
	h2.waitEvent(EventRotationSucceeded)
	h2.waitAfter(30 * time.Second)
	evs := f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 1 || evs[0].fields["reason"] != "token" || evs[0].fields["next_index"] != "2" {
		t.Fatalf("rotation at threshold = %+v", evs)
	}
	if ps := f.loadState(); ps.TokenTier == nil || *ps.TokenTier != 1 {
		t.Fatalf("token_tier after rotation = %v, want 1", ps.TokenTier)
	}
	h2.stop()

	// Day rollover while stopped: on the new day usage is already 20m, whose
	// floor(20m/15m) equals the saved tier 1. The date change must still reset
	// the tier and rotate once so the new day's first threshold is not skipped.
	stub.set(20_000_000, nil)
	h3 := newServeHarness(t, f)
	h3.fc.Advance(24 * time.Hour)
	h3.opts.TokenUsage = stub.fn
	h3.start()
	h3.waitEvent(EventSessionReady)
	h3.waitEvent(EventRotationSucceeded)
	h3.waitAfter(30 * time.Second)
	ps := f.loadState()
	if ps.NextIndex != 3 || ps.TokenTier == nil || *ps.TokenTier != 1 || ps.TokenDay != "2026-12-30" {
		t.Fatalf("state after day rollover = next_index %d day %q tier %v, want 3, 2026-12-30, 1",
			ps.NextIndex, ps.TokenDay, ps.TokenTier)
	}
	evs = f.eventsWithName(EventRotationSucceeded)
	if len(evs) != 2 || evs[1].fields["reason"] != "token" || evs[1].fields["next_index"] != "3" {
		t.Fatalf("rotation after day rollover = %+v", evs)
	}
	h3.stop()
	f.assertNoSession()
	f.assertLockFree()
}
