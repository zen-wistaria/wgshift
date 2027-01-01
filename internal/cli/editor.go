package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"wgshift/internal/config"
)

// FR-037: keep suggestions aligned with public help, never internal entry points.
var optionName = regexp.MustCompile("--[a-z][a-z0-9-]*")

func completeLine(line, base string) (string, []string) {
	start := strings.LastIndexAny(line, " \t") + 1
	before, partial := line[:start], line[start:]
	args := splitCommandLine(before)
	if len(args) > 0 && args[0] == "wgshift" {
		args = args[1:]
	}
	help := len(args) > 0 && args[0] == "help"
	if help {
		args = args[1:]
	}
	var options []string
	add := func(v string) {
		if strings.HasPrefix(v, partial) {
			options = append(options, v)
		}
	}
	if strings.HasPrefix(partial, "-") {
		add("--help")
		add("--data-dir")
		var usage string
		longest := 0
		for _, page := range helpPages {
			path := strings.Fields(page.name)
			if len(path) > longest && len(args) >= len(path) && slices.Equal(args[:len(path)], path) {
				longest = len(path)
				details, _, _ := strings.Cut(page.details, "Examples:")
				usage = page.args + " " + details
			}
		}
		for _, flag := range optionName.FindAllString(usage, -1) {
			add(flag)
		}
	} else {
		if help && len(args) == 0 {
			add("all")
		} else if len(args) == 0 {
			add("clear")
			add("cls")
			add("exit")
			add("quit")
		}
		for _, page := range helpPages {
			path := strings.Fields(page.name)
			if len(path) > len(args) && slices.Equal(args, path[:len(args)]) {
				add(path[len(args)])
			}
		}
		path := strings.Join(args, " ")
		if !help && (path == "config use" || path == "config profiles remove" ||
			path == "config profiles clone" || path == "config profiles rename" ||
			path == "config diff" || strings.HasPrefix(path, "config diff ") ||
			strings.HasSuffix(path, " --profile")) {
			if base == "" {
				base = config.DefaultDataDir()
			}
			names, _, _ := config.ListProfiles(base)
			for _, name := range names {
				add(name)
			}
		}
	}
	slices.Sort(options)
	options = slices.Compact(options)
	if len(options) == 0 {
		return line, nil
	}
	if len(options) == 1 {
		return before + options[0] + " ", nil
	}
	prefix := options[0]
	for !strings.HasPrefix(options[len(options)-1], prefix) {
		prefix = prefix[:len(prefix)-1]
	}
	return before + prefix, options
}

func remember(history []string, line string) []string {
	line = strings.TrimSpace(line)
	if line == "" || strings.Contains(line, "--doh") || strings.Contains(line, "--probe") || strings.Contains(line, "://") || len(history) > 0 && history[len(history)-1] == line {
		return history
	}
	history = append(history, line)
	return history[max(0, len(history)-100):]
}

func commandLine(in io.Reader, out io.Writer, style Style, base string, history []string) (string, error) {
	input, ok := in.(*os.File)
	if !ok || !isTTYFile(input) || !isTTYWriter(out) || os.Getenv("TERM") == "dumb" {
		return readPromptLine(in, out)
	}
	restore, err := editMode(input, out)
	if err != nil {
		return readPromptLine(in, out)
	}
	defer restore()
	return editLine(in, out, style, base, history)
}

// Avoid reading past Enter: reset and restore may need the very next byte.
type keyReader struct{ io.Reader }

func (k keyReader) Read(p []byte) (int, error) { return k.Reader.Read(p[:1]) }

func editLine(in io.Reader, out io.Writer, style Style, base string, history []string) (string, error) {
	prompt := style.prompt()
	reader := bufio.NewReader(keyReader{in})
	var line, draft []rune
	pos, index, width := 0, len(history), 0
	redraw := func() {
		// Keep the cursor and its surroundings visible on an 80-column console.
		lo := max(0, pos-62)
		hi := min(len(line), lo+64)
		visible := string(line[lo:hi])
		pad := max(0, width-utf8.RuneCountInString(visible))
		fmt.Fprint(out, "\r", prompt, visible, strings.Repeat(" ", pad), strings.Repeat("\b", hi-pos+pad))
		width = hi - lo
	}
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			return "", err
		}
		// FR-038: clear on the same buffer as Ctrl+L. Returning the command
		// would restore the larger Windows scrollback before clearing it.
		if (r == '\n' || r == '\r') && isClearCommand(splitCommandLine(string(line))) {
			line, draft = nil, nil
			pos, index = 0, len(history)
			r = '\f' // Ctrl+L
		}
		switch r {
		case '\n', '\r':
			if len(line) > 62 {
				fmt.Fprint(out, "\r", prompt, string(line))
			}
			fmt.Fprintln(out)
			return string(line), nil
		case 3:
			fmt.Fprintln(out, "^C")
			return "", nil
		case 4, 26:
			return "", io.EOF
		case 1:
			pos = 0
		case 5:
			pos = len(line)
		case '\f': // Ctrl+L
			if err := clearScreen(out, style); err != nil {
				return "", err
			}
			width = 0
		case 21:
			line = nil
			pos = 0
		case 8, 127:
			if pos > 0 {
				line = slices.Delete(line, pos-1, pos)
				pos--
			}
		case '\t':
			if pos != len(line) {
				continue
			}
			completed, choices := completeLine(string(line), base)
			line = []rune(completed)
			pos = len(line)
			if len(choices) > 0 {
				fmt.Fprintln(out, "\n"+strings.Join(choices, "  "))
				width = 0
			}
		case 27:
			prefix, _, err := reader.ReadRune()
			if err != nil {
				return "", err
			}
			if prefix != '[' && prefix != 'O' {
				continue
			}
			key, _, err := reader.ReadRune()
			if err != nil {
				return "", err
			}
			switch key {
			case 'A':
				if index > 0 {
					if index == len(history) {
						draft = slices.Clone(line)
					}
					index--
					line = []rune(history[index])
					pos = len(line)
				}
			case 'B':
				if index < len(history) {
					index++
					line = draft
					if index < len(history) {
						line = []rune(history[index])
					}
					pos = len(line)
				}
			case 'D':
				pos = max(0, pos-1)
			case 'C':
				pos = min(len(line), pos+1)
			case 'H':
				pos = 0
			case 'F':
				pos = len(line)
			case '3':
				if tail, _, _ := reader.ReadRune(); tail == '~' && pos < len(line) {
					line = slices.Delete(line, pos, pos+1)
				}
			}
		default:
			if r < 32 {
				continue
			}
			line = slices.Insert(line, pos, r)
			pos++
		}
		redraw()
	}
}
