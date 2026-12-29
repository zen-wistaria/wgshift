//go:build windows

package runner

import (
	"context"
	"errors"
	"io/fs"
	"net/netip"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestNetshAddrArgs_T006(t *testing.T) {
	valid := []struct {
		name  string
		verb  string
		iface string
		addr  string
		want  []string
	}{
		{
			name:  "add /64 loopback",
			verb:  "add",
			iface: "Loopback Pseudo-Interface 1",
			addr:  "2001:db8:abcd:1200::1/64",
			want: []string{
				"interface", "ipv6", "add", "address",
				"Loopback Pseudo-Interface 1", "2001:db8:abcd:1200::1/64", "store=active",
			},
		},
		{
			name:  "add /62 with space",
			verb:  "add",
			iface: "Ethernet 2",
			addr:  "2001:db8:abcd:1200::1/62",
			want: []string{
				"interface", "ipv6", "add", "address",
				"Ethernet 2", "2001:db8:abcd:1200::1/62", "store=active",
			},
		},
		{
			name:  "delete /64 drops prefix length",
			verb:  "delete",
			iface: "Loopback Pseudo-Interface 1",
			addr:  "2001:db8:abcd:1200::1/64",
			want: []string{
				"interface", "ipv6", "delete", "address",
				"Loopback Pseudo-Interface 1", "2001:db8:abcd:1200::1", "store=active",
			},
		},
		{
			name:  "delete /62 drops prefix length",
			verb:  "delete",
			iface: "WireGuard Tunnel",
			addr:  "2001:db8:abcd:1200::1/62",
			want: []string{
				"interface", "ipv6", "delete", "address",
				"WireGuard Tunnel", "2001:db8:abcd:1200::1", "store=active",
			},
		},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := netshAddrArgs(tc.verb, tc.iface, netip.MustParsePrefix(tc.addr))
			if err != nil {
				t.Fatalf("netshAddrArgs: %v", err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("args = %q; want %q", got, tc.want)
			}
		})
	}

	for _, verb := range []string{"", "del", "ADD", "remove"} {
		t.Run("invalid verb "+verb, func(t *testing.T) {
			if _, err := netshAddrArgs(verb, "Loopback Pseudo-Interface 1", netip.MustParsePrefix("2001:db8::1/64")); err == nil {
				t.Fatalf("netshAddrArgs accepted verb %q", verb)
			}
		})
	}

	invalidAddrs := []struct {
		name string
		addr netip.Prefix
	}{
		{"zero", netip.Prefix{}},
		{"ipv4", netip.MustParsePrefix("192.0.2.1/24")},
		{"ipv4 mapped", netip.MustParsePrefix("::ffff:192.0.2.1/120")},
		{"unspecified", netip.MustParsePrefix("::/64")},
		{"loopback", netip.MustParsePrefix("::1/128")},
		{"multicast", netip.MustParsePrefix("ff02::1/64")},
		{"link local", netip.MustParsePrefix("fe80::1/64")},
		{"prefix len zero", netip.PrefixFrom(netip.MustParseAddr("2001:db8::1"), 0)},
	}
	for _, tc := range invalidAddrs {
		for _, verb := range []string{"add", "delete"} {
			t.Run("invalid addr "+verb+" "+tc.name, func(t *testing.T) {
				if args, err := netshAddrArgs(verb, "Loopback Pseudo-Interface 1", tc.addr); err == nil {
					t.Fatalf("netshAddrArgs accepted %v: %q", tc.addr, args)
				}
			})
		}
	}

	addr := netip.MustParsePrefix("2001:db8::1/64")
	for _, payload := range injectionPayloads {
		for _, verb := range []string{"add", "delete"} {
			if args, err := netshAddrArgs(verb, payload, addr); err == nil {
				t.Errorf("netshAddrArgs(%q) accepted iface %q: %q", verb, payload, args)
			}
		}
	}
}

