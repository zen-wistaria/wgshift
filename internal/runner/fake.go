package runner

import (
	"context"
	"io"
	"net/netip"
	"sync"

	"wgshift/internal/config"
)

// Op identifies a Runner method recorded by Fake.
type Op string

const (
	OpTunnelUp        Op = "tunnel_up"
	OpTunnelDown      Op = "tunnel_down"
	OpAddAddress      Op = "add_address"
	OpDeleteAddress   Op = "delete_address"
	OpAddRoute        Op = "add_route"
	OpDeleteRoute     Op = "delete_route"
	OpInterfaceExists Op = "interface_exists"
	OpLoopback        Op = "loopback_interface"
	OpDNSStart        Op = "dns_start"
	OpDNSApply        Op = "dns_apply"
	OpDNSRemove       Op = "dns_remove"
	OpUnblockHost     Op = "unblock_host"
)

// Call is one operation recorded by Fake. Fields not relevant to Op are zero.
type Call struct {
	Op    Op
	Iface string
	Addr  netip.Prefix
	Route Route
	Host  string
}

// Fake is an in-memory Runner for daemon tests. It records every call and
// returns configurable errors per operation. The zero value is ready to use;
// LoopbackInterface defaults to "lo" and InterfaceExists defaults to true.
type Fake struct {
	mu sync.Mutex

	AddAddressErr      error
	DeleteAddressErr   error
	AddRouteErr        error
	DeleteRouteErr     error
	InterfaceExistsErr error
	LoopbackErr        error

	UnblockHostErr error

	// LoopbackName overrides the name returned by LoopbackInterface (default
	// "lo").
	LoopbackName string
	// Interfaces, when non-nil, maps interface names to their existence; names
	// absent from the map do not exist.
	Interfaces map[string]bool
	// ErrFunc, when non-nil, runs for every operation after it is recorded. n
	// is the 1-based call count for op. A non-nil result overrides the
	// per-operation error field, allowing tests to fail only the Nth call.
	// ErrFunc must not call back into Fake.
	ErrFunc func(op Op, n int) error

	calls  []Call
	counts map[Op]int
}

var _ Runner = (*Fake)(nil)

func (f *Fake) record(c Call, staticErr *error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, c)
	if f.counts == nil {
		f.counts = make(map[Op]int)
	}
	f.counts[c.Op]++
	if f.ErrFunc != nil {
		if err := f.ErrFunc(c.Op, f.counts[c.Op]); err != nil {
			return err
		}
	}
	if staticErr != nil {
		return *staticErr
	}
	return nil
}

func (f *Fake) TunnelUp(ctx context.Context, dir, name, data string) (bool, error) {
	if err := f.record(Call{Op: OpTunnelUp, Iface: name}, nil); err != nil {
		return false, err
	}
	if f.Interfaces != nil && !f.Interfaces[name] {
		return true, &Error{Code: CodeInterfaceMissing, Message: "tunnel not ready"}
	}
	return true, nil
}
func (f *Fake) TunnelDown(ctx context.Context, dir, name string) error {
	return f.record(Call{Op: OpTunnelDown, Iface: name}, nil)
}

func (f *Fake) AddAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	return f.record(Call{Op: OpAddAddress, Iface: iface, Addr: addr}, &f.AddAddressErr)
}

func (f *Fake) DeleteAddress(ctx context.Context, iface string, addr netip.Prefix) error {
	return f.record(Call{Op: OpDeleteAddress, Iface: iface, Addr: addr}, &f.DeleteAddressErr)
}

func (*Fake) RouteExists(Route) (bool, error) { return false, nil }

func (f *Fake) AddRoute(ctx context.Context, route Route) error {
	return f.record(Call{Op: OpAddRoute, Route: route}, &f.AddRouteErr)
}

func (f *Fake) DeleteRoute(ctx context.Context, route Route) error {
	return f.record(Call{Op: OpDeleteRoute, Route: route}, &f.DeleteRouteErr)
}

func (f *Fake) InterfaceExists(name string) (bool, error) {
	if err := f.record(Call{Op: OpInterfaceExists, Iface: name}, &f.InterfaceExistsErr); err != nil {
		return false, err
	}
	f.mu.Lock()
	interfaces := f.Interfaces
	f.mu.Unlock()
	if interfaces == nil {
		return true, nil
	}
	return interfaces[name], nil
}

func (f *Fake) StartDNS(cfg config.Config) (io.Closer, error) {
	return nil, f.record(Call{Op: OpDNSStart}, nil)
}
func (f *Fake) ApplyDNS(ctx context.Context, id string, cfg config.Config) error {
	return f.record(Call{Op: OpDNSApply, Iface: cfg.Interface, Host: id}, nil)
}
func (f *Fake) RemoveDNS(ctx context.Context, id, iface string) error {
	return f.record(Call{Op: OpDNSRemove, Iface: iface, Host: id}, nil)
}

func (f *Fake) UnblockHost(ctx context.Context, host string) error {
	return f.record(Call{Op: OpUnblockHost, Host: host}, &f.UnblockHostErr)
}

func (f *Fake) LoopbackInterface() (string, error) {
	if err := f.record(Call{Op: OpLoopback}, &f.LoopbackErr); err != nil {
		return "", err
	}
	f.mu.Lock()
	name := f.LoopbackName
	f.mu.Unlock()
	if name == "" {
		name = "lo"
	}
	return name, nil
}

// Calls returns a copy of the recorded operations in call order.
func (f *Fake) Calls() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Call(nil), f.calls...)
}

// Reset clears recorded calls and per-operation call counts.
func (f *Fake) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = nil
	f.counts = nil
}
