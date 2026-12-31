package daemon

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/dnsproxy"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

func (d *Daemon) staticRoutes() []config.RouteConfig {
	routes := slices.Clone(d.cfg.Routes)
	for _, dst := range d.cfg.Features.Protect {
		if !slices.ContainsFunc(routes, func(r config.RouteConfig) bool { return r.Dst == dst }) {
			routes = append(routes, config.RouteConfig{Dst: dst})
		}
	}
	return routes
}

// FR-025. Only the session owner mutates leases and routes, under d.mu.
// Workers resolve upstream DNS outside the lock and never touch the OS.
type domainResolver interface {
	LookupRoute(context.Context, string) (dnsproxy.RouteAnswer, error)
	RouteRequests() <-chan dnsproxy.RouteRequest
}
type lease struct {
	expires map[netip.Addr]time.Time
	next    time.Time
	busy    bool
}
type refreshResult struct {
	name     string
	previous *lease
	answer   dnsproxy.RouteAnswer
	err      error
}
type domainRoutes struct {
	resolver     domainResolver
	ctx          context.Context
	cancel       context.CancelFunc
	leases       map[string]*lease
	owned        map[netip.Addr]bool
	results      chan refreshResult
	pending      int
	retryCleanup time.Time
}

func (d *Daemon) localAnswer(name string) dnsproxy.RouteAnswer {
	a := dnsproxy.RouteAnswer{Name: name, Local: true, IPs: make(map[netip.Addr]time.Duration)}
	for _, m := range d.cfg.HostMaps {
		if m.Host == name {
			if ip, err := netip.ParseAddr(m.IP); err == nil && ip.Is6() {
				a.IPs[ip] = 0
			}
		}
	}
	return a
}

// FR-025 AC5: the first DNS packet can arrive before the tunnel is ready.
// Retry only transient failures against the same resolver. A valid negative
// response must not be mistaken for a network failure.
func (d *Daemon) initialAAAA(ctx context.Context, resolver domainResolver, name string) (dnsproxy.RouteAnswer, error) {
	for _, delay := range [...]time.Duration{0, 250 * time.Millisecond, 750 * time.Millisecond} {
		if delay != 0 {
			select {
			case <-ctx.Done():
			case <-d.after(delay):
			}
		}
		if ctx.Err() != nil {
			break
		}
		a, err := resolver.LookupRoute(ctx, name)
		if errors.Is(err, dnsproxy.ErrDNSUnavailable) {
			continue
		}
		if err != nil {
			return a, &Error{Code: CodeDomainLookupFailed, Domain: name, Message: "invalid response to AAAA query"}
		}
		if len(a.IPs) == 0 {
			return a, &Error{Code: CodeDomainNoAAAA, Domain: name, Message: "DNS returned no AAAA record"}
		}
		return a, nil
	}
	return dnsproxy.RouteAnswer{}, &Error{Code: CodeDomainLookupFailed, Domain: name, Message: "AAAA lookup timed out or DNS server failed"}
}

func (d *Daemon) startDomains(ctx context.Context) error {
	if len(d.cfg.Features.Domains) == 0 {
		return nil
	}
	resolver, ok := d.dnsProxy.(domainResolver)
	if !ok {
		return errors.New("domain routing requires the local DNS proxy")
	}
	life, cancel := context.WithCancel(context.Background())
	d.domains = &domainRoutes{resolver: resolver, ctx: life, cancel: cancel, leases: make(map[string]*lease), owned: make(map[netip.Addr]bool), results: make(chan refreshResult, 4)}
	// Limit DNS time across all names, excluding OS route operations.
	remaining := 8 * time.Second
	for _, name := range d.cfg.Features.Domains {
		if strings.HasPrefix(name, "*.") {
			continue
		}
		a := d.localAnswer(name)
		if len(a.IPs) == 0 {
			started := time.Now()
			lookup, stop := context.WithTimeout(ctx, remaining)
			var err error
			a, err = d.initialAAAA(lookup, resolver, name)
			stop()
			remaining -= time.Since(started)
			if err != nil {
				return err
			}
		}
		if err := d.applyAnswer(ctx, a); err != nil {
			return err
		}
	}
	return nil
}

// Run separately from the control loop. Health probes can need DNS and
// the loop must still reject concurrent rotations while d.mu is held.
func (d *Daemon) runDomains(t *domainRoutes) {
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	requests := t.resolver.RouteRequests()
	for {
		select {
		case <-t.ctx.Done():
			return
		case req := <-requests:
			d.mu.Lock()
			req.Ready <- d.domains == t && d.applyAnswer(t.ctx, req.Answer) == nil
			d.mu.Unlock()
		case result := <-t.results:
			d.mu.Lock()
			if d.domains == t {
				d.finishRefresh(t, result)
			}
			d.mu.Unlock()
		case <-tick.C:
			d.mu.Lock()
			if d.domains == t {
				d.refreshDomains(t)
			}
			d.mu.Unlock()
		}
	}
}

