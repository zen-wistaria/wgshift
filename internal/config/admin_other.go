//go:build !linux && !windows

package config

// IsAdmin reports false on platforms without a privilege check implemented.
func IsAdmin() bool {
	return false
}
