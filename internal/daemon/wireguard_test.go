package daemon

import (
	"context"
	"errors"
	"strings"
	"testing"

	"wgshift/internal/config"
	"wgshift/internal/runner"
)

func TestTunnelLifecycle_FR018(t *testing.T) {
	f := newFixture(t, hostsTestConfig("example.org"))
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpTunnelUp && f.loadSession().OwnedTunnel != "wg0" {
			t.Fatal("missing tunnel intent")
		}
		if op == runner.OpTunnelDown {
			return errors.New("service busy")
		}
		return nil
	}
	d := f.newDaemon()
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := d.Stop(t.Context()); ErrorCode(err) != CodeCleanupFailed {
		t.Fatalf("stop: %v", err)
	}
	calls := f.fake.Calls()
	if calls[0].Op != runner.OpDNSStart || calls[1].Op != runner.OpTunnelUp || calls[len(calls)-2].Op != runner.OpDeleteRoute || countOp(calls, runner.OpDNSRemove) != 1 || calls[len(calls)-1].Op != runner.OpTunnelDown {
		t.Fatalf("order: %v", ops(calls))
	}
	s := f.loadSession()
	if s.OwnedTunnel != "wg0" || s.ActiveAddress != nil || len(s.OwnedRoutes)+len(s.OwnedHosts) != 0 || strings.Contains(f.output(), "PrivateKey") {
		t.Fatal("wrong cleanup record or unsafe log")
	}
	f.fake.Reset()
	f.fake.ErrFunc = nil
	f.cfg.Interface = "new"
	if err := CleanupStale(context.Background(), f.options()); err != nil {
		t.Fatal(err)
	}
	if c := f.fake.Calls(); len(c) != 1 || c[0].Op != runner.OpTunnelDown || c[0].Iface != "wg0" {
		t.Fatalf("retry: %v", c)
	}
	f.assertNoSession()
}

func TestTunnelPreflight_FR018(t *testing.T) {
	f := newFixture(t, testConfig())
	f.cfg.WireGuardConfig = ""
	if err := f.newDaemon().Start(t.Context()); ErrorCode(err) != config.CodeInvalidConfig || len(f.fake.Calls()) != 0 {
		t.Fatalf("legacy profile: %v", err)
	}
	f.cfg = testConfig()
	f.fake.ErrFunc = func(op runner.Op, n int) error {
		if op == runner.OpTunnelUp {
			return errors.New("existing tunnel")
		}
		return nil
	}
	if err := f.newDaemon().Start(t.Context()); ErrorCode(err) != CodeStartFailed || len(f.fake.Calls()) != 1 {
		t.Fatalf("conflict: %v", err)
	}
	f.assertNoSession()
}
