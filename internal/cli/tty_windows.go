//go:build windows

package cli

import (
	"os"

	"golang.org/x/sys/windows"
)

// isTTYFile reports whether f is a Windows console handle. os.SameFile cannot
// distinguish a console from NUL here because both are character devices.
func isTTYFile(f *os.File) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(f.Fd()), &mode) == nil
}

// enableVirtualTerminal turns on ANSI escape processing for a console handle;
// without it the console prints raw escape sequences.
func enableVirtualTerminal(f *os.File) bool {
	const enableVTProcessing = 0x0004
	h := windows.Handle(f.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return false
	}
	if mode&enableVTProcessing != 0 {
		return true
	}
	return windows.SetConsoleMode(h, mode|enableVTProcessing) == nil
}
