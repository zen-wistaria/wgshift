//go:build linux

package runner

import (
	"context"
	"encoding/hex"
	"errors"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// IPRunner is the Linux Netlink Runner (FR-006, NFR-004, NFR-005).
type IPRunner struct {
	exec func(ctx context.Context, args []string) error
	hostBlocker
	tunnelManager
}

// New returns the Linux kernel network adapter.
func New() Runner { return IPRunner{} }

// CheckPrivilege returns error[permission_denied] when the process is not root
// (FR-006).
func CheckPrivilege() error { return checkEuid(os.Geteuid()) }

func checkEuid(euid int) error {
	if euid != 0 {
		return &Error{Code: CodePermissionDenied, Message: "network commands require root privileges"}
	}
	return nil
}

func (r IPRunner) AddAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	return r.runAddr(ctx, "add", iface, addr)
}

func (r IPRunner) DeleteAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	err := r.runAddr(ctx, "del", iface, addr)
	return mapDeleteError(ctx, err, func() (bool, error) { return addressExists(iface, addr) })
}

func (r IPRunner) runAddr(ctx context.Context, verb, iface string, addr netip.Prefix) error {
	args, err := addrArgs(verb, iface, addr)
	if err != nil {
		return err
	}
	if err := requireInterface(iface); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.exec != nil {
		return r.exec(ctx, args)
	}
	link, err := netlink.LinkByName(iface)
	if err != nil {
		return err
	}
	a := &netlink.Addr{IPNet: ipNetwork(addr)}
	if verb == "add" {
		return netlink.AddrAdd(link, a)
	}
	return deletion(netlink.AddrDel(link, a))
}

func (r IPRunner) AddRoute(ctx context.Context, route Route) error {
	return r.runRoute(ctx, "add", route)
}

func (r IPRunner) DeleteRoute(ctx context.Context, route Route) error {
	err := r.runRoute(ctx, "del", route)
	return mapDeleteError(ctx, err, func() (bool, error) { return routeExists(route) })
}

func (IPRunner) RouteExists(route Route) (bool, error) { return routeExists(route) }

func routeExists(route Route) (bool, error) {
	ok, err := interfaceExists(route.Dev)
	if err != nil || !ok {
		return false, err
	}
	data, err := os.ReadFile("/proc/net/ipv6_route")
	if err != nil {
		return false, err
	}
	dst := route.Dst.Masked()
	wantDst := hex.EncodeToString(dst.Addr().AsSlice())
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 10 || strings.Join(fields[9:], " ") != route.Dev {
			continue
		}
		if !strings.EqualFold(fields[0], wantDst) {
			continue
		}
		bits, err := strconv.ParseUint(fields[1], 16, 8)
		if err != nil || int(bits) != dst.Bits() {
			continue
		}
		if route.Via.IsValid() {
			viaAddr := route.Via.As16()
			via := hex.EncodeToString(viaAddr[:])
			if !strings.EqualFold(fields[4], via) {
				continue
			}
		} else if fields[4] != strings.Repeat("0", 32) {
			continue
		}
		return true, nil
	}
	return false, nil
}

func (r IPRunner) runRoute(ctx context.Context, verb string, route Route) error {
	args, err := routeArgs(verb, route)
	if err != nil {
		return err
	}
	if err := requireInterface(route.Dev); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.exec != nil {
		return r.exec(ctx, args)
	}
	link, err := netlink.LinkByName(route.Dev)
	if err != nil {
		return err
	}
	rt := &netlink.Route{LinkIndex: link.Attrs().Index, Dst: ipNetwork(route.Dst), Priority: route.Metric, Scope: netlink.SCOPE_LINK}
	if route.Via.IsValid() {
		rt.Gw = route.Via.AsSlice()
		rt.Scope = netlink.SCOPE_UNIVERSE
	}
	managed := link.Type() == "wireguard" && strings.HasPrefix(link.Attrs().Alias, "wgshift-")
	if route.Dst.Bits() == 0 && managed {
		if verb == "add" {
			return routeDefault(link, rt)
		}
		rt.Table = policyTable(link.Attrs().Alias)
	}
	if verb == "add" {
		err := netlink.RouteAdd(rt)
		if managed && errors.Is(err, unix.EEXIST) && !route.Via.IsValid() && route.Metric == 0 && hasLinkRoute(link, rt) {
			return nil
		}
		return err
	}
	return deletion(netlink.RouteDel(rt))
}

func (IPRunner) InterfaceExists(name string) (bool, error) {
	return interfaceExists(name)
}

func (IPRunner) LoopbackInterface() (string, error) {
	return loopbackInterface()
}

func ipNetwork(p netip.Prefix) *net.IPNet {
	return &net.IPNet{IP: p.Addr().AsSlice(), Mask: net.CIDRMask(p.Bits(), p.Addr().BitLen())}
}

func deletion(err error) error {
	if errors.Is(err, unix.ESRCH) || errors.Is(err, unix.EADDRNOTAVAIL) || errors.Is(err, unix.ENODEV) || errors.Is(err, unix.ENOENT) {
		return fs.ErrNotExist
	}
	return err
}
