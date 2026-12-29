//go:build linux

package runner

import (
	"context"
	"errors"
	"io/fs"
	"net/netip"
	"os"
	"os/exec"
	"testing"
)

func TestPrivilege_NonAdminDenied(t *testing.T) {
	err := checkEuid(1000)
	if err == nil {
		t.Fatal("checkEuid(1000) = nil; want permission_denied")
	}
	if got := ErrorCode(err); got != CodePermissionDenied {
		t.Fatalf("checkEuid(1000) code = %q; want %q", got, CodePermissionDenied)
	}
	if err := checkEuid(0); err != nil {
		t.Fatalf("checkEuid(0) = %v; want nil", err)
	}

	if os.Geteuid() == 0 {
		if err := CheckPrivilege(); err != nil {
			t.Fatalf("CheckPrivilege() as root = %v; want nil", err)
		}
	} else if err := CheckPrivilege(); ErrorCode(err) != CodePermissionDenied {
		t.Fatalf("CheckPrivilege() as non-root = %v; want permission_denied", err)
	}
}

func TestIPRunner_RejectsUnsafeInputBeforeExec_T005(t *testing.T) {
	r := New()
	ctx := context.Background()
	addr := netip.MustParsePrefix("2001:db8:abcd:1200::1/64")

	if err := r.AddAddress(ctx, "wg0; rm -rf /", addr); err == nil {
		t.Fatal("AddAddress accepted injection iface")
	}
	if err := r.DeleteAddress(ctx, "wg0; rm -rf /", addr); err == nil {
		t.Fatal("DeleteAddress accepted injection iface")
	}
	if err := r.AddAddress(ctx, "lo", netip.MustParsePrefix("192.0.2.1/24")); err == nil {
		t.Fatal("AddAddress accepted IPv4 address")
	}

	badDev := Route{Dst: netip.MustParsePrefix("2001:db8:abcd:1200::/64"), Dev: "wg0; rm -rf /"}
	if err := r.AddRoute(ctx, badDev); err == nil {
		t.Fatal("AddRoute accepted injection dev")
	}
	if err := r.DeleteRoute(ctx, badDev); err == nil {
		t.Fatal("DeleteRoute accepted injection dev")
	}
	badMetric := Route{Dst: netip.MustParsePrefix("2001:db8::/64"), Dev: "lo", Metric: 10000}
	if err := r.AddRoute(ctx, badMetric); err == nil {
		t.Fatal("AddRoute accepted metric 10000")
	}

	if ok, err := r.InterfaceExists("wg0; rm -rf /"); err != nil || ok {
		t.Fatalf("InterfaceExists(injection) = %v, %v; want false, nil", ok, err)
	}
	if ok, err := r.InterfaceExists("definitely-missing-if0"); err != nil || ok {
		t.Fatalf("InterfaceExists(missing) = %v, %v; want false, nil", ok, err)
	}

	missingDev := Route{Dst: netip.MustParsePrefix("2001:db8::/64"), Dev: "definitely-missing-if0"}
	if err := r.AddRoute(ctx, missingDev); ErrorCode(err) != CodeInterfaceMissing {
		t.Fatalf("AddRoute(missing dev) = %v; want interface_missing", err)
	}
	if err := r.AddAddress(ctx, "definitely-missing-if0", addr); ErrorCode(err) != CodeInterfaceMissing {
		t.Fatalf("AddAddress(missing iface) = %v; want interface_missing", err)
	}
}

func TestIPRunner_DeleteAbsentMapsNotExist_T005(t *testing.T) {
	lo, err := New().LoopbackInterface()
	if err != nil {
		t.Fatalf("LoopbackInterface: %v", err)
	}
	exitErr := exec.Command("false").Run()
	if exitErr == nil {
		t.Fatal("expected non-zero exit error")
	}
	r := IPRunner{exec: func(context.Context, []string) error { return exitErr }}
	ctx := context.Background()
	addr := netip.MustParsePrefix("2001:db8:abcd:1200::1/64")
	route := Route{Dst: netip.MustParsePrefix("2001:db8:abcd:1200::/64"), Dev: lo}
	if err := r.DeleteAddress(ctx, lo, addr); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("DeleteAddress(absent) = %v; want fs.ErrNotExist", err)
	}
	if err := r.DeleteRoute(ctx, route); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("DeleteRoute(absent) = %v; want fs.ErrNotExist", err)
	}
	if err := r.DeleteAddress(ctx, "definitely-missing-if0", addr); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("DeleteAddress(missing iface) = %v; want fs.ErrNotExist", err)
	}
	if err := r.DeleteRoute(ctx, Route{Dst: route.Dst, Dev: "definitely-missing-if0"}); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("DeleteRoute(missing dev) = %v; want fs.ErrNotExist", err)
	}
}

func TestIPRunner_LoopbackDetected_T005(t *testing.T) {
	r := New()
	lo, err := r.LoopbackInterface()
	if err != nil {
		t.Fatalf("LoopbackInterface: %v", err)
	}
	if lo == "" {
		t.Fatal("LoopbackInterface returned empty name")
	}
	if ok, err := r.InterfaceExists(lo); err != nil || !ok {
		t.Fatalf("InterfaceExists(%q) = %v, %v; want true, nil", lo, ok, err)
	}
}
