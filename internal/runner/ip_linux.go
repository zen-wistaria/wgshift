//go:build linux

package runner

import (
	"bytes"
	"context"
	"encoding/hex"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// IPRunner is the Linux iproute2 Runner (FR-006, NFR-004, NFR-005).
type IPRunner struct {
	exec func(ctx context.Context, args []string) error
	hostBlocker
	tunnelManager
}

// New returns the Linux runner that executes ip -6 with separate arguments.
func New() Runner { return IPRunner{} }

func (r IPRunner) run(ctx context.Context, args []string) error {
	if r.exec != nil {
		return r.exec(ctx, args)
	}
	return runIP(ctx, args)
}

// CheckPrivilege returns error[permission_denied] when the process is not root
// (FR-006).
func CheckPrivilege() error { return checkEuid(os.Geteuid()) }

func checkEuid(euid int) error {
	if euid != 0 {
		return &Error{Code: CodePermissionDenied, Message: "network commands require root privileges"}
	}
	return nil
}

func (r IPRunner) AddAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	return r.runAddr(ctx, "add", iface, addr)
}

func (r IPRunner) DeleteAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	err := r.runAddr(ctx, "del", iface, addr)
	return mapDeleteError(ctx, err, func() (bool, error) { return addressExists(iface, addr) })
}

func (r IPRunner) runAddr(ctx context.Context, verb, iface string, addr netip.Prefix) error {
	args, err := addrArgs(verb, iface, addr)
	if err != nil {
		return err
	}
	if err := requireInterface(iface); err != nil {
		return err
	}
	return r.run(ctx, args)
}

func (r IPRunner) AddRoute(ctx context.Context, route Route) error {
	return r.runRoute(ctx, "add", route)
}

func (r IPRunner) DeleteRoute(ctx context.Context, route Route) error {
	err := r.runRoute(ctx, "del", route)
	return mapDeleteError(ctx, err, func() (bool, error) { return routeExists(route) })
}

func routeExists(route Route) (bool, error) {
	ok, err := interfaceExists(route.Dev)
	if err != nil || !ok {
		return false, err
	}
	data, err := os.ReadFile("/proc/net/ipv6_route")
	if err != nil {
		return false, err
	}
	dst := route.Dst.Masked()
	wantDst := hex.EncodeToString(dst.Addr().AsSlice())
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 10 || strings.Join(fields[9:], " ") != route.Dev {
			continue
		}
		if !strings.EqualFold(fields[0], wantDst) {
			continue
		}
		bits, err := strconv.ParseUint(fields[1], 16, 8)
		if err != nil || int(bits) != dst.Bits() {
			continue
		}
		if route.Via.IsValid() {
			viaAddr := route.Via.As16()
			via := hex.EncodeToString(viaAddr[:])
			if !strings.EqualFold(fields[4], via) {
				continue
			}
		} else if fields[4] != strings.Repeat("0", 32) {
			continue
		}
		return true, nil
	}
	return false, nil
}

func (r IPRunner) runRoute(ctx context.Context, verb string, route Route) error {
	args, err := routeArgs(verb, route)
	if err != nil {
		return err
	}
	if err := requireInterface(route.Dev); err != nil {
		return err
	}
	return r.run(ctx, args)
}

func (IPRunner) InterfaceExists(name string) (bool, error) {
	return interfaceExists(name)
}

func (IPRunner) LoopbackInterface() (string, error) {
	return loopbackInterface()
}

func runIP(ctx context.Context, args []string) error {
	cmd := exec.CommandContext(ctx, "ip", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return commandError("ip", args, err, stderr.String())
	}
	return nil
}
