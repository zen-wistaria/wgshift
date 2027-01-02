package cli

// T-003 / FR-001 / FR-002 / FR-006: config command surface (API-01..API-05,
// DESIGN.md §10 S-01).

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

type commandContext struct {
	dataDir         string
	baseDir         string
	profile         string
	profileSet      bool
	profileSelected bool
	stdout          io.Writer
	stderr          io.Writer
	opts            runOptions
}

func (c commandContext) configPath() string { return config.ConfigPath(c.dataDir) }
func (c commandContext) statePath() string  { return state.StatePath(c.dataDir) }
func (c commandContext) now() time.Time     { return c.opts.now().UTC() }

func requireProfile(ctx commandContext) int {
	if ctx.profileSelected {
		return 0
	}
	return writeCLIError(ctx.stderr, config.CodeProfileRequired,
		"no profile selected",
		`pass --profile <name> or run "wgshift config set --profile <name> ..."`)
}

// FR-017: lock the current selection before any command that could change
// it writes the target. An explicit --profile already points ctx at the target.
func lockProfileSwitch(args []string, ctx commandContext) (*state.Lock, error) {
	var target string
	switch {
	case ctx.profileSet && len(args) > 0 && args[0] == "set":
		target = ctx.profile
	case len(args) == 2 && args[0] == "use":
		target = args[1]
	case len(args) == 3 && args[0] == "profiles" && args[1] == "add":
		target = args[2]
	default:
		return nil, nil
	}
	if !config.ValidProfileName(target) || !ctx.opts.isAdmin() {
		return nil, nil
	}
	current, selected, err := resolveProfile(ctx.baseDir, "")
	if err != nil || !selected || current == target {
		return nil, err
	}
	lock := state.NewLock(state.LockPath(config.ProfileDataDir(ctx.baseDir, current)))
	if err := lock.Acquire(); err != nil {
		// A missing profile directory cannot have an active session.
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		if errorCode(err) == state.CodeRunActive {
			return nil, &state.Error{Code: state.CodeRunActive, Message: fmt.Sprintf("profile %q is running", current)}
		}
		return nil, err
	}
	return lock, nil
}

func editConfig(args []string, ctx commandContext) int {
	if len(args) == 0 {
		return writeCLIError(ctx.stderr, "unknown_command", "config subcommand is required",
			`run "wgshift help" for the command list`)
	}
	if len(args) >= 2 && args[1] == "clear" && (args[0] == "route" || args[0] == "map" || args[0] == "block") {
		return runProfileEdit(args, ctx)
	}
	switch args[0] {
	case "unset", "domain", "protect", "blacklist":
		return runProfileEdit(args, ctx)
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
	case "diff":
		return configDiff(args[1:], ctx)
	case "use":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runConfigUse(args[1:], ctx)
	case "profiles":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runConfigProfiles(args[1:], ctx)
	case "route":
		return runConfigRoute(args[1:], ctx)
	case "map":
		return runConfigMap(args[1:], ctx)
	case "block":
		return runConfigBlock(args[1:], ctx)
	default:
		return writeCLIError(ctx.stderr, "unknown_command",
			fmt.Sprintf("unknown config subcommand %q", args[0]),
			`run "wgshift help" for the command list`)
	}
}

func runConfigRoute(args []string, ctx commandContext) int {
	if len(args) == 0 {
		return writeCLIError(ctx.stderr, "unknown_command", "config route subcommand is required",
			`use "wgshift config route add|remove|list|clear"`)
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
			`use "wgshift config route add|remove|list|clear"`)
	}
}

