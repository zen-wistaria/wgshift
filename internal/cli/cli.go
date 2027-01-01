// Package cli defines the wgshift command surface, flags, output, and
// exit codes (PRD §10, §11).
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"strings"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/runner"
)

// Version and Author are reported by `version`/`about` and can be overridden
// at build time with -ldflags "-X wgshift/internal/cli.Version=... -X ...Author=...".
var (
	Version = "1.4.0"
	Author  = "zen-wistaria"
)

// License is reported by `wgshift about`.
const License = "MIT"

// runOptions holds injectable dependencies for tests.
type runOptions struct {
	onUpdated       func()
	shellBase       string
	inShell         bool
	isAdmin         func() bool
	now             func() time.Time
	newRunner       func() runner.Runner
	checkPrivilege  func() error
	documents       func() (string, error)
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
	if o.documents == nil {
		o.documents = config.BackupDocuments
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
	rest, explicitProfile, profileSet, err := extractProfile(rest)
	if err != nil {
		return writeCLIError(stderr, config.CodeInvalidConfig, err.Error(),
			`use a lowercase profile name (letters, digits, "-", "_"; max 32 chars)`)
	}
	if profileSet && !(len(rest) >= 2 && rest[0] == "config" && rest[1] == "set") {
		return writeCLIError(stderr, config.CodeInvalidConfig,
			`flag "--profile" is only supported by "config set"`,
			`select a profile with "wgshift config set --profile <name> ..." or "wgshift config use <name>"`)
	}
	if !daemonChild {
		if topic, ok := helpRequest(rest); ok {
			return writeHelp(stdout, stderr, topic, opts.stdoutStyle(stdout))
		}
	}
	if !daemonChild && len(rest) > 0 && rest[0] == "shell" {
		if len(rest) != 1 || opts.inShell || !opts.stdinIsTTY() || !isTTYWriter(stdout) {
			return writeCLIError(stderr, config.CodeInvalidConfig, "shell needs an interactive terminal", "run wgshift shell from a terminal")
		}
		if !opts.isAdmin() {
			return permissionDenied(stderr)
		}
		opts.shellBase = dataDir
		return runInteractive(opts.stdin, stdout, stderr, opts)
	}
	if dataDir == "" {
		dataDir = config.DefaultDataDir()
	}
	// FR-014: help and metadata must remain usable with an admin-only profile.
	profile, selected := config.DefaultProfile, false
	if !daemonChild && commandNeedsElevation(rest) {
		profile, selected, err = resolveProfile(dataDir, explicitProfile)
	}
	if err != nil {
		code := errorCode(err)
		if code == "" {
			if errors.Is(err, fs.ErrPermission) {
				code = config.CodePermissionDenied
			} else {
				code = config.CodeInvalidConfig
			}
		}
		return writeCLIError(stderr, code, err.Error(), configErrorHint(code))
	}
	ctx := commandContext{
		dataDir:         config.ProfileDataDir(dataDir, profile),
		baseDir:         dataDir,
		profile:         profile,
		profileSet:      profileSet,
		profileSelected: selected,
		stdout:          stdout,
		stderr:          stderr,
		opts:            opts,
	}
	if daemonChild {
		return runBackgroundSession(ctx)
	}
	switch rest[0] {
	case "pool", "watch", "route", "dns", "history", "backup", "restore", "doctor", "autostart", "update", "tray":
		return extended(rest, ctx)
	case "--wgshift-uninstall":
		if len(rest) != 1 {
			return 2
		}
		if code := prepareMaintenance(ctx); code != 0 {
			return code
		}
		names, _, err := config.ListProfiles(ctx.baseDir)
		if err != nil {
			return renderReadError(ctx.stderr, err, "profiles")
		}
		for _, name := range names {
			ctx.profile = name
			ctx.dataDir = config.ProfileDataDir(ctx.baseDir, name)
			if err := autostart(ctx, false); err != nil {
				return renderReadError(ctx.stderr, err, "autostart")
			}
		}
		return 0
	case "--wgshift-maintenance":
		if len(rest) != 1 {
			return 2
		}
		return prepareMaintenance(ctx)
	case "version":
		fmt.Fprintf(stdout, "wgshift %s\n", Version)
		return 0
	case "about":
		return aboutCommand(stdout)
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
	return extractOption(args, "--data-dir", "path")
}

// extractProfile removes --profile <name> / --profile=<name> from args at any
// position (FR-017) and reports whether the flag was given explicitly.
func extractProfile(args []string) ([]string, string, bool, error) {
	rest, profile, err := extractOption(args, "--profile", "name")
	if err != nil {
		return nil, "", false, err
	}
	if profile == "" {
		return rest, "", false, nil
	}
	if !config.ValidProfileName(profile) {
		return nil, "", false, fmt.Errorf("invalid profile name %q", profile)
	}
	return rest, profile, true, nil
}

// resolveProfile picks the explicit profile, the selected default, or the
// legacy root config as the default profile for existing installs.
func resolveProfile(baseDir, explicit string) (string, bool, error) {
	if explicit != "" {
		return explicit, true, nil
	}
	name, ok, err := config.LoadSelectedProfile(baseDir)
	if err != nil {
		return "", false, err
	}
	if ok {
		return name, true, nil
	}
	if _, err := os.Stat(config.ConfigPath(baseDir)); err == nil {
		return config.DefaultProfile, true, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", false, fmt.Errorf("read default profile config: %w", err)
	}
	return config.DefaultProfile, false, nil
}

func extractOption(args []string, name, noun string) ([]string, string, error) {
	rest := make([]string, 0, len(args))
	var value string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == name:
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("flag %s requires a %s", name, noun)
			}
			i++
			value = args[i]
		case strings.HasPrefix(arg, name+"="):
			value = strings.TrimPrefix(arg, name+"=")
		default:
			rest = append(rest, arg)
			continue
		}
		if value == "" {
			return nil, "", fmt.Errorf("flag %s cannot be empty", name)
		}
	}
	return rest, value, nil
}
