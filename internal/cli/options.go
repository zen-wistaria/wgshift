package cli

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"wgshift/internal/config"
	"wgshift/internal/state"
)

// FR-026: collect only supplied options so config.Set can apply them to the
// locked profile alongside the other changes, then validate and save once.
func bindFeatureFlags(fs *flag.FlagSet, in *config.SetInput) {
	type features = config.Features
	add := func(edit func(*features)) { in.FeatureEdits = append(in.FeatureEdits, edit) }
	for name, field := range map[string]func(*features) *bool{
		"cache":          func(f *features) *bool { return &f.Cache },
		"recycle":        func(f *features) *bool { return &f.Recycle },
		"reconnect":      func(f *features) *bool { return &f.Reconnect },
		"rotate-failure": func(f *features) *bool { return &f.RotateFailure },
	} {
		fs.BoolFunc(name, "", func(s string) error {
			v, err := strconv.ParseBool(s)
			if err == nil {
				add(func(f *features) { *field(f) = v })
			}
			return err
		})
	}
	for name, field := range map[string]func(*features) *string{
		"schedule":       func(f *features) *string { return &f.Schedule },
		"reset-schedule": func(f *features) *string { return &f.ResetSchedule },
		"recycle-after":  func(f *features) *string { return &f.RecycleAfter },
		"probe":          func(f *features) *string { return &f.Probe },
		"doh":            func(f *features) *string { return &f.DoH },
	} {
		fs.Func(name, "", func(s string) error { add(func(f *features) { *field(f) = s }); return nil })
	}
	fs.Func("health", "", func(s string) error {
		seconds, err := strconv.Atoi(s)
		if err == nil {
			add(func(f *features) { f.Health = seconds })
		}
		return err
	})
	for _, name := range []string{"domains", "protect", "blacklist"} {
		fs.Func(name, "", func(s string) error {
			var items []string
			if s != "" {
				var err error
				items, err = splitCommaList(s)
				if err != nil {
					return err
				}
			}
			add(func(f *features) { list, _ := featureList(f, name); *list = items })
			return nil
		})
	}
}

func featureList(f *config.Features, name string) (*[]string, string) {
	switch name {
	case "domain", "domains":
		return &f.Domains, "host"
	case "protect":
		return &f.Protect, "dst"
	case "blacklist":
		return &f.Blacklist, "ip"
	}
	return nil, ""
}

