package runner

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"

	"wgshift/internal/config"
)

// PeerStatus contains only public telemetry (FR-020).
type PeerStatus struct {
	Endpoint       string
	Handshake      time.Time
	Sent, Received int64
	Keepalive      int
}

// FR-027: only imported global IPv6 addresses compete with the pool.
func importedGlobal(ip netip.Addr) bool {
	return ip.Is6() && ip.As16()[0]>>5 == 1 // 2000::/3
}

// FR-018: the private runtime file also identifies the session during recovery.
type tunnelManager struct{}

func tunnelPath(dir, name string) (string, error) {
	if !config.ValidTunnelName(name) {
		return "", errors.New("invalid WireGuard tunnel name")
	}
	return filepath.Abs(filepath.Join(dir, "tunnel", name+".conf"))
}

func (tunnelManager) TunnelUp(ctx context.Context, dir, name, data string) (bool, error) {
	path, err := tunnelPath(dir, name)
	if err != nil {
		return false, err
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return false, err
	}
	for _, iface := range ifaces {
		if strings.EqualFold(iface.Name, name) {
			return false, &Error{Code: "start_failed", Message: "WireGuard interface already exists; stop it before starting wgshift"}
		}
	}
	if err := preflightTunnel(name); err != nil {
		return false, err
	}
	if err := config.WriteTunnelFile(path, data); err != nil {
		return false, err
	}
	// Never forward command output: parse errors may echo key material.
	if err := startTunnel(ctx, path); err != nil {
		if ErrorCode(err) != "" {
			return true, err
		}
		return true, &Error{Code: "start_failed", Message: "WireGuard could not start the imported tunnel"}
	}
	if err := waitTunnel(ctx, func() bool {
		iface, err := net.InterfaceByName(name)
		return err == nil && iface.Flags&net.FlagUp != 0 && tunnelReady(ctx, name)
	}); err != nil {
		return true, &Error{Code: CodeInterfaceMissing, Message: "WireGuard interface did not become ready"}
	}
	return true, prepareTunnelSource(name, data)
}

func waitTunnel(ctx context.Context, ready func() bool) error {
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for ctx.Err() == nil {
		if ready() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
	return ctx.Err()
}

func (tunnelManager) TunnelDown(ctx context.Context, dir, name string) error {
	path, err := tunnelPath(dir, name)
	if err != nil {
		return err
	}
	if err := stopTunnel(ctx, name, path); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
