//go:build linux

package runner

import (
	"bytes"
	"context"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
)

// IPRunner is the Linux iproute2 Runner (FR-006, NFR-004, NFR-005).
type IPRunner struct{}

// New returns the Linux runner that executes ip -6 with separate arguments.
func New() Runner { return IPRunner{} }

// CheckPrivilege returns error[permission_denied] when the process is not root
// (FR-006).
func CheckPrivilege() error { return checkEuid(os.Geteuid()) }

func checkEuid(euid int) error {
	if euid != 0 {
		return &Error{Code: CodePermissionDenied, Message: "perintah jaringan membutuhkan hak root"}
	}
	return nil
}

func (IPRunner) AddAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	return runAddr(ctx, "add", iface, addr)
}

func (IPRunner) DeleteAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	return runAddr(ctx, "del", iface, addr)
}

func runAddr(ctx context.Context, verb, iface string, addr netip.Prefix) error {
	args, err := addrArgs(verb, iface, addr)
	if err != nil {
		return err
	}
	if err := requireInterface(iface); err != nil {
		return err
	}
	return runIP(ctx, args)
}

func (IPRunner) AddRoute(ctx context.Context, route Route) error {
	return runRoute(ctx, "add", route)
}

func (IPRunner) DeleteRoute(ctx context.Context, route Route) error {
	return runRoute(ctx, "del", route)
}

func runRoute(ctx context.Context, verb string, route Route) error {
	args, err := routeArgs(verb, route)
	if err != nil {
		return err
	}
	if err := requireInterface(route.Dev); err != nil {
		return err
	}
	return runIP(ctx, args)
}

func requireInterface(name string) error {
	ok, err := interfaceExists(name)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{
			Code:    CodeInterfaceMissing,
			Message: fmt.Sprintf("interface %q tidak ditemukan", name),
		}
	}
	return nil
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
