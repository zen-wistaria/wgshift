package cli

import (
	"context"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// FR-024: Inno Setup uses a fixed 64-bit Program Files destination.
func detectInstall(_ context.Context, exe string) (installKind, error) {
	root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return "", err
	}
	return windowsInstall(exe, root), nil
}

func windowsInstall(exe, root string) installKind {
	if strings.EqualFold(filepath.Clean(exe), filepath.Join(root, "wgshift", "wgshift.exe")) {
		return setup
	}
	return portable
}

// The running executable can stay locked until this process exits. Only
// schedule removal inside the protected installation directory.
func deferUpdateCleanup(old string) bool {
	root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil || !strings.EqualFold(filepath.Dir(old), filepath.Join(root, "wgshift")) {
		return false
	}
	path, err := windows.UTF16PtrFromString(old)
	return err == nil && windows.MoveFileEx(path, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT) == nil
}
