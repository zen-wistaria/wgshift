package daemon

import (
	"context"
	"sync"
	"testing"
	"time"
)

type fakeTimer struct {
	at time.Time
	ch chan time.Time
}

// fakeClock is a deterministic clock/timer source for Serve tests.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []fakeTimer
}

func newFakeClock(start time.Time) *fakeClock {
	return &fakeClock{now: start}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	if d <= 0 {
		ch <- c.now
		return ch
	}
	c.timers = append(c.timers, fakeTimer{at: c.now.Add(d), ch: ch})
	return ch
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	kept := c.timers[:0]
	for _, t := range c.timers {
		if !t.at.After(c.now) {
			t.ch <- c.now
			continue
		}
		kept = append(kept, t)
	}
	c.timers = kept
}

type serveHarness struct {
	t          *testing.T
	f          *fixture
	opts       Options
	fc         *fakeClock
	afterCalls chan time.Duration
	events     chan string
	d          *Daemon
	cancel     func()
	done       chan error
	stopped    bool
}

func newServeHarness(t *testing.T, f *fixture) *serveHarness {
	t.Helper()
	h := &serveHarness{
		t:          t,
		f:          f,
		fc:         newFakeClock(f.now),
		afterCalls: make(chan time.Duration, 64),
		events:     make(chan string, 128),
	}
	opts := f.options()
	opts.Now = h.fc.Now
	opts.After = func(d time.Duration) <-chan time.Time {
		ch := h.fc.After(d)
		select {
		case h.afterCalls <- d:
		default:
		}
		return ch
	}
	opts.ControlPollInterval = 2 * time.Millisecond
	inner := opts.Emit
	opts.Emit = func(at time.Time, level Level, event string, fields ...Field) error {
		err := inner(at, level, event, fields...)
		select {
		case h.events <- event:
		default:
		}
		return err
	}
	h.opts = opts
	return h
}

func (h *serveHarness) start() {
	h.t.Helper()
	d, err := New(h.opts)
	if err != nil {
		h.t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err := d.Start(ctx); err != nil {
		cancel()
		h.t.Fatalf("Start: %v", err)
	}
	h.d = d
	h.cancel = cancel
	h.done = make(chan error, 1)
	go func() { h.done <- d.Serve(ctx) }()
	h.t.Cleanup(func() {
		if h.stopped {
			return
		}
		cancel()
		select {
		case <-h.done:
		case <-time.After(3 * time.Second):
		}
	})
}

func (h *serveHarness) waitEvent(name string) {
	h.t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case got := <-h.events:
			if got == name {
				return
			}
		case <-deadline:
			h.t.Fatalf("event %s tidak muncul; events=%v", name, h.f.eventNames())
		}
	}
}

func (h *serveHarness) waitAfter(want time.Duration) {
	h.t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case got := <-h.afterCalls:
			if got == want {
				return
			}
		case <-deadline:
			h.t.Fatalf("timer After(%v) tidak dijadwalkan", want)
		}
	}
}

func (h *serveHarness) stop() {
	h.t.Helper()
	h.cancel()
	select {
	case err := <-h.done:
		h.stopped = true
		if err != nil {
			h.t.Fatalf("Serve: %v", err)
		}
	case <-time.After(3 * time.Second):
		h.stopped = true
		h.t.Fatal("Serve tidak berhenti setelah cancel")
	}
}

func (f *fixture) eventsWithName(name string) []recordedEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []recordedEvent
	for _, e := range f.events {
		if e.name == name {
			out = append(out, e)
		}
	}
	return out
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timeout menunggu %s", what)
}
