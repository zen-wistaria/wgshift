package runner

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"
	"wgshift/internal/config"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// FR-020: check a per-profile alias before removing a link during recovery.
func tunnelAlias(path string) string {
	return fmt.Sprintf("wgshift-%x", sha256.Sum256([]byte(path)))
}

func preflightTunnel(name string) error {
	client, err := wgctrl.New()
	if err != nil {
		return err
	}
	return client.Close()
}

func startTunnel(ctx context.Context, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if dns, search := config.WireGuardDNS(string(data)); len(dns)+len(search) > 0 && checkDNSManager() != nil {
		return &Error{Code: "host_block_failed", Message: "profile DNS requires resolvectl or openresolv"}
	}
	c, err := parseTunnel(ctx, string(data))
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	name := strings.TrimSuffix(filepath.Base(path), ".conf")
	link := &netlink.Wireguard{LinkAttrs: netlink.LinkAttrs{Name: name, Alias: tunnelAlias(path), MTU: c.mtu}}
	if link.MTU == 0 {
		link.MTU = tunnelMTU(c.device.Peers)
	}
	if err := netlink.LinkAdd(link); err != nil {
		if errors.Is(err, unix.EOPNOTSUPP) {
			return &Error{Code: "start_failed", Message: "kernel WireGuard support is unavailable"}
		}
		return err
	}
	// Some kernels ignore IFLA_IFALIAS in RTM_NEWLINK for WireGuard.
	if err := netlink.LinkSetAlias(link, link.Alias); err != nil {
		return errors.Join(err, netlink.LinkDel(link))
	}
	client, err := wgctrl.New()
	if err != nil {
		return err
	}
	defer client.Close()
	if c.device.FirewallMark == nil || *c.device.FirewallMark == 0 {
		mark := policyTable(link.Alias)
		c.device.FirewallMark = &mark
	}
	if err := client.ConfigureDevice(name, c.device); err != nil {
		return err
	}
	for _, prefix := range c.addresses {
		addr := &netlink.Addr{IPNet: &prefix}
		if ip, ok := netip.AddrFromSlice(prefix.IP); ok && importedGlobal(ip) {
			// FR-027: keep the address valid but prefer the active pool source.
			addr.ValidLft = 0xffffffff
			addr.PreferedLft = 0
		}
		if err := netlink.AddrAdd(link, addr); err != nil {
			return err
		}
	}
	if err := netlink.LinkSetUp(link); err != nil {
		return err
	}
	if c.table < 0 {
		return nil
	}
	seen := make(map[string]bool)
	for _, peer := range c.device.Peers {
		for _, prefix := range peer.AllowedIPs {
			if err := ctx.Err(); err != nil {
				return err
			}
			if seen[prefix.String()] {
				continue
			}
			seen[prefix.String()] = true
			bits, size := prefix.Mask.Size()
			// FR-004: only the profile's explicit route list may enable IPv6 default routing.
			if size == 128 && bits == 0 && c.table == 0 {
				continue
			}
			r := netlink.Route{LinkIndex: link.Index, Dst: &prefix, Table: c.table, Scope: netlink.SCOPE_LINK}
			if bits == 0 && c.table == 0 {
				if err := routeDefault(link, &r); err != nil {
					return err
				}
			} else if err := netlink.RouteAdd(&r); err != nil {
				if !errors.Is(err, unix.EEXIST) || !hasLinkRoute(link, &r) {
					return err
				}
			}
		}
	}
	return nil
}

func hasLinkRoute(link netlink.Link, r *netlink.Route) bool {
	routes, err := netlink.RouteList(link, netlink.FAMILY_ALL)
	if err != nil {
		return false
	}
	for _, existing := range routes {
		if existing.Dst != nil && existing.Dst.String() == r.Dst.String() && existing.Table == unix.RT_TABLE_MAIN && (r.Table == 0 || r.Table == existing.Table) {
			return true
		}
	}
	return false
}

