package cli

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

const featureHelp = "wgshift commands: history\n"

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
	if code := requireProfile(c); code != 0 {
		return code
	}
	cfg, err := config.Load(c.configPath())
	if err != nil {
		return fail(err)
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return fail(err)
	}
	ps, err := state.LoadPoolStateFor(c.statePath(), p)
	if errors.Is(err, fs.ErrNotExist) {
		ps = state.NewPoolState(p.Fingerprint(), c.now())
	} else if err != nil {
		return fail(err)
	}
	switch cmd {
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
	}
	return bad("unknown command")
}
