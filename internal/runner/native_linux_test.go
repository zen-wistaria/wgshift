package runner

import (
	"strings"
	"testing"
	"time"

	"wgshift/internal/config"
)

func TestNativeProfileDNS_FR020(t *testing.T) {
	cfg := config.Config{WireGuardConfig: "[Interface]\nDNS=192.0.2.5, corp.example\n"}
	if !NeedsDNS(cfg) || cfg.HasDNSRules() {
		t.Fatal("plain DNS must not start a proxy")
	}
	cfg.WireGuardConfig = "[Interface]\n# DNS=192.0.2.5"
	if NeedsDNS(cfg) {
		t.Fatal("comment activated DNS")
	}
}

func TestNativeConfig_FR020(t *testing.T) {
	data := "[Interface]\nPrivateKey = " + strings.Repeat("A", 42) + "E=\nAddress=10.1.2.3/24, fd42::2/64\nMTU=1380\nListenPort=0\nFwMark=0xca6c\nTable=off\n[Peer]\nPublicKey=" + strings.Repeat("B", 43) + "=\nAllowedIPs=::/0, 192.0.2.0/24\nEndpoint=[2001:db8::1]:51820\nPersistentKeepalive=25\n"
	c, err := parseTunnel(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.addresses) != 2 || c.addresses[0].IP.String() != "10.1.2.3" || c.mtu != 1380 || c.table != -1 || *c.device.FirewallMark != 51820 || len(c.device.Peers) != 1 {
		t.Fatal("interface mismatch")
	}
	p := c.device.Peers[0]
	if len(p.AllowedIPs) != 2 || p.Endpoint.Port != 51820 || *p.PersistentKeepaliveInterval != 25*time.Second {
		t.Fatal("peer mismatch")
	}
	for _, bad := range []string{"AllowedIPs=broken", "Endpoint=host:0", "PersistentKeepalive=-1", "PostUp=bad", "PublicKey=bad"} {
		if _, err := parseTunnel(t.Context(), data+bad+"\n"); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