func (d *Daemon) refreshDomains(t *domainRoutes) {
	now := d.now()
	if !t.retryCleanup.IsZero() && !now.Before(t.retryCleanup) {
		if err := d.pruneDomainRoutes(t.ctx); err != nil {
			d.event(LevelWarn, "domain_cleanup_failed", Field{"error_code", CodeRouteRemoveFailed})
		}
	}
	for name, l := range t.leases {
		if t.pending >= cap(t.results) {
			break
		}
		if l.busy || l.next.IsZero() || now.Before(l.next) {
			continue
		}
		l.busy = true
		t.pending++
		go func() {
			a, err := t.resolver.LookupRoute(t.ctx, name)
			t.results <- refreshResult{name, l, a, err}
		}()
	}
}

func (d *Daemon) finishRefresh(t *domainRoutes, r refreshResult) {
	t.pending--
	// A fresh client answer supersedes a slower scheduled lookup.
	if t.leases[r.name] != r.previous {
		return
	}
	if r.err == nil {
		r.err = d.applyAnswer(t.ctx, r.answer)
	}
	if r.err != nil {
		r.previous.busy = false
		r.previous.next = d.now().Add(5 * time.Second)
		d.event(LevelWarn, "domain_refresh_failed", Field{"error_code", CodeRouteAddFailed})
	}
}

// Keep every address until its advertised expiry, including when a CDN
// returns another set to a second client before the first TTL has elapsed.
func (d *Daemon) applyAnswer(ctx context.Context, a dnsproxy.RouteAnswer) error {
	t := d.domains
	old := t.leases[a.Name]
	if old == nil && len(a.IPs) == 0 {
		return nil
	}
	if old == nil && len(t.leases) >= 1024 {
		return errors.New("too many active DNS names")
	}
	now := d.now()
	l := &lease{expires: make(map[netip.Addr]time.Time)}
	if old != nil {
		for ip, end := range old.expires {
			if end.After(now) {
				l.expires[ip] = end
			}
		}
	}
	for ip, ttl := range a.IPs {
		if !ip.Is6() || ip.Is4In6() || !ip.IsGlobalUnicast() {
			return errors.New("invalid IPv6 route target")
		}
		if a.Local {
			l.expires[ip] = time.Time{}
		} else {
			l.expires[ip] = now.Add(ttl)
		}
	}
	for _, end := range l.expires {
		if l.next.IsZero() || end.Before(l.next) {
			l.next = end
		}
	}
	// Stage new /128s before dropping any expired or shared destinations.
	for ip := range a.IPs {
		if err := d.ensureDomainRoute(ctx, ip); err != nil {
			return errors.Join(err, d.pruneDomainRoutes(context.WithoutCancel(ctx)))
		}
	}
	if len(l.expires) == 0 && !slices.Contains(d.cfg.Features.Domains, a.Name) {
		delete(t.leases, a.Name)
	} else {
		if len(l.expires) == 0 {
			l.next = now.Add(30 * time.Second)
		}
		t.leases[a.Name] = l
	}
	return d.pruneDomainRoutes(ctx)
}

func (d *Daemon) ensureDomainRoute(ctx context.Context, ip netip.Addr) error {
	rt := runner.Route{Dst: netip.PrefixFrom(ip, 128), Dev: d.cfg.Interface}
	dst := rt.Dst.String()
	for _, r := range d.session.OwnedRoutes {
		if r.Dev == rt.Dev && r.Dst == dst {
			return nil
		}
	}
	// WireGuard may already have supplied an AllowedIPs host route.
	if exists, err := d.runner.RouteExists(rt); err != nil || exists {
		return err
	}
	if err := d.session.AddOwnedRoute(state.OwnedRoute{Dst: dst, Dev: rt.Dev}); err != nil {
		return err
	}
	if err := state.SaveRunSession(d.sessionPath, d.session); err != nil {
		d.session.RemoveOwnedRoute(dst, rt.Dev)
		return err
	}
	if err := d.addRoute(ctx, rt); err != nil {
		d.session.RemoveOwnedRoute(dst, rt.Dev)
		d.domains.retryCleanup = d.now()
		return err
	}
	d.domains.owned[ip] = true
	return nil
}

// Only routes installed by the dynamic table are candidates for removal.
func (d *Daemon) pruneDomainRoutes(ctx context.Context) error {
	t := d.domains
	var result error
	dirty := !t.retryCleanup.IsZero()
	t.retryCleanup = time.Time{}
routes:
	for ip := range t.owned {
		for _, l := range t.leases {
			if _, ok := l.expires[ip]; ok {
				continue routes
			}
		}
		rt := runner.Route{Dst: netip.PrefixFrom(ip, 128), Dev: d.cfg.Interface}
		if err := d.deleteRoute(ctx, rt); err != nil {
			result = errors.Join(result, err)
			continue
		}
		delete(t.owned, ip)
		d.session.RemoveOwnedRoute(rt.Dst.String(), rt.Dev)
		dirty = true
	}
	if dirty {
		result = errors.Join(result, state.SaveRunSession(d.sessionPath, d.session))
	}
	if result != nil {
		t.retryCleanup = d.now().Add(5 * time.Second)
	}
	return result
}
