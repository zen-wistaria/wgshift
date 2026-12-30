//go:build integration && windows

package runner

import (
	"context"
	"crypto/rand"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"wgshift/internal/config"
)

// FR-012, FR-019: exercise Windows DNS Client via an exact, disposable NRPT
// namespace. No global DNS settings, WireGuard service or user profiles.
func TestIntegrationDNSWindows_FR019(t *testing.T) {
	if err := CheckPrivilege(); err != nil {
		t.Skip(err)
	}
	id := "wgshift-" + rand.Text()
	host := strings.ToLower(id) + ".example"
	cfg := config.Config{WireGuardConfig: "[Interface]\nDNS = 192.0.2.53\n", BlockedHosts: []string{host}, HostMaps: []config.HostMap{{Host: host, IP: "2001:db8::123"}, {Host: "v4." + host, IP: "192.0.2.1"}}}
	r := New()
	var listener io.Closer
	var err error
	defer func() {
		if err := r.RemoveDNS(context.Background(), id, ""); err != nil {
			t.Errorf("remove DNS rule %s: %v", id, err)
		}
		if listener != nil {
			if err := listener.Close(); err != nil {
				t.Error(err)
			}
		}
		if names, err := dnsRuleNames(id); err != nil || len(names) != 0 {
			t.Errorf("rule remained %s: %v", id, err)
		}
	}()
	listener, err = r.StartDNS(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = r.ApplyDNS(t.Context(), id, cfg); err != nil {
		t.Fatalf("apply: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	for _, tc := range []struct{ family, name, want string }{{"ip6", host, "2001:db8::123"}, {"ip4", "v4." + host, "192.0.2.1"}, {"ip4", host, ""}} {
		ips, err := net.DefaultResolver.LookupIP(ctx, tc.family, tc.name+".")
		if tc.want == "" {
			if len(ips) > 0 {
				t.Errorf("A block: %v", ips)
			}
			continue
		}
		if err != nil || len(ips) != 1 || ips[0].String() != tc.want {
			t.Errorf("%s: got %v, %v", tc.family, ips, err)
		}
	}
}