func tunnelMTU(peers []wgtypes.PeerConfig) int {
	mtu := 1500
	for _, p := range peers {
		if p.Endpoint == nil {
			continue
		}
		routes, err := netlink.RouteGet(p.Endpoint.IP)
		if err != nil || len(routes) == 0 {
			continue
		}
		if l, err := netlink.LinkByIndex(routes[0].LinkIndex); err == nil {
			mtu = min(mtu, l.Attrs().MTU)
		}
		if routes[0].MTU > 0 {
			mtu = min(mtu, routes[0].MTU)
		}
	}
	return max(1280, mtu-80)
}

func device(name string) (*wgtypes.Device, error) {
	client, err := wgctrl.New()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return client.Device(name)
}

func TunnelPeers(name string) ([]PeerStatus, error) {
	d, err := device(name)
	if err != nil {
		return nil, err
	}
	var peers []PeerStatus
	for _, p := range d.Peers {
		entry := PeerStatus{Handshake: p.LastHandshakeTime.UTC(), Received: p.ReceiveBytes, Sent: p.TransmitBytes, Keepalive: int(p.PersistentKeepaliveInterval / time.Second)}
		if p.Endpoint != nil {
			entry.Endpoint = p.Endpoint.String()
		}
		peers = append(peers, entry)
	}
	return peers, nil
}

// Linux sets lifetimes when adding the addresses above.
func prepareTunnelSource(name, data string) error { return nil }

func tunnelReady(ctx context.Context, name string) bool {
	d, err := device(name)
	return err == nil && d.Type == wgtypes.LinuxKernel && len(d.Peers) > 0
}

// Default routes have their own table. Excluding the WireGuard socket's
// mark keeps encrypted packets on the underlying connection (FR-020).
func policyTable(alias string) int {
	id := sha256.Sum256([]byte(alias))
	return int(binary.BigEndian.Uint32(id[:4])&0x3fffffff) + 65536
}

func tunnelRule(alias string, family int, mark int) *netlink.Rule {
	r := netlink.NewRule()
	r.Table = policyTable(alias)
	r.Family = family
	r.Priority = 32765
	r.Invert = true
	r.Mark = uint32(mark)
	r.Protocol = staticProtocol
	return r
}

// Private protocol ID plus the per-profile table identifies owned rules.
const staticProtocol = 199

func routeDefault(link netlink.Link, r *netlink.Route) error {
	d, err := device(link.Attrs().Name)
	if err != nil {
		return err
	}
	family := netlink.FAMILY_V6
	if r.Dst.IP.To4() != nil {
		family = netlink.FAMILY_V4
	}
	rule := tunnelRule(link.Attrs().Alias, family, d.FirewallMark)
	r.Table = rule.Table
	if err := netlink.RouteAdd(r); err != nil {
		return err
	}
	if err := netlink.RuleAdd(rule); err != nil {
		return errors.Join(err, netlink.RouteDel(r))
	}
	return nil
}

func removeRules(alias string) error {
	for _, family := range []int{netlink.FAMILY_V4, netlink.FAMILY_V6} {
		rules, err := netlink.RuleList(family)
		if err != nil {
			return err
		}
		for _, r := range rules {
			if r.Table == policyTable(alias) && r.Protocol == staticProtocol && r.Priority == 32765 && r.Invert {
				if err := netlink.RuleDel(&r); err != nil && !errors.Is(err, unix.ENOENT) {
					return err
				}
			}
		}
	}
	return nil
}

func stopTunnel(ctx context.Context, name, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	alias := tunnelAlias(path)
	link, err := netlink.LinkByName(name)
	var missing netlink.LinkNotFoundError
	if errors.As(err, &missing) {
		return removeRules(alias)
	}
	if err != nil {
		return err
	}
	if link.Type() != "wireguard" || link.Attrs().Alias != alias {
		return errors.New("WireGuard tunnel identity mismatch")
	}
	if err := removeRules(alias); err != nil {
		return err
	}
	return netlink.LinkDel(link)
}
