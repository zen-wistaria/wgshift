package config

import (
	"strings"
	"testing"
)

func TestTunnelDNS_FR012(t *testing.T) {
	const data = "[Interface]\nDns = 2001:db8::53, corp.example # upstream\n[Peer]\nAllowedIPs = 192.0.2.0/24, ::/0 # default\n"
	c := Config{WireGuardConfig: data}
	if !strings.Contains(c.tunnelConfigFor("windows"), DNSLoopback) || c.tunnelConfigFor("linux") != data {
		t.Fatal("expected Windows firewall preparation and untouched Linux DNS")
	}
	c.BlockedHosts = []string{"app.example"}
	if got := c.tunnelConfigFor("linux"); strings.Contains(got, "2001:db8::53") || !strings.Contains(got, "AllowedIPs") {
		t.Fatal("Linux runtime must leave DNS to wgshift")
	}
	for _, tc := range []struct {
		data string
		want bool
	}{
		{data, true},
		{strings.Replace(data, "::/0", "0.0.0.0/0", 1), true},
		{strings.Replace(data, "::/0", "::/1", 1), false},
		{strings.Replace(data, "[Peer]", "Table = off\n[Peer]", 1), false},
		{data + "[Peer]\n", false},
		{strings.Replace(data, "2001:db8::53, ", "", 1), false},
	} {
		c.WireGuardConfig = tc.data
		got := c.tunnelConfigFor("windows")
		if strings.Contains(got, DNSLoopback) != tc.want || c.WireGuardConfig != tc.data || (!tc.want && got != tc.data) || (tc.want && !strings.Contains(got, "2001:db8::53")) {
			t.Errorf("unexpected runtime DNS for %q", tc.data)
		}
	}
}