func runConfigBlock(args []string, ctx commandContext) int {
	if len(args) == 0 {
		return writeCLIError(ctx.stderr, "unknown_command", "config block subcommand is required",
			`use "wgshift config block add|remove|list|clear"`)
	}
	switch args[0] {
	case "add":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runBlockAdd(args[1:], ctx)
	case "remove":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runBlockRemove(args[1:], ctx)
	case "list":
		if !ctx.opts.isAdmin() {
			return permissionDenied(ctx.stderr)
		}
		return runBlockList(args[1:], ctx)
	default:
		return writeCLIError(ctx.stderr, "unknown_command",
			fmt.Sprintf("unknown block subcommand %q", args[0]),
			`use "wgshift config block add|remove|list|clear"`)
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
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	fs := flag.NewFlagSet("config set", flag.ContinueOnError)
	in := config.SetInput{}
	bindFeatureFlags(fs, &in)
	var prefix, iface, wgPath, intervalStr, tokenThresholdStr string
	var loopbackPrefix int
	var autoRotateTokens bool
	fs.StringVar(&prefix, "prefix", "", "")
	fs.IntVar(&loopbackPrefix, "loopback-prefix", 0, "")
	fs.StringVar(&iface, "interface", "", "")
	fs.StringVar(&wgPath, "wg-config", "", "")
	fs.StringVar(&intervalStr, "interval", "", "")
	fs.BoolVar(&autoRotateTokens, "auto-rotate-tokens", false, "")
	fs.StringVar(&tokenThresholdStr, "token-threshold", "", "")
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			configErrorHint(config.CodeInvalidConfig))
	}
	seen := visited(fs)
	if seen["prefix"] {
		in.Prefix = &prefix
	}
	if seen["loopback-prefix"] {
		in.LoopbackPrefixLen = &loopbackPrefix
	}
	if seen["wg-config"] {
		in.WireGuardPath = &wgPath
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
	if seen["auto-rotate-tokens"] {
		in.AutoRotateTokens = &autoRotateTokens
	}
	if seen["token-threshold"] {
		millions, err := parseTokenThresholdMillions(tokenThresholdStr)
		if err != nil {
			return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
				configErrorHint(config.CodeInvalidConfig))
		}
		in.TokenThresholdMillions = &millions
	}
	cfg, err := config.Set(ctx.configPath(), ctx.statePath(), in, ctx.now())
	if err != nil && len(in.FeatureEdits) > 0 && (errorCode(err) == config.CodeInvalidConfig || errorCode(err) == config.CodeInvalidHost) {
		return renderCommandError(ctx.stderr, err, "see wgshift config set --help")
	}
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if err := config.SaveSelectedProfile(ctx.baseDir, ctx.profile); err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if _, err := fmt.Fprintln(ctx.stdout, "Saving config..."); err != nil {
		return 1
	}
	if err := writeConfigSummary(ctx.stdout, ctx.profile, ctx.configPath(), cfg); err != nil {
		return 1
	}
	if len(in.FeatureEdits) > 0 {
		if err := writeOptions(ctx.stdout, cfg.Features); err != nil {
			return 1
		}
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

func parseTokenThresholdMillions(s string) (int, error) {
	if len(s) < 2 || s[len(s)-1] != 'm' {
		return 0, fmt.Errorf("invalid token threshold: %q (use millions, e.g. 15m)", s)
	}
	for i := 0; i < len(s)-1; i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid token threshold: %q (use millions, e.g. 15m)", s)
		}
	}
	n, err := strconv.Atoi(s[:len(s)-1])
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid token threshold: %q (use millions, e.g. 15m)", s)
	}
	return n, nil
}

func runConfigShow(args []string, ctx commandContext) int {
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	fs := flag.NewFlagSet("config show", flag.ContinueOnError)
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`command "config show" accepts no arguments`)
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if err := writeConfigSummary(ctx.stdout, ctx.profile, ctx.configPath(), cfg); err != nil {
		return 1
	}
	if err := writeOptions(ctx.stdout, cfg.Features); err != nil {
		return 1
	}
	return 0
}

