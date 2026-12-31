package daemon

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/state"
)

// FR-029: the daemon owns the active session. Never import tunnel credentials,
// pool parameters or automation settings from a control request.
func (d *Daemon) applyLiveRules(ctx context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.running || d.session.State != state.SessionRunning {
		return &Error{Code: CodeNotRunning, Message: "session is not running"}
	}
	staged, err := config.Load(config.ConfigPath(state.RulesDir(d.dataDir, id)))
	if err != nil {
		return err
	}
	path := config.ConfigPath(d.dataDir)
	saved, err := config.Load(path)
	if err != nil {
		return err
	}
	saved.Routes = staged.Routes
	saved.BlockedHosts = staged.BlockedHosts
	saved.HostMaps = staged.HostMaps
	saved.Features.Domains = staged.Features.Domains
	saved.UpdatedAt = state.FormatTime(d.now())
	if err := saved.Validate(); err != nil {
		return err
	}

	previous, domains := d.cfg, d.domains
	owned := slices.Clone(d.session.OwnedRoutes)
	err = d.replaceRules(ctx, saved, domains, owned)
	if err == nil {
		err = config.Save(path, saved)
	}
	if err != nil {
		if rollback := d.replaceRules(context.WithoutCancel(ctx), previous, domains, owned); rollback != nil {
			d.event(LevelWarn, "rules_restore_failed", Field{"error_code", CodeCleanupFailed})
			return &Error{Code: CodeCleanupFailed, Message: "could not restore the previous session rules"}
		}
	}
	if d.domains != nil {
		d.refreshDomains(d.domains)
		go d.runDomains(d.domains)
	}
	return err
}

// Restore unexpired answers even when a static route is demoted to a
// domain route. Never claim an address that was supplied by another owner.
func (d *Daemon) retainedLeases(old *domainRoutes) map[string]*lease {
	kept := make(map[string]*lease)
	if old == nil {
		return kept
	}
	for name, l := range old.leases {
		if !slices.ContainsFunc(d.cfg.Features.Domains, func(rule string) bool {
			return name == rule || strings.HasPrefix(rule, "*.") && strings.HasSuffix(name, rule[1:])
		}) {
			continue
		}
		local := d.localAnswer(name)
		if len(local.IPs) > 0 {
			// Preserve already owned /128s when only an unrelated rule changes.
			kept[name] = &lease{expires: localExpiry(local.IPs)}
			continue
		}
		wasLocal := false
		for _, end := range l.expires {
			if end.IsZero() {
				wasLocal = true
				break
			}
		}
		if wasLocal {
			continue
		}
		clone := *l
		clone.busy = false
		kept[name] = &clone
	}
	return kept
}

func localExpiry(ips map[netip.Addr]time.Duration) map[netip.Addr]time.Time {
	expires := make(map[netip.Addr]time.Time)
	for ip := range ips {
		expires[ip] = time.Time{}
	}
	return expires
}

func (d *Daemon) replaceRules(ctx context.Context, cfg config.Config, old *domainRoutes, owned []state.OwnedRoute) error {
	if d.stopDNS(ctx, &d.session) != 0 {
		return &Error{Code: CodeHostBlockFailed, Message: "remove previous DNS policy"}
	}
	d.cfg.Routes, d.cfg.BlockedHosts, d.cfg.HostMaps = cfg.Routes, cfg.BlockedHosts, cfg.HostMaps
	d.cfg.Features.Domains = cfg.Features.Domains
	kept := d.retainedLeases(old)
	routes := d.staticRoutes()
	dynamic := make(map[netip.Addr]bool)
	for _, l := range kept {
		for ip := range l.expires {
			dst := netip.PrefixFrom(ip, 128).String()
			if slices.ContainsFunc(routes, func(r config.RouteConfig) bool { return r.Dst == dst }) {
				continue
			}
			if slices.ContainsFunc(owned, func(r state.OwnedRoute) bool { return r.Dst == dst }) {
				routes = append(routes, config.RouteConfig{Dst: dst})
				dynamic[ip] = true
			}
		}
	}
	if err := d.syncRoutes(ctx, routes); err != nil {
		return err
	}
	if d.cfg.HasDNSRules() {
		proxy, err := d.runner.StartDNS(d.cfg)
		if err != nil {
			return &Error{Code: CodeHostBlockFailed, Message: "start DNS proxy"}
		}
		d.dnsProxy = proxy
		d.setDNSSource(d.active.Addr())
	}
	if err := d.startDomains(ctx); err != nil {
		return &Error{Code: CodeRouteAddFailed, Message: err.Error()}
	}
	for name, l := range kept {
		d.domains.leases[name] = l
		for ip, end := range l.expires {
			if end.IsZero() {
				if err := d.ensureDomainRoute(ctx, ip); err != nil {
					return &Error{Code: CodeRouteAddFailed, Message: err.Error()}
				}
			}
		}
	}
	for ip := range dynamic {
		d.domains.owned[ip] = true
	}
	if err := d.enableDNS(ctx); err != nil {
		return err
	}
	return state.SaveRunSession(d.sessionPath, d.session)
}

func (d *Daemon) syncRoutes(ctx context.Context, routes []config.RouteConfig) error {
	for _, owned := range slices.Clone(d.session.OwnedRoutes) {
		if slices.ContainsFunc(routes, func(r config.RouteConfig) bool { return ownedRouteFromConfig(d.cfg.Interface, r) == owned }) {
			continue
		}
		rr, err := runnerRouteFromOwned(owned)
		if err == nil {
			err = d.deleteRoute(ctx, rr)
		}
		if err != nil {
			return &Error{Code: CodeRouteRemoveFailed, Message: err.Error()}
		}
		d.session.RemoveOwnedRoute(owned.Dst, owned.Dev)
	}
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		return err
	}
	for _, r := range routes {
		if !slices.Contains(d.session.OwnedRoutes, ownedRouteFromConfig(d.cfg.Interface, r)) {
			if err := d.addSessionRoute(ctx, r); err != nil {
				return err
			}
		}
	}
	return nil
}
