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
		t.Skipf("integration netsh membutuhkan hak administrator: %v", err)
	}
	if _, err := exec.LookPath("netsh"); err != nil {
		t.Skipf("netsh tidak tersedia: %v", err)
	}

	r := New()
	ctx := context.Background()
	lo, err := r.LoopbackInterface()
	if err != nil {
		t.Skipf("interface loopback tidak ditemukan: %v", err)
	}
	if ok, err := r.InterfaceExists(lo); err != nil || !ok {
		t.Skipf("InterfaceExists(%q) = %v, %v", lo, ok, err)
	}

	t.Run("alamat /64 dan /62", func(t *testing.T) {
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
					t.Fatalf("tambah alamat %s: %v", addr, err)
				}
				if err := r.DeleteAddress(ctx, lo, addr); err != nil {
					t.Fatalf("hapus alamat %s: %v", addr, err)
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
					t.Fatalf("hapus route %s: %v", route.Dst, err)
				}
			})
		}
	})
}
