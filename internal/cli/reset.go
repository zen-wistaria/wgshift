package cli

// T-104 / FR-010 / FR-011 / API-09: reset pool usage after confirmation and
// stale session cleanup (DESIGN.md §10 S-05).

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/netip"

	"wg-out-change/internal/config"
	"wg-out-change/internal/pool"
	"wg-out-change/internal/runner"
	"wg-out-change/internal/state"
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
			`gunakan "wg-out-change reset [--yes]"`)
	}
	held, err := state.NewLock(state.LockPath(ctx.dataDir)).Held()
	if err != nil {
		return renderReadError(ctx.stderr, err, "lock sesi")
	}
	if held {
		return writeCLIError(ctx.stderr, state.CodeRunActive, "sesi run masih aktif",
			configErrorHint(state.CodeRunActive))
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	p, err := pool.New(cfg.Prefix, cfg.PoolPrefixLen, cfg.LoopbackPrefixLen)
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
				"reset membutuhkan konfirmasi di terminal interaktif",
				configErrorHint(codeConfirmationRequired))
		}
		if err := WriteResetPrompt(ctx.stdout, int(used), int(total)); err != nil {
			return 1
		}
		answer, _ := bufio.NewReader(ctx.opts.stdin).ReadString('\n')
		if !isTTYReader(ctx.opts.stdin) {
			// Non-terminal stdin does not echo Enter; keep output on its own line.
			if _, err := fmt.Fprintln(ctx.stdout); err != nil {
				return 1
			}
		}
		if !ParseResetAnswer(answer) {
			if _, err := fmt.Fprintf(ctx.stdout, "Reset dibatalkan; pool tetap %d/%d\n", used, total); err != nil {
				return 1
			}
			return 0
		}
	}
	if code := cleanupStaleSession(ctx); code != 0 {
		return code
	}
	if err := state.SavePoolState(ctx.statePath(), state.NewPoolState(p.Fingerprint(), ctx.now())); err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return writeCLIError(ctx.stderr, config.CodePermissionDenied,
				fmt.Sprintf("tidak dapat menulis state: %v", err),
				configErrorHint(config.CodePermissionDenied))
		}
		return writeCLIError(ctx.stderr, "cleanup_failed",
			fmt.Sprintf("simpan state pool: %v", err), configErrorHint("cleanup_failed"))
	}
	if _, err := fmt.Fprintf(ctx.stdout, "Pool direset: 0/%d terpakai, next_index=0\n", total); err != nil {
		return 1
	}
	return 0
}

func cleanupStaleSession(ctx commandContext) int {
	sessPath := state.SessionPath(ctx.dataDir)
	sess, err := state.LoadRunSession(sessPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0
		}
		if errors.Is(err, fs.ErrPermission) {
			return writeCLIError(ctx.stderr, config.CodePermissionDenied,
				fmt.Sprintf("tidak dapat membaca session: %v", err),
				configErrorHint(config.CodePermissionDenied))
		}
		code := errorCode(err)
		if code == "" {
			code = state.CodeInvalidState
		}
		return writeCLIError(ctx.stderr, code, err.Error(), configErrorHint(code))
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
			loopback, err := rr.LoopbackInterface()
			if err != nil {
				remaining++
			} else if err := rr.DeleteAddress(cleanupCtx, loopback, addr); err != nil && !errors.Is(err, fs.ErrNotExist) {
				remaining++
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
	if remaining > 0 {
		return writeCLIError(ctx.stderr, "cleanup_failed",
			fmt.Sprintf("pembersihan sesi basi gagal; %d item tersisa", remaining),
			configErrorHint("cleanup_failed"))
	}
	if err := state.DeleteRunSession(sessPath); err != nil {
		return writeCLIError(ctx.stderr, "cleanup_failed",
			fmt.Sprintf("hapus session basi: %v", err), configErrorHint("cleanup_failed"))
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
