package daemon

import (
	"testing"
	"wgshift/internal/config"
)

func TestDomain_FR023(t *testing.T) {
	cfg := testConfig()
	cfg.Features.Domains = []string{"test.example"}
	cfg.HostMaps = []config.HostMap{{Host: "test.example", IP: "2001:db8::7"}}
	d := newFixture(t, cfg).newDaemon()
	routes, err := d.sessionRoutes(t.Context())
	if err != nil || len(routes) != 1 || routes[0].Dst != "2001:db8::7/128" {
		t.Fatal(routes, err)
	}
}