func runConfigUse(args []string, ctx commandContext) int {
	if ctx.profileSet {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig,
			`"config use" takes the profile name as an argument`,
			`use "wgshift config use <name>"`)
	}
	if len(args) == 0 {
		name := config.DefaultProfile
		selected, ok, err := config.LoadSelectedProfile(ctx.baseDir)
		if err != nil {
			return renderCommandError(ctx.stderr, err, "")
		}
		if ok {
			name = selected
		} else if _, err := os.Stat(config.ConfigPath(ctx.baseDir)); err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				code := errorCode(err)
				if code == "" {
					code = config.CodeInvalidConfig
				}
				return writeCLIError(ctx.stderr, code, err.Error(), configErrorHint(code))
			}
			if _, err := fmt.Fprintln(ctx.stdout, "Default profile: none"); err != nil {
				return 1
			}
			return 0
		}
		if _, err := fmt.Fprintf(ctx.stdout, "Default profile: %s\n", name); err != nil {
			return 1
		}
		return 0
	}
	if len(args) != 1 {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig,
			`command "config use" accepts one profile name`,
			`use "wgshift config use <name>"`)
	}
	name := args[0]
	if !config.ValidProfileName(name) {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig,
			fmt.Sprintf("invalid profile name %q", name),
			`use a lowercase profile name (letters, digits, "-", "_"; max 32 chars)`)
	}
	dir := config.ProfileDataDir(ctx.baseDir, name)
	status, err := config.ProfileStatus(dir)
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if status != "pending" {
		if _, err := config.Load(config.ConfigPath(dir)); err != nil {
			return renderCommandError(ctx.stderr, err, "")
		}
	}
	if err := config.SaveSelectedProfile(ctx.baseDir, name); err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if _, err := fmt.Fprintf(ctx.stdout, "Default profile: %s\n", name); err != nil {
		return 1
	}
	return 0
}

func runConfigProfiles(args []string, ctx commandContext) int {
	hint := "see wgshift config profiles --help"
	if len(args) == 3 && args[0] == "rename" {
		if !config.ValidProfileName(args[1]) || !config.ValidProfileName(args[2]) {
			return writeCLIError(ctx.stderr, config.CodeInvalidConfig, "invalid profile name", hint)
		}
		if code := checkProfileService(ctx, args[1]); code != 0 {
			return code
		}
		if code := checkProfileService(ctx, args[2]); code != 0 {
			return code
		}
		if err := config.RenameProfile(ctx.baseDir, args[1], args[2]); err != nil {
			return renderCommandError(ctx.stderr, err, hint)
		}
		fmt.Fprintf(ctx.stdout, "Renamed profile %s to %s.\n", args[1], args[2])
		return 0
	}
	if len(args) == 3 && args[0] == "clone" {
		if err := config.CloneProfile(ctx.baseDir, args[1], args[2], ctx.now()); err != nil {
			return renderCommandError(ctx.stderr, err, hint)
		}
		fmt.Fprintf(ctx.stdout, "Cloned profile %s to %s. Selection unchanged.\n", args[1], args[2])
		fmt.Fprintln(ctx.stdout, "Keep the source and clone offline when using the other profile.")
		return 0
	}
	if len(args) == 2 && (args[0] == "add" || args[0] == "remove") {
		name := args[1]
		if !config.ValidProfileName(name) {
			return writeCLIError(ctx.stderr, config.CodeInvalidConfig, "invalid profile name", hint)
		}
		if args[0] == "add" {
			if err := config.AddProfile(ctx.baseDir, name); err != nil {
				return renderCommandError(ctx.stderr, err, hint)
			}
			fmt.Fprintln(ctx.stdout, "Created and selected profile:", name)
			fmt.Fprintln(ctx.stdout, "Next: config set --prefix <prefix> --loopback-prefix 64 --wg-config <file>")
			return 0
		}
		if code := checkProfileService(ctx, name); code != 0 {
			return code
		}
		if err := config.RemoveProfile(ctx.baseDir, name); err != nil {
			if errorCode(err) == state.CodeRunActive {
				hint = "stop the profile before removing it"
			}
			return renderCommandError(ctx.stderr, err, hint)
		}
		fmt.Fprintln(ctx.stdout, "Removed profile:", name)
		return 0
	}
	if len(args) > 0 && (len(args) != 1 || args[0] != "list") {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, "expected add, remove, clone, rename or list", hint)
	}
	names, selected, err := config.ListProfiles(ctx.baseDir)
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	columns := []TableColumn{{Header: "PROFILE"}, {Header: "DEFAULT"}, {Header: "CONFIG"}}
	rows := make([][]string, 0, len(names))
	for _, name := range names {
		mark := "no"
		if name == selected {
			mark = "yes"
		}
		status, err := config.ProfileStatus(config.ProfileDataDir(ctx.baseDir, name))
		if err != nil {
			return renderCommandError(ctx.stderr, err, hint)
		}
		rows = append(rows, []string{name, mark, status})
	}
	if err := WriteTable(ctx.stdout, columns, rows, 0); err != nil {
		return 1
	}
	return 0
}

