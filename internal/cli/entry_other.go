//go:build !windows

package cli

import "io"

func runEntry(args []string, stdout, stderr io.Writer, opts runOptions) int {
	return runWith(args, stdout, stderr, opts)
}
