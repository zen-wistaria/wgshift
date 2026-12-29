//go:build linux

package config

import "os"

// IsAdmin reports whether the current process runs as root (FR-006).
func IsAdmin() bool {
	return os.Geteuid() == 0
}