func writeProfileLine(w io.Writer, profile string) error {
	_, err := fmt.Fprintf(w, "Profile: %s\n", profile)
	return err
}

func writeConfigSummary(w io.Writer, profile, configPath string, cfg config.Config) error {
	if _, err := fmt.Fprintf(w, "Profile: %s\nConfig: %s\n\n", profile, configPath); err != nil {
		return err
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return err
	}
	wgStatus := "not imported"
	if cfg.WireGuardConfig != "" {
		wgStatus = "imported"
	}
	rows := []SummaryRow{
		{Label: "prefix", Value: cfg.Prefix},
		{Label: "loopback prefix", Value: fmt.Sprintf("/%d", cfg.LoopbackPrefixLen)},
		{Label: "pool size", Value: fmt.Sprintf("%d subnets", p.Size())},
		{Label: "interface", Value: cfg.Interface},
		{Label: "WireGuard", Value: wgStatus},
		{Label: "interval", Value: formatInterval(cfg.IntervalSeconds)},
		{Label: "token rotate", Value: strconv.FormatBool(cfg.AutoRotateTokens)},
		{Label: "token threshold", Value: formatTokenThreshold(cfg.TokenThresholdMillions)},
		{Label: "routes", Value: strconv.Itoa(len(cfg.Routes))},
		{Label: "blocked hosts", Value: strconv.Itoa(len(cfg.BlockedHosts))},
	}
	if len(cfg.HostMaps) > 0 {
		rows = append(rows, SummaryRow{Label: "host mappings", Value: strconv.Itoa(len(cfg.HostMaps))})
	}
	return WriteSummary(w, rows)
}

func formatInterval(seconds int) string {
	return (time.Duration(seconds) * time.Second).String()
}

func formatTokenThreshold(millions int) string {
	return fmt.Sprintf("%dm", millions)
}

func runRouteAdd(args []string, ctx commandContext) int {
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	fs := flag.NewFlagSet("config route add", flag.ContinueOnError)
	var dst, via string
	var metric int
	fs.StringVar(&dst, "dst", "", "")
	fs.StringVar(&via, "via", "", "")
	fs.IntVar(&metric, "metric", 0, "")
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute, err.Error(),
			configErrorHint(config.CodeInvalidRoute))
	}
	seen := visited(fs)
	if !seen["dst"] {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute,
			"flag --dst is required", configErrorHint(config.CodeInvalidRoute))
	}
	if seen["metric"] && (metric < 1 || metric > 9999) {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute,
			fmt.Sprintf("route metric must be 1..9999: %d", metric),
			configErrorHint(config.CodeInvalidRoute))
	}
	dsts, err := splitCommaList(dst)
	if err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute, err.Error(),
			configErrorHint(config.CodeInvalidRoute))
	}
	routes := make([]config.RouteConfig, len(dsts))
	for i, d := range dsts {
		routes[i] = config.RouteConfig{Dst: d, Via: via, Metric: metric}
	}
	cfg, err := config.AddRoutes(ctx.configPath(), routes, ctx.now())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if err := writeProfileLine(ctx.stdout, ctx.profile); err != nil {
		return 1
	}
	heading := "Routes added:"
	if len(routes) == 1 {
		heading = "Route added:"
	}
	if _, err := fmt.Fprintln(ctx.stdout, heading); err != nil {
		return 1
	}
	for i, route := range routes {
		if i > 0 {
			if _, err := fmt.Fprintln(ctx.stdout); err != nil {
				return 1
			}
		}
		if err := WriteSummary(ctx.stdout, routeSummaryRows(route, cfg.Interface)); err != nil {
			return 1
		}
	}
	return 0
}

