// Package cli defines the wg-out-change command surface, flags, output, and
// exit codes (PRD §10, §11).
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"wg-out-change/internal/config"
	"wg-out-change/internal/runner"
)

// Version is the CLI version reported by `wg-out-change version`.
const Version = "0.1.0"

const usageText = `wg-out-change

Pemakaian:
  wg-out-change <perintah> [flag]

Perintah:
  config set|show|route   Kelola profil dan route persisten (API-01..API-05)
  run                     Jalankan sesi foreground (API-06)
  rotate                  Minta rotasi manual ke sesi aktif (API-07)
  status                  Tampilkan status read-only (API-08)
  reset [--yes]           Kosongkan tanda pool terpakai (API-09)
  version                 Tampilkan versi
  help                    Tampilkan bantuan ini

Kode keluar:
  0  sukses
  1  error operasional
  2  error penggunaan atau validasi
`

// runOptions holds injectable dependencies for tests.
type runOptions struct {
	isAdmin        func() bool
	now            func() time.Time
	newRunner      func() runner.Runner
	checkPrivilege func() error
	stdin          io.Reader
	stdinIsTTY     func() bool
	stdoutStyle    func(io.Writer) Style
	signalContext  func(context.Context, ...os.Signal) (context.Context, context.CancelFunc)
	rotateTimeout  time.Duration
	rotatePoll     time.Duration
	cleanupTimeout time.Duration
}

func (o runOptions) withDefaults() runOptions {
	if o.isAdmin == nil {
		o.isAdmin = config.IsAdmin
	}
	if o.now == nil {
		o.now = time.Now
	}
	if o.newRunner == nil {
		o.newRunner = runner.New
	}
	if o.checkPrivilege == nil {
		o.checkPrivilege = runner.CheckPrivilege
	}
	if o.stdin == nil {
		o.stdin = os.Stdin
	}
	if o.stdinIsTTY == nil {
		stdin := o.stdin
		o.stdinIsTTY = func() bool { return isTTYReader(stdin) }
	}
	if o.stdoutStyle == nil {
		o.stdoutStyle = DetectStyle
	}
	if o.signalContext == nil {
		o.signalContext = signal.NotifyContext
	}
	if o.rotateTimeout <= 0 {
		o.rotateTimeout = 10 * time.Second
	}
	if o.rotatePoll <= 0 {
		o.rotatePoll = 100 * time.Millisecond
	}
	if o.cleanupTimeout <= 0 {
		o.cleanupTimeout = 5 * time.Second
	}
	return o
}

func isTTYReader(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	if devNull, err := os.Stat(os.DevNull); err == nil && os.SameFile(info, devNull) {
		return false
	}
	return true
}

// Run executes one command invocation and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return runWith(args, stdout, stderr, runOptions{})
}

func runWith(args []string, stdout, stderr io.Writer, opts runOptions) int {
	opts = opts.withDefaults()
	rest, dataDir, err := extractDataDir(args)
	if err != nil {
		return writeCLIError(stderr, config.CodeInvalidConfig, err.Error(),
			`berikan path setelah "--data-dir"`)
	}
	if len(rest) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	if dataDir == "" {
		dataDir = config.DefaultDataDir()
	}
	ctx := commandContext{
		dataDir: dataDir,
		stdout:  stdout,
		stderr:  stderr,
		opts:    opts,
	}
	switch rest[0] {
	case "version":
		fmt.Fprintf(stdout, "wg-out-change %s\n", Version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	case "config":
		return runConfig(rest[1:], ctx)
	case "run":
		return runSessionCommand(rest[1:], ctx)
	case "rotate":
		return rotateCommand(rest[1:], ctx)
	case "status":
		return statusCommand(rest[1:], ctx)
	case "reset":
		return resetCommand(rest[1:], ctx)
	default:
		return writeCLIError(stderr, "unknown_command",
			fmt.Sprintf("perintah tidak dikenal %q", rest[0]),
			`jalankan "wg-out-change help" untuk daftar perintah`)
	}
}

// extractDataDir removes --data-dir <path> / --data-dir=<path> from args at any
// position (PRD §9) and returns the remaining arguments.
func extractDataDir(args []string) ([]string, string, error) {
	rest := make([]string, 0, len(args))
	var dataDir string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--data-dir":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("flag --data-dir membutuhkan path")
			}
			i++
			dataDir = args[i]
		case strings.HasPrefix(arg, "--data-dir="):
			dataDir = strings.TrimPrefix(arg, "--data-dir=")
		default:
			rest = append(rest, arg)
			continue
		}
		if dataDir == "" {
			return nil, "", fmt.Errorf("flag --data-dir tidak boleh kosong")
		}
	}
	return rest, dataDir, nil
}
