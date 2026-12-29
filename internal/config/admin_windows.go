//go:build windows

package config

import "golang.org/x/sys/windows"

// IsAdmin reports whether the current process token is elevated (FR-006).
func IsAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}