func splitCommaList(value string) ([]string, error) {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			return nil, fmt.Errorf("empty entry in comma-separated list: %q", value)
		}
		items = append(items, item)
	}
	return items, nil
}

func routeSummaryRows(r config.RouteConfig, iface string) []SummaryRow {
	metric := ""
	if r.Metric > 0 {
		metric = strconv.Itoa(r.Metric)
	}
	return []SummaryRow{
		{Label: "dst", Value: r.Dst},
		{Label: "dev", Value: iface},
		{Label: "via", Value: r.Via},
		{Label: "metric", Value: metric},
	}
}

func runRouteRemove(args []string, ctx commandContext) int {
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	fs := flag.NewFlagSet("config route remove", flag.ContinueOnError)
	var dst string
	fs.StringVar(&dst, "dst", "", "")
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute, err.Error(),
			`example: wgshift config route remove --dst ::/0`)
	}
	seen := visited(fs)
	if !seen["dst"] {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute,
			"flag --dst is required",
			`example: wgshift config route remove --dst ::/0`)
	}
	cfg, err := config.RemoveRoute(ctx.configPath(), dst, ctx.now())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if err := writeProfileLine(ctx.stdout, ctx.profile); err != nil {
		return 1
	}
	_, err = fmt.Fprintf(ctx.stdout, "Route removed: %s dev %s\n", dst, cfg.Interface)
	if err != nil {
		return 1
	}
	return 0
}

func runRouteList(args []string, ctx commandContext) int {
	if code := requireProfile(ctx); code != 0 {
		return code
	}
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
		rows = append(rows, []string{r.Dst, cfg.Interface, r.Via, metric, "config"})
	}
	if err := writeProfileLine(ctx.stdout, ctx.profile); err != nil {
		return 1
	}
	if _, err := fmt.Fprintln(ctx.stdout); err != nil {
		return 1
	}
	if err := WriteTable(ctx.stdout, columns, rows, 0); err != nil {
		return 1
	}
	return 0
}

func runBlockAdd(args []string, ctx commandContext) int {
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	fs := flag.NewFlagSet("config block add", flag.ContinueOnError)
	var host string
	fs.StringVar(&host, "host", "", "")
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidHost, err.Error(),
			configErrorHint(config.CodeInvalidHost))
	}
	if !visited(fs)["host"] {
		return writeCLIError(ctx.stderr, config.CodeInvalidHost,
			"flag --host is required", configErrorHint(config.CodeInvalidHost))
	}
	hosts, err := splitCommaList(host)
	if err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidHost, err.Error(),
			configErrorHint(config.CodeInvalidHost))
	}
	if _, err := config.AddBlockedHosts(ctx.configPath(), hosts, ctx.now()); err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if err := writeProfileLine(ctx.stdout, ctx.profile); err != nil {
		return 1
	}
	if len(hosts) == 1 {
		_, err = fmt.Fprintf(ctx.stdout, "Host blocked: %s\n", hosts[0])
	} else {
		_, err = fmt.Fprintf(ctx.stdout, "Hosts blocked: %s\n", strings.Join(hosts, ", "))
	}
	if err != nil {
		return 1
	}
	return 0
}

