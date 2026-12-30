package cli

// T-104 / FR-010 / FR-011 / API-09: reset pool usage after confirmation and
// stale session cleanup (DESIGN.md §10 S-05).

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/netip"

	"wgshift/internal/config"
	"wgshift/internal/daemon"
	"wgshift/internal/pool"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

const codeConfirmationRequired = "confirmation_required"

func resetCommand(args []string, ctx commandContext) int {
	if !ctx.opts.isAdmin() {
		return permissionDenied(ctx.stderr)
	}
	flags := flag.NewFlagSet("reset", flag.ContinueOnError)
	var yes bool
	flags.BoolVar(&yes, "yes", false, "")
	if err := parseFlags(flags, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`use "wgshift reset [--yes]"`)
	}
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	held, err := state.NewLock(state.LockPath(ctx.dataDir)).Held()
	if err != nil {
		return renderReadError(ctx.stderr, err, "session lock")
	}
	if held {
		return writeCLIError(ctx.stderr, state.CodeRunActive, "a session is still active",
			configErrorHint(state.CodeRunActive))
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	var used uint64
	ps, err := state.LoadPoolState(ctx.statePath())
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return renderReadError(ctx.stderr, err, "state")
		}
	} else {
		// Allow a fingerprint mismatch: reset is the documented way to repair
		// state_mismatch, but other schema/bounds errors stay fatal.
		if err := ps.ValidateFor(p); err != nil && errorCode(err) != state.CodeStateMismatch {
			return renderReadError(ctx.stderr, err, "state")
		}
		used = ps.NextIndex
	}
	total := p.Size()
	if !yes {
		if !ctx.opts.stdinIsTTY() {
			return writeCLIError(ctx.stderr, codeConfirmationRequired,
				"reset requires confirmation in an interactive terminal",
				configErrorHint(codeConfirmationRequired))
		}
		if err := WriteResetPrompt(ctx.stdout, int(used), int(total)); err != nil {
			return 1
		}
		answer, _ := readLine(ctx.opts.stdin)
		if !isTTYReader(ctx.opts.stdin) {
			// Non-terminal stdin does not echo Enter; keep output on its own line.
			if _, err := fmt.Fprintln(ctx.stdout); err != nil {
				return 1
			}
		}
		if !ParseResetAnswer(answer) {
			if _, err := fmt.Fprintf(ctx.stdout, "Reset cancelled; pool remains %d/%d\n", used, total); err != nil {
				return 1
			}
			return 0
		}
	}
	if code := cleanupStaleSession(ctx, cfg); code != 0 {
		return code
	}
	if err := state.SavePoolState(ctx.statePath(), state.NewPoolState(p.Fingerprint(), ctx.now())); err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return writeCLIError(ctx.stderr, config.CodePermissionDenied,
				fmt.Sprintf("cannot write state: %v", err),
				configErrorHint(config.CodePermissionDenied))
		}
		return writeCLIError(ctx.stderr, "cleanup_failed",
			fmt.Sprintf("save pool state: %v", err), configErrorHint("cleanup_failed"))
	}
	if _, err := fmt.Fprintf(ctx.stdout, "Pool reset: 0/%d used, next_index=0\n", total); err != nil {
		return 1
	}
	return 0
}

func cleanupStaleSession(ctx commandContext, cfg config.Config) int {
	sessPath := state.SessionPath(ctx.dataDir)
	sess, err := state.LoadRunSession(sessPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0
		}
		if errors.Is(err, fs.ErrPermission) {
			return writeCLIError(ctx.stderr, config.CodePermissionDenied,
				fmt.Sprintf("cannot read session: %v", err),
				configErrorHint(config.CodePermissionDenied))
		}
		code := errorCode(err)
		if code == "" {
			code = state.CodeInvalidState
		}
		return writeCLIError(ctx.stderr, code, err.Error(), configErrorHint(code))
	}

	// Managed tunnels require the same locked, retryable reconciliation as start.
	if sess.OwnedTunnel != "" {
		err := daemon.CleanupStale(context.Background(), daemon.Options{DataDir: ctx.dataDir, Config: cfg, Runner: ctx.opts.newRunner(), OpTimeout: ctx.opts.cleanupTimeout})
		if err != nil {
			return renderDaemonError(ctx.stderr, err)
		}
		return 0
	}
	var r runner.Runner
	getRunner := func() runner.Runner {
		if r == nil {
			r = ctx.opts.newRunner()
		}
		return r
	}
	cleanupCtx, cancel := context.WithTimeout(context.Background(), ctx.opts.cleanupTimeout)
	defer cancel()

	remaining := 0
	if sess.ActiveAddress != nil {
		addr, err := netip.ParsePrefix(*sess.ActiveAddress)
		if err != nil {
			remaining++
		} else {
			rr := getRunner()
			dev := sess.ActiveAddressDev
			if dev == "" {
				// Legacy session: address was attached to loopback.
				dev, err = rr.LoopbackInterface()
				if err != nil {
					remaining++
					dev = ""
				}
			}
			if dev != "" {
				if err := rr.DeleteAddress(cleanupCtx, dev, addr); err != nil && !errors.Is(err, fs.ErrNotExist) {
					remaining++
				}
			}
		}
	}
	for _, owned := range sess.OwnedRoutes {
		rr, err := routeFromOwned(owned)
		if err == nil {
			err = getRunner().DeleteRoute(cleanupCtx, rr)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			remaining++
		}
	}
	for _, host := range sess.OwnedHosts {
		if err := getRunner().UnblockHost(cleanupCtx, host); err != nil && !errors.Is(err, fs.ErrNotExist) {
			remaining++
		}
	}
	if remaining > 0 {
		return writeCLIError(ctx.stderr, "cleanup_failed",
			fmt.Sprintf("stale session cleanup failed; %d items remain", remaining),
			configErrorHint("cleanup_failed"))
	}
	if err := state.DeleteRunSession(sessPath); err != nil {
		return writeCLIError(ctx.stderr, "cleanup_failed",
			fmt.Sprintf("delete stale session: %v", err), configErrorHint("cleanup_failed"))
	}
	return 0
}

func routeFromOwned(r state.OwnedRoute) (runner.Route, error) {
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
