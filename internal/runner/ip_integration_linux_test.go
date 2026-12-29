//go:build integration

package runner

import (
	"context"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"testing"
)

func TestIntegrationIPRunner_T005(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("integration iproute2 hanya untuk linux")
	}
	if os.Geteuid() != 0 {
		t.Skip("integration iproute2 membutuhkan root")
	}
	if _, err := exec.LookPath("ip"); err != nil {
		t.Skipf("iproute2 tidak tersedia: %v", err)
	}
	if err := CheckPrivilege(); err != nil {
		t.Fatalf("CheckPrivilege() as root = %v", err)
	}

	r := New()
	ctx := context.Background()
	lo, err := r.LoopbackInterface()
	if err != nil {
		t.Fatalf("LoopbackInterface: %v", err)
	}
	if ok, err := r.InterfaceExists(lo); err != nil || !ok {
		t.Fatalf("InterfaceExists(%q) = %v, %v; want true, nil", lo, ok, err)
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
				_ = r.DeleteAddress(ctx, lo, addr)
				if err := r.AddAddress(ctx, lo, addr); err != nil {
					t.Fatalf("tambah alamat %s: %v", addr, err)
				}
				t.Cleanup(func() { _ = r.DeleteAddress(context.Background(), lo, addr) })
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
				_ = r.DeleteRoute(ctx, route)
				if err := r.AddRoute(ctx, route); err != nil {
					t.Fatalf("tambah route %s: %v", route.Dst, err)
				}
				t.Cleanup(func() { _ = r.DeleteRoute(context.Background(), route) })
				if err := r.DeleteRoute(ctx, route); err != nil {
					t.Fatalf("hapus route %s: %v", route.Dst, err)
				}
			})
		}
	})
}
