package cli

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"time"
	"wgshift/internal/config"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

// FR-033: route provenance alone cannot prove which path the OS picked.
func routeOrigin(cfg config.Config, leases []state.DomainRoute, ip netip.Addr) (string, string) {
	for _, r := range leases {
		if r.IP == ip.String() {
			if r.Status == "mapped" {
				return "mapped", ""
			}
			return "dynamic", r.Expires
		}
	}
	for _, r := range cfg.Routes {
		if p, err := netip.ParsePrefix(r.Dst); err == nil && p.Contains(ip) {
			return "static", ""
		}
	}
	for _, s := range cfg.Features.Protect {
		if p, err := netip.ParsePrefix(s); err == nil && p.Contains(ip) {
			return "protected", ""
		}
	}
	return "system", ""
}
func isPoolPath(dev string, source netip.Addr, tunnel string, active netip.Addr) bool {
	return dev == tunnel && source.IsValid() && source == active
}
func selectedPath(ip netip.Addr) (string, netip.Addr, error) {
	index, err := runner.RouteIndex(ip)
	if err != nil {
		return "", netip.Addr{}, err
	}
	iface, err := net.InterfaceByIndex(index)
	if err != nil {
		return "", netip.Addr{}, err
	}
	// UDP connect selects a local address without transmitting data.
	conn, err := net.DialUDP("udp6", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(ip, 443)))
	if err != nil {
		return iface.Name, netip.Addr{}, err
	}
	defer conn.Close()
	return iface.Name, conn.LocalAddr().(*net.UDPAddr).AddrPort().Addr(), nil
}
func checkRoute(c commandContext, cfg config.Config, args []string) int {
	probe := len(args) == 3 && args[2] == "--probe"
	if probe {
		args = args[:2]
	}
	host := diagnosticHost(args, "check")
	if host == "" {
		return writeCLIError(c.stderr, config.CodeInvalidHost, "expected route check <domain> [--probe]", "see wgshift route check --help")
	}
	held, err := state.NewLock(state.LockPath(c.dataDir)).Held()
	if err != nil {
		return renderReadError(c.stderr, err, "session lock")
	}
	sess, err := state.LoadRunSession(state.SessionPath(c.dataDir))
	if !held || err != nil || sess.State != state.SessionRunning || sess.ActiveAddress == nil {
		return writeCLIError(c.stderr, "not_running", "profile is not running", "start the profile first")
	}
	active, err := netip.ParsePrefix(*sess.ActiveAddress)
	if err != nil {
		return renderReadError(c.stderr, err, "active IPv6")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip6", host+".")
	if err != nil || len(ips) == 0 {
		return writeCLIError(c.stderr, "domain_lookup_failed", "no system AAAA answer", "compare results with wgshift dns lookup "+host)
	}
	var rows []state.DomainRoute
	if len(cfg.Features.Domains) > 0 {
		var code int
		rows, code = readLeases(c)
		if code != 0 {
			return code
		}
	}
	fmt.Fprintln(c.stdout, "Profile:", c.profile, "\nDomain:", host, "\nActive:", active.Addr())
	code := 0
	for _, ip := range ips {
		kind, expires := routeOrigin(cfg, rows, ip)
		ttl := "-"
		if at, e := time.Parse(time.RFC3339, expires); e == nil {
			ttl = max(0, at.Sub(c.now()).Round(time.Second)).String()
		}
		dev, src, err := selectedPath(ip)
		fmt.Fprintf(c.stdout, "\nAAAA            %s\nRoute rule      %s\nLease TTL       %s\n", ip, kind, ttl)
		if err != nil {
			fmt.Fprintln(c.stdout, "ERR  No usable IPv6 route")
			code = 1
			continue
		}
		fmt.Fprintf(c.stdout, "Interface       %s\nSource IPv6     %s\n", dev, src)
		if !isPoolPath(dev, src, cfg.Interface, active.Addr()) {
			fmt.Fprintln(c.stdout, "WARN  Route does not use the active tunnel and pool IP.")
			code = 1
			continue
		}
		fmt.Fprintln(c.stdout, "OK  Active tunnel and pool IP selected.")
		if probe {
			start := time.Now()
			dial := net.Dialer{Timeout: 3 * time.Second, LocalAddr: &net.TCPAddr{IP: src.AsSlice()}}
			conn, err := dial.DialContext(ctx, "tcp6", netip.AddrPortFrom(ip, 443).String())
			if err != nil {
				fmt.Fprintln(c.stdout, "WARN  TCP 443 unavailable")
				code = 1
				continue
			}
			conn.Close()
			fmt.Fprintln(c.stdout, "OK  TCP 443", time.Since(start).Round(time.Millisecond))
		}
	}
	return code
}
