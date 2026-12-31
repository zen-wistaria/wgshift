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

func extended(args []string, c commandContext) int {
	cmd, args := args[0], args[1:]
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
	// FR-026: keep legacy command names as entry points to the same edits.
	if cmd == "settings" && len(args) > 0 {
		return runConfig(append([]string{"set"}, args...), c)
	}
	if cmd == "pool" && len(args) > 0 && args[0] == "blacklist" && !slices.Equal(args, []string{"blacklist", "list"}) {
		return runProfileEdit(args, c)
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
	if cmd == "backup" {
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
		var path string
		if len(args) > 1 || (len(args) == 1 && (args[0] == "" || strings.HasPrefix(args[0], "-"))) {
			return bad("expected an optional directory or new backup file")
		}
		if len(args) == 1 {
			path = args[0]
		}
		path, err = config.Backup(path, c.profile, cfg, ps)
		if err != nil {
			if errors.Is(err, fs.ErrPermission) {
				return writeCLIError(c.stderr, config.CodePermissionDenied, "cannot create backup: "+err.Error(), "choose a writable directory")
			}
			return renderCommandError(c.stderr, fmt.Errorf("cannot create backup: %w", err), "choose a writable directory or an unused file name")
		}
		fmt.Fprintln(c.stdout, "Private backup created:", path)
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
		return bad("expected status or blacklist add|remove|list|clear")
	case "settings":
		fmt.Fprintf(c.stdout, "Recycle: %t\nRecycle delay: %s\nSchedule UTC: %s\nHealth: %ds\nReconnect: %t\nRotate on failure: %t\nPublic IP probe: %t\nDNS cache: %t\nDoH: %t\nRoute domains: %s\nProtected IPv6: %s\n", f.Recycle, f.RecycleAfter, f.Schedule, f.Health, f.Reconnect, f.RotateFailure, f.Probe != "", f.Cache, f.DoH != "", strings.Join(f.Domains, ","), strings.Join(f.Protect, ","))
	}
	return 0
}
