//go:build integration && windows

package runner

import (
	"context"
	"net/netip"
	"os/exec"
	"testing"
)

func TestIntegrationNetshRunner_T006(t *testing.T) {
	if err := CheckPrivilege(); err != nil {
		t.Skipf("netsh integration requires administrator privileges: %v", err)
	}
	if _, err := exec.LookPath("netsh"); err != nil {
		t.Skipf("netsh not available: %v", err)
	}

	r := New()
	ctx := context.Background()
	lo, err := r.LoopbackInterface()
	if err != nil {
		t.Skipf("loopback interface not found: %v", err)
	}
	if ok, err := r.InterfaceExists(lo); err != nil || !ok {
		t.Skipf("InterfaceExists(%q) = %v, %v", lo, ok, err)
	}

	t.Run("addresses /64 and /62", func(t *testing.T) {
		cases := []struct {
			name string
			cidr string
		}{
			{"64", "2001:db8:1:1::1/64"},
			{"62", "2001:db8:2::1/62"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				addr := netip.MustParsePrefix(tc.cidr)
				t.Cleanup(func() {
					_ = r.DeleteAddress(context.Background(), lo, addr)
				})
				_ = r.DeleteAddress(ctx, lo, addr)
				if err := r.AddAddress(ctx, lo, addr); err != nil {
					t.Fatalf("add address %s: %v", addr, err)
				}
				if err := r.DeleteAddress(ctx, lo, addr); err != nil {
					t.Fatalf("delete address %s: %v", addr, err)
				}
			})
		}
	})

	t.Run("route /64 dan /62", func(t *testing.T) {
		cases := []struct {
			name string
			dst  string
		}{
			{"64", "2001:db8:5::/64"},
			{"62", "2001:db8:4::/62"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				route := Route{Dst: netip.MustParsePrefix(tc.dst), Dev: lo}
				t.Cleanup(func() {
					_ = r.DeleteRoute(context.Background(), route)
				})
				_ = r.DeleteRoute(ctx, route)
				if err := r.AddRoute(ctx, route); err != nil {
					t.Fatalf("tambah route %s: %v", route.Dst, err)
				}
				if err := r.DeleteRoute(ctx, route); err != nil {
					t.Fatalf("delete route %s: %v", route.Dst, err)
				}
			})
		}
	})
}
