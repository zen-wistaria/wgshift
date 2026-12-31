//go:build windows

package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"

	"wgshift/internal/config"
	"wgshift/internal/runner"
)

const (
	elevatedHoldArg       = "--wgshift-elevated-hold"
	seeMaskNoCloseProcess = 0x00000040
)

// shellExecuteInfo matches SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         windows.Handle
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     windows.Handle
	lpIDList     unsafe.Pointer
	lpClass      *uint16
	hkeyClass    windows.Handle
	dwHotKey     uint32
	hIcon        windows.Handle
	hProcess     windows.Handle
}

var (
	procShellExecuteExW = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	launchElevated      = shellExecuteElevated
)

// runEntry adds Windows UAC elevation and the interactive double-click prompt
// (FR-006, FR-014).
func runEntry(args []string, stdout, stderr io.Writer, opts runOptions) int {
	if len(args) == 2 && args[0] == bootArg && config.ValidProfileName(args[1]) {
		service, err := svc.IsWindowsService()
		if err != nil || !service || svc.Run(bootPrefix+args[1], bootService(args[1])) != nil {
			return 1
		}
		return 0
	}
	if runner.RunTunnelService(args) {
		return 0
	}
	opts = opts.withDefaults()
	hold := false
	filtered := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == elevatedHoldArg {
			hold = true
			continue
		}
		filtered = append(filtered, arg)
	}
	args = filtered

	if hold {
		code := runWith(args, stdout, stderr, opts)
		if (len(args) == 0 || args[0] != "tray") && opts.stdinIsTTY() && isTTYWriter(stdout) {
			_, _ = io.WriteString(stderr, "Press Enter to close...")
			_, _ = readPromptLine(opts.stdin, stdout)
		}
		return code
	}

	interactive := len(args) == 0 && opts.stdinIsTTY() && isTTYWriter(stdout)
	if (interactive || commandNeedsElevation(args)) && !opts.isAdmin() {
		childArgs := args
		wait := false
		if !interactive && args[0] != "tray" {
			childArgs = append(append([]string{}, args...), elevatedHoldArg)
			wait = true
		}
		code, err := launchElevated(childArgs, wait)
		if err != nil {
			message := fmt.Sprintf("administrator elevation failed: %v", err)
			if errors.Is(err, windows.ERROR_CANCELLED) {
				message = "administrator elevation was cancelled"
			}
			return writeCLIError(stderr, config.CodePermissionDenied, message,
				`accept the UAC prompt or run from an elevated terminal`)
		}
		return code
	}
	if interactive {
		return runInteractive(opts.stdin, stdout, stderr, opts)
	}
	return runWith(args, stdout, stderr, opts)
}

// shellExecuteElevated relaunches the current executable with the "runas"
// verb. Interactive children are not waited for so the original console closes;
// one-shot children are waited for so the caller receives their exit code.
func shellExecuteElevated(args []string, wait bool) (int, error) {
	exe, err := os.Executable()
	if err != nil {
		return 0, err
	}
	var paramsPtr *uint16
	if len(args) > 0 {
		parts := make([]string, len(args))
		for i, arg := range args {
			parts[i] = windows.EscapeArg(arg)
		}
		paramsPtr, err = windows.UTF16PtrFromString(strings.Join(parts, " "))
		if err != nil {
			return 0, err
		}
	}
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return 0, err
	}
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return 0, err
	}
	var dirPtr *uint16
	if cwd, err := os.Getwd(); err == nil {
		dirPtr, _ = windows.UTF16PtrFromString(cwd)
	}
	info := shellExecuteInfo{
		fMask:        seeMaskNoCloseProcess,
		lpVerb:       verb,
		lpFile:       file,
		lpParameters: paramsPtr,
		lpDirectory:  dirPtr,
		nShow:        windows.SW_SHOWNORMAL,
	}
	info.cbSize = uint32(unsafe.Sizeof(info))
	r1, _, callErr := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(info)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(file)
	runtime.KeepAlive(paramsPtr)
	runtime.KeepAlive(dirPtr)
	if r1 == 0 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return 0, callErr
		}
		return 0, syscall.EINVAL
	}
	if info.hProcess == 0 {
		return 0, nil
	}
	defer windows.CloseHandle(info.hProcess)
	if !wait {
		return 0, nil
	}
	if _, err := windows.WaitForSingleObject(info.hProcess, windows.INFINITE); err != nil {
		return 1, err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(info.hProcess, &code); err != nil {
		return 1, err
	}
	return int(code), nil
}
