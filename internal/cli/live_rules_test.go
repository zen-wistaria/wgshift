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
	run := func(command string, success bool) {
		res := invokeWithOpts(append(strings.Fields(command), "--data-dir", dir), runOptions{isAdmin: func() bool { return true }, rotatePoll: 5 * time.Millisecond, startTimeout: 3 * time.Second})
		if (res.code == 0) != success {
			t.Fatalf("%s: %+v", command, res)
		}
		if *session().ActiveAddress != *initial.ActiveAddress {
			t.Fatal("address changed")
		}
	}
	run("config block add --host block.example", true)
	if session().OwnedDNS == "" {
		t.Fatal("missing DNS policy")
	}
	run("config map add --host www.example --ip 2001:db8::123", true)
	run("config domain add --host www.example", true)
	if len(session().OwnedRoutes) != 1 {
		t.Fatal("missing mapped route")
	}
	run("config route add --dst 2001:db8::123/128", true)
	run("config domain clear", true)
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
