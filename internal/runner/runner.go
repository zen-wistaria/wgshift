// Package runner wraps the OS network operations required by run, rotation,
// and cleanup: IPv6 addresses on the configured interface and routes via
// Netlink (Linux) or netsh (Windows) (FR-006, NFR-004, NFR-005).
//
// Commands are built as argument slices and executed with
// exec.CommandContext without a shell. Inputs are validated with net/netip and
// conservative interface-name rules before any command is constructed.
package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/netip"
	"os/exec"
	"strconv"
	"strings"
	"unicode/utf8"

	"wgshift/internal/config"
)

// Error codes emitted by the runner (PRD §10).
const (
	CodePermissionDenied = "permission_denied"
	CodeInterfaceMissing = "interface_missing"
)

// Error is a domain error carrying a stable error code (PRD §10).
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// ErrorCode returns the error's stable code.
func (e *Error) ErrorCode() string { return e.Code }

// ErrorCode returns the domain error code of err, or "" if err is not an
// *Error.
func ErrorCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// Route is an IPv6 route passed to the OS. A zero Via means no gateway; a
// zero Metric means the OS default (E-02).
type Route struct {
	Dst    netip.Prefix
	Dev    string
	Via    netip.Addr
	Metric int
}

// Runner is the OS network adapter used by run, rotation, and cleanup
// (FR-004, FR-005, NFR-005). Implementations never invoke a shell.
type Runner interface {
	// FR-018: owned signals whether rollback is needed, even on readiness failure.
	TunnelUp(ctx context.Context, dir, name, data string) (owned bool, err error)
	TunnelDown(ctx context.Context, dir, name string) error
	AddAddress(ctx context.Context, iface string, addr netip.Prefix) error
	DeleteAddress(ctx context.Context, iface string, addr netip.Prefix) error
	RouteExists(route Route) (bool, error)
	AddRoute(ctx context.Context, route Route) error
	DeleteRoute(ctx context.Context, route Route) error
	InterfaceExists(name string) (bool, error)
	// LoopbackInterface cleans up legacy sessions without active_address_dev (FR-011).
	LoopbackInterface() (string, error)
	// FR-012: cleanup detaches resolver policy before closing the proxy.
	StartDNS(cfg config.Config) (io.Closer, error)
	ApplyDNS(ctx context.Context, id string, cfg config.Config) error
	RemoveDNS(ctx context.Context, id, iface string) error
	// UnblockHost removes the wgshift-owned entry for host; an absent entry
	// counts as clean (FR-012, R-4).
	UnblockHost(ctx context.Context, host string) error
}

const maxStderrLen = 512

// validInterfaceName applies a conservative allowlist so a name cannot become
// an option or carry shell metacharacters. Internal single spaces are allowed
// for Windows interface names (T-006); option-looking tokens are rejected.
func validInterfaceName(name string) bool {
	if len(name) == 0 || len(name) > 255 {
		return false
	}
	if name == "." || name == ".." || name[0] == '-' || name[0] == ' ' ||
		name[len(name)-1] == ' ' {
		return false
	}
	prevSpace := false
	tokenStart := true
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == ' ' {
			if prevSpace {
				return false
			}
			prevSpace = true
			tokenStart = true
			continue
		}
		if tokenStart && c == '-' {
			return false
		}
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z',
			c >= '0' && c <= '9', c == '_', c == '-', c == '.':
		default:
			return false
		}
		prevSpace = false
		tokenStart = false
	}
	return true
}

func requireInterface(name string) error {
	ok, err := interfaceExists(name)
	if err != nil {
		return err
	}
	if !ok {
		return &Error{
			Code:    CodeInterfaceMissing,
			Message: fmt.Sprintf("interface %q not found", name),
		}
	}
	return nil
}

// mapDeleteError reports an absent interface or an item already gone from an
// existing interface as fs.ErrNotExist so cleanup can treat it as clean (R-4).
func mapDeleteError(ctx context.Context, err error, exists func() (bool, error)) error {
	if err == nil {
		return nil
	}
	if ErrorCode(err) == CodeInterfaceMissing {
		return fmt.Errorf("%w: %w", err, fs.ErrNotExist)
	}
	var exitErr *exec.ExitError
	if ctx.Err() != nil || !errors.As(err, &exitErr) {
		return err
	}
	present, checkErr := exists()
	if checkErr == nil && !present {
		return fmt.Errorf("%w: %w", err, fs.ErrNotExist)
	}
	return err
}

