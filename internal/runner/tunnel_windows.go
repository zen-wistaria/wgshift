package runner

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

func wireGuardTool(exe string) string {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "WireGuard", exe)
}

func runWireGuard(ctx context.Context, exe string, args ...string) error {
	cmd := exec.CommandContext(ctx, wireGuardTool(exe), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd.Run()
}

// A stopped service can also belong to another client. The Windows installer
// may replace it, so check SCM before installation and verify the path on stop.
func tunnelService(name string) (path string, running bool, err error) {
	m, err := mgr.Connect()
	if err != nil {
		return "", false, err
	}
	defer m.Disconnect()
	s, err := m.OpenService("WireGuardTunnel$" + name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	defer s.Close()
	cfg, err := s.Config()
	if err != nil {
		return "", false, err
	}
	args, err := windows.DecomposeCommandLine(cfg.BinaryPathName)
	if err != nil || len(args) != 3 || !strings.EqualFold(args[0], wireGuardTool("wireguard.exe")) || args[1] != "/tunnelservice" || args[2] == "" {
		return "", false, errors.New("unrecognized WireGuard service")
	}
	status, err := s.Query()
	return args[2], status.State == svc.Running, err
}

func preflightTunnel(name string) error {
	for _, exe := range []string{"wireguard.exe", "wg.exe"} {
		if _, err := exec.LookPath(wireGuardTool(exe)); err != nil {
			return &Error{Code: "start_failed", Message: "install WireGuard for Windows first"}
		}
	}
	path, _, err := tunnelService(name)
	if err != nil || path != "" {
		return &Error{Code: "start_failed", Message: "WireGuard service already exists or cannot be checked"}
	}
	return nil
}

func startTunnel(ctx context.Context, path string) error {
	return runWireGuard(ctx, "wireguard.exe", "/installtunnelservice", path)
}

func tunnelReady(ctx context.Context, name string) bool {
	_, running, err := tunnelService(name)
	return err == nil && running && runWireGuard(ctx, "wg.exe", "show", name, "public-key") == nil
}

func stopTunnel(ctx context.Context, name, path string) error {
	installed, _, err := tunnelService(name)
	if err != nil || installed == "" {
		return err
	}
	if !strings.EqualFold(installed, path) {
		return errors.New("different WireGuard service owns this name")
	}
	if err := runWireGuard(ctx, "wireguard.exe", "/uninstalltunnelservice", name); err != nil {
		return err
	}
	return waitTunnel(ctx, func() bool {
		installed, _, err := tunnelService(name)
		exists, checkErr := interfaceExists(name)
		return err == nil && installed == "" && checkErr == nil && !exists
	})
}
