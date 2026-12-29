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

	"wg-out-change/internal/config"
	"wg-out-change/internal/state"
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
		return writeCLIError(ctx.stderr, "unknown_command", "subperintah config wajib diisi",
			`jalankan "wg-out-change help" untuk daftar perintah`)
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
			fmt.Sprintf("subperintah config tidak dikenal %q", args[0]),
			`jalankan "wg-out-change help" untuk daftar perintah`)
	}
}

func runConfigRoute(args []string, ctx commandContext) int {
	if len(args) == 0 {
		return writeCLIError(ctx.stderr, "unknown_command", "subperintah config route wajib diisi",
			`gunakan "wg-out-change config route add|remove|list"`)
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
			fmt.Sprintf("subperintah route tidak dikenal %q", args[0]),
			`gunakan "wg-out-change config route add|remove|list"`)
	}
}

func parseFlags(fs *flag.FlagSet, args []string) error {
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("argumen tidak dikenal: %s", strings.Join(fs.Args(), " "))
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
	var poolPrefix, loopbackPrefix int
	fs.StringVar(&prefix, "prefix", "", "")
	fs.IntVar(&poolPrefix, "pool-prefix", 0, "")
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
	if seen["pool-prefix"] {
		in.PoolPrefixLen = &poolPrefix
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
	if _, err := fmt.Fprintln(ctx.stdout, "Menyimpan config..."); err != nil {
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
		return 0, fmt.Errorf("interval tidak valid: %q", s)
	}
	if d < 0 {
		return 0, fmt.Errorf("interval tidak boleh negatif: %s", s)
	}
	if d > 0 && (d < time.Second || d%time.Second != 0) {
		return 0, fmt.Errorf("interval harus 0 atau minimal 1 detik (bilangan bulat): %s", s)
	}
	return int(d / time.Second), nil
}

func runConfigShow(args []string, ctx commandContext) int {
	fs := flag.NewFlagSet("config show", flag.ContinueOnError)
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(),
			`perintah "config show" tidak menerima argumen`)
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
	rows := []SummaryRow{
		{Label: "prefix", Value: cfg.Prefix},
		{Label: "pool prefix", Value: fmt.Sprintf("/%d", cfg.PoolPrefixLen)},
		{Label: "loopback prefix", Value: fmt.Sprintf("/%d", cfg.LoopbackPrefixLen)},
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
			"flag --dst dan --dev wajib diisi", configErrorHint(config.CodeInvalidRoute))
	}
	if seen["metric"] && (metric < 1 || metric > 9999) {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute,
			fmt.Sprintf("metric route harus 1..9999: %d", metric),
			configErrorHint(config.CodeInvalidRoute))
	}
	route := config.RouteConfig{Dst: dst, Dev: dev, Via: via, Metric: metric}
	if _, err := config.AddRoute(ctx.configPath(), route, ctx.now()); err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	if _, err := fmt.Fprintln(ctx.stdout, "Route ditambahkan:"); err != nil {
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
			`contoh: wg-out-change config route remove --dst ::/0 --dev wg0`)
	}
	seen := visited(fs)
	if !seen["dst"] || !seen["dev"] {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute,
			"flag --dst dan --dev wajib diisi",
			`contoh: wg-out-change config route remove --dst ::/0 --dev wg0`)
	}
	if _, err := config.RemoveRoute(ctx.configPath(), dst, dev, ctx.now()); err != nil {
		return renderCommandError(ctx.stderr, err, "")
	}
	_, err := fmt.Fprintf(ctx.stdout, "Route dihapus: %s dev %s\n", dst, dev)
	if err != nil {
		return 1
	}
	return 0
}

func runRouteList(args []string, ctx commandContext) int {
	fs := flag.NewFlagSet("config route list", flag.ContinueOnError)
	if err := parseFlags(fs, args); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidRoute, err.Error(),
			`perintah "config route list" tidak menerima argumen`)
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
		"perintah ini membutuhkan hak administrator/root",
		`jalankan perintah sebagai administrator/root (sudo di Linux atau terminal Administrator di Windows)`)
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
		return `jalankan "wg-out-change config set --prefix 2001:db8:abcd:1200::/56 --pool-prefix 60 --loopback-prefix 64 --interface wg0 --interval 10m"`
	case config.CodePoolInUse:
		return `jalankan "wg-out-change reset" lebih dulu untuk mengosongkan tanda pool`
	case config.CodeRouteExists:
		return `periksa daftar route dengan "wg-out-change config route list"`
	case config.CodeRouteNotFound:
		return `periksa daftar route dengan "wg-out-change config route list"`
	case config.CodeRouteLimit:
		return `hapus route yang tidak dipakai dengan "wg-out-change config route remove"`
	case config.CodePermissionDenied:
		return `jalankan perintah sebagai administrator/root`
	case config.CodeInvalidRoute:
		return `contoh: wg-out-change config route add --dst ::/0 --dev wg0 --via fe80::1 --metric 100`
	case config.CodeInvalidConfig:
		return `contoh: wg-out-change config set --prefix 2001:db8:abcd:1200::/56 --pool-prefix 60 --loopback-prefix 64 --interface wg0 --interval 10m`
	case "state_mismatch":
		return `jalankan "wg-out-change reset" untuk menyelaraskan state pool dengan config`
	case "invalid_state":
		return `periksa file state/session di direktori data, lalu jalankan "wg-out-change reset" bila perlu`
	case "run_active":
		return `hentikan sesi run (Ctrl+C atau SIGTERM) lalu jalankan ulang perintah ini`
	case "not_running":
		return `jalankan "wg-out-change run" lebih dulu`
	case "shutting_down":
		return `tunggu sesi run selesai berhenti lalu coba lagi`
	case "rotate_in_progress":
		return `tunggu permintaan rotate sebelumnya selesai lalu coba lagi`
	case "pool_exhausted":
		return `hentikan run lalu jalankan "wg-out-change reset"`
	case "confirmation_required":
		return `jalankan "wg-out-change reset --yes" untuk melanjutkan tanpa prompt`
	case "interface_missing":
		return `periksa nama interface dengan "wg-out-change config set --interface <nama>"`
	case "route_add_failed":
		return `periksa route yang sudah ada di tabel route OS lalu coba lagi`
	case "addr_add_failed":
		return `periksa alamat loopback di OS lalu coba lagi`
	case "cleanup_failed":
		return `periksa alamat/route yang tersisa di OS lalu jalankan ulang perintah ini`
	case "timeout":
		return `periksa sesi run lalu coba lagi`
	default:
		return ""
	}
}