func runBlockRemove(args []string, ctx commandContext) int {
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	fs := flag.NewFlagSet("config block remove", flag.ContinueOnError)
	var host string
	fs.StringVar(&host, "host", "", "")
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidHost, err.Error(),
			`example: wgshift config block remove --host fb.com`)
	}
	if !visited(fs)["host"] {
		return writeCLIError(ctx.stderr, config.CodeInvalidHost,
			"flag --host is required",
			`example: wgshift config block remove --host fb.com`)
	}
	if _, err := config.RemoveBlockedHost(ctx.configPath(), host, ctx.now()); err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if err := writeProfileLine(ctx.stdout, ctx.profile); err != nil {
		return 1
	}
	if _, err := fmt.Fprintf(ctx.stdout, "Host unblocked: %s\n", host); err != nil {
		return 1
	}
	return 0
}

func runBlockList(args []string, ctx commandContext) int {
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	fs := flag.NewFlagSet("config block list", flag.ContinueOnError)
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidHost, err.Error(),
			`command "config block list" accepts no arguments`)
	}
	cfg, err := config.Load(ctx.configPath())
	if err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	columns := []TableColumn{{Header: "HOST"}}
	rows := make([][]string, 0, len(cfg.BlockedHosts))
	for _, host := range cfg.BlockedHosts {
		rows = append(rows, []string{host})
	}
	if err := writeProfileLine(ctx.stdout, ctx.profile); err != nil {
		return 1
	}
	if _, err := fmt.Fprintln(ctx.stdout); err != nil {
		return 1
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
	case config.CodeInvalidConfig, config.CodeInvalidRoute, config.CodeInvalidHost,
		config.CodeProfileRequired, "unknown_command", "confirmation_required":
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
	case config.CodeProfileRequired:
		return `run "wgshift config set --profile <name> ..." or "wgshift config use <name>"`
	case config.CodeConfigMissing:
		return `run "wgshift config set --profile <name> --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --wg-config wg0.conf"`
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
		return `example: wgshift config route add --dst ::/0 --via fe80::1 --metric 100`
	case config.CodeInvalidHost:
		return `example: wgshift config block add --host fb.com`
	case config.CodeHostExists:
		return `check blocked hosts with "wgshift config block list"`
	case config.CodeHostNotFound:
		return `check blocked hosts with "wgshift config block list"`
	case config.CodeHostLimit:
		return `remove unused hosts with "wgshift config block remove"`
	case "host_block_failed":
		return `check DNS servers, loopback port 53 and OS resolver permissions`
	case config.CodeInvalidConfig:
		return `see "wgshift config set --help" for profile options and examples`
	case "state_mismatch":
		return `run "wgshift reset" to align pool state with config`
	case "invalid_state":
		return `check the state/session files in the data directory, then run "wgshift reset" if needed`
	case "run_active":
		return `stop the session with "wgshift stop" then retry this command`
	case "not_running":
		return `run "wgshift start" first`
	case "shutting_down":
		return `wait for the session to finish stopping then try again`
	case "rotate_in_progress":
		return `wait for the previous rotate request to finish then try again`
	case "pool_exhausted":
		return `stop the session with "wgshift stop" then run "wgshift reset"`
	case "confirmation_required":
		return `run "wgshift reset --yes" to continue without a prompt`
	case "interface_missing":
		return `check WireGuard and reimport with "wgshift config set --wg-config <file.conf>"`
	case "route_add_failed":
		return `check for an existing route in the OS routing table then try again`
	case "route_remove_failed":
		return `check the existing ::/0 route on the configured interface then try again`
	case "addr_add_failed":
		return `check the loopback address in the OS then try again`
	case "cleanup_failed":
		return `check the tunnel and remaining addresses/routes/hosts entries in the OS then rerun this command`
	case "timeout":
		return `check the session status and log then try again`
	case "start_failed":
		return `check kernel or driver support, tunnel conflicts and data directory permissions`
	default:
		return ""
	}
}

func checkProfileService(ctx commandContext, name string) int {
	if profileUsesDefaultDir(ctx.baseDir) {
		enabled, err := profileAutostartExists(name)
		if err != nil {
			return renderReadError(ctx.stderr, err, "autostart")
		}
		if enabled {
			return writeCLIError(ctx.stderr, config.CodeInvalidConfig, "profile has an autostart service", "select the profile and run wgshift autostart disable first")
		}
	}

	return 0
}
