package cli

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

const featureHelp = `wgshift 1.3 commands
  settings [--recycle] [--recycle-after 24h] [--schedule HH:MM]
           [--health seconds]
           [--reconnect] [--rotate-failure] [--probe https://host/path]
           [--cache] [--doh https://IP/dns-query]
           [--domains example.com,*.example.com] [--protect IPv6/CIDR,...]
  pool status | pool blacklist list
  pool blacklist add|remove --ip IPv6[/prefix]
  history [--limit N] | doctor [--host name] [--public]
  autostart enable|disable | tray | update [--apply]
  backup file | restore file --as newname

Settings apply on next start. Schedule is UTC. Set booleans to =false
or text to = to disable. Recycle only starts after the pool is exhausted.
Domain routes follow AAAA TTLs. A wildcard covers subdomains only.
Backups include private keys. Store them in a trusted private directory.
`

func extended(args []string, c commandContext) int {
	cmd, args := args[0], args[1:]
	if wantsHelp(args) {
		fmt.Fprint(c.stdout, featureHelp)
		return 0
	}
	if !c.opts.isAdmin() {
		return permissionDenied(c.stderr)
	}
	bad := func(s string) int {
		return writeCLIError(c.stderr, config.CodeInvalidConfig, s, "see wgshift "+cmd+" --help")
	}
	fail := func(err error) int { return renderReadError(c.stderr, err, cmd) }
	switch cmd {
	case "restore":
		if len(args) != 3 || args[1] != "--as" || !config.ValidProfileName(args[2]) || args[2] == config.DefaultProfile {
			return bad("expected file --as newname")
		}
		if err := config.Restore(c.baseDir, args[0], args[2]); err != nil {
			return fail(err)
		}
		fmt.Fprintln(c.stdout, "Restored profile:", args[2])
		return 0
	case "update":
		return updateCommand(c, args)
	case "tray":
		if len(args) != 0 {
			return bad("unexpected argument")
		}
		return trayCommand(c)
	}
	if code := requireProfile(c); code != 0 {
		return code
	}
	cfg, err := config.Load(c.configPath())
	if err != nil {
		return fail(err)
	}
	if cmd == "doctor" {
		return doctor(c, cfg, args)
	}
	if cmd == "autostart" {
		if len(args) != 1 || (args[0] != "enable" && args[0] != "disable") {
			return bad("expected enable or disable")
		}
		if args[0] == "enable" {
			if err := cfg.RequireWireGuard(); err != nil {
				return fail(err)
			}
		}
		if err := autostart(c, args[0] == "enable"); err != nil {
			return fail(err)
		}
		fmt.Fprintln(c.stdout, "Autostart:", args[0], c.profile)
		return 0
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return fail(err)
	}
	mutate := cmd == "settings" && len(args) > 0 || cmd == "backup" || cmd == "pool" && len(args) > 2
	if mutate {
		lock := state.NewLock(state.LockPath(c.dataDir))
		if err := lock.Acquire(); err != nil {
			return fail(err)
		}
		defer lock.Release()
	}
	ps, err := state.LoadPoolStateFor(c.statePath(), p)
	if errors.Is(err, fs.ErrNotExist) {
		ps = state.NewPoolState(p.Fingerprint(), c.now())
	} else if err != nil {
		return fail(err)
	}
	f := &cfg.Features
	switch cmd {
	case "backup":
		if len(args) != 1 {
			return bad("expected a new backup file")
		}
		if err := config.Backup(args[0], cfg, ps); err != nil {
			return fail(err)
		}
		fmt.Fprintln(c.stdout, "Private backup created. Keep this file secure.")
		return 0
	case "history":
		flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
		n := flags.Int("limit", 20, "")
		if parseFlags(flags, args) != nil || *n < 1 {
			return bad("expected --limit N (N > 0)")
		}
		if len(ps.History) == 0 {
			fmt.Fprintln(c.stdout, "No recorded allocations.")
			return 0
		}
		for i := len(ps.History) - 1; i >= 0 && i >= len(ps.History)-*n; i-- {
			h := ps.History[i]
			fmt.Fprintln(c.stdout, h.At, h.Reason, h.Address)
		}
		return 0
	case "pool":
		if slices.Equal(args, []string{"status"}) || slices.Equal(args, []string{"blacklist", "list"}) {
			fmt.Fprintf(c.stdout, "Pool used: %d/%d\nRecycle: %t\nBlacklist: %d\n", ps.NextIndex, p.Size(), f.Recycle, len(f.Blacklist))
			for _, v := range f.Blacklist {
				fmt.Fprintln(c.stdout, v)
			}
			return 0
		}
		if len(args) != 4 || args[0] != "blacklist" || args[2] != "--ip" {
			return bad("expected blacklist add|remove --ip IPv6[/prefix]")
		}
		raw := args[3]
		idx := slices.Index(f.Blacklist, raw)
		switch args[1] {
		case "add":
			if idx >= 0 {
				return bad("already blacklisted")
			}
			f.Blacklist = append(f.Blacklist, raw)
		case "remove":
			if idx < 0 {
				return bad("entry not found")
			}
			f.Blacklist = slices.Delete(f.Blacklist, idx, idx+1)
		default:
			return bad("expected add or remove")
		}
	case "settings":
		flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
		flags.BoolVar(&f.Recycle, "recycle", f.Recycle, "")
		flags.StringVar(&f.RecycleAfter, "recycle-after", f.RecycleAfter, "")
		flags.IntVar(&f.Health, "health", f.Health, "")
		flags.BoolVar(&f.Reconnect, "reconnect", f.Reconnect, "")
		flags.BoolVar(&f.RotateFailure, "rotate-failure", f.RotateFailure, "")
		flags.StringVar(&f.Schedule, "schedule", f.Schedule, "")
		flags.StringVar(&f.Probe, "probe", f.Probe, "")
		flags.StringVar(&f.DoH, "doh", f.DoH, "")
		flags.BoolVar(&f.Cache, "cache", f.Cache, "")
		for name, dest := range map[string]*[]string{"domains": &f.Domains, "protect": &f.Protect} {
			flags.Func(name, "", func(s string) error {
				if s == "" {
					*dest = nil
				} else {
					*dest = strings.Split(s, ",")
				}
				return nil
			})
		}
		if err := parseFlags(flags, args); err != nil {
			return bad(err.Error())
		}
		if len(args) == 0 {
			fmt.Fprintf(c.stdout, "Recycle: %t\nRecycle delay: %s\nSchedule UTC: %s\nHealth: %ds\nReconnect: %t\nRotate on failure: %t\nPublic IP probe: %t\nDNS cache: %t\nDoH: %t\nRoute domains: %s\nProtected IPv6: %s\n", f.Recycle, f.RecycleAfter, f.Schedule, f.Health, f.Reconnect, f.RotateFailure, f.Probe != "", f.Cache, f.DoH != "", strings.Join(f.Domains, ","), strings.Join(f.Protect, ","))
			return 0
		}
	}
	cfg.UpdatedAt = state.FormatTime(c.now())
	if err := config.Save(c.configPath(), cfg); err != nil {
		return renderCommandError(c.stderr, err, "")
	}
	fmt.Fprintln(c.stdout, "Saved profile:", c.profile)
	return 0
}