func TestNetshRouteArgs_T006(t *testing.T) {
	valid := []struct {
		name  string
		verb  string
		route Route
		want  []string
	}{
		{
			name: "add full",
			verb: "add",
			route: Route{
				Dst:    netip.MustParsePrefix("::/0"),
				Dev:    "WireGuard Tunnel",
				Via:    netip.MustParseAddr("fe80::1"),
				Metric: 100,
			},
			want: []string{
				"interface", "ipv6", "add", "route", "::/0", "WireGuard Tunnel",
				"nexthop=fe80::1", "metric=100", "store=active",
			},
		},
		{
			name: "delete full omits metric",
			verb: "delete",
			route: Route{
				Dst:    netip.MustParsePrefix("::/0"),
				Dev:    "WireGuard Tunnel",
				Via:    netip.MustParseAddr("fe80::1"),
				Metric: 100,
			},
			want: []string{
				"interface", "ipv6", "delete", "route", "::/0", "WireGuard Tunnel",
				"nexthop=fe80::1", "store=active",
			},
		},
		{
			name:  "add minimal /62",
			verb:  "add",
			route: Route{Dst: netip.MustParsePrefix("2001:db8:abcd:1200::/62"), Dev: "Ethernet 2"},
			want: []string{
				"interface", "ipv6", "add", "route", "2001:db8:abcd:1200::/62", "Ethernet 2", "store=active",
			},
		},
		{
			name:  "delete minimal /62",
			verb:  "delete",
			route: Route{Dst: netip.MustParsePrefix("2001:db8:abcd:1200::/62"), Dev: "Ethernet 2"},
			want: []string{
				"interface", "ipv6", "delete", "route", "2001:db8:abcd:1200::/62", "Ethernet 2", "store=active",
			},
		},
		{
			name:  "add via only",
			verb:  "add",
			route: Route{Dst: netip.MustParsePrefix("2001:db8::/48"), Dev: "wg0", Via: netip.MustParseAddr("2001:db8::2")},
			want: []string{
				"interface", "ipv6", "add", "route", "2001:db8::/48", "wg0",
				"nexthop=2001:db8::2", "store=active",
			},
		},
		{
			name:  "add max metric",
			verb:  "add",
			route: Route{Dst: netip.MustParsePrefix("2001:db8::/48"), Dev: "wg0", Metric: 9999},
			want: []string{
				"interface", "ipv6", "add", "route", "2001:db8::/48", "wg0",
				"metric=9999", "store=active",
			},
		},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := netshRouteArgs(tc.verb, tc.route)
			if err != nil {
				t.Fatalf("netshRouteArgs: %v", err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("args = %q; want %q", got, tc.want)
			}
		})
	}

	invalidRoutes := []struct {
		name  string
		route Route
	}{
		{name: "zero", route: Route{}},
		{name: "ipv4 dst", route: Route{Dst: netip.MustParsePrefix("192.0.2.0/24"), Dev: "wg0"}},
		{
			name:  "dst host bits",
			route: Route{Dst: netip.PrefixFrom(netip.MustParseAddr("2001:db8::1"), 64), Dev: "wg0"},
		},
		{
			name:  "ipv4 via",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Via: netip.MustParseAddr("192.0.2.1")},
		},
		{
			name:  "multicast via",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Via: netip.MustParseAddr("ff02::1")},
		},
		{
			name:  "metric negative",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Metric: -1},
		},
		{
			name:  "metric too large",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Metric: 10000},
		},
	}
	for _, tc := range invalidRoutes {
		for _, verb := range []string{"add", "delete"} {
			t.Run("invalid route "+verb+" "+tc.name, func(t *testing.T) {
				if args, err := netshRouteArgs(verb, tc.route); err == nil {
					t.Fatalf("netshRouteArgs accepted %+v: %q", tc.route, args)
				}
			})
		}
	}

	for _, verb := range []string{"", "del", "ADD", "remove"} {
		t.Run("invalid verb "+verb, func(t *testing.T) {
			route := Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0"}
			if _, err := netshRouteArgs(verb, route); err == nil {
				t.Fatalf("netshRouteArgs accepted verb %q", verb)
			}
		})
	}

	dst := netip.MustParsePrefix("2001:db8::/64")
	for _, payload := range injectionPayloads {
		for _, verb := range []string{"add", "delete"} {
			route := Route{Dst: dst, Dev: payload}
			if args, err := netshRouteArgs(verb, route); err == nil {
				t.Errorf("netshRouteArgs(%q) accepted dev %q: %q", verb, payload, args)
			}
		}
	}
}

