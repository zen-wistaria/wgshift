//go:build integration

package runner

import (
	"net"
	"os"
	"testing"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"

	"wgshift/internal/dnsproxy"
)

// FR-012: reproduce the output interface constraint used by systemd-resolved.
func TestIntegrationResolvedLoopback_FR012(t *testing.T) {
	if os.Getenv("WGSHIFT_ISOLATED_NETNS") != "1" {
		t.Skip("requires a private network namespace")
	}
	const name = "wg-resolve"
	link := &netlink.Dummy{LinkAttrs: netlink.LinkAttrs{Name: name}}
	if err := netlink.LinkAdd(link); err != nil {
		t.Fatal(err)
	}
	defer netlink.LinkDel(link)
	if err := netlink.LinkSetUp(link); err != nil {
		t.Fatal(err)
	}
	check := func(want bool) {
		t.Helper()
		routes, err := netlink.RouteGetWithOptions(net.ParseIP(dnsproxy.Loopback), &netlink.RouteGetOptions{Oif: name})
		local := err == nil && len(routes) == 1 && routes[0].Type == unix.RTN_LOCAL && routes[0].Src.Equal(net.IPv4(127, 0, 0, 1))
		if local != want {
			t.Fatalf("want local=%v, got %v, %v", want, routes, err)
		}
	}
	check(false)
	if err := resolvedProxyRoute("session-a", name, true); err != nil {
		t.Fatal(err)
	}
	check(true)
	for _, id := range []string{"session-b", "session-a", "session-a"} {
		if err := resolvedProxyRoute(id, name, false); err != nil {
			t.Fatal(err)
		}
		check(id == "session-b")
	}
}
