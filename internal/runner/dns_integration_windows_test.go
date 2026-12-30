//go:build integration && windows

package runner

import (
	"context"
	"crypto/rand"
	"io"
	"net/netip"
	"strings"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/dnsproxy"

	"golang.org/x/sys/windows"
)

// FR-012, FR-019: exercise Windows DNS Client via an exact, disposable NRPT
// namespace. No global DNS settings, WireGuard service or user profiles.
func TestIntegrationDNSWindows_FR019(t *testing.T) {
	if err := CheckPrivilege(); err != nil {
		t.Skip(err)
	}
	id := "wgshift-" + rand.Text()
	host := strings.ToLower(id) + ".example"
	wildcard := "route." + host
	child := "test.api." + wildcard
	cfg := config.Config{WireGuardConfig: "[Interface]\nDNS = 192.0.2.53\n", BlockedHosts: []string{host}, HostMaps: []config.HostMap{{Host: host, IP: "2001:db8::123"}, {Host: "v4." + host, IP: "192.0.2.1"}}}
	cfg.Features.Domains = []string{"*." + wildcard}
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
	// FR-025: give the proxy a private AAAA fixture without adding an
	// exact NRPT rule. Only the wildcard in the routing policy can match.
	proxyCfg := cfg
	proxyCfg.HostMaps = append(proxyCfg.HostMaps, config.HostMap{Host: child, IP: "2001:db8::456"})
	listener, err = r.StartDNS(proxyCfg)
	if err != nil {
		t.Fatal(err)
	}
	requests := listener.(*dnsproxy.Server).RouteRequests()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() {
		for {
			select {
			case req := <-requests:
				req.Ready <- req.Answer.Name == child && req.Answer.Local
			case <-ctx.Done():
				return
			}
		}
	}()
	if err = r.ApplyDNS(t.Context(), id, cfg); err != nil {
		t.Fatalf("apply: %v", err)
	}
	for _, tc := range []struct {
		qtype      uint16
		name, want string
	}{
		{windows.DNS_TYPE_AAAA, host, "2001:db8::123"},
		{windows.DNS_TYPE_AAAA, child, "2001:db8::456"},
		{windows.DNS_TYPE_A, "v4." + host, "192.0.2.1"},
		{windows.DNS_TYPE_A, host, ""},
	} {
		// The NRPT registry entry can precede DNS Client policy activation.
		// Only retry positive lookups while waiting for the mapping to appear.
		deadline := time.Now().Add(8 * time.Second)
		ips, err := queryWindowsDNS(tc.name, tc.qtype)
		for tc.want != "" && err != nil && time.Now().Before(deadline) {
			time.Sleep(200 * time.Millisecond)
			ips, err = queryWindowsDNS(tc.name, tc.qtype)
		}
		if tc.want == "" {
			if err != windows.DNS_INFO_NO_RECORDS || len(ips) != 0 {
				t.Errorf("A block: expected NODATA, got %v, %v", ips, err)
			}
			continue
		}
		if err != nil || len(ips) != 1 || ips[0].String() != tc.want {
			t.Errorf("%s type %d: want %s, got %v, %v", tc.name, tc.qtype, tc.want, ips, err)
		}
	}
}

// Query Windows DNS Client through NRPT without GetAddrInfoW address-family
// selection. No explicit server is supplied, so the installed policy is tested.
func queryWindowsDNS(name string, qtype uint16) ([]netip.Addr, error) {
	const dnsQueryBypassCache = 0x8
	const dnsFreeRecordList = 1
	var records *windows.DNSRecord
	err := windows.DnsQuery(name+".", qtype, dnsQueryBypassCache, nil, &records, nil)
	if records != nil {
		defer windows.DnsRecordListFree(records, dnsFreeRecordList)
	}
	var ips []netip.Addr
	for r := records; r != nil; r = r.Next {
		if r.Type != qtype || r.Dw&3 != windows.DnsSectionAnswer {
			continue
		}
		switch qtype {
		case windows.DNS_TYPE_A:
			ips = append(ips, netip.AddrFrom4([4]byte(r.Data[:4])))
		case windows.DNS_TYPE_AAAA:
			ips = append(ips, netip.AddrFrom16([16]byte(r.Data[:16])))
		}
	}
	return ips, err
}
