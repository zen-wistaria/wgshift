package cli

// T-003 / FR-001 / FR-002 / FR-006: config command surface (API-01..API-05,
// DESIGN.md §10 S-01).

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

type commandContext struct {
	dataDir string
	stdout  io.Writer
	stderr  io.Writer
	opts    runOptions
}

func (c commandContext) configPath() string { return config.ConfigPath(c.dataDir) }
func (c commandContext) statePath() string  { return state.StatePath(c.dataDir) }
func (c commandContext) now() time.Time     { return c.opts.now().UTC() }

func runConfig(args []string, ctx commandContext) int {
	if len(args) == 0 {
		return writeCLIError(ctx.stderr, "unknown_command", "config subcommand is required",
			`run "wgshift help" for the command list`)
	}
	switch args[0] {
	case "set":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runConfigSet(args[1:], ctx)
	case "show":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runConfigShow(args[1:], ctx)
	case "route":
		return runConfigRoute(args[1:], ctx)
	default:
		return writeCLIError(ctx.stderr, "unknown_command",
			fmt.Sprintf("unknown config subcommand %q", args[0]),
			`run "wgshift help" for the command list`)
	}
}

func runConfigRoute(args []string, ctx commandContext) int {
	if len(args) == 0 {
		return writeCLIError(ctx.stderr, "unknown_command", "config route subcommand is required",
			`use "wgshift config route add|remove|list"`)
	}
	switch args[0] {
	case "add":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runRouteAdd(args[1:], ctx)
	case "remove":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runRouteRemove(args[1:], ctx)
	case "list":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runRouteList(args[1:], ctx)
	default:
		return writeCLIError(ctx.stderr, "unknown_command",
			fmt.Sprintf("unknown route subcommand %q", args[0]),
			`use "wgshift config route add|remove|list"`)
	}
}

func parseFlags(fs *flag.FlagSet, args []string) error {
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unknown arguments: %s", strings.Join(fs.Args(), " "))
	}
	return nil
}

func visited(fs *flag.FlagSet) map[string]bool {
	seen := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	return seen
}

func runConfigSet(args []string, ctx commandContext) int {
	fs := flag.NewFlagSet("config set", flag.ContinueOnError)
	var prefix, iface, intervalStr string
	var loopbackPrefix int
	fs.StringVar(&prefix, "prefix", "", "")
	fs.IntVar(&loopbackPrefix, "loopback-prefix", 0, "")
	fs.StringVar(&iface, "interface", "", "")
	fs.StringVar(&intervalStr, "interval", "", "")
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			configErrorHint(config.CodeInvalidConfig))
	}
	seen := visited(fs)
	in := config.SetInput{}
	if seen["prefix"] {
		in.Prefix = &prefix
	}
	if seen["loopback-prefix"] {
		in.LoopbackPrefixLen = &loopbackPrefix
	}
	if seen["interface"] {
		in.Interface = &iface
	}
	if seen["interval"] {
		secs, err := parseIntervalSeconds(intervalStr)
		if err != nil {
			return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
				configErrorHint(config.CodeInvalidConfig))
		}
		in.IntervalSeconds = &secs
	}
	cfg, err := config.Set(ctx.configPath(), ctx.statePath(), in, ctx.now())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if _, err := fmt.Fprintln(ctx.stdout, "Saving config..."); err != nil {
		return 1
	}
	if err := writeConfigSummary(ctx.stdout, ctx.configPath(), cfg); err != nil {
		return 1
	}
	return 0
}

func parseIntervalSeconds(s string) (int, error) {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("invalid interval: %q", s)
	}
	if d < 0 {
		return 0, fmt.Errorf("interval must not be negative: %s", s)
	}
	if d > 0 && (d < time.Second || d%time.Second != 0) {
		return 0, fmt.Errorf("interval must be 0 or a whole number of seconds (at least 1s): %s", s)
	}
	return int(d / time.Second), nil
}

func runConfigShow(args []string, ctx commandContext) int {
	fs := flag.NewFlagSet("config show", flag.ContinueOnError)
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`command "config show" accepts no arguments`)
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if err := writeConfigSummary(ctx.stdout, ctx.configPath(), cfg); err != nil {
		return 1
	}
	return 0
}

func writeConfigSummary(w io.Writer, configPath string, cfg config.Config) error {
	if _, err := fmt.Fprintf(w, "Config: %s\n\n", configPath); err != nil {
		return err
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return err
	}
	rows := []SummaryRow{
		{Label: "prefix", Value: cfg.Prefix},
		{Label: "loopback prefix", Value: fmt.Sprintf("/%d", cfg.LoopbackPrefixLen)},
		{Label: "pool size", Value: fmt.Sprintf("%d subnets", p.Size())},
		{Label: "interface", Value: cfg.Interface},
		{Label: "interval", Value: formatInterval(cfg.IntervalSeconds)},
		{Label: "routes", Value: strconv.Itoa(len(cfg.Routes))},
	}
	return WriteSummary(w, rows)
}

func formatInterval(seconds int) string {
	return (time.Duration(seconds) * time.Second).String()
}

