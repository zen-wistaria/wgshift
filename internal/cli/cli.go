// Package cli defines the wg-out-change command surface, flags, output, and
// exit codes (PRD §10, §11).
package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"wg-out-change/internal/config"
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
	isAdmin func() bool
	now     func() time.Time
}

func (o runOptions) withDefaults() runOptions {
	if o.isAdmin == nil {
		o.isAdmin = config.IsAdmin
	}
	if o.now == nil {
		o.now = time.Now
	}
	return o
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
	switch rest[0] {
	case "version":
		fmt.Fprintf(stdout, "wg-out-change %s\n", Version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	case "config":
		if dataDir == "" {
			dataDir = config.DefaultDataDir()
		}
		ctx := commandContext{
			dataDir: dataDir,
			stdout:  stdout,
			stderr:  stderr,
			opts:    opts,
		}
		return runConfig(rest[1:], ctx)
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
