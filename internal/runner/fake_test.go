package runner

import (
	"context"
	"errors"
	"net/netip"
	"sync"
	"testing"
)

func TestFakeRunner_RecordsAndErrors_T005(t *testing.T) {
	ctx := context.Background()
	addr := netip.MustParsePrefix("2001:db8:abcd:1200::1/64")
	route := Route{
		Dst:    netip.MustParsePrefix("::/0"),
		Dev:    "wg0",
		Via:    netip.MustParseAddr("fe80::1"),
		Metric: 100,
	}

	f := &Fake{}
	if err := f.AddAddress(ctx, "lo", addr); err != nil {
		t.Fatalf("AddAddress: %v", err)
	}
	if err := f.DeleteAddress(ctx, "lo", addr); err != nil {
		t.Fatalf("DeleteAddress: %v", err)
	}
	if err := f.AddRoute(ctx, route); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	if err := f.DeleteRoute(ctx, route); err != nil {
		t.Fatalf("DeleteRoute: %v", err)
	}
	if ok, err := f.InterfaceExists("wg0"); err != nil || !ok {
		t.Fatalf("InterfaceExists(wg0) = %v, %v; want true, nil", ok, err)
	}
	if name, err := f.LoopbackInterface(); err != nil || name != "lo" {
		t.Fatalf("LoopbackInterface() = %q, %v; want lo, nil", name, err)
	}

	calls := f.Calls()
	wantOps := []Op{
		OpAddAddress, OpDeleteAddress, OpAddRoute, OpDeleteRoute,
		OpInterfaceExists, OpLoopback,
	}
	if len(calls) != len(wantOps) {
		t.Fatalf("len(Calls) = %d; want %d", len(calls), len(wantOps))
	}
	for i, want := range wantOps {
		if calls[i].Op != want {
			t.Errorf("calls[%d].Op = %q; want %q", i, calls[i].Op, want)
		}
	}
	if calls[0].Iface != "lo" || calls[0].Addr != addr {
		t.Errorf("calls[0] = %+v", calls[0])
	}
	if calls[2].Route != route {
		t.Errorf("calls[2].Route = %+v; want %+v", calls[2].Route, route)
	}
	if calls[4].Iface != "wg0" {
		t.Errorf("calls[4].Iface = %q; want wg0", calls[4].Iface)
	}

	calls[0].Iface = "mutated"
	if got := f.Calls()[0].Iface; got != "lo" {
		t.Fatalf("Calls returned shared slice: %q", got)
	}
}

func TestFakeRunner_ConfiguredErrors_T005(t *testing.T) {
	ctx := context.Background()
	addr := netip.MustParsePrefix("2001:db8::1/64")
	route := Route{Dst: netip.MustParsePrefix("2001:db8::/64"), Dev: "wg0"}
	sentinel := errors.New("failed")

	tests := []struct {
		name string
		fake *Fake
		call func(*Fake) error
	}{
		{
			name: "add address",
			fake: &Fake{AddAddressErr: sentinel},
			call: func(f *Fake) error { return f.AddAddress(ctx, "lo", addr) },
		},
		{
			name: "delete address",
			fake: &Fake{DeleteAddressErr: sentinel},
			call: func(f *Fake) error { return f.DeleteAddress(ctx, "lo", addr) },
		},
		{
			name: "add route",
			fake: &Fake{AddRouteErr: sentinel},
			call: func(f *Fake) error { return f.AddRoute(ctx, route) },
		},
		{
			name: "delete route",
			fake: &Fake{DeleteRouteErr: sentinel},
			call: func(f *Fake) error { return f.DeleteRoute(ctx, route) },
		},
		{
			name: "interface exists",
			fake: &Fake{InterfaceExistsErr: sentinel},
			call: func(f *Fake) error {
				ok, err := f.InterfaceExists("wg0")
				if ok {
					t.Errorf("InterfaceExists ok = true on error")
				}
				return err
			},
		},
		{
			name: "loopback",
			fake: &Fake{LoopbackErr: sentinel},
			call: func(f *Fake) error {
				name, err := f.LoopbackInterface()
				if name != "" {
					t.Errorf("LoopbackInterface name = %q on error", name)
				}
				return err
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(tc.fake); !errors.Is(err, sentinel) {
				t.Fatalf("err = %v; want %v", err, sentinel)
			}
			if calls := tc.fake.Calls(); len(calls) != 1 {
				t.Fatalf("len(Calls) = %d; want 1", len(calls))
			}
		})
	}
}