func TestNetshRunner_ExecArgs_T006(t *testing.T) {
	lo, err := loopbackInterface()
	if err != nil {
		t.Fatalf("loopbackInterface: %v", err)
	}
	addr := netip.MustParsePrefix("2001:db8:abcd:1200::1/64")
	route := Route{
		Dst:    netip.MustParsePrefix("2001:db8:abcd:1200::/64"),
		Dev:    lo,
		Via:    netip.MustParseAddr("fe80::1"),
		Metric: 100,
	}

	var calls [][]string
	r := NetshRunner{exec: func(_ context.Context, args []string) error {
		calls = append(calls, append([]string(nil), args...))
		return nil
	}}
	ctx := context.Background()
	if err := r.AddAddress(ctx, lo, addr); err != nil {
		t.Fatalf("AddAddress: %v", err)
	}
	if err := r.DeleteAddress(ctx, lo, addr); err != nil {
		t.Fatalf("DeleteAddress: %v", err)
	}
	if err := r.AddRoute(ctx, route); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	if err := r.DeleteRoute(ctx, route); err != nil {
		t.Fatalf("DeleteRoute: %v", err)
	}

	want := [][]string{
		{"interface", "ipv6", "add", "address", lo, "2001:db8:abcd:1200::1/64", "store=active"},
		{"interface", "ipv6", "delete", "address", lo, "2001:db8:abcd:1200::1", "store=active"},
		{"interface", "ipv6", "add", "route", "2001:db8:abcd:1200::/64", lo, "nexthop=fe80::1", "metric=100", "store=active"},
		{"interface", "ipv6", "delete", "route", "2001:db8:abcd:1200::/64", lo, "nexthop=fe80::1", "store=active"},
	}
	if len(calls) != len(want) {
		t.Fatalf("exec calls = %d; want %d: %q", len(calls), len(want), calls)
	}
	for i := range want {
		if !slices.Equal(calls[i], want[i]) {
			t.Errorf("call %d = %q; want %q", i, calls[i], want[i])
		}
	}
}

func TestNetshRunner_RejectsUnsafeInputBeforeExec_T006(t *testing.T) {
	lo, err := loopbackInterface()
	if err != nil {
		t.Fatalf("loopbackInterface: %v", err)
	}
	ctx := context.Background()
	addr := netip.MustParsePrefix("2001:db8:abcd:1200::1/64")
	dst := netip.MustParsePrefix("2001:db8::/64")
	called := 0
	r := NetshRunner{exec: func(context.Context, []string) error {
		called++
		return nil
	}}

	for _, payload := range injectionPayloads {
		if err := r.AddAddress(ctx, payload, addr); err == nil {
			t.Errorf("AddAddress accepted injection iface %q", payload)
		}
		if err := r.DeleteAddress(ctx, payload, addr); err == nil {
			t.Errorf("DeleteAddress accepted injection iface %q", payload)
		}
		badRoute := Route{Dst: dst, Dev: payload}
		if err := r.AddRoute(ctx, badRoute); err == nil {
			t.Errorf("AddRoute accepted injection dev %q", payload)
		}
		if err := r.DeleteRoute(ctx, badRoute); err == nil {
			t.Errorf("DeleteRoute accepted injection dev %q", payload)
		}
	}

	if err := r.AddAddress(ctx, lo, netip.MustParsePrefix("192.0.2.1/24")); err == nil {
		t.Error("AddAddress accepted IPv4 address")
	}
	if err := r.AddRoute(ctx, Route{Dst: dst, Dev: lo, Metric: 10000}); err == nil {
		t.Error("AddRoute accepted metric 10000")
	}
	missingAddr := netip.MustParsePrefix("2001:db8::1/64")
	if err := r.AddAddress(ctx, "definitely-missing-if0", missingAddr); ErrorCode(err) != CodeInterfaceMissing {
		t.Errorf("AddAddress(missing iface) = %v; want interface_missing", err)
	}
	if err := r.AddRoute(ctx, Route{Dst: dst, Dev: "definitely-missing-if0"}); ErrorCode(err) != CodeInterfaceMissing {
		t.Errorf("AddRoute(missing dev) = %v; want interface_missing", err)
	}
	if called != 0 {
		t.Fatalf("exec called %d times for rejected input; want 0", called)
	}
}

