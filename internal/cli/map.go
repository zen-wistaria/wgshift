package cli

import (
	"flag"
	"fmt"

	"wgshift/internal/config"
)

// FR-019 / API-18: exact local DNS answers, independent of the A filter.
func runConfigMap(args []string, ctx commandContext) int {
	if wantsHelp(args) || len(args) > 0 && wantsHelp(args[1:]) {
		fmt.Fprint(ctx.stdout, mapHelpText)
		return 0
	}
	if len(args) == 0 || args[0] != "add" && args[0] != "remove" && args[0] != "list" {
		return writeCLIError(ctx.stderr, "unknown_command", "expected a map subcommand", "use wgshift config map add|remove|list")
	}
	if !ctx.opts.isAdmin() {
		return permissionDenied(ctx.stderr)
	}
	if code := requireProfile(ctx); code != 0 {
		return code
	}
	action := args[0]
	fs := flag.NewFlagSet("config map "+action, flag.ContinueOnError)
	var host, ip string
	if action != "list" {
		fs.StringVar(&host, "host", "", "")
		fs.StringVar(&ip, "ip", "", "")
	}
	const hint = "see wgshift config map --help"
	if err := parseFlags(fs, args[1:]); err != nil {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, err.Error(), hint)
	}
	if action == "list" {
		cfg, err := config.Load(ctx.configPath())
		if err != nil {
			return renderCommandError(ctx.stderr, err, hint)
		}
		rows := make([][]string, 0, len(cfg.HostMaps))
		for _, m := range cfg.HostMaps {
			rows = append(rows, []string{m.Host, m.IP})
		}
		if err := writeProfileLine(ctx.stdout, ctx.profile); err != nil {
			return 1
		}
		if _, err := fmt.Fprintln(ctx.stdout); err != nil {
			return 1
		}
		if err := WriteTable(ctx.stdout, []TableColumn{{Header: "HOST"}, {Header: "IP"}}, rows, 0); err != nil {
			return 1
		}
		return 0
	}
	if host == "" || action == "add" && ip == "" {
		return writeCLIError(ctx.stderr, config.CodeInvalidConfig, "--host is required and add also requires --ip", hint)
	}
	var err error
	message := "Mapping added"
	if action == "add" {
		err = config.AddHostMap(ctx.configPath(), host, ip, ctx.now())
	} else {
		message = "Mapping removed"
		var target *string
		if visited(fs)["ip"] {
			target = &ip
		}
		err = config.RemoveHostMap(ctx.configPath(), host, target, ctx.now())
	}
	if err != nil {
		return renderCommandError(ctx.stderr, err, hint)
	}
	if err := writeProfileLine(ctx.stdout, ctx.profile); err != nil {
		return 1
	}
	if ip != "" {
		host += " " + ip
	}
	if _, err := fmt.Fprintf(ctx.stdout, "%s: %s\n", message, host); err != nil {
		return 1
	}
	return 0
}