func addressExists(name string, addr netip.Prefix) (bool, error) {
	ok, err := interfaceExists(name)
	if err != nil || !ok {
		return false, err
	}
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return false, err
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return false, err
	}
	want := addr.Addr()
	for _, a := range addrs {
		var ip net.IP
		switch v := a.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip == nil {
			continue
		}
		got, ok := netip.AddrFromSlice(ip)
		if ok && got.Unmap() == want {
			return true, nil
		}
	}
	return false, nil
}

func validateAddress(addr netip.Prefix) error {
	if !addr.IsValid() {
		return errors.New("invalid IPv6 address")
	}
	a := addr.Addr()
	if !a.Is6() || a.Is4In6() {
		return fmt.Errorf("address must be IPv6: %s", addr)
	}
	if addr.Bits() < 1 || addr.Bits() > 128 {
		return fmt.Errorf("invalid address prefix length: %s", addr)
	}
	if a.Zone() != "" {
		return fmt.Errorf("address must not contain a zone: %s", addr)
	}
	if a.IsUnspecified() || a.IsMulticast() || a.IsLoopback() ||
		a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast() ||
		a.IsInterfaceLocalMulticast() {
		return fmt.Errorf("address must be global unicast: %s", addr)
	}
	return nil
}

func validRoutePrefix(p netip.Prefix) bool {
	if !p.IsValid() {
		return false
	}
	a := p.Addr()
	if !a.Is6() || a.Is4In6() || a.Zone() != "" {
		return false
	}
	return p.Masked() == p
}

func validGateway(a netip.Addr) bool {
	return a.IsValid() && a.Is6() && !a.Is4In6() && a.Zone() == "" &&
		!a.IsUnspecified() && !a.IsMulticast()
}

func validateRoute(r Route) error {
	if !validRoutePrefix(r.Dst) {
		return fmt.Errorf("invalid route dst: %q", r.Dst)
	}
	if !validInterfaceName(r.Dev) {
		return fmt.Errorf("unsafe or invalid route dev: %q", r.Dev)
	}
	if r.Via.IsValid() && !validGateway(r.Via) {
		return fmt.Errorf("invalid route via: %q", r.Via)
	}
	if r.Metric != 0 && (r.Metric < 1 || r.Metric > 9999) {
		return fmt.Errorf("route metric must be 0 or 1..9999: %d", r.Metric)
	}
	return nil
}

// addrArgs builds the argument slice for ip -6 addr add/del (T-005).
func addrArgs(verb, iface string, addr netip.Prefix) ([]string, error) {
	if verb != "add" && verb != "del" {
		return nil, fmt.Errorf("unknown addr operation: %q", verb)
	}
	if err := validateAddress(addr); err != nil {
		return nil, err
	}
	if !validInterfaceName(iface) {
		return nil, fmt.Errorf("unsafe or invalid interface name: %q", iface)
	}
	return []string{"-6", "addr", verb, addr.String(), "dev", iface}, nil
}

// routeArgs builds the argument slice for ip -6 route add/del (T-005).
func routeArgs(verb string, r Route) ([]string, error) {
	if verb != "add" && verb != "del" {
		return nil, fmt.Errorf("unknown route operation: %q", verb)
	}
	if err := validateRoute(r); err != nil {
		return nil, err
	}
	args := []string{"-6", "route", verb, r.Dst.String(), "dev", r.Dev}
	if r.Via.IsValid() {
		args = append(args, "via", r.Via.String())
	}
	if r.Metric != 0 {
		args = append(args, "metric", strconv.Itoa(r.Metric))
	}
	return args, nil
}

func interfaceExists(name string) (bool, error) {
	if !validInterfaceName(name) {
		return false, nil
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return false, fmt.Errorf("list interfaces: %w", err)
	}
	for _, iface := range ifaces {
		if iface.Name == name {
			return true, nil
		}
	}
	return false, nil
}

func loopbackInterface() (string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("list interfaces: %w", err)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			return iface.Name, nil
		}
	}
	return "", errors.New("loopback interface not found")
}

// commandError formats a failed OS command with its stderr, truncated so a
// noisy command cannot flood operator output.
func commandError(name string, args []string, err error, stderr string) error {
	cmd := name + " " + strings.Join(args, " ")
	msg := strings.TrimSpace(stderr)
	if msg == "" {
		return fmt.Errorf("%s: %w", cmd, err)
	}
	return fmt.Errorf("%s: %w: %s", cmd, err, truncateOutput(msg))
}

func truncateOutput(s string) string {
	if len(s) <= maxStderrLen {
		return s
	}
	cut := maxStderrLen
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "... (truncated)"
}
