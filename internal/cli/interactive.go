package cli

// FR-014: Windows interactive prompt and command elevation classification
// (DESIGN.md §9, §10 S-06).

import (
	"errors"
	"io"
	"os"
	"strings"
	"unicode"
)

const interactivePrompt = "wgshift> "

// FR-037: keep the initial prompt and every editor redraw identical.
func (s Style) prompt() string {
	return s.Paint(TokenPrimary, interactivePrompt)
}

// commandNeedsElevation reports whether args name a command that needs
// administrator privileges on Windows.
func commandNeedsElevation(args []string) bool {
	rest, _, err := extractDataDir(args)
	if err != nil {
		return false
	}
	rest, _, _, err = extractProfile(rest)
	if err != nil || len(rest) == 0 {
		return false
	}
	if _, ok := helpRequest(rest); ok {
		return false
	}
	switch rest[0] {
	case "config":
		return configNeedsElevation(rest[1:])
	case "pool":
		return len(rest) == 2 && rest[1] == "status"
	case "watch", "route", "dns", "history", "backup", "restore", "doctor", "autostart", "update", "tray",
		"shell", "start", "stop", "rotate", "status", "reset":
		return true
	default:
		return false
	}
}

func configNeedsElevation(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "set", "show", "use", "diff", "profiles", "unset":
		return true
	case "route", "block", "map", "domain", "protect", "blacklist":
		return len(args) >= 2 && (args[1] == "add" || args[1] == "remove" || args[1] == "list" || args[1] == "clear")
	default:
		return false
	}
}

// readLine reads one line without buffering ahead so a command prompt can
// share stdin with reset's confirmation prompt.
func readLine(r io.Reader) (string, error) {
	var b []byte
	buf := make([]byte, 1)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if buf[0] == '\n' {
				return strings.TrimSuffix(string(b), "\r"), nil
			}
			b = append(b, buf[0])
		}
		if err != nil {
			return string(b), err
		}
	}
}

// runInteractive runs commands from stdin until exit, quit, or EOF.
func runInteractive(in io.Reader, stdout, stderr io.Writer, opts runOptions) int {
	opts = opts.withDefaults()
	opts.stdin = in
	style := opts.stdoutStyle(stdout)
	var history []string
	opts.inShell = true
	updated := false
	opts.onUpdated = func() { updated = true }
	for {
		if _, err := io.WriteString(stdout, style.prompt()); err != nil {
			return 1
		}
		line, err := commandLine(in, stdout, style, opts.shellBase, history)
		if err != nil && line == "" {
			_, _ = io.WriteString(stdout, "\n")
			if errors.Is(err, io.EOF) {
				return 0
			}
			return 1
		}
		history = remember(history, line)
		args := splitCommandLine(line)
		if len(args) > 0 && (strings.EqualFold(args[0], "exit") || strings.EqualFold(args[0], "quit")) {
			return 0
		}
		if isClearCommand(args) {
			if err := clearScreen(stdout, style); err != nil {
				return 1
			}
			continue
		}
		if len(args) > 0 && args[0] == "wgshift" {
			args = args[1:]
		}
		if len(args) > 0 {
			if opts.shellBase != "" {
				args = append([]string{"--data-dir", opts.shellBase}, args...)
			}
			_ = runWith(args, stdout, stderr, opts)
			if updated {
				return 0
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				_, _ = io.WriteString(stdout, "\n")
				return 0
			}
			return 1
		}
	}
}

func isClearCommand(args []string) bool {
	if len(args) == 2 && args[0] == "wgshift" {
		args = args[1:]
	}
	return len(args) == 1 && (strings.EqualFold(args[0], "clear") || strings.EqualFold(args[0], "cls"))
}

// FR-038: leave scrollback intact and keep plain terminals free of escapes.
func clearScreen(out io.Writer, style Style) error {
	if !style.IsTTY() {
		return nil
	}
	clear := "\x1b[2J\x1b[H"
	if !style.Enabled() {
		rows := 24
		if f, ok := out.(*os.File); ok {
			if n := screenRows(f); n > 0 {
				rows = n
			}
		}
		clear = strings.Repeat("\n", rows)
	}
	_, err := io.WriteString(out, clear)
	return err
}

// splitCommandLine splits one interactive input line into arguments, honoring
// single and double quotes. Backslashes are literal for Windows paths.
func splitCommandLine(line string) []string {
	var args []string
	var cur strings.Builder
	inToken := false
	var quote rune
	for _, r := range line {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
			inToken = true
		case unicode.IsSpace(r):
			if inToken {
				args = append(args, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			cur.WriteRune(r)
			inToken = true
		}
	}
	if inToken {
		args = append(args, cur.String())
	}
	return args
}
