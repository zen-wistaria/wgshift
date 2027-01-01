package cli

import (
	"fmt"
	"os"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/state"
)

// FR-031: query the session owner, since wildcard leases are not config entries.
func routeCommand(c commandContext, cfg config.Config, args []string) int {
	if len(args) > 0 && args[0] == "check" {
		return checkRoute(c, cfg, args)
	}
	if len(args) != 1 || args[0] != "list" {
		return writeCLIError(c.stderr, config.CodeInvalidConfig, "expected route list or check", "see wgshift route --help")
	}
	held, err := state.NewLock(state.LockPath(c.dataDir)).Held()
	if err != nil {
		return renderReadError(c.stderr, err, "session lock")
	}
	if !held {
		fmt.Fprintln(c.stdout, "Session stopped. No live domain routes.")
		return 0
	}
	if len(cfg.Features.Domains) == 0 {
		fmt.Fprintln(c.stdout, "No domain routes configured.")
		return 0
	}
	rows, code := readLeases(c)
	if code != 0 {
		return code
	}
	fmt.Fprintln(c.stdout, "Profile:", c.profile)
	if len(rows) == 0 {
		fmt.Fprintln(c.stdout, "No active domain routes. Wildcards wait for an AAAA query.")
		return 0
	}
	now := c.opts.now()
	last := ""
	for _, r := range rows {
		if last != r.Name {
			fmt.Fprintln(c.stdout, r.Name)
			last = r.Name
		}
		ttl, refresh := "-", "-"
		if at, e := time.Parse(time.RFC3339, r.Expires); e == nil {
			ttl = max(0, at.Sub(now).Round(time.Second)).String()
		}
		if at, e := time.Parse(time.RFC3339, r.Refresh); e == nil {
			refresh = at.In(now.Location()).Format("15:04:05")
		}
		if r.IP != "" {
			fmt.Fprintln(c.stdout, "  "+r.IP)
		}
		fmt.Fprintf(c.stdout, "  TTL %-10s refresh local %-8s  %s\n", ttl, refresh, r.Status)
	}
	return 0
}

func readLeases(c commandContext) ([]state.DomainRoute, int) {
	req, err := state.NewRoutesRequest(c.now())
	if err != nil {
		return nil, renderReadError(c.stderr, err, "request")
	}
	dir := state.RulesDir(c.dataDir, req.ID)
	if err := os.Mkdir(dir, 0700); err != nil {
		return nil, renderReadError(c.stderr, err, "route snapshot")
	}
	defer os.RemoveAll(dir)
	if code := exchangeControl(c, req, "read domain routes"); code != 0 {
		return nil, code
	}
	rows, err := state.ReadRoutes(dir)
	if err != nil {
		return nil, renderReadError(c.stderr, err, "route snapshot")
	}
	return rows, 0
}
