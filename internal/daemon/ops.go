package daemon

import (
	"context"
	"errors"
	"io/fs"
	"net/netip"
	"time"

	"wg-out-change/internal/config"
	"wg-out-change/internal/runner"
	"wg-out-change/internal/state"
)

func ownedRouteFromConfig(r config.RouteConfig) state.OwnedRoute {
	return state.OwnedRoute{
		Dst:    r.Dst,
		Dev:    r.Dev,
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

// alreadyAbsent follows PRD R-4: an item the OS reports as already gone counts
// as clean.
// shortcut: plain runner errors cannot distinguish already-absent routes, so
// adapters must wrap the OS not-found condition with fs.ErrNotExist; upgrade
// when the Linux/Windows adapters map their not-found exit status.
func alreadyAbsent(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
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

func cloneRunSession(s state.RunSession) state.RunSession {
	c := s
	c.OwnedRoutes = append([]state.OwnedRoute(nil), s.OwnedRoutes...)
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
