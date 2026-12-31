package runner

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"golang.zx2c4.com/wireguard/windows/conf"
	"golang.zx2c4.com/wireguard/windows/driver"
	"golang.zx2c4.com/wireguard/windows/tunnel"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"

	"wgshift/internal/config"
)

const serviceArg = "--wgshift-tunnel-service"
const driverHash = "b1b85e072c45d81358be29d94c599dc76652f912be8c0f0a41e2d5d89a6461d3"

// FR-020: never let the non-resource build search for a DLL next to the EXE.
var embeddedDriver bool

func checkDriver() error {
	if !embeddedDriver {
		return errors.New("use the Windows portable release or build with packaging/windows/build.ps1")
	}
	info, err := windows.FindResource(0, "wireguard.dll", windows.RT_RCDATA)
	if err != nil {
		return errors.New("WireGuardNT resource missing")
	}
	b, err := windows.LoadResourceData(0, info)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != driverHash {
		return errors.New("WireGuardNT integrity check failed")
	}
	if driver.Version() == "unknown" {
		return errors.New("WireGuardNT could not load")
	}
	return nil
}

// RunTunnelService is the private SCM entry point. The tunnel is demand-start
// only and its log stays with the profile, outside the official client's data.
func RunTunnelService(args []string) bool {
	if len(args) == 0 || args[0] != serviceArg {
		return false
	}
	service, err := svc.IsWindowsService()
	if err != nil || !service || len(args) != 2 || !filepath.IsAbs(args[1]) || checkDriver() != nil {
		os.Exit(1)
	}
	path := args[1]
	data, err := os.ReadFile(path)
	if err != nil || !config.ValidWireGuard(string(data)) {
		os.Exit(1)
	}
	conf.PresetRootDirectory(filepath.Dir(path))
	if tunnel.Run(path) != nil {
		os.Exit(1)
	}
	return true
}

func preflightTunnel(name string) error {
	if err := checkDriver(); err != nil {
		return &Error{Code: "start_failed", Message: err.Error()}
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.OpenService("WireGuardTunnel$" + name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err == nil {
		s.Close()
	}
	return &Error{Code: "start_failed", Message: "WireGuard service already exists or cannot be checked"}
}

func startTunnel(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name, err := conf.NameFromPath(path)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.CreateService("WireGuardTunnel$"+name, exe, mgr.Config{
		DisplayName: "wgshift tunnel " + name, StartType: mgr.StartManual, ErrorControl: mgr.ErrorNormal,
		Dependencies: []string{"Nsi", "TcpIp"}, SidType: windows.SERVICE_SID_TYPE_UNRESTRICTED,
	}, serviceArg, path)
	if err != nil {
		return err
	}
	defer s.Close()
	return s.Start()
}

func tunnelReady(ctx context.Context, name string) bool {
	m, err := mgr.Connect()
	if err != nil {
		return false
	}
	defer m.Disconnect()
	s, err := m.OpenService("WireGuardTunnel$" + name)
	if err != nil {
		return false
	}
	defer s.Close()
	status, err := s.Query()
	if err != nil || status.State != svc.Running {
		return false
	}
	peers, err := TunnelPeers(name)
	return err == nil && len(peers) > 0
}

// FR-027: keep the original addresses reachable but opt them out of
// automatic source selection on this session's private adapter.
func prepareTunnelSource(name, data string) error {
	cfg, err := conf.FromWgQuick(data, name)
	if err != nil {
		return errors.New("cannot read tunnel addresses")
	}
	luid, err := interfaceLUID(name)
	if err != nil || luid == 0 {
		return errors.New("cannot identify tunnel adapter")
	}
	for _, prefix := range cfg.Interface.Addresses {
		ip := prefix.Addr()
		if !importedGlobal(ip) {
			continue
		}
		row, err := winipcfg.LUID(luid).IPAddress(ip)
		if err != nil {
			return fmt.Errorf("read tunnel address: %w", err)
		}
		row.SkipAsSource = true
		if err := row.Set(); err != nil {
			return fmt.Errorf("prefer pool address: %w", err)
		}
	}
	return nil
}

func TunnelPeers(name string) ([]PeerStatus, error) {
	if err := checkDriver(); err != nil {
		return nil, err
	}
	a, err := driver.OpenAdapter(name)
	if err != nil {
		return nil, err
	}
	defer a.Close()
	raw, err := a.Configuration()
	if err != nil {
		return nil, err
	}
	cfg := conf.FromDriverConfiguration(raw, &conf.Config{Name: name})
	var peers []PeerStatus
	for _, p := range cfg.Peers {
		entry := PeerStatus{Received: int64(p.RxBytes), Sent: int64(p.TxBytes), Keepalive: int(p.PersistentKeepalive)}
		if !p.Endpoint.IsEmpty() {
			entry.Endpoint = p.Endpoint.String()
		}
		if p.LastHandshakeTime != 0 {
			entry.Handshake = time.Unix(0, int64(p.LastHandshakeTime)).UTC()
		}
		peers = append(peers, entry)
	}
	return peers, nil
}

func ownsService(args []string, path string) bool {
	if len(args) != 3 || !strings.EqualFold(args[2], path) {
		return false
	}
	exe, err := os.Executable()
	if err == nil && strings.EqualFold(args[0], exe) && args[1] == serviceArg {
		return true
	}
	// Sessions left by the previous version point to the same private config.
	root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	return err == nil && args[1] == "/tunnelservice" && strings.EqualFold(args[0], filepath.Join(root, "WireGuard", "wireguard.exe"))
}

func stopTunnel(ctx context.Context, name, path string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	serviceName := "WireGuardTunnel$" + name
	s, err := m.OpenService(serviceName)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	err = stopOwnedService(ctx, s, path)
	s.Close()
	if err != nil {
		return err
	}
	return waitTunnel(ctx, func() bool {
		check, err := m.OpenService(serviceName)
		if err == nil {
			check.Close()
			return false
		}
		exists, checkErr := interfaceExists(name)
		return errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) && checkErr == nil && !exists
	})
}

func stopOwnedService(ctx context.Context, s *mgr.Service, path string) error {
	cfg, err := s.Config()
	if err != nil {
		return err
	}
	args, err := windows.DecomposeCommandLine(cfg.BinaryPathName)
	if err != nil || !ownsService(args, path) {
		return errors.New("different WireGuard service owns this name")
	}
	if err := waitTunnel(ctx, func() bool {
		st, err := s.Query()
		if err != nil {
			return false
		}
		if st.State == svc.Running {
			_, _ = s.Control(svc.Stop)
		}
		return st.State == svc.Stopped
	}); err != nil {
		return err
	}
	return s.Delete()
}
