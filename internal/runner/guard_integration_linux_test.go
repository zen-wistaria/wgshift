//go:build integration

package runner

import (
	"github.com/vishvananda/netlink"
	"net"
	"os"
	"testing"
)

// FR-023. Use a disposable isolated namespace and a fake fallback route.
func TestIntegrationGuard_FR023(t *testing.T) {
	if os.Getenv("WGSHIFT_ISOLATED_NETNS") != "1" {
		t.Skip("isolated namespace required")
	}
	link := &netlink.Wireguard{LinkAttrs: netlink.LinkAttrs{Name: "wsprotect"}}
	if err := netlink.LinkAdd(link); err != nil {
		t.Fatal(err)
	}
	defer netlink.LinkDel(link)
	if err := netlink.LinkSetUp(link); err != nil {
		t.Fatal(err)
	}
	fallback := &netlink.Dummy{LinkAttrs: netlink.LinkAttrs{Name: "wsfallback"}}
	if err := netlink.LinkAdd(fallback); err != nil {
		t.Fatal(err)
	}
	defer netlink.LinkDel(fallback)
	if err := netlink.LinkSetUp(fallback); err != nil {
		t.Fatal(err)
	}
	_, dst, _ := net.ParseCIDR("2001:db8:88::/48")
	if err := netlink.RouteAdd(&netlink.Route{LinkIndex: fallback.Index, Dst: dst}); err != nil {
		t.Fatal(err)
	}
	id := "wgshift-guard-test"
	dest := net.ParseIP("2001:db8:88::7")
	prefixes := []string{"2001:db8:88::/48"}
	check := func(index int) {
		routes, err := netlink.RouteGet(dest)
		if err != nil || len(routes) == 0 || routes[0].LinkIndex != index {
			t.Fatalf("expected link %d, got %v %v", index, routes, err)
		}
	}
	check(fallback.Index)
	if err := Guard(t.Context(), id, link.Name, prefixes, true); err != nil {
		t.Fatal(err)
	}
	check(link.Index)
	if err := netlink.LinkDel(link); err != nil {
		t.Fatal(err)
	}
	if routes, err := netlink.RouteGet(dest); err == nil && len(routes) > 0 {
		t.Fatalf("traffic escaped through %v", routes)
	}
	next := &netlink.Wireguard{LinkAttrs: netlink.LinkAttrs{Name: link.Name}}
	if err := netlink.LinkAdd(next); err != nil {
		t.Fatal(err)
	}
	defer netlink.LinkDel(next)
	if err := netlink.LinkSetUp(next); err != nil {
		t.Fatal(err)
	}
	if err := ReattachGuard(id, next.Name); err != nil {
		t.Fatal(err)
	}
	check(next.Index)
	if err := Guard(t.Context(), id, link.Name, prefixes, false); err != nil {
		t.Fatal(err)
	}
	check(fallback.Index)
}
