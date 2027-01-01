package cli

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// API-10, FR-014: exercise the same public paths as non-admin users on
// Windows. A corrupt profile makes accidental access visible on any OS.
func TestHelpTopics_API10_FR014(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "profile.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		args = append([]string{"--data-dir", dir}, args...)
		if commandNeedsElevation(args) {
			t.Fatalf("help requests elevation: %v", args)
		}
		r := invokeWithOpts(args, runOptions{isAdmin: func() bool { return false }})
		if r.code != 0 || r.stderr != "" || !strings.Contains(r.stdout, "Usage:") {
			t.Fatalf("%v: %+v", args, r)
		}
		for _, line := range strings.Split(r.stdout, "\n") {
			if len(line) > 80 || strings.TrimRight(line, " ") != line || strings.IndexFunc(line, func(c rune) bool { return c < 32 || c > 126 }) >= 0 {
				t.Errorf("%v: invalid line %q", args, line)
			}
		}
		return r.stdout
	}
	root := run("help")
	if strings.Count(root, "\n") > 36 || strings.Contains(root, "API-") || !strings.Contains(root, "help all") {
		t.Fatalf("expected compact command index:\n%s", root)
	}
	for _, args := range [][]string{nil, {"-h"}, {"--help"}} {
		if run(args...) != root {
			t.Fatal(args)
		}
	}
	all := run("help", "all")
	for _, topic := range []string{
		"config", "config unset", "config route clear", "config map clear", "config block clear",
		"config domain", "config domain add", "config domain remove", "config domain list", "config domain clear",
		"config protect", "config protect add", "config protect remove", "config protect list", "config protect clear",
		"config blacklist", "config blacklist add", "config blacklist remove", "config blacklist list", "config blacklist clear",
		"config set", "config show", "config diff", "config profiles", "config profiles add", "config profiles rename", "config profiles clone", "config profiles remove", "config profiles list", "config use",
		"config block", "config block add", "config block remove", "config block list",
		"config map", "config map add", "config map remove", "config map list",
		"config route", "config route add", "config route remove", "config route list",
		"start", "stop", "rotate", "reset", "status", "doctor", "dns", "dns lookup", "route", "route list", "route check", "watch", "history",
		"pool", "pool status",
		"backup", "restore", "autostart", "autostart enable", "autostart disable", "shell", "tray", "update", "version", "about", "help",
	} {
		args := strings.Fields(topic)
		page := run(append([]string{"help"}, args...)...)
		if !strings.Contains(page, "wgshift "+topic) || !strings.Contains(all, page) {
			t.Errorf("missing page for %q", topic)
		}
		if len(args) == 1 && !strings.Contains(root, "  "+topic+" ") {
			t.Errorf("index missing %s", topic)
		}
		for _, suffix := range []string{"--help", "-h", "help"} {
			if got := run(append(args, suffix)...); got != page {
				t.Errorf("inconsistent %s %s", topic, suffix)
			}
		}
	}
	if run("reset", "--yes", "--help") != run("help", "reset") {
		t.Fatal("reset help ignored")
	}
	options := run("config", "set", "--help")
	for _, snippet := range []string{"config domain remove --host", "config domain clear", "config unset"} {
		if !strings.Contains(options, snippet) {
			t.Errorf("config set help missing %q", snippet)
		}
	}
	for _, flag := range strings.Fields("--domains --protect --blacklist --recycle --schedule --reset-schedule --health --cache --probe --doh --reconnect --recycle-after --rotate-failure") {
		if !strings.Contains(run("config", "set", "--help"), flag) {
			t.Errorf("config set missing %s", flag)
		}
	}
	for _, flag := range strings.Fields("--domains --protect --cache --doh --health --probe --rotate-failure --reconnect --schedule --recycle --recycle-after TTL *.example.com") {
		if !strings.Contains(options, flag) {
			t.Errorf("config set missing %s", flag)
		}
	}
}

func TestHelpUnknown_API10(t *testing.T) {
	for _, s := range []string{"help missing", "help config routes", "pool blacklist bad --help", "settings --help", "pool blacklist --help"} {
		r := invokeWithOpts(strings.Fields(s), runOptions{isAdmin: func() bool { return false }})
		if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "error[unknown_command]") {
			t.Fatalf("%s: %+v", s, r)
		}
	}
	if !commandNeedsElevation([]string{"restore", "profile.json", "--as", "help"}) {
		t.Fatal("profile value treated as help")
	}
}

func TestHelpStyle_API10(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"help", "all"}, {"config", "set", "--help"}} {
		plain := invokeWithOpts(args, runOptions{})
		tty := invokeWithOpts(args, runOptions{stdoutStyle: func(io.Writer) Style { return Style{tty: true, color: true} }})
		if !strings.Contains(tty.stdout, "\x1b[") || regexp.MustCompile("\x1b\\[[0-9]+m").ReplaceAllString(tty.stdout, "") != plain.stdout {
			t.Errorf("%v: color changed help content or headings were not highlighted", args)
		}
	}
}

func TestRemovedCommands_FR026(t *testing.T) {
	dir := t.TempDir()
	for _, line := range []string{"settings", "settings --cache", "pool blacklist add --ip 2001:db8::1", "pool blacklist list"} {
		args := strings.Fields(line)
		if commandNeedsElevation(args) {
			t.Errorf("obsolete command requested elevation: %v", args)
		}
		r := invokeWithOpts(append([]string{"--data-dir", dir}, args...), runOptions{})
		if r.code != 2 || !strings.Contains(r.stderr, "unknown_command") {
			t.Errorf("%s: %+v", line, r)
		}
	}
	help := invokeWithOpts([]string{"help", "all"}, runOptions{}).stdout
	if strings.Contains(help, "wgshift settings") || strings.Contains(help, "pool blacklist") {
		t.Fatal("obsolete help")
	}
}
