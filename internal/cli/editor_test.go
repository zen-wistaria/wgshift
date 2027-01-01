package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"wgshift/internal/config"
)

func TestCompletion_FR037(t *testing.T) {
	dir := t.TempDir()
	if err := config.AddProfile(dir, "office"); err != nil {
		t.Fatal(err)
	}
	for typed, want := range map[string]string{
		"help al":                         "help all ",
		"config profiles list --pre":      "config profiles list --pre",
		"wat":                             "watch ",
		"config prof":                     "config profiles ",
		"config set --pref":               "config set --prefix ",
		"config use of":                   "config use office ",
		"wgshift config set --profile of": "wgshift config set --profile office ",
		"help route ch":                   "help route check ",
		"config profiles ren":             "config profiles rename "} {
		got, _ := completeLine(typed, dir)
		if got != want {
			t.Errorf("%q -> %q want %q", typed, got, want)
		}
	}
	if _, items := completeLine("config profiles ", dir); len(items) < 5 {
		t.Fatal(items)
	}
}

func TestEditor_FR037(t *testing.T) {
	var out bytes.Buffer
	for input, want := range map[string]string{
		"wat\t\r":             "watch ",
		"abc\x1b[A\x1b[B\n":   "abc",
		"\x1b[A\x1b[A\r":      "status",
		"watcX\x7fh\r":        "watch",
		"stat s\x1b[D\x7fu\r": "status",
		"\x03":                "",
	} {
		got, err := editLine(strings.NewReader(input), &out, "", []string{"status", "version"})
		if err != nil || got != want {
			t.Errorf("input %q -> %q, %v", input, got, err)
		}
	}
	if _, err := editLine(strings.NewReader("\x04"), &out, "", nil); err != io.EOF {
		t.Fatal(err)
	}
	if len(remember(nil, "config set --probe https://example.com/private")) != 0 {
		t.Fatal("private URL in history")
	}
}
