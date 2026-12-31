package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"wgshift/internal/config"
)

func trayCommand(c commandContext) int {
	return writeCLIError(c.stderr, "invalid_config", "tray is available on Windows only", "")
}

// FR-024. Pin the service to the profile directory, independent of later selections.
func unitText(exe, dir string) string {
	return fmt.Sprintf(`[Unit]
Description=wgshift managed profile
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
UMask=0077
ExecStart=%s --data-dir %s --wgshift-daemon
Restart=on-failure
RestartSec=15s
TimeoutStopSec=45s

[Install]
WantedBy=multi-user.target
`, exe, dir)
}
func autostart(c commandContext, enable bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if c.baseDir != config.DefaultDataDir() || !config.ValidProfileName(c.profile) || (exe != "/usr/bin/wgshift" && exe != "/usr/local/bin/wgshift") {
		return errors.New("autostart requires installed wgshift and the default data directory")
	}
	unit := "wgshift-profile-" + c.profile + ".service"
	path := filepath.Join("/etc/systemd/system", unit)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	systemctl := func(args ...string) error { return exec.CommandContext(ctx, "/usr/bin/systemctl", args...).Run() }
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	data := unitText(exe, c.dataDir)
	if err == nil && strings.TrimSpace(string(old)) != strings.TrimSpace(data) {
		return errors.New("different unit owns this name")
	}
	if !enable {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err := systemctl("disable", unit); err != nil {
			return err
		}
		if err := os.Remove(path); err != nil {
			return err
		}
		return systemctl("daemon-reload")
	}
	if errors.Is(err, os.ErrNotExist) {
		f, e := os.CreateTemp(filepath.Dir(path), ".wgshift-*")
		if e != nil {
			return e
		}
		defer os.Remove(f.Name())
		_, e = f.WriteString(data)
		if e == nil {
			e = f.Sync()
		}
		e = errors.Join(e, f.Close())
		if e != nil {
			return e
		}
		if e = os.Link(f.Name(), path); e != nil {
			return e
		}
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	return systemctl("enable", unit)
}

func profileUsesDefaultDir(dir string) bool { return filepath.Clean(dir) == config.DefaultDataDir() }

func profileAutostartExists(name string) (bool, error) {
	_, err := os.Lstat(filepath.Join("/etc/systemd/system", "wgshift-profile-"+name+".service"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
