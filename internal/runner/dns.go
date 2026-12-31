package runner

import (
	"context"
	"io"
	"runtime"
	"slices"
	"strings"

	"wgshift/internal/config"
	"wgshift/internal/dnsproxy"
)

// Bind first so a port conflict cannot redirect queries to another process.
func (tunnelManager) StartDNS(cfg config.Config) (io.Closer, error) {
	if err := checkDNSManager(); err != nil {
		return nil, err
	}
	servers, _ := config.WireGuardDNS(cfg.WireGuardConfig)
	if len(servers) == 0 && cfg.Features.DoH == "" {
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

// FR-020: Linux also delegates plain profile DNS to the resolver manager.
func NeedsDNS(cfg config.Config) bool {
	if cfg.HasDNSRules() {
		return true
	}
	servers, search := config.WireGuardDNS(cfg.WireGuardConfig)
	return runtime.GOOS == "linux" && len(servers)+len(search) > 0
}

func (tunnelManager) ApplyDNS(ctx context.Context, id string, cfg config.Config) error {
	servers, search := config.WireGuardDNS(cfg.WireGuardConfig)
	names := append(slices.Clone(cfg.BlockedHosts), cfg.Features.Domains...)
	for _, m := range cfg.HostMaps {
		names = append(names, m.Host)
	}
	if cfg.Features.DoH != "" || cfg.Features.Cache {
		names = []string{"."}
	}
	for i, name := range names {
		names[i] = strings.TrimPrefix(name, "*")
	}
	slices.Sort(names)
	return applyDNS(ctx, id, cfg.Interface, slices.Compact(names), search, servers)
}
