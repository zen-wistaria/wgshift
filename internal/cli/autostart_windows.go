package cli

import (
	"context"
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"os"
	"path/filepath"
	"strings"
	"wgshift/internal/config"
	"wgshift/internal/state"
)

const bootArg = "--wgshift-boot"
const bootPrefix = "wgshift-profile-"

// FR-024. A service running as SYSTEM must not launch a user-writable portable binary.
func autostart(c commandContext, enable bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return err
	}
	data, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return err
	}
	if !strings.EqualFold(c.baseDir, filepath.Join(data, "wgshift")) || !config.ValidProfileName(c.profile) || !strings.EqualFold(exe, filepath.Join(root, "wgshift", "wgshift.exe")) {
		return errors.New("autostart requires the Windows installer and default data directory")
	}
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer manager.Disconnect()
	name := bootPrefix + c.profile
	s, err := manager.OpenService(name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		if !enable {
			return nil
		}
		s, err = manager.CreateService(name, exe, mgr.Config{DisplayName: "wgshift " + c.profile, StartType: mgr.StartAutomatic, DelayedAutoStart: true, Dependencies: []string{"Nsi", "TcpIp"}}, bootArg, c.profile)
		if err != nil {
			return err
		}
		return s.Close()
	}
	if err != nil {
		return err
	}
	defer s.Close()
	cfg, err := s.Config()
	if err != nil {
		return err
	}
	args, err := windows.DecomposeCommandLine(cfg.BinaryPathName)
	if err != nil || len(args) != 3 || !strings.EqualFold(args[0], exe) || args[1] != bootArg || args[2] != c.profile {
		return errors.New("different service owns this name")
	}
	if !enable {
		return s.Delete()
	}
	cfg.StartType = mgr.StartAutomatic
	return s.UpdateConfig(cfg)
}

type bootService string

func (s bootService) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dir := config.ProfileDataDir(config.DefaultDataDir(), string(s))
	log, err := os.OpenFile(state.LogPath(dir), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return false, 1
	}
	defer log.Close()
	opts := runOptions{signalContext: func(context.Context, ...os.Signal) (context.Context, context.CancelFunc) { return ctx, cancel }}
	result := make(chan int, 1)
	go func() {
		result <- runWith([]string{"--data-dir", dir, backgroundDaemonArg}, log, log, opts)
	}()
	current := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	status <- current
	for {
		select {
		case code := <-result:
			return false, uint32(code)
		case r := <-requests:
			switch r.Cmd {
			case svc.Interrogate:
				status <- current
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				cancel()
				return false, uint32(<-result)
			}
		}
	}
}

func profileUsesDefaultDir(dir string) bool {
	return strings.EqualFold(filepath.Clean(dir), config.DefaultDataDir())
}

func profileAutostartExists(name string) (bool, error) {
	manager, err := mgr.Connect()
	if err != nil {
		return false, err
	}
	defer manager.Disconnect()
	service, err := manager.OpenService(bootPrefix + name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, service.Close()
}
