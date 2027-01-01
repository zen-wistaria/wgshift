package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/daemon"
	"wgshift/internal/dnsproxy"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

type liveRunner struct{ *runner.Fake }

func (r *liveRunner) StartDNS(config.Config) (io.Closer, error)   { return r, nil }
func (r *liveRunner) Close() error                                { return nil }
func (r *liveRunner) RouteRequests() <-chan dnsproxy.RouteRequest { return nil }
func (r *liveRunner) LookupRoute(ctx context.Context, name string) (dnsproxy.RouteAnswer, error) {
	return dnsproxy.RouteAnswer{}, dnsproxy.ErrDNSUnavailable
}

// FR-032: exercise the control path without binding the system DNS port.
func (r *liveRunner) Inspect(_ context.Context, host string) []dnsproxy.Result {
	if host != "block.example" {
		return nil
	}
	return []dnsproxy.Result{
		{Type: "A", Rule: "blocked", Upstream: "192.0.2.30", Effective: "NODATA"},
		{Type: "AAAA", Rule: "forward", Upstream: "2001:db8::44", Effective: "2001:db8::44"},
	}
}

func TestLiveRules_FR029(t *testing.T) {
	dir := t.TempDir()
	cfg := importedConfig()
	saveConfig(t, dir, cfg)
	r := &liveRunner{&runner.Fake{}}
	var fail atomic.Bool
	r.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpDNSApply && fail.Swap(false) {
			return errors.New("policy rejected")
		}
		return nil
	}
	d, err := daemon.New(daemon.Options{Config: cfg, Runner: r, DataDir: dir, ControlPollInterval: 5 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if err = d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- d.Serve(ctx) }()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	session := func() state.RunSession {
		s, err := state.LoadRunSession(state.SessionPath(dir))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	initial := session()
	run := func(command string, success bool) string {
		res := invokeWithOpts(append(strings.Fields(command), "--data-dir", dir), runOptions{isAdmin: func() bool { return true }, rotatePoll: 5 * time.Millisecond, startTimeout: 3 * time.Second})
		if (res.code == 0) != success {
			t.Fatalf("%s: %+v", command, res)
		}
		if *session().ActiveAddress != *initial.ActiveAddress {
			t.Fatal("address changed")
		}
		return res.stdout
	}
	run("config block add --host block.example", true)
	if session().OwnedDNS == "" {
		t.Fatal("missing DNS policy")
	}
	answers := run("dns lookup block.example", true)
	for _, field := range []string{"A (blocked)", "192.0.2.30", "NODATA", "AAAA (forward)", "2001:db8::44"} {
		if !strings.Contains(answers, field) {
			t.Fatalf("missing %q in %q", field, answers)
		}
	}
	run("config map add --host www.example --ip 2001:db8::123", true)
	run("config domain add --host www.example", true)
	// FR-031: read the daemon snapshot through the same control channel
	// used to change rules, without disturbing the active allocation.
	report := run("route list", true)
	for _, field := range []string{"www.example", "2001:db8::123", "mapped", "TTL", "refresh local"} {
		if !strings.Contains(report, field) {
			t.Fatalf("missing %q in %q", field, report)
		}
	}
	if len(session().OwnedRoutes) != 1 {
		t.Fatal("missing mapped route")
	}
	run("config route add --dst 2001:db8::123/128", true)
	run("config domain clear", true)
	if report := run("route list", true); !strings.Contains(report, "No domain routes configured.") {
		t.Fatalf("stale domain report: %q", report)
	}
	if len(session().OwnedRoutes) != 1 {
		t.Fatal("removed shared static route")
	}
	run("config set --domains www.example", true)
	run("config route remove --dst 2001:db8::123/128", true)
	if len(session().OwnedRoutes) != 1 {
		t.Fatal("removed shared dynamic route")
	}
	before, err := os.ReadFile(config.ConfigPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	fail.Store(true)
	run("config route add --dst 2001:db8::444/128", false)
	after, err := os.ReadFile(config.ConfigPath(dir))
	if err != nil || string(before) != string(after) || len(session().OwnedRoutes) != 1 || session().OwnedDNS == "" {
		t.Fatal("did not restore rules")
	}
	run("config map remove --host www.example", true)
	if len(session().OwnedRoutes) != 0 {
		t.Fatal("stale map route")
	}
	run("config unset domains", true)
	run("config block clear", true)
	if session().OwnedDNS != "" {
		t.Fatal("stale DNS policy")
	}
	for _, call := range r.Calls() {
		if call.Op == runner.OpTunnelDown || call.Op == runner.OpDeleteAddress {
			t.Fatal("session interrupted")
		}
	}
}
