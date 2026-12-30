package daemon

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"wgshift/internal/config"
)

// FR-023: resolve a snapshot before redirecting DNS. Routes use the same
// write-ahead and rollback path as explicit profile routes.
func (d *Daemon) sessionRoutes(ctx context.Context) ([]config.RouteConfig, error) {
	routes := append([]config.RouteConfig(nil), d.cfg.Routes...)
	seen := map[string]bool{}
	for _, r := range routes {
		seen[r.Dst] = true
	}
	add := func(v string) {
		if !seen[v] {
			seen[v] = true
			routes = append(routes, config.RouteConfig{Dst: v})
		}
	}
	for _, v := range d.cfg.Features.Protect {
		add(v)
	}
	ctx, cancel := context.WithTimeout(ctx, d.opTimeout)
	defer cancel()
	for _, name := range d.cfg.Features.Domains {
		var ips []netip.Addr
		for _, m := range d.cfg.HostMaps {
			if m.Host == name {
				if ip, e := netip.ParseAddr(m.IP); e == nil && ip.Is6() {
					ips = append(ips, ip)
				}
			}
		}
		if len(ips) == 0 {
			var err error
			ips, err = net.DefaultResolver.LookupNetIP(ctx, "ip6", name+".")
			if err != nil || len(ips) == 0 {
				return nil, fmt.Errorf("no AAAA route for %s", name)
			}
		}
		for _, a := range ips {
			if !a.IsGlobalUnicast() || !a.Is6() || a.Is4In6() {
				return nil, fmt.Errorf("invalid route target for %s", name)
			}
			add(netip.PrefixFrom(a, 128).String())
		}
	}
	return routes, nil
}
