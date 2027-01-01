package cli

import (
	"net/netip"
	"testing"
	"wgshift/internal/config"
	"wgshift/internal/state"
)

func TestRouteCheck_FR033(t *testing.T) {
	ip := netip.MustParseAddr("2001:db8::1")
	cfg := baseConfig(config.RouteConfig{Dst: "2001:db8::/64"})
	if label, _ := routeOrigin(cfg, nil, ip); label != "static" {
		t.Fatal(label)
	}
	rows := []state.DomainRoute{{Name: "a.example", IP: ip.String(), Expires: "2027-01-01T00:00:00Z"}}
	if label, expires := routeOrigin(baseConfig(), rows, ip); label != "dynamic" || expires == "" {
		t.Fatal(label, expires)
	}
	if diagnosticHost([]string{"check", "A.Example."}, "check") != "a.example" || diagnosticHost([]string{"check", "::1"}, "check") != "" {
		t.Fatal("host validation")
	}
	if isPoolPath("eth0", ip, cfg.Interface, ip) || isPoolPath(cfg.Interface, ip.Next(), cfg.Interface, ip) || !isPoolPath(cfg.Interface, ip, cfg.Interface, ip) {
		t.Fatal("source and device must both match")
	}
}
