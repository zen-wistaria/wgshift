package runner

import (
	"net/netip"
	"testing"
)

func TestImportedSource_FR027(t *testing.T) {
	for ip, want := range map[string]bool{"2001:db8::1": true, "2a11:6c7:f07:764::2": true, "fdab::4": false, "fe80::1": false, "10.0.0.1": false, "::1": false} {
		if importedGlobal(netip.MustParseAddr(ip)) != want {
			t.Errorf("unexpected source policy for %s", ip)
		}
	}
}
