// Package cli defines the wg-out-change command surface, flags, output, and
// exit codes (API-10: version, help).
package cli

import (
	"fmt"
	"io"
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

// Run executes one command invocation and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "wg-out-change %s\n", Version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	default:
		fmt.Fprintf(stderr, "error[unknown_command]: perintah tidak dikenal %q\n", args[0])
		fmt.Fprintln(stderr, "saran: jalankan \"wg-out-change help\" untuk daftar perintah")
		return 2
	}
}
