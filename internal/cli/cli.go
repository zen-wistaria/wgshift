// Package cli defines the wgshift command surface, flags, output, and
// exit codes (PRD §10, §11).
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/runner"
)

// Version is the CLI version reported by `wgshift version`.
const Version = "0.1.0"

const usageText = `wgshift

Usage:
  wgshift <command> [flags]

Commands:
  config set|show|route|block  Manage the persistent profile, routes, and blocked
                               hosts (API-01..API-05, API-11..API-13)
  start                        Start a background session (API-06)
  stop                         Stop the background session (API-14)
  rotate                       Request a manual rotation from the active session (API-07)
  status                       Show read-only status (API-08)
  reset [--yes]                Clear pool usage marks (API-09)
  version                      Show version
  help                         Show this help

Config set options:
  --prefix <ipv6/prefix>       IPv6 block routed to this host; its subnets are the
                               rotation pool. Example: 2001:db8:abcd:1200::/60 with
                               --loopback-prefix 64 gives 16 /64 subnets.
  --loopback-prefix <len>      Prefix length of each rotated address, longer than
                               the pool prefix (recommended: 64).
  --interface <name>           WireGuard interface used for routes and addresses.
  --interval <duration>        Time-based rotation interval (e.g. 10m, 1h). Default
                               0 or omitted on first config set disables time
                               rotation. Prefer either --interval or token rotation
                               (--auto-rotate-tokens) to avoid clashing triggers.
  --auto-rotate-tokens[=bool]  Rotate when daily OpenCode token usage crosses a
                               threshold (default false).
  --token-threshold <N>m       Token threshold in millions (e.g. 15m; default 0).

--prefix, --loopback-prefix, and --interface are required on first config set.
Later config set calls update only the flags provided.

Examples:
  wgshift config set --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --interface wg0
  wgshift config set --interval 10m
  wgshift config set --auto-rotate-tokens --token-threshold 15m
`

// runOptions holds injectable dependencies for tests.
type runOptions struct {
	isAdmin         func() bool
	now             func() time.Time
	newRunner       func() runner.Runner
	checkPrivilege  func() error
	stdin           io.Reader
	stdinIsTTY      func() bool
	stdoutStyle     func(io.Writer) Style
	signalContext   func(context.Context, ...os.Signal) (context.Context, context.CancelFunc)
	rotateTimeout   time.Duration
	rotatePoll      time.Duration
	cleanupTimeout  time.Duration
	startTimeout    time.Duration
	startPoll       time.Duration
	stopTimeout     time.Duration
	spawnBackground func(exe string, args []string, logPath string) error
}

func (o runOptions) withDefaults() runOptions {
	if o.isAdmin == nil {
		o.isAdmin = config.IsAdmin
	}
	if o.now == nil {
		o.now = time.Now
	}
	if o.newRunner == nil {
		o.newRunner = runner.New
	}
	if o.checkPrivilege == nil {
		o.checkPrivilege = runner.CheckPrivilege
	}
	if o.stdin == nil {
		o.stdin = os.Stdin
	}
	if o.stdinIsTTY == nil {
		stdin := o.stdin
		o.stdinIsTTY = func() bool { return isTTYReader(stdin) }
	}
	if o.stdoutStyle == nil {
		o.stdoutStyle = DetectStyle
	}
	if o.signalContext == nil {
		o.signalContext = signal.NotifyContext
	}
	if o.rotateTimeout <= 0 {
		o.rotateTimeout = 10 * time.Second
	}
	if o.rotatePoll <= 0 {
		o.rotatePoll = 100 * time.Millisecond
	}
	if o.cleanupTimeout <= 0 {
		o.cleanupTimeout = 5 * time.Second
	}
	if o.startTimeout <= 0 {
		o.startTimeout = 30 * time.Second
	}
	if o.startPoll <= 0 {
		o.startPoll = 25 * time.Millisecond
	}
	if o.stopTimeout <= 0 {
		o.stopTimeout = 15 * time.Second
	}
	if o.spawnBackground == nil {
		o.spawnBackground = spawnBackgroundProcess
	}
	return o
}

func isTTYReader(r io.Reader) bool {
	f, ok := r.(*os.File)
	return ok && isTTYFile(f)
}

func isTTYWriter(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && isTTYFile(f)
}

// Run executes one command invocation and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return runEntry(args, stdout, stderr, runOptions{})
}

func runWith(args []string, stdout, stderr io.Writer, opts runOptions) int {
	opts = opts.withDefaults()
	daemonChild := false
	filtered := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == backgroundDaemonArg {
			daemonChild = true
			continue
		}
		filtered = append(filtered, arg)
	}
	args = filtered
	rest, dataDir, err := extractDataDir(args)
	if err != nil {
		return writeCLIError(stderr, config.CodeInvalidConfig, err.Error(),
			`provide a path after "--data-dir"`)
	}
	if dataDir == "" {
		dataDir = config.DefaultDataDir()
	}
	ctx := commandContext{
		dataDir: dataDir,
		stdout:  stdout,
		stderr:  stderr,
		opts:    opts,
	}
	if daemonChild {
		return runBackgroundSession(ctx)
	}
	if len(rest) == 0 {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	switch rest[0] {
	case "version":
		fmt.Fprintf(stdout, "wgshift %s\n", Version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	case "config":
		return runConfig(rest[1:], ctx)
	case "start":
		return startSessionCommand(rest[1:], ctx)
	case "stop":
		return stopCommand(rest[1:], ctx)
	case "rotate":
		return rotateCommand(rest[1:], ctx)
	case "status":
		return statusCommand(rest[1:], ctx)
	case "reset":
		return resetCommand(rest[1:], ctx)
	default:
		return writeCLIError(stderr, "unknown_command",
			fmt.Sprintf("unknown command %q", rest[0]),
			`run "wgshift help" for the command list`)
	}
}

// extractDataDir removes --data-dir <path> / --data-dir=<path> from args at any
// position (PRD §9) and returns the remaining arguments.
func extractDataDir(args []string) ([]string, string, error) {
	rest := make([]string, 0, len(args))
	var dataDir string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--data-dir":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("flag --data-dir requires a path")
			}
			i++
			dataDir = args[i]
		case strings.HasPrefix(arg, "--data-dir="):
			dataDir = strings.TrimPrefix(arg, "--data-dir=")
		default:
			rest = append(rest, arg)
			continue
		}
		if dataDir == "" {
			return nil, "", fmt.Errorf("flag --data-dir cannot be empty")
		}
	}
	return rest, dataDir, nil
}
