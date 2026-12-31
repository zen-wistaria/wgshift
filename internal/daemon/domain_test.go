package daemon

import (
	"context"
	"errors"
	"io"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/dnsproxy"
	"wgshift/internal/runner"
)

type routeRunner struct {
	*runner.Fake
	requests chan dnsproxy.RouteRequest
	lookup   func(context.Context, string) (dnsproxy.RouteAnswer, error)
}

func (r *routeRunner) StartDNS(config.Config) (io.Closer, error)   { return r, nil }
func (r *routeRunner) Close() error                                { return nil }
func (r *routeRunner) RouteRequests() <-chan dnsproxy.RouteRequest { return r.requests }
func (r *routeRunner) LookupRoute(ctx context.Context, name string) (dnsproxy.RouteAnswer, error) {
	return r.lookup(ctx, name)
}
func (r *routeRunner) RouteExists(rt runner.Route) (bool, error) {
	return rt.Dst.String() == "2001:db8::9/128", nil
}

func answer(name string, ips ...string) dnsproxy.RouteAnswer {
	a := dnsproxy.RouteAnswer{Name: name, IPs: map[netip.Addr]time.Duration{}}
	for _, ip := range ips {
		a.IPs[netip.MustParseAddr(ip)] = time.Second
	}
	return a
}

func TestDomainTTL_FR025(t *testing.T) {
	cfg := testConfig(testRoute("2001:db8::5/128"))
	cfg.Features.Domains = []string{"example.com", "*.example.com"}
	if !cfg.HasDNSRules() {
		t.Fatal("domain routing must enable the proxy")
	}
	f := newFixture(t, cfg)
	var lookups atomic.Int32
	r := &routeRunner{Fake: f.fake, requests: make(chan dnsproxy.RouteRequest)}
	r.lookup = func(ctx context.Context, name string) (dnsproxy.RouteAnswer, error) {
		if name != "example.com" {
			return dnsproxy.RouteAnswer{}, errors.New("unexpected wildcard lookup")
		}
		if lookups.Add(1) == 1 {
			return answer(name, "2001:db8::1", "2001:db8::5", "2001:db8::9"), nil
		}
		return answer(name, "2001:db8::2"), nil
	}
	o := f.options()
	o.Runner = r
	o.Now = time.Now
	d, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := f.loadSession().OwnedRoutes; len(got) != 2 {
		t.Fatal(got)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- d.Serve(ctx) }()
	req := dnsproxy.RouteRequest{Answer: answer("a.example.com", "2001:db8::1"), Ready: make(chan bool, 1)}
	req.Answer.Local = true
	select {
	case r.requests <- req:
	case <-ctx.Done():
		t.Fatal("route request stalled")
	}
	select {
	case ok := <-req.Ready:
		if !ok {
			t.Fatal("route rejected")
		}
	case <-ctx.Done():
		t.Fatal("route ack stalled")
	}
	for ctx.Err() == nil {
		if got := f.loadSession().OwnedRoutes; len(got) == 3 && got[2].Dst == "2001:db8::2/128" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if ctx.Err() != nil {
		t.Fatal("route did not refresh")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	f.assertNoSession()
	if lookups.Load() < 2 {
		t.Fatal(lookups.Load())
	}
	for _, c := range f.fake.Calls() {
		if c.Route.Dst.String() == "2001:db8::9/128" {
			t.Fatal("modified foreign route", c)
		}
	}
}

func TestDomainRollback_FR025(t *testing.T) {
	cfg := testConfig()
	cfg.Features.Domains = []string{"*.example.com"}
	f := newFixture(t, cfg)
	o := f.options()
	o.Runner = &routeRunner{Fake: f.fake}
	d, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := d.Stop(t.Context()); err != nil {
			t.Error(err)
		}
	}()
	d.mu.Lock()
	defer d.mu.Unlock()
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpAddRoute && n == 3 {
			return errors.New("failed add")
		}
		return nil
	}
	const name = "test.example.com"
	if err := d.applyAnswer(t.Context(), answer(name, "2001:db8::1")); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(time.Second)
	if err := d.applyAnswer(t.Context(), answer(name, "2001:db8::2", "2001:db8::3")); err == nil {
		t.Fatal("missing add failure")
	}
	if got := f.loadSession().OwnedRoutes; len(got) != 1 || got[0].Dst != "2001:db8::1/128" {
		t.Fatal(got)
	}
	if err := d.applyAnswer(t.Context(), answer(name)); err != nil {
		t.Fatal(err)
	}
	if got := f.loadSession().OwnedRoutes; len(got) != 0 {
		t.Fatal(got)
	}
}

func TestStartDomainRetry_FR025(t *testing.T) {
	for _, tc := range []struct {
		name     string
		failures int
		empty    bool
		wantCode string
		calls    int
	}{
		{"ready after two failures", 2, false, "", 3},
		{"no AAAA", 0, true, "domain_no_aaaa", 1},
		{"unreachable DNS", 10, false, "domain_lookup_failed", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig(config.RouteConfig{Dst: "2001:4860:4860::8888/128"})
			cfg.Features.Domains = []string{"*.example.com", "first.example.com", "second.example.com"}
			f := newFixture(t, cfg)
			opts := f.options()
			var waits []time.Duration
			opts.After = func(delay time.Duration) <-chan time.Time {
				waits = append(waits, delay)
				ch := make(chan time.Time, 1)
				ch <- testNow
				return ch
			}
			calls, first := 0, 0
			opts.Runner = &routeRunner{Fake: f.fake, lookup: func(ctx context.Context, name string) (dnsproxy.RouteAnswer, error) {
				switch name {
				case "first.example.com":
					first++
					return answer(name, "2001:db8::10"), nil
				case "second.example.com":
					calls++
					if calls <= tc.failures {
						return dnsproxy.RouteAnswer{}, dnsproxy.ErrDNSUnavailable
					}
					if tc.empty {
						return answer(name), nil
					}
					return answer(name, "2001:db8::11"), nil
				default:
					t.Fatal("queried wildcard", name)
					return dnsproxy.RouteAnswer{}, nil
				}
			}}
			d, err := New(opts)
			if err != nil {
				t.Fatal(err)
			}
			err = d.Start(t.Context())
			if ErrorCode(err) != tc.wantCode || calls != tc.calls || first != 1 || len(waits) != calls-1 {
				t.Fatalf("start=%v calls=%d first=%d waits=%v", err, calls, first, waits)
			}
			if err == nil {
				if len(f.loadSession().OwnedRoutes) != 3 {
					t.Fatal("missing static or domain routes")
				}
				if err := d.Stop(t.Context()); err != nil {
					t.Fatal(err)
				}
			} else if d.poolState.NextIndex != 0 || d.domains != nil {
				t.Fatal("failed startup left active state")
			}
			f.assertNoSession()
		})
	}
}
