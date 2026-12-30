package runner

import (
	"context"
	"io"
	"net/netip"
	"slices"
	"strings"

	"wgshift/internal/config"
	"wgshift/internal/dnsproxy"
)

// FR-012, FR-019: extract the upstream before redirecting any OS queries.
// A DNS directive may mix IP addresses and search suffixes.
func wireGuardDNS(data string) (servers []netip.Addr, search []string) {
	for line := range strings.SplitSeq(data, "\n") {
		line, _, _ = strings.Cut(line, "#")
		k, v, ok := strings.Cut(line, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(k), "DNS") {
			continue
		}
		for part := range strings.SplitSeq(v, ",") {
			field := strings.TrimSpace(part)
			if a, err := netip.ParseAddr(field); err == nil {
				servers = append(servers, a)
			} else if field != "" {
				search = append(search, field)
			}
		}
	}
	return
}

// Bind first so a port conflict cannot redirect queries to another process.
func (tunnelManager) StartDNS(cfg config.Config) (io.Closer, error) {
	if err := checkDNSManager(); err != nil {
		return nil, err
	}
	servers, _ := wireGuardDNS(cfg.WireGuardConfig)
	if len(servers) == 0 {
		var err error
		servers, err = systemDNS()
		if err != nil {
			return nil, err
		}
	}
	proxy, err := dnsproxy.Start(cfg, servers)
	if err != nil {
		return nil, err
	}
	return proxy, nil
}

func (tunnelManager) ApplyDNS(ctx context.Context, id string, cfg config.Config) error {
	_, search := wireGuardDNS(cfg.WireGuardConfig)
	names := slices.Clone(cfg.BlockedHosts)
	for _, m := range cfg.HostMaps {
		names = append(names, m.Host)
	}
	slices.Sort(names)
	return applyDNS(ctx, id, cfg.Interface, slices.Compact(names), search)
}
