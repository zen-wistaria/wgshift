package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"wgshift/internal/config"
)

// FR-024: keep explicit restores scriptable. Prompt only for missing input.
func runRestore(c commandContext, args []string) int {
	bad := func(message string) int {
		return writeCLIError(c.stderr, config.CodeInvalidConfig, message, "see wgshift restore --help")
	}
	var path, name string
	if len(args) >= 2 && args[len(args)-2] == "--as" {
		name = args[len(args)-1]
		args = args[:len(args)-2]
		if !config.ValidProfileName(name) || name == config.DefaultProfile {
			return bad("expected a new profile name other than default")
		}
	}
	if len(args) > 1 || len(args) == 1 && (args[0] == "" || strings.HasPrefix(args[0], "-")) {
		return bad("expected a file or directory and optional --as <name>")
	}
	tty := c.opts.stdinIsTTY()
	if !tty && (len(args) == 0 || name == "") {
		return bad("non-interactive restore requires a file and --as <name>")
	}
	if len(args) == 0 {
		dir, err := c.opts.documents()
		if err != nil {
			return renderReadError(c.stderr, err, "Documents")
		}
		path = dir
	} else {
		path = args[0]
	}
	info, err := os.Stat(path)
	if err != nil {
		return renderReadError(c.stderr, err, "backup")
	}
	prompt := func(label string) (string, int) {
		fmt.Fprint(c.stdout, label)
		line, err := readPromptLine(c.opts.stdin, c.stdout)
		if err != nil && err != io.EOF {
			return "", renderReadError(c.stderr, err, "input")
		}
		line = strings.TrimSpace(line)
		if line == "" || err == io.EOF {
			fmt.Fprintln(c.stdout, "Restore cancelled.")
			return "", 0
		}
		return line, 0
	}
	if info.IsDir() {
		if !tty {
			return bad("non-interactive restore requires a file and --as <name>")
		}
		files, err := config.ListBackups(path)
		if err != nil {
			return renderReadError(c.stderr, err, "backup directory")
		}
		if len(files) == 0 {
			fmt.Fprintln(c.stdout, "No backups found in", path)
			return 0
		}
		fmt.Fprintln(c.stdout, "Backups in", path)
		for i, file := range files {
			quoted := strconv.QuoteToASCII(file)
			fmt.Fprintf(c.stdout, "  %d. %s\n", i+1, quoted[1:len(quoted)-1])
		}
		line, code := prompt("Backup number (Enter to cancel): ")
		if line == "" {
			return code
		}
		n, err := strconv.Atoi(line)
		if err != nil || n < 1 || n > len(files) {
			return bad("invalid backup number")
		}
		path = filepath.Join(path, files[n-1])
	}
	if name == "" {
		line, code := prompt("New profile name (Enter to cancel): ")
		if line == "" {
			return code
		}
		name = line
	}
	if err := config.Restore(c.baseDir, path, name); err != nil {
		return renderReadError(c.stderr, err, "backup")
	}
	fmt.Fprintln(c.stdout, "Restored profile:", name)
	return 0
}
