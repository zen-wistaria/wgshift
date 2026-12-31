package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// FR-014: command classification decides which Windows commands need UAC.
func TestCommandNeedsElevation_FR014(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{[]string{"status"}, true},
		{[]string{"config", "show"}, true},
		{[]string{"config", "domain", "clear"}, true},
		{[]string{"config", "domain", "remove", "--host", "abc.com"}, true},
		{[]string{"config", "unset", "health"}, true},
		{[]string{"config", "protect", "list"}, true},
		{[]string{"config", "blacklist", "add", "--ip", "2001:db8::1"}, true},
		{[]string{"config", "profiles"}, true},
		{[]string{"config", "profiles", "help"}, false},
		{[]string{"start"}, true},
		{[]string{"stop"}, true},
		{[]string{"rotate"}, true},
		{[]string{"reset"}, true},
		{[]string{"--data-dir", "C:\\data", "status"}, true},
		{[]string{"config", "show", "--data-dir=C:\\data"}, true},
		{[]string{"--profile", "work", "start"}, true},
		{[]string{"config", "show", "--profile=work"}, true},
		{[]string{"--profile", "bad name", "status"}, false},
		{[]string{"--profile"}, false},
		{[]string{"config", "set", "help"}, false},
		{[]string{"config", "set", "-h"}, false},
		{[]string{"config", "route", "-h"}, false},
		{[]string{"config", "route", "add", "help"}, false},
		{[]string{"config", "block", "add", "--help"}, false},
		{[]string{"config", "help"}, false},
		{[]string{"config", "route"}, false},
		{[]string{"config", "route", "add"}, true},
		{[]string{"config", "block", "list"}, true},
		{[]string{"version"}, false},
		{[]string{"about"}, false},
		{[]string{"help"}, false},
		{[]string{"-h"}, false},
		{[]string{"bogus"}, false},
		{nil, false},
		{[]string{"--data-dir"}, false},
		{[]string{"--data-dir=", "status"}, false},
	}
	for _, tt := range tests {
		if got := commandNeedsElevation(tt.args); got != tt.want {
			t.Errorf("commandNeedsElevation(%q) = %v, want %v", tt.args, got, tt.want)
		}
	}
}

// FR-014: interactive command lines honor quotes and keep Windows backslashes.
func TestSplitCommandLine_FR014(t *testing.T) {
	tests := []struct {
		line string
		want []string
	}{
		{"status", []string{"status"}},
		{"  config set --interface wg0  ", []string{"config", "set", "--interface", "wg0"}},
		{`config set --data-dir "C:\Program Files\wgshift" --interval 10m`,
			[]string{"config", "set", "--data-dir", `C:\Program Files\wgshift`, "--interval", "10m"}},
		{`config block add --host 'fb.com'`, []string{"config", "block", "add", "--host", "fb.com"}},
		{`version ""`, []string{"version", ""}},
		{"", nil},
	}
	for _, tt := range tests {
		got := splitCommandLine(tt.line)
		if fmt.Sprint(got) != fmt.Sprint(tt.want) {
			t.Errorf("splitCommandLine(%q) = %q, want %q", tt.line, got, tt.want)
		}
	}
}

// FR-014: errors keep the interactive prompt alive and exit/quit end it with 0.
func TestRunInteractive_FR014(t *testing.T) {
	var stdout, stderr bytes.Buffer
	in := strings.NewReader("version\nhelp\nbogus\n\"version\"\nexit\n")
	opts := runOptions{
		isAdmin: func() bool { return true },
	}
	code := runInteractive(in, &stdout, &stderr, opts)
	if code != 0 {
		t.Fatalf("interactive code = %d, want 0", code)
	}
	if got := strings.Count(stdout.String(), interactivePrompt); got != 5 {
		t.Fatalf("prompt count = %d, want 5\nstdout:\n%s", got, stdout.String())
	}
	if !strings.Contains(stdout.String(), "wgshift "+Version) {
		t.Fatalf("stdout missing version output: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "Usage:") {
		t.Fatalf("stdout missing help output: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "error[unknown_command]: ") {
		t.Fatalf("stderr missing command error: %q", stderr.String())
	}
}

// FR-014: quit and EOF exit the prompt cleanly.
func TestRunInteractive_QuitAndEOF_FR014(t *testing.T) {
	for _, input := range []string{"quit\n", "EXIT\n", "version\n"} {
		var stdout, stderr bytes.Buffer
		code := runInteractive(strings.NewReader(input), &stdout, &stderr, runOptions{
			isAdmin: func() bool { return true },
		})
		if code != 0 {
			t.Errorf("input %q: code = %d, want 0", input, code)
		}
	}
}

// FR-014: reset confirmation reads from the same unbuffered stdin as the prompt.
func TestRunInteractive_ResetConfirmation_FR014(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	input := fmt.Sprintf("reset --data-dir %q\ny\nexit\n", dir)
	var stdout, stderr bytes.Buffer
	code := runInteractive(strings.NewReader(input), &stdout, &stderr, runOptions{
		isAdmin:    func() bool { return true },
		stdinIsTTY: func() bool { return true },
	})
	if code != 0 {
		t.Fatalf("interactive code = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Pool reset: 0/16 used, next_index=0") {
		t.Fatalf("stdout missing reset result: %q", stdout.String())
	}
	if strings.Contains(stderr.String(), "error[") {
		t.Fatalf("stderr has unexpected error: %q", stderr.String())
	}
}

func TestReadLine_CRLFAndEOF_FR014(t *testing.T) {
	line, err := readLine(strings.NewReader("status\r\nnext"))
	if err != nil || line != "status" {
		t.Fatalf("first readLine = %q, %v; want status, nil", line, err)
	}
	line, err = readLine(strings.NewReader("next"))
	if err == nil || line != "next" {
		t.Fatalf("final readLine = %q, %v; want next, EOF", line, err)
	}
}