func TestNetshRunner_ErrorWrapping_T006(t *testing.T) {
	lo, err := loopbackInterface()
	if err != nil {
		t.Fatalf("loopbackInterface: %v", err)
	}
	sentinel := errors.New("netsh failed")
	r := NetshRunner{exec: func(context.Context, []string) error { return sentinel }}
	ctx := context.Background()
	addr := netip.MustParsePrefix("2001:db8:abcd:1200::1/64")
	route := Route{Dst: netip.MustParsePrefix("2001:db8::/64"), Dev: lo}

	for name, call := range map[string]func() error{
		"add address":    func() error { return r.AddAddress(ctx, lo, addr) },
		"delete address": func() error { return r.DeleteAddress(ctx, lo, addr) },
		"add route":      func() error { return r.AddRoute(ctx, route) },
		"delete route":   func() error { return r.DeleteRoute(ctx, route) },
	} {
		if err := call(); !errors.Is(err, sentinel) {
			t.Errorf("%s error = %v; want wrapped sentinel", name, err)
		}
	}

	base := errors.New("exit status 1")
	args := []string{
		"interface", "ipv6", "add", "address",
		"Loopback Pseudo-Interface 1", "2001:db8::1/64", "store=active",
	}
	cmdErr := commandError("netsh", args, base, "  The object already exists.\r\n")
	if !errors.Is(cmdErr, base) {
		t.Fatalf("commandError does not wrap base: %v", cmdErr)
	}
	msg := cmdErr.Error()
	for _, want := range []string{
		"netsh interface ipv6 add address Loopback Pseudo-Interface 1 2001:db8::1/64 store=active",
		"exit status 1",
		"The object already exists.",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q missing %q", msg, want)
		}
	}
	if strings.ContainsAny(msg, "\r\n") {
		t.Errorf("error contains raw newline: %q", msg)
	}
	truncated := commandError("netsh", args, base, strings.Repeat("y", 2000))
	if !strings.Contains(truncated.Error(), "(truncated)") {
		t.Errorf("long stderr was not marked truncated: %q", truncated.Error())
	}
}

func TestNetshRunner_DeleteAbsentMapsNotExist_T006(t *testing.T) {
	lo, err := loopbackInterface()
	if err != nil {
		t.Fatalf("loopbackInterface: %v", err)
	}
	exitErr := exec.Command("cmd", "/c", "exit", "1").Run()
	if exitErr == nil {
		t.Fatal("expected non-zero exit error")
	}
	r := NetshRunner{exec: func(context.Context, []string) error { return exitErr }}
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

func TestNetshInterfaceHelpers_T006(t *testing.T) {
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
	if ok, err := r.InterfaceExists("wg0; rm -rf /"); err != nil || ok {
		t.Fatalf("InterfaceExists(injection) = %v, %v; want false, nil", ok, err)
	}
	if ok, err := r.InterfaceExists("definitely-missing-if0"); err != nil || ok {
		t.Fatalf("InterfaceExists(missing) = %v, %v; want false, nil", ok, err)
	}
}

func TestPrivilegeWindows_T006(t *testing.T) {
	if err := checkElevated(false); ErrorCode(err) != CodePermissionDenied {
		t.Fatalf("checkElevated(false) = %v; want permission_denied", err)
	}
	if err := checkElevated(true); err != nil {
		t.Fatalf("checkElevated(true) = %v; want nil", err)
	}
	elevated := windows.GetCurrentProcessToken().IsElevated()
	if elevated {
		if err := CheckPrivilege(); err != nil {
			t.Fatalf("CheckPrivilege() elevated = %v; want nil", err)
		}
	} else if err := CheckPrivilege(); ErrorCode(err) != CodePermissionDenied {
		t.Fatalf("CheckPrivilege() non-elevated = %v; want permission_denied", err)
	}
}
