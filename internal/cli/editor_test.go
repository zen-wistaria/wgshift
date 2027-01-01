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
		got, err := editLine(strings.NewReader(input), &out, Style{}, "", []string{"status", "version"})
		if err != nil || got != want {
			t.Errorf("input %q -> %q, %v", input, got, err)
		}
	}
	if _, err := editLine(strings.NewReader("\x04"), &out, Style{}, "", nil); err != io.EOF {
		t.Fatal(err)
	}
	if len(remember(nil, "config set --probe https://example.com/private")) != 0 {
		t.Fatal("private URL in history")
	}
}

func TestPromptRedraw_FR037(t *testing.T) {
	for _, style := range []Style{{tty: true, color: true}, {tty: true}} {
		want := style.Paint(TokenPrimary, interactivePrompt)
		for _, keys := range []string{"\t\t", "rou\t", "\x1b[A\x1b[B", strings.Repeat("a", 65)} {
			var out bytes.Buffer
			_, err := editLine(strings.NewReader(keys+"\r"), &out, style, "", []string{"status"})
			if err != nil {
				t.Fatal(err)
			}
			frames := strings.Split(out.String(), "\r")[1:]
			if len(frames) < 2 {
				t.Fatalf("missing prompt redraw for %q", keys)
			}
			for _, frame := range frames {
				if !strings.HasPrefix(frame, want) || strings.Contains(strings.TrimPrefix(frame, want), "\x1b") {
					t.Fatalf("expected only the prompt styled as %q, got %q", want, frame)
				}
			}
		}
	}
}

func TestClearScreen_FR038(t *testing.T) {
	for _, style := range []Style{{tty: true, color: true}, {tty: true}, {}} {
		var out, stderr bytes.Buffer
		opts := runOptions{stdoutStyle: func(io.Writer) Style { return style }}
		code := runInteractive(strings.NewReader("clear\nCLS\nexit\n"), &out, &stderr, opts)
		if code != 0 || stderr.Len() != 0 || strings.Count(out.String(), style.prompt()) != 3 {
			t.Fatalf("clear commands: %d, %q, %q", code, out.String(), stderr.String())
		}
		if style.color {
			if strings.Count(out.String(), "\x1b[2J\x1b[H"+style.prompt()) != 2 {
				t.Fatal(out.String())
			}
		} else if strings.Contains(out.String(), "\x1b") || strings.Contains(out.String(), "\n") != style.tty {
			t.Fatalf("unexpected plain output %q", out.String())
		}
	}
	for _, name := range []string{"clear", "cls"} {
		if completed, _ := completeLine(name, ""); completed != name+" " {
			t.Fatal(completed)
		}
	}
}

func TestClearShortcut_FR038(t *testing.T) {
	var out bytes.Buffer
	style := Style{tty: true, color: true}
	line, err := editLine(strings.NewReader("stats\x1b[D\x0cu\r"), &out, style, "", nil)
	if err != nil || line != "status" || !strings.Contains(out.String(), "\x1b[2J\x1b[H\r"+style.prompt()+"stats\b") {
		t.Fatalf("lost draft or cursor: %q %v %q", line, err, out.String())
	}
}

// FR-038: clear must finish while the editor still owns the prompt buffer.
func TestClearInEditor_FR038(t *testing.T) {
	style := Style{tty: true, color: true}
	for _, command := range []string{"cls", "clear", " CLS ", "cle\t", "wgshift clear"} {
		var out bytes.Buffer
		line, err := editLine(strings.NewReader(command+"\r\x1b[A\r"), &out, style, "", []string{"version"})
		if err != nil || line != "version" {
			t.Fatalf("%q: history returned %q, %v", command, line, err)
		}
		if !strings.Contains(out.String(), "\x1b[2J\x1b[H\r"+style.prompt()+"\r"+style.prompt()+"version") {
			t.Fatalf("%q: missing clean prompt: %q", command, out.String())
		}
	}
	for _, command := range []string{"config domain clear", "clear extra"} {
		line, err := editLine(strings.NewReader(command+"\r"), io.Discard, style, "", nil)
		if err != nil || line != command {
			t.Fatalf("%q: unexpected dispatch %q, %v", command, line, err)
		}
	}
}
