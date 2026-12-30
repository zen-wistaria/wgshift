package runner

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"wgshift/internal/dnsproxy"

	"github.com/miekg/dns"
)

func systemDNS() ([]netip.Addr, error) {
	path := "/etc/resolv.conf"
	if usesResolved() {
		if target, err := filepath.EvalSymlinks(path); err == nil && target == "/run/systemd/resolve/stub-resolv.conf" {
			path = "/run/systemd/resolve/resolv.conf"
		}
	}
	cfg, err := dns.ClientConfigFromFile(path)
	if err != nil {
		return nil, err
	}
	var servers []netip.Addr
	for _, s := range cfg.Servers {
		if a, err := netip.ParseAddr(s); err == nil {
			servers = append(servers, a)
		}
	}
	return servers, nil
}

func usesResolved() bool {
	_, err := os.Stat("/run/systemd/resolve")
	_, lookErr := exec.LookPath("resolvectl")
	return err == nil && lookErr == nil
}

func checkDNSManager() error {
	if usesResolved() {
		return nil
	}
	_, err := exec.LookPath("resolvconf")
	return err
}

func applyDNS(ctx context.Context, id, iface string, names, search []string) error {
	if usesResolved() {
		if err := exec.CommandContext(ctx, "resolvectl", "dns", iface, dnsproxy.Loopback).Run(); err != nil {
			return err
		}
		args := []string{"domain", iface, "~."}
		for _, suffix := range search {
			if strings.HasPrefix(suffix, "-") {
				return errors.New("invalid DNS search domain")
			}
			args = append(args, suffix)
		}
		return exec.CommandContext(ctx, "resolvectl", args...).Run()
	}
	// Like wg-quick, use the system resolvconf manager. The private record
	// identifies this session and restores previous nameservers on removal.
	cmd := exec.CommandContext(ctx, "resolvconf", "-a", "lo."+id, "-m", "0", "-x")
	input := "nameserver " + dnsproxy.Loopback + "\n"
	if len(search) > 0 {
		input += "search " + strings.Join(search, " ") + "\n"
	}
	cmd.Stdin = strings.NewReader(input)
	return cmd.Run()
}

func (IPRunner) RemoveDNS(ctx context.Context, id, iface string) error {
	if usesResolved() {
		exists, err := interfaceExists(iface)
		if err != nil || !exists {
			return err
		}
		return exec.CommandContext(ctx, "resolvectl", "revert", iface).Run()
	}
	return exec.CommandContext(ctx, "resolvconf", "-d", "lo."+id, "-f").Run()
}