func TestFakeRunner_InterfacesAndLoopbackOverride_T005(t *testing.T) {
	f := &Fake{
		Interfaces:   map[string]bool{"wg0": true, "wg1": false},
		LoopbackName: "Loopback Pseudo-Interface 1",
	}
	if ok, err := f.InterfaceExists("wg0"); err != nil || !ok {
		t.Fatalf("InterfaceExists(wg0) = %v, %v; want true, nil", ok, err)
	}
	if ok, err := f.InterfaceExists("wg1"); err != nil || ok {
		t.Fatalf("InterfaceExists(wg1) = %v, %v; want false, nil", ok, err)
	}
	if ok, err := f.InterfaceExists("missing0"); err != nil || ok {
		t.Fatalf("InterfaceExists(missing0) = %v, %v; want false, nil", ok, err)
	}
	name, err := f.LoopbackInterface()
	if err != nil || name != "Loopback Pseudo-Interface 1" {
		t.Fatalf("LoopbackInterface() = %q, %v", name, err)
	}
}

func TestFakeRunner_ErrFuncPerCall_T005(t *testing.T) {
	ctx := context.Background()
	r1 := Route{Dst: netip.MustParsePrefix("2001:db8:1::/64"), Dev: "wg0"}
	r2 := Route{Dst: netip.MustParsePrefix("2001:db8:2::/64"), Dev: "wg0"}
	sentinel := errors.New("second route failed")

	f := &Fake{}
	f.ErrFunc = func(op Op, n int) error {
		if op == OpAddRoute && n == 2 {
			return sentinel
		}
		return nil
	}
	if err := f.AddRoute(ctx, r1); err != nil {
		t.Fatalf("AddRoute #1: %v", err)
	}
	if err := f.AddRoute(ctx, r2); !errors.Is(err, sentinel) {
		t.Fatalf("AddRoute #2 = %v; want %v", err, sentinel)
	}
	if err := f.AddRoute(ctx, r1); err != nil {
		t.Fatalf("AddRoute #3: %v", err)
	}
	if err := f.DeleteRoute(ctx, r1); err != nil {
		t.Fatalf("DeleteRoute should use its own count: %v", err)
	}
	if calls := f.Calls(); len(calls) != 4 {
		t.Fatalf("len(Calls) = %d; want 4", len(calls))
	}

	f.Reset()
	if calls := f.Calls(); len(calls) != 0 {
		t.Fatalf("len(Calls) after Reset = %d; want 0", len(calls))
	}
	if err := f.AddRoute(ctx, r1); err != nil {
		t.Fatalf("AddRoute after Reset = %v; want nil (count restarts)", err)
	}
}

func TestFakeRunner_ConcurrentCalls_T005(t *testing.T) {
	ctx := context.Background()
	addr := netip.MustParsePrefix("2001:db8::1/64")
	route := Route{Dst: netip.MustParsePrefix("2001:db8::/64"), Dev: "wg0"}

	f := &Fake{}
	const workers, iterations = 8, 25
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_ = f.AddAddress(ctx, "lo", addr)
				_ = f.DeleteAddress(ctx, "lo", addr)
				_ = f.AddRoute(ctx, route)
				_ = f.DeleteRoute(ctx, route)
				_, _ = f.InterfaceExists("lo")
				_, _ = f.LoopbackInterface()
				_ = f.Calls()
			}
		}()
	}
	wg.Wait()
	if got, want := len(f.Calls()), workers*iterations*6; got != want {
		t.Fatalf("len(Calls) = %d; want %d", got, want)
	}
}