func runRouteAdd(args []string, ctx commandContext) int {
	fs := flag.NewFlagSet("config route add", flag.ContinueOnError)
	var dst, dev, via string
	var metric int
	fs.StringVar(&dst, "dst", "", "")
	fs.StringVar(&dev, "dev", "", "")
	fs.StringVar(&via, "via", "", "")
	fs.IntVar(&metric, "metric", 0, "")
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute, err.Error(),
			configErrorHint(config.CodeInvalidRoute))
	}
	seen := visited(fs)
	if !seen["dst"] || !seen["dev"] {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute,
			"flags --dst and --dev are required", configErrorHint(config.CodeInvalidRoute))
	}
	if seen["metric"] && (metric < 1 || metric > 9999) {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute,
			fmt.Sprintf("route metric must be 1..9999: %d", metric),
			configErrorHint(config.CodeInvalidRoute))
	}
	route := config.RouteConfig{Dst: dst, Dev: dev, Via: via, Metric: metric}
	if _, err := config.AddRoute(ctx.configPath(), route, ctx.now()); err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if _, err := fmt.Fprintln(ctx.stdout, "Route added:"); err != nil {
		return 1
	}
	if err := WriteSummary(ctx.stdout, routeSummaryRows(route)); err != nil {
		return 1
	}
	return 0
}

func routeSummaryRows(r config.RouteConfig) []SummaryRow {
	metric := ""
	if r.Metric > 0 {
		metric = strconv.Itoa(r.Metric)
	}
	return []SummaryRow{
		{Label: "dst", Value: r.Dst},
		{Label: "dev", Value: r.Dev},
		{Label: "via", Value: r.Via},
		{Label: "metric", Value: metric},
	}
}

func runRouteRemove(args []string, ctx commandContext) int {
	fs := flag.NewFlagSet("config route remove", flag.ContinueOnError)
	var dst, dev string
	fs.StringVar(&dst, "dst", "", "")
	fs.StringVar(&dev, "dev", "", "")
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute, err.Error(),
			`example: wgshift config route remove --dst ::/0 --dev wg0`)
	}
	seen := visited(fs)
	if !seen["dst"] || !seen["dev"] {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute,
			"flags --dst and --dev are required",
			`example: wgshift config route remove --dst ::/0 --dev wg0`)
	}
	if _, err := config.RemoveRoute(ctx.configPath(), dst, dev, ctx.now()); err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	_, err := fmt.Fprintf(ctx.stdout, "Route removed: %s dev %s\n", dst, dev)
	if err != nil {
		return 1
	}
	return 0
}

func runRouteList(args []string, ctx commandContext) int {
	fs := flag.NewFlagSet("config route list", flag.ContinueOnError)
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute, err.Error(),
			`command "config route list" accepts no arguments`)
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	columns := []TableColumn{
		{Header: "DST"},
		{Header: "DEV"},
		{Header: "VIA"},
		{Header: "METRIC", Right: true},
		{Header: "OWNER"},
	}
	rows := make([][]string, 0, len(cfg.Routes))
	for _, r := range cfg.Routes {
		metric := ""
		if r.Metric > 0 {
			metric = strconv.Itoa(r.Metric)
		}
		rows = append(rows, []string{r.Dst, r.Dev, r.Via, metric, "config"})
	}
	if err := WriteTable(ctx.stdout, columns, rows, 0); err != nil {
		return 1
	}
	return 0
}

func permissionDenied(stderr io.Writer) int {
	return writeCLIError(stderr, config.CodePermissionDenied,
		"this command requires administrator/root privileges",
		`run the command as administrator/root (sudo on Linux or an Administrator terminal on Windows)`)
}

func writeCLIError(stderr io.Writer, code, message, hint string) int {
	_ = WriteError(stderr, DetectStyle(stderr), code, message, hint)
	switch code {
	case config.CodeInvalidConfig, config.CodeInvalidRoute, "unknown_command", "confirmation_required":
		return 2
	default:
		return 1
	}
}

func renderCommandError(stderr io.Writer, err error, hint string) int {
	code := errorCode(err)
	message := err.Error()
	if code == "" {
		code = config.CodeInvalidConfig
	}
	if hint == "" {
		hint = configErrorHint(code)
	}
	return writeCLIError(stderr, code, message, hint)
}

func errorCode(err error) string {
	var coded interface{ ErrorCode() string }
	if errors.As(err, &coded) {
		return coded.ErrorCode()
	}
	return ""
}

func configErrorHint(code string) string {
	switch code {
	case config.CodeConfigMissing:
		return `run "wgshift config set --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --interface wg0 --interval 10m"`
	case config.CodePoolInUse:
		return `run "wgshift reset" first to clear the pool usage marks`
	case config.CodeRouteExists:
		return `check routes with "wgshift config route list"`
	case config.CodeRouteNotFound:
		return `check routes with "wgshift config route list"`
	case config.CodeRouteLimit:
		return `remove unused routes with "wgshift config route remove"`
	case config.CodePermissionDenied:
		return `run the command as administrator/root`
	case config.CodeInvalidRoute:
		return `example: wgshift config route add --dst ::/0 --dev wg0 --via fe80::1 --metric 100`
	case config.CodeInvalidConfig:
		return `example: wgshift config set --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --interface wg0 --interval 10m`
	case "state_mismatch":
		return `run "wgshift reset" to align pool state with config`
	case "invalid_state":
		return `check the state/session files in the data directory, then run "wgshift reset" if needed`
	case "run_active":
		return `stop the run session (Ctrl+C or SIGTERM) then retry this command`
	case "not_running":
		return `run "wgshift run" first`
	case "shutting_down":
		return `wait for the run session to finish stopping then try again`
	case "rotate_in_progress":
		return `wait for the previous rotate request to finish then try again`
	case "pool_exhausted":
		return `stop run then run "wgshift reset"`
	case "confirmation_required":
		return `run "wgshift reset --yes" to continue without a prompt`
	case "interface_missing":
		return `check the interface name with "wgshift config set --interface <name>"`
	case "route_add_failed":
		return `check for an existing route in the OS routing table then try again`
	case "addr_add_failed":
		return `check the loopback address in the OS then try again`
	case "cleanup_failed":
		return `check remaining addresses/routes in the OS then rerun this command`
	case "timeout":
		return `check the run session then try again`
	default:
		return ""
	}
}
