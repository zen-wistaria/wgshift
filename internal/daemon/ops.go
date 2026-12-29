package daemon

import (
	"context"
	"errors"
	"io/fs"
	"net/netip"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

func ownedRouteFromConfig(iface string, r config.RouteConfig) state.OwnedRoute {
	return state.OwnedRoute{
		Dst:    r.Dst,
		Dev:    iface,
		Via:    r.Via,
		Metric: r.Metric,
	}
}

func runnerRouteFromOwned(r state.OwnedRoute) (runner.Route, error) {
	dst, err := netip.ParsePrefix(r.Dst)
	if err != nil {
		return runner.Route{}, err
	}
	var via netip.Addr
	if r.Via != "" {
		via, err = netip.ParseAddr(r.Via)
		if err != nil {
			return runner.Route{}, err
		}
	}
	return runner.Route{Dst: dst, Dev: r.Dev, Via: via, Metric: r.Metric}, nil
}

// alreadyAbsent follows PRD R-4: an item the OS reports as already gone,
// including when its interface was removed (e.g. WireGuard disconnected),
// counts as clean.
func alreadyAbsent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || runner.ErrorCode(err) == runner.CodeInterfaceMissing
}

func (d *Daemon) addAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	c, cancel := context.WithTimeout(ctx, d.opTimeout)
	defer cancel()
	return d.runner.AddAddress(c, iface, addr)
}

func (d *Daemon) deleteAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	c, cancel := context.WithTimeout(ctx, d.opTimeout)
	defer cancel()
	if err := d.runner.DeleteAddress(c, iface, addr); err != nil && !alreadyAbsent(err) {
		return err
	}
	return nil
}

func (d *Daemon) addRoute(ctx context.Context, r runner.Route) error {
	c, cancel := context.WithTimeout(ctx, d.opTimeout)
	defer cancel()
	return d.runner.AddRoute(c, r)
}

func (d *Daemon) deleteRoute(ctx context.Context, r runner.Route) error {
	c, cancel := context.WithTimeout(ctx, d.opTimeout)
	defer cancel()
	if err := d.runner.DeleteRoute(c, r); err != nil && !alreadyAbsent(err) {
		return err
	}
	return nil
}

func (d *Daemon) blockHost(ctx context.Context, host string) error {
	c, cancel := context.WithTimeout(ctx, d.opTimeout)
	defer cancel()
	return d.runner.BlockHost(c, host)
}

func (d *Daemon) unblockHost(ctx context.Context, host string) error {
	c, cancel := context.WithTimeout(ctx, d.opTimeout)
	defer cancel()
	if err := d.runner.UnblockHost(c, host); err != nil && !alreadyAbsent(err) {
		return err
	}
	return nil
}

func cloneRunSession(s state.RunSession) state.RunSession {
	c := s
	c.OwnedRoutes = append([]state.OwnedRoute(nil), s.OwnedRoutes...)
	c.OwnedHosts = append([]string(nil), s.OwnedHosts...)
	if s.ActiveAddress != nil {
		a := *s.ActiveAddress
		c.ActiveAddress = &a
	}
	return c
}

func durationMillis(start, end time.Time) int64 {
	if ms := end.Sub(start).Milliseconds(); ms > 0 {
		return ms
	}
	return 0
}
