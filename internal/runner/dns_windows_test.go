package runner

import (
	"net/netip"
	"slices"
	"testing"
	"wgshift/internal/config"
)

func TestWindowsSystemDNS_FR012(t *testing.T) {
	// T-131: virtual adapters can precede the uplink in GetAdaptersAddresses.
	var got []netip.Addr
	for _, s := range []string{
		"fec0:0:0:ffff::1", "fec0:0:0:ffff::2", "fec0:0:0:ffff::3",
		"192.0.2.53", "::ffff:192.0.2.53", "2001:db8::53", "192.0.2.53", "fd00::53",
	} {
		got = appendSystemDNS(got, netip.MustParseAddr(s))
	}
	want := []netip.Addr{netip.MustParseAddr("192.0.2.53"), netip.MustParseAddr("2001:db8::53"), netip.MustParseAddr("fd00::53")}
	if !slices.Equal(got, want) {
		t.Fatalf("system DNS = %v, want %v", got, want)
	}
	explicit, _ := config.WireGuardDNS("[Interface]\nDNS = fec0:0:0:ffff::1, 2001:4860:4860::8888\n")
	if len(explicit) != 2 || explicit[0].String() != "fec0:0:0:ffff::1" || explicit[1].String() != "2001:4860:4860::8888" {
		t.Fatalf("profile DNS changed: %v", explicit)
	}
}
