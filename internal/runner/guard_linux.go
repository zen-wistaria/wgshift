package runner

import (
	"context"
	"errors"
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
	"net/netip"
)

// FR-023. An unreachable fallback stays in the private table if the
// WireGuard link disappears. Match both protocol and table during cleanup.
func Guard(ctx context.Context, id, iface string, prefixes []string, enable bool) error {
	table := policyTable(id)
	all := ipNetwork(netip.MustParsePrefix("::/0"))
	fallback := netlink.Route{Table: table, Protocol: staticProtocol, Dst: all, Priority: 32760, Type: unix.RTN_UNREACHABLE, Family: unix.AF_INET6}
	direct := netlink.Route{Table: table, Protocol: staticProtocol, Dst: all, Priority: 100, Scope: netlink.SCOPE_LINK, Family: unix.AF_INET6}
	if enable {
		link, err := netlink.LinkByName(iface)
		if err != nil {
			return err
		}
		if link.Type() != "wireguard" {
			return errors.New("expected WireGuard device")
		}
		direct.LinkIndex = link.Attrs().Index
		if err = netlink.RouteAdd(&fallback); err != nil {
			return err
		}
		if err = netlink.RouteAdd(&direct); err != nil {
			return err
		}
		for _, raw := range prefixes {
			if err := ctx.Err(); err != nil {
				return err
			}
			prefix, err := netip.ParsePrefix(raw)
			if err != nil {
				return err
			}
			rule := netlink.NewRule()
			rule.Table = table
			rule.Protocol = staticProtocol
			rule.Family = netlink.FAMILY_V6
			rule.Priority = 1000
			rule.Dst = ipNetwork(prefix)
			if err := netlink.RuleAdd(rule); err != nil {
				return err
			}
		}
		return nil
	}
	rules, err := netlink.RuleList(netlink.FAMILY_V6)
	if err != nil {
		return err
	}
	for _, r := range rules {
		if r.Priority == 1000 && r.Protocol == staticProtocol && r.Table == table {
			if err := netlink.RuleDel(&r); err != nil && !errors.Is(err, unix.ENOENT) {
				return err
			}
		}
	}
	routes, err := netlink.RouteListFiltered(netlink.FAMILY_V6, &netlink.Route{Table: table}, netlink.RT_FILTER_TABLE)
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ESRCH) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, r := range routes {
		if r.Protocol == staticProtocol && (r.Priority == 100 || r.Priority == 32760) {
			if err := netlink.RouteDel(&r); err != nil && !errors.Is(err, unix.ESRCH) {
				return err
			}
		}
	}
	return nil
}

// ReattachGuard restores only the unicast route. The original unreachable
// fallback and destination rules stay in force throughout reconnect.
func ReattachGuard(id, iface string) error {
	link, err := netlink.LinkByName(iface)
	if err != nil {
		return err
	}
	if link.Type() != "wireguard" {
		return errors.New("expected WireGuard device")
	}
	return netlink.RouteAdd(&netlink.Route{LinkIndex: link.Attrs().Index, Table: policyTable(id), Protocol: staticProtocol, Dst: ipNetwork(netip.MustParsePrefix("::/0")), Priority: 100, Scope: netlink.SCOPE_LINK, Family: unix.AF_INET6})
}
