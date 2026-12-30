package runner

import (
	"context"
	"errors"
	"github.com/miekg/dns"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
	"wgshift/internal/config"
)

type Check struct {
	Name, Detail string
	Failed       bool
}

// Health verifies the actual addresses and peer configuration, even if the
// interface still exists after connectivity was lost (FR-022).
func Health(ctx context.Context, c config.Config, active netip.Addr, probe string) []Check {
	iface, err := net.InterfaceByName(c.Interface)
	if err != nil || iface.Flags&net.FlagUp == 0 {
		return []Check{{"interface", "down", true}}
	}
	checks := []Check{{"interface", c.Interface, false}}
	found := false
	addresses, _ := iface.Addrs()
	for _, v := range addresses {
		p, e := netip.ParsePrefix(v.String())
		if e == nil && p.Addr() == active {
			found = true
		}
	}
	checks = append(checks, Check{"address", active.String(), !found})
	for _, route := range c.Routes {
		dst, _ := netip.ParsePrefix(route.Dst)
		via, _ := netip.ParseAddr(route.Via)
		ok, e := routeExists(Route{Dst: dst, Dev: c.Interface, Via: via, Metric: route.Metric})
		checks = append(checks, Check{"route", route.Dst, e != nil || !ok})
	}
	peers, err := TunnelPeers(c.Interface)
	var last time.Time
	for _, p := range peers {
		if p.Handshake.After(last) {
			last = p.Handshake
		}
	}
	detail := "none yet"
	if !last.IsZero() {
		detail = last.UTC().Format(time.RFC3339)
	}
	checks = append(checks, Check{"handshake", detail, err != nil || len(peers) == 0})
	if c.HasDNSRules() {
		q := new(dns.Msg).SetQuestion("localhost.", dns.TypeA)
		// Unsupported class guarantees a local reply without contacting the upstream.
		q.Question[0].Qclass = dns.ClassCHAOS
		reply, _, err := (&dns.Client{Timeout: time.Second}).ExchangeContext(ctx, q, config.DNSLoopback+":53")
		checks = append(checks, Check{"DNS proxy", config.DNSLoopback, err != nil || reply == nil || reply.Rcode != dns.RcodeRefused})
	}
	if probe != "" {
		ip, err := publicIP(ctx, probe)
		value := ip.String()
		if err != nil {
			value = "unavailable"
		}
		checks = append(checks, Check{"public IPv6", value, err != nil || ip != active})
	}
	return checks
}
func publicIP(ctx context.Context, endpoint string) (netip.Addr, error) {
	var dial net.Dialer
	transport := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, address string) (net.Conn, error) {
		return dial.DialContext(ctx, "tcp6", address)
	}}
	client := http.Client{Transport: transport, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return netip.Addr{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return netip.Addr{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 129))
	if err != nil || len(data) > 128 || resp.StatusCode != 200 {
		return netip.Addr{}, errors.New("public IP probe failed")
	}
	return netip.ParseAddr(strings.TrimSpace(string(data)))
}
