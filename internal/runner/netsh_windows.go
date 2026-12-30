//go:build windows

package runner

import (
	"bytes"
	"context"
	"fmt"
	"net/netip"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// NetshRunner is the Windows netsh Runner (FR-006, NFR-004, NFR-005).
type NetshRunner struct {
	exec func(ctx context.Context, args []string) error
	hostBlocker
	tunnelManager
}

// New returns the Windows runner that executes netsh with separate arguments.
func New() Runner { return NetshRunner{exec: runNetsh} }

// CheckPrivilege returns error[permission_denied] when the process token is
// not elevated (FR-006).
func CheckPrivilege() error {
	return checkElevated(windows.GetCurrentProcessToken().IsElevated())
}

func checkElevated(elevated bool) error {
	if !elevated {
		return &Error{Code: CodePermissionDenied, Message: "network commands require administrator privileges"}
	}
	return nil
}

func (r NetshRunner) run(ctx context.Context, args []string) error {
	if r.exec != nil {
		return r.exec(ctx, args)
	}
	return runNetsh(ctx, args)
}

func (r NetshRunner) AddAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	return r.runAddr(ctx, "add", iface, addr)
}

func (r NetshRunner) DeleteAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	err := r.runAddr(ctx, "delete", iface, addr)
	return mapDeleteError(ctx, err, func() (bool, error) { return addressExists(iface, addr) })
}

func (r NetshRunner) runAddr(ctx context.Context, verb, iface string, addr netip.Prefix) error {
	args, err := netshAddrArgs(verb, iface, addr)
	if err != nil {
		return err
	}
	if err := requireInterface(iface); err != nil {
		return err
	}
	return r.run(ctx, args)
}

func (r NetshRunner) AddRoute(ctx context.Context, route Route) error {
	return r.runRoute(ctx, "add", route)
}

func (r NetshRunner) DeleteRoute(ctx context.Context, route Route) error {
	err := r.runRoute(ctx, "delete", route)
	return mapDeleteError(ctx, err, func() (bool, error) { return routeExists(route) })
}

func (NetshRunner) RouteExists(route Route) (bool, error) { return routeExists(route) }

func routeExists(route Route) (bool, error) {
	luid, err := interfaceLUID(route.Dev)
	if err != nil || luid == 0 {
		return false, err
	}
	var table *windows.MibIpForwardTable2
	if err := windows.GetIpForwardTable2(uint16(windows.AF_INET6), &table); err != nil {
		return false, err
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	dst := route.Dst.Masked()
	wantDst := dst.Addr().As16()
	for _, row := range table.Rows() {
		if row.InterfaceLuid != luid || int(row.DestinationPrefix.PrefixLength) != dst.Bits() {
			continue
		}
		prefix := (*windows.RawSockaddrInet6)(unsafe.Pointer(&row.DestinationPrefix.Prefix))
		if prefix.Family != windows.AF_INET6 || prefix.Addr != wantDst {
			continue
		}
		if route.Via.IsValid() {
			next := (*windows.RawSockaddrInet6)(unsafe.Pointer(&row.NextHop))
			if next.Family != windows.AF_INET6 || next.Addr != route.Via.As16() {
				continue
			}
		}
		return true, nil
	}
	return false, nil
}

func interfaceLUID(name string) (uint64, error) {
	var table *windows.MibIfTable2
	if err := windows.GetIfTable2Ex(windows.MibIfTableNormal, &table); err != nil {
		return 0, err
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))
	for _, row := range unsafe.Slice(&table.Table[0], table.NumEntries) {
		if windows.UTF16ToString(row.Alias[:]) == name {
			return row.InterfaceLuid, nil
		}
	}
	return 0, nil
}

func (r NetshRunner) runRoute(ctx context.Context, verb string, route Route) error {
	args, err := netshRouteArgs(verb, route)
	if err != nil {
		return err
	}
	if err := requireInterface(route.Dev); err != nil {
		return err
	}
	return r.run(ctx, args)
}

func (r NetshRunner) InterfaceExists(name string) (bool, error) {
	return interfaceExists(name)
}

func (r NetshRunner) LoopbackInterface() (string, error) {
	return loopbackInterface()
}

// netshAddrArgs builds the netsh interface ipv6 add/delete address arguments
// (PRD §10, T-006). netsh delete address accepts only the address without a
// prefix length, while add address takes address/prefix. store=active keeps
// changes out of the persistent store.
func netshAddrArgs(verb, iface string, addr netip.Prefix) ([]string, error) {
	if verb != "add" && verb != "delete" {
		return nil, fmt.Errorf("unknown address operation: %q", verb)
	}
	if err := validateAddress(addr); err != nil {
		return nil, err
	}
	if !validInterfaceName(iface) {
		return nil, fmt.Errorf("unsafe or invalid interface name: %q", iface)
	}
	addrText := addr.String()
	if verb == "delete" {
		addrText = addr.Addr().String()
	}
	return []string{"interface", "ipv6", verb, "address", iface, addrText, "store=active"}, nil
}

// netshRouteArgs builds the netsh interface ipv6 add/delete route arguments
// (PRD §10, T-006). delete route does not accept metric, so add and delete
// match on prefix, interface, and optional nexthop; store=active keeps changes
// out of the persistent store.
func netshRouteArgs(verb string, route Route) ([]string, error) {
	if verb != "add" && verb != "delete" {
		return nil, fmt.Errorf("unknown route operation: %q", verb)
	}
	if err := validateRoute(route); err != nil {
		return nil, err
	}
	args := []string{"interface", "ipv6", verb, "route", route.Dst.String(), route.Dev}
	if route.Via.IsValid() {
		args = append(args, "nexthop="+route.Via.String())
	}
	if verb == "add" && route.Metric != 0 {
		args = append(args, "metric="+strconv.Itoa(route.Metric))
	}
	args = append(args, "store=active")
	return args, nil
}

func runNetsh(ctx context.Context, args []string) error {
	cmd := exec.CommandContext(ctx, "netsh", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return commandError("netsh", args, err, stderr.String())
	}
	return nil
}
