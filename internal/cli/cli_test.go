package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDispatchVersionAndHelp(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "version",
			args:       []string{"version"},
			wantCode:   0,
			wantStdout: "wgshift " + Version,
		},
		{
			name:       "about",
			args:       []string{"about"},
			wantCode:   0,
			wantStdout: "license",
		},
		{
			name:       "help",
			args:       []string{"help"},
			wantCode:   0,
			wantStdout: "Usage:",
		},
		{
			name:       "unknown command",
			args:       []string{"bogus"},
			wantCode:   2,
			wantStderr: "error[unknown_command]: unknown command \"bogus\"",
		},
		{
			name:       "no command",
			args:       nil,
			wantCode:   0,
			wantStdout: "Usage:",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Run(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Fatalf("exit code = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want substring %q", stdout.String(), tt.wantStdout)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want substring %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

// API-15: about reports build metadata overridable via ldflags.
func TestAbout_ShowsVersionAuthorLicense(t *testing.T) {
	origVersion, origAuthor := Version, Author
	defer func() { Version, Author = origVersion, origAuthor }()
	Version = "1.2.3"
	Author = "Test Author"
	var stdout, stderr bytes.Buffer
	code := runWith([]string{"about"}, &stdout, &stderr, runOptions{
		isAdmin: func() bool { return false },
	})
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"wgshift", "version", "1.2.3", "author", "Test Author",
		"license", "MIT", "description", "IPv6 prefix rotation",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("about missing %q:\n%s", want, out)
		}
	}
	if strings.ContainsRune(out, '\x1b') {
		t.Errorf("about contains ANSI escape: %q", out)
	}
}

func TestHelp_ConfigSetOptionsDetailed(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"help", "all"}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"--prefix <ipv6/prefix>",
		"IPv6 block routed to this host",
		"--wg-config <file.conf>",
		"--interval <duration>",
		"Time-based rotation interval",
		"Default",
		"--auto-rotate-tokens[=bool]",
		"Examples:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("help missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Exit codes:") {
		t.Errorf("help still contains exit codes section")
	}
	for _, line := range strings.Split(out, "\n") {
		if len(line) > 100 {
			t.Errorf("help line exceeds 100 columns (%d): %q", len(line), line)
		}
	}
}

func TestHelp_RouteBlockOptionsDetailed(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"help", "all"}, &stdout, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"wgshift config route",
		"config route add --dst <ipv6/prefix[,...]>", "--via <ipv6>", "--metric <1..9999>",
		"config route remove --dst <ipv6/prefix>",
		"config route list",
		"--dst is required",
		"--via is optional",
		"omit it to route",
		"wgshift config block",
		"config block add --host <domain[,...]>",
		"config block remove --host <domain>",
		"config block list",
		"local DNS proxy",
		"config map add",
		"Examples:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("help missing %q:\n%s", want, out)
		}
	}
}

func TestSubcommandHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"config help", []string{"config", "help"}, []string{"wgshift config", "set [flags]", "route", "block"}},
		{"config -h", []string{"config", "-h"}, []string{"wgshift config", "Subcommands:"}},
		{"config set help", []string{"config", "set", "help"}, []string{"wgshift config set", "--prefix <ipv6/prefix>", "--interval <duration>", "Examples:"}},
		{"config set -h", []string{"config", "set", "-h"}, []string{"wgshift config set", "--profile <name>", "--auto-rotate-tokens[=bool]"}},
		{"config set --help", []string{"config", "set", "--help"}, []string{"wgshift config set", "--token-threshold <N>m"}},
		{"config show help", []string{"config", "show", "help"}, []string{"wgshift config show", "Show the saved profile."}},
		{"config profiles help", []string{"config", "profiles", "help"}, []string{"wgshift config profiles", "DEFAULT=yes"}},
		{"config route help", []string{"config", "route", "help"}, []string{"wgshift config route", "add --dst", "remove --dst", "list"}},
		{"config route -h", []string{"config", "route", "-h"}, []string{"wgshift config route", "Subcommands:"}},
		{"config route add -h", []string{"config", "route", "add", "-h"}, []string{"wgshift config route add", "--dst <ipv6/prefix[,...]>", "Comma-separated destination IPv6 prefixes", "--via <ipv6>", "--metric <1..9999>", "Optional next-hop IPv6 gateway address", "omit it to route directly via the WireGuard interface", "config route add --dst 2001:db8::/48"}},
		{"config route remove help", []string{"config", "route", "remove", "help"}, []string{"wgshift config route remove", "--dst <ipv6/prefix>"}},
		{"config route list -h", []string{"config", "route", "list", "-h"}, []string{"wgshift config route list", "List the persistent routes"}},
		{"config block help", []string{"config", "block", "help"}, []string{"wgshift config block", "add --host", "remove --host", "list"}},
		{"config block -h", []string{"config", "block", "-h"}, []string{"wgshift config block", "Subcommands:"}},
		{"config block add --help", []string{"config", "block", "add", "--help"}, []string{"wgshift config block add", "--host <domain[,...]>", "fb.com,abc.com"}},
		{"config block remove help", []string{"config", "block", "remove", "help"}, []string{"wgshift config block remove", "--host <domain>"}},
		{"config block list -h", []string{"config", "block", "list", "-h"}, []string{"wgshift config block list", "List the blocked hosts"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := runWith(tt.args, &stdout, &stderr, runOptions{
				isAdmin: func() bool { return false },
			})
			if code != 0 {
				t.Fatalf("code = %d, want 0; stderr = %q", code, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr = %q, want empty", stderr.String())
			}
			out := stdout.String()
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("stdout missing %q:\n%s", want, out)
				}
			}
			for _, line := range strings.Split(out, "\n") {
				if len(line) > 100 {
					t.Errorf("help line exceeds 100 columns (%d): %q", len(line), line)
				}
			}
		})
	}
}

func TestPublicCommandsSkipPrivateProfile_FR014(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "profile.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"version"}, {"about"}, {"help"}, {"config", "set", "--help"}, {"config", "map", "--help"}} {
		var stdout, stderr bytes.Buffer
		if code := Run(append(args, "--data-dir", dir), &stdout, &stderr); code != 0 || stdout.Len() == 0 {
			t.Fatalf("%v: exit %d, stderr %s", args, code, &stderr)
		}
	}
}
