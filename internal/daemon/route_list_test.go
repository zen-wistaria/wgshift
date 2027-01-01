package daemon

import (
	"net/netip"
	"os"
	"testing"
	"time"
	"wgshift/internal/state"
)

func TestRouteSnapshot_FR031(t *testing.T) {
	f := newFixture(t, testConfig())
	d := f.newDaemon()
	ip := netip.MustParseAddr("2001:db8::9")
	d.domains = &domainRoutes{leases: map[string]*lease{
		"local.example":   {expires: map[netip.Addr]time.Time{ip: {}}},
		"abc.example":     {expires: map[netip.Addr]time.Time{ip: testNow.Add(25 * time.Second)}, next: testNow.Add(20 * time.Second)},
		"pending.example": {failure: "no_aaaa", next: testNow.Add(30 * time.Second)},
	}}
	req, err := state.NewRoutesRequest(testNow)
	if err != nil || req.ValidateRequest() != nil {
		t.Fatal(err)
	}
	dir := state.RulesDir(f.dir, req.ID)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := d.writeRoutes(req.ID); err != nil {
		t.Fatal(err)
	}
	rows, err := state.ReadRoutes(dir)
	if err != nil || len(rows) != 3 || rows[0].Name != "abc.example" || rows[0].Expires != state.FormatTime(testNow.Add(25*time.Second)) || rows[1].Status != "mapped" || rows[2].Status != "no_aaaa" {
		t.Fatal(rows, err)
	}
}
