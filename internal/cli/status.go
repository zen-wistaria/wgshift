package cli

// T-103 / FR-006 / FR-009 / API-08: read-only `status` command (DESIGN.md §10 S-04).

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"strconv"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

func statusCommand(args []string, ctx commandContext) int {
	flags := flag.NewFlagSet("status", flag.ContinueOnError)
	if err := parseFlags(flags, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`command "status" accepts no arguments`)
	}
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	ps, err := state.LoadPoolStateFor(ctx.statePath(), p)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			ps = state.NewPoolState(p.Fingerprint(), ctx.now())
		} else {
			return renderReadError(ctx.stderr, err, "state")
		}
	}
	held, err := state.NewLock(state.LockPath(ctx.dataDir)).Held()
	if err != nil {
		return renderReadError(ctx.stderr, err, "session lock")
	}
	var session *state.RunSession
	sess, err := state.LoadRunSession(state.SessionPath(ctx.dataDir))
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return renderReadError(ctx.stderr, err, "session")
		}
	} else {
		session = &sess
	}

	statusName := "stopped"
	pid := ""
	active := ""
	recovery := "none"
	// Route owner: a live or stale session owns its recorded routes ("session");
	// once stopped, no session owns anything, so configured routes are "config".
	var routes [][]string
	switch {
	case held:
		statusName = "running"
		if session != nil {
			pid = strconv.Itoa(session.PID)
			active = derefAddress(session.ActiveAddress)
			routes = ownedRouteRows(session.OwnedRoutes, "session")
		} else {
			routes = configRouteRows(cfg.Interface, cfg.Routes)
		}
		if active == "" {
			active = derefAddress(ps.ActiveAddress)
		}
	case session != nil:
		statusName = "recovery_needed"
		recovery = "needed"
		pid = strconv.Itoa(session.PID)
		active = derefAddress(session.ActiveAddress)
		if active == "" {
			active = derefAddress(ps.ActiveAddress)
		}
		routes = ownedRouteRows(session.OwnedRoutes, "session")
	default:
		routes = configRouteRows(cfg.Interface, cfg.Routes)
	}

	configRows := []SummaryRow{
		{Label: "profile", Value: ctx.profile},
		{Label: "prefix", Value: cfg.Prefix},
		{Label: "loopback prefix", Value: fmt.Sprintf("/%d", cfg.LoopbackPrefixLen)},
		{Label: "pool size", Value: fmt.Sprintf("%d subnets", p.Size())},
		{Label: "interface", Value: cfg.Interface},
		{Label: "interval", Value: formatInterval(cfg.IntervalSeconds)},
		{Label: "token rotate", Value: strconv.FormatBool(cfg.AutoRotateTokens)},
		{Label: "token threshold", Value: formatTokenThreshold(cfg.TokenThresholdMillions)},
	}
	sessionRows := []SummaryRow{
		{Label: "state", Value: statusName},
		{Label: "pid", Value: pid},
		{Label: "active", Value: active},
		{Label: "pool used", Value: fmt.Sprintf("%d/%d", ps.NextIndex, p.Size())},
		{Label: "recovery", Value: recovery},
	}
	if held && session != nil && session.OwnedTunnel != "" {
		iface, _ := net.InterfaceByName(session.OwnedTunnel)
		sessionRows = append(sessionRows, SummaryRow{Label: "interface state", Value: interfaceStatus(iface)})
		peers, err := runner.TunnelPeers(session.OwnedTunnel)
		sessionRows = append(sessionRows, peerRows(session.OwnedTunnel, peers, err)...)
		if session.OwnedDNS != "" && cfg.HasDNSRules() {
			sessionRows = append(sessionRows, SummaryRow{Label: "DNS proxy", Value: config.DNSLoopback + ":53"}, SummaryRow{Label: "blocked hosts", Value: strconv.Itoa(len(cfg.BlockedHosts))}, SummaryRow{Label: "host mappings", Value: strconv.Itoa(len(cfg.HostMaps))})
		}
	}
	if err := writeStatus(ctx.stdout, configRows, sessionRows, routes); err != nil {
		return 1
	}
	return 0
}

func derefAddress(addr *string) string {
	if addr == nil {
		return ""
	}
	return *addr
}

func ownedRouteRows(routes []state.OwnedRoute, owner string) [][]string {
	rows := make([][]string, 0, len(routes))
	for _, r := range routes {
		metric := ""
		if r.Metric > 0 {
			metric = strconv.Itoa(r.Metric)
		}
		rows = append(rows, []string{r.Dst, r.Dev, r.Via, metric, owner})
	}
	return rows
}

func configRouteRows(iface string, routes []config.RouteConfig) [][]string {
	owned := make([]state.OwnedRoute, 0, len(routes))
	for _, r := range routes {
		owned = append(owned, state.OwnedRoute{Dst: r.Dst, Dev: iface, Via: r.Via, Metric: r.Metric})
	}
	return ownedRouteRows(owned, "config")
}

var statusRouteColumns = []TableColumn{
	{Header: "dst"},
	{Header: "dev"},
	{Header: "via"},
	{Header: "metric", Right: true},
	{Header: "owner"},
}

func writeStatus(w io.Writer, configRows, sessionRows []SummaryRow, routes [][]string) error {
	if _, err := fmt.Fprintln(w, "Config"); err != nil {
		return err
	}
	if err := WriteSummary(w, configRows); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "\nSession"); err != nil {
		return err
	}
	if err := WriteSummary(w, sessionRows); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "\nRoutes"); err != nil {
		return err
	}
	return WriteTable(w, statusRouteColumns, routes, 0)
}

func interfaceStatus(iface *net.Interface) string {
	if iface == nil {
		return "unavailable"
	}
	if iface.Flags&net.FlagUp != 0 {
		return "up"
	}
	return "down"
}

// FR-020: local readiness does not imply a successful handshake.
func peerRows(name string, peers []runner.PeerStatus, err error) []SummaryRow {
	rows := []SummaryRow{{Label: "WireGuard", Value: name}}
	if err != nil {
		return append(rows, SummaryRow{Label: "peer status", Value: "unavailable"})
	}
	rows = append(rows, SummaryRow{Label: "peers", Value: strconv.Itoa(len(peers))})
	for i, p := range peers {
		handshake := ""
		if !p.Handshake.IsZero() {
			handshake = p.Handshake.UTC().Format(time.RFC3339)
		}
		rows = append(rows, SummaryRow{Label: fmt.Sprintf("peer %d endpoint", i+1), Value: p.Endpoint},
			SummaryRow{Label: "handshake", Value: handshake}, SummaryRow{Label: "received", Value: fmt.Sprintf("%d B", p.Received)}, SummaryRow{Label: "sent", Value: fmt.Sprintf("%d B", p.Sent)}, SummaryRow{Label: "keepalive", Value: fmt.Sprintf("%ds", p.Keepalive)})
	}
	return rows
}
