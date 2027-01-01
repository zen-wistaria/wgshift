package daemon

import (
	"net/netip"
	"testing"
	"time"
	"wgshift/internal/config"
)

func TestMonitor_FR022(t *testing.T) {
	now := time.Date(2026, 1, 1, 23, 59, 0, 0, time.UTC)
	if NextDaily(now, "00:00") != time.Minute {
		t.Fatal("midnight")
	}
	var b recoveryBudget
	for i := 1; i <= 14; i++ {
		if b.trigger(true) != (i%3 == 0 && i <= 9) {
			t.Fatal(i)
		}
	}
	if b.trigger(false) || b.attempts != 0 {
		t.Fatal("recovery budget did not reset")
	}
}
func TestDomain_FR023(t *testing.T) {
	cfg := testConfig()
	cfg.Features.Domains = []string{"test.example"}
	cfg.HostMaps = []config.HostMap{{Host: "test.example", IP: "2001:db8::7"}}
	d := newFixture(t, cfg).newDaemon()
	a := d.localAnswer("test.example")
	if _, ok := a.IPs[netip.MustParseAddr("2001:db8::7")]; !ok || !a.Local || len(a.IPs) != 1 {
		t.Fatal(a)
	}
}

func TestReconnect_FR022(t *testing.T) {
	f := newFixture(t, testConfig())
	d := f.newDaemon()
	if err := d.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	addr := d.active
	if err := d.reconnect(t.Context(), addr, 1); err != nil {
		t.Fatal(err)
	}
	if addr != d.active || d.poolState.NextIndex != 1 || len(d.poolState.History) != 1 {
		t.Fatal(d.poolState)
	}
	if err := d.Stop(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.assertNoSession()
	f.assertLockFree()
}
