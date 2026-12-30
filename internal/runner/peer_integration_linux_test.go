//go:build integration

package runner

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/vishvananda/netlink"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// FR-020: the test adds default routes. Run only in a disposable network namespace.
func TestIntegrationLocalPeers_FR020(t *testing.T) {
	if os.Getenv("WGSHIFT_ISOLATED_NETNS") != "1" {
		t.Skip("requires a private network namespace")
	}
	links, err := netlink.LinkList()
	if err != nil || len(links) != 1 || links[0].Attrs().Name != "lo" {
		t.Fatal("expected only loopback")
	}
	a, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	b, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	r := New()
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	up := func(name string, key, remote wgtypes.Key, port, other int, allowed string) {
		t.Helper()
		data := fmt.Sprintf("[Interface]\nPrivateKey=%s\nListenPort=%d\n[Peer]\nPublicKey=%s\nEndpoint=127.0.0.1:%d\nAllowedIPs=%s\nPersistentKeepalive=1\n", key, port, remote.PublicKey(), other, allowed)
		owned, err := r.TunnelUp(ctx, dir, name, data)
		if owned {
			t.Cleanup(func() {
				if err := r.TunnelDown(context.Background(), dir, name); err != nil {
					t.Error(err)
				}
			})
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	up("wsclient", a, b, 45001, 45002, "0.0.0.0/0, ::/0")
	up("wsserver", b, a, 45002, 45001, "192.0.2.1/32")
	if err := waitTunnel(ctx, func() bool {
		peers, err := TunnelPeers("wsclient")
		return err == nil && len(peers) == 1 && !peers[0].Handshake.IsZero() && peers[0].Sent > 0 && peers[0].Received > 0
	}); err != nil {
		t.Fatal("local handshake missing", err)
	}
	if err := r.TunnelDown(ctx, dir, "wsclient"); err != nil {
		t.Fatal(err)
	}
	if err := r.TunnelDown(ctx, dir, "wsserver"); err != nil {
		t.Fatal(err)
	}
	rules, err := netlink.RuleList(netlink.FAMILY_V4)
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range rules {
		if rule.Protocol == staticProtocol {
			t.Fatal("stale rule")
		}
	}
}