func runProfileEdit(args []string, c commandContext) int {
	if !c.opts.isAdmin() {
		return permissionDenied(c.stderr)
	}
	if code := requireProfile(c); code != 0 {
		return code
	}
	name := args[0]
	bad := func(msg string) int {
		return writeCLIError(c.stderr, config.CodeInvalidConfig, msg, "see wgshift config "+name+" --help")
	}
	if len(args) < 2 {
		return bad("expected an option name or list action")
	}
	action := args[1]
	readOnly := name != "unset" && action == "list"
	if !readOnly {
		lock := state.NewLock(state.LockPath(c.dataDir))
		if err := lock.Acquire(); err != nil {
			return renderCommandError(c.stderr, err, "stop the session before editing this profile")
		}
		defer lock.Release()
	}
	cfg, err := config.Load(c.configPath())
	if err != nil {
		return renderCommandError(c.stderr, err, "")
	}
	list, key := featureList(&cfg.Features, name)
	label := map[string]string{"domain": "Route domains", "protect": "Protected prefixes", "blacklist": "Blacklist"}[name]
	switch {
	case name == "unset":
		for _, option := range args[1:] {
			if !unsetOption(&cfg, strings.TrimPrefix(option, "--")) {
				return bad(fmt.Sprintf("cannot unset %q", option))
			}
		}
	case action == "clear":
		if len(args) != 2 {
			return bad("clear takes no arguments")
		}
		switch name {
		case "route":
			cfg.Routes = nil
		case "block":
			cfg.BlockedHosts = nil
		case "map":
			cfg.HostMaps = nil
		default:
			*list = nil
		}
	case readOnly:
		if len(args) != 2 {
			return bad("list takes no arguments")
		}
		fmt.Fprintf(c.stdout, "Profile: %s\n%s: %d\n", c.profile, label, len(*list))
		for _, entry := range *list {
			fmt.Fprintln(c.stdout, entry)
		}
		return 0
	case action == "add" || action == "remove":
		fs := flag.NewFlagSet(name, flag.ContinueOnError)
		raw := fs.String(key, "", "")
		if err := parseFlags(fs, args[2:]); err != nil {
			return bad(err.Error())
		}
		if *raw == "" {
			return bad("--" + key + " is required")
		}
		items, err := splitCommaList(*raw)
		if err != nil {
			return bad(err.Error())
		}
		for _, item := range items {
			i := slices.Index(*list, item)
			if action == "add" {
				if i >= 0 {
					return bad(fmt.Sprintf("entry %q already exists", item))
				}
				*list = append(*list, item)
			} else {
				if i < 0 {
					return bad(fmt.Sprintf("entry %q not found", item))
				}
				*list = slices.Delete(*list, i, i+1)
			}
		}
	default:
		return bad("expected add, remove, list or clear")
	}
	cfg.UpdatedAt = state.FormatTime(c.now())
	if err := config.Save(c.configPath(), cfg); err != nil {
		return renderCommandError(c.stderr, err, "see wgshift config "+name+" --help")
	}
	fmt.Fprintln(c.stdout, "Saved profile:", c.profile)
	if list != nil {
		fmt.Fprintf(c.stdout, "%s: %d\n", label, len(*list))
	}
	return 0
}

func unsetOption(cfg *config.Config, name string) bool {
	f := &cfg.Features
	switch name {
	case "domains", "protect", "blacklist":
		list, _ := featureList(f, name)
		*list = nil
	case "interval":
		cfg.IntervalSeconds = 0
	case "token-threshold":
		cfg.TokenThresholdMillions = 0
		cfg.AutoRotateTokens = false
	case "auto-rotate-tokens":
		cfg.AutoRotateTokens = false
	case "recycle":
		f.Recycle = false
	case "recycle-after":
		f.RecycleAfter = ""
	case "schedule":
		f.Schedule = ""
	case "reset-schedule":
		f.ResetSchedule = ""
	case "health":
		f.Health = 0
		f.Reconnect = false
		f.RotateFailure = false
	case "probe":
		f.Probe = ""
		f.RotateFailure = false
	case "reconnect":
		f.Reconnect = false
	case "rotate-failure":
		f.RotateFailure = false
	case "cache":
		f.Cache = false
	case "doh":
		f.DoH = ""
	default:
		return false
	}
	return true
}

func writeOptions(w io.Writer, f config.Features) error {
	value := func(s string) string {
		if s == "" {
			return "off"
		}
		return s
	}
	count := func(n int, cmd string) string { return fmt.Sprintf("%d  (wgshift config %s list)", n, cmd) }
	if _, err := fmt.Fprintln(w, "\nAutomation and DNS"); err != nil {
		return err
	}
	return WriteSummary(w, []SummaryRow{
		{"rotate local", value(f.Schedule)},
		{"reset local", value(f.ResetSchedule)},
		{"recycle", strconv.FormatBool(f.Recycle)},
		{"recycle delay", value(f.RecycleAfter)},
		{"health", formatInterval(f.Health)},
		{"reconnect", strconv.FormatBool(f.Reconnect)},
		{"rotate failure", strconv.FormatBool(f.RotateFailure)},
		{"public IP probe", strconv.FormatBool(f.Probe != "")},
		{"DNS cache", strconv.FormatBool(f.Cache)},
		{"DoH", strconv.FormatBool(f.DoH != "")},
		{"route domains", count(len(f.Domains), "domain")},
		{"protected IPv6", count(len(f.Protect), "protect")},
		{"blacklist", count(len(f.Blacklist), "blacklist")},
	})
}
