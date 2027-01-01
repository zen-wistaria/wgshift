package runner

import (
	"errors"
	"github.com/vishvananda/netlink"
	"net/netip"
)

// FR-033. Ask the kernel for a route including policy routing.
func RouteIndex(ip netip.Addr) (int, error) {
	routes, err := netlink.RouteGet(ip.AsSlice())
	if err != nil {
		return 0, err
	}
	if len(routes) == 0 {
		return 0, errors.New("no IPv6 route")
	}
	return routes[0].LinkIndex, nil
}
