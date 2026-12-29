package runner

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// injectionPayloads covers NFR-005 adversarial interface names.
var injectionPayloads = []string{
	"wg0; rm -rf /",
	"wg0;rm -rf /",
	"wg0 && rm -rf /",
	"wg0 || rm -rf /",
	"wg0 | cat",
	"wg0 $(id)",
	"wg0 `id`",
	"wg0\nrm -rf /",
	"wg0\trm",
	"wg0 rm -rf",
	"wg0/rm",
	"wg0\"x",
	"wg0'x",
	"wg0>x",
	"wg0<x",
	"wg0\\x",
	"wg0\x00",
	"wg0;reboot",
	"--help",
	"-6",
	"",
	".",
	"..",
	"wg0:1",
	"wg0@eth0",
	"wg0$HOME",
	"wg0\n",
	strings.Repeat("a", 256),
	"wg0;",
	"wg0&",
	"wg0#x",
	"wg0*x",
	"wg0?x",
	"wg0~x",
	"wg0(1)",
	"wg0{1}",
	"wg0[1]",
	"wg0!x",
	"wg0=x",
	"wg0,x",
	" wg0",
	"wg0 ",
	"wg0  x",
	"wg0 -rf",
	"wg0é",
}

func TestValidInterfaceName_NFR005(t *testing.T) {
	valid := []string{
		"lo",
		"wg0",
		"eth0",
		"eth0.100",
		"br-abc",
		"wg_0",
		"A1",
		"Loopback Pseudo-Interface 1",
		"Ethernet 2",
		"WireGuard Tunnel",
		"wi-fi 2",
		strings.Repeat("a", 255),
	}
	for _, name := range valid {
		if !validInterfaceName(name) {
			t.Errorf("validInterfaceName(%q) = false; want true", name)
		}
	}
	if len(injectionPayloads) < 20 {
		t.Fatalf("need at least 20 injection payloads, have %d", len(injectionPayloads))
	}
	for _, payload := range injectionPayloads {
		if validInterfaceName(payload) {
			t.Errorf("validInterfaceName(%q) = true; want false", payload)
		}
	}
}

func TestAddrArgs_T005(t *testing.T) {
	valid := []struct {
		name  string
		verb  string
		iface string
		addr  string
		want  []string
	}{
		{
			name:  "add /64",
			verb:  "add",
			iface: "lo",
			addr:  "2001:db8:abcd:1200::1/64",
			want:  []string{"-6", "addr", "add", "2001:db8:abcd:1200::1/64", "dev", "lo"},
		},
		{
			name:  "add /62",
			verb:  "add",
			iface: "lo",
			addr:  "2001:db8:abcd:1200::1/62",
			want:  []string{"-6", "addr", "add", "2001:db8:abcd:1200::1/62", "dev", "lo"},
		},
		{
			name:  "del /64",
			verb:  "del",
			iface: "lo",
			addr:  "2001:db8:abcd:1200::1/64",
			want:  []string{"-6", "addr", "del", "2001:db8:abcd:1200::1/64", "dev", "lo"},
		},
		{
			name:  "del /62",
			verb:  "del",
			iface: "lo",
			addr:  "2001:db8:abcd:1200::1/62",
			want:  []string{"-6", "addr", "del", "2001:db8:abcd:1200::1/62", "dev", "lo"},
		},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := addrArgs(tc.verb, tc.iface, netip.MustParsePrefix(tc.addr))
			if err != nil {
				t.Fatalf("addrArgs: %v", err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("args = %q; want %q", got, tc.want)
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
		{"zone", netip.PrefixFrom(netip.MustParseAddr("fe80::1%lo"), 64)},
		{"prefix len zero", netip.PrefixFrom(netip.MustParseAddr("2001:db8::1"), 0)},
	}
	for _, tc := range invalidAddrs {
		t.Run("invalid addr "+tc.name, func(t *testing.T) {
			if args, err := addrArgs("add", "lo", tc.addr); err == nil {
				t.Fatalf("addrArgs accepted %v: %q", tc.addr, args)
			}
		})
	}

	for _, verb := range []string{"", "replace", "ADD"} {
		t.Run("invalid verb "+verb, func(t *testing.T) {
			if _, err := addrArgs(verb, "lo", netip.MustParsePrefix("2001:db8::1/64")); err == nil {
				t.Fatalf("addrArgs accepted verb %q", verb)
			}
		})
	}

	addr := netip.MustParsePrefix("2001:db8::1/64")
	for _, payload := range injectionPayloads {
		if args, err := addrArgs("add", payload, addr); err == nil {
			t.Errorf("addrArgs accepted iface %q: %q", payload, args)
		}
	}
}

func TestRouteArgs_T005(t *testing.T) {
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
				Dev:    "wg0",
				Via:    netip.MustParseAddr("fe80::1"),
				Metric: 100,
			},
			want: []string{"-6", "route", "add", "::/0", "dev", "wg0", "via", "fe80::1", "metric", "100"},
		},
		{
			name: "del full",
			verb: "del",
			route: Route{
				Dst:    netip.MustParsePrefix("::/0"),
				Dev:    "wg0",
				Via:    netip.MustParseAddr("fe80::1"),
				Metric: 100,
			},
			want: []string{"-6", "route", "del", "::/0", "dev", "wg0", "via", "fe80::1", "metric", "100"},
		},
		{
			name:  "add minimal /62",
			verb:  "add",
			route: Route{Dst: netip.MustParsePrefix("2001:db8:abcd:1200::/62"), Dev: "wg0"},
			want:  []string{"-6", "route", "add", "2001:db8:abcd:1200::/62", "dev", "wg0"},
		},
		{
			name:  "del metric only",
			verb:  "del",
			route: Route{Dst: netip.MustParsePrefix("2001:db8::/48"), Dev: "wg0", Metric: 1},
			want:  []string{"-6", "route", "del", "2001:db8::/48", "dev", "wg0", "metric", "1"},
		},
		{
			name:  "add via only",
			verb:  "add",
			route: Route{Dst: netip.MustParsePrefix("2001:db8::/48"), Dev: "wg0", Via: netip.MustParseAddr("2001:db8::2")},
			want:  []string{"-6", "route", "add", "2001:db8::/48", "dev", "wg0", "via", "2001:db8::2"},
		},
		{
			name:  "add max metric",
			verb:  "add",
			route: Route{Dst: netip.MustParsePrefix("2001:db8::/48"), Dev: "wg0", Metric: 9999},
			want:  []string{"-6", "route", "add", "2001:db8::/48", "dev", "wg0", "metric", "9999"},
		},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := routeArgs(tc.verb, tc.route)
			if err != nil {
				t.Fatalf("routeArgs: %v", err)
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
		{
			name:  "zero",
			route: Route{},
		},
		{
			name:  "ipv4 dst",
			route: Route{Dst: netip.MustParsePrefix("192.0.2.0/24"), Dev: "wg0"},
		},
		{
			name:  "ipv4 mapped dst",
			route: Route{Dst: netip.MustParsePrefix("::ffff:192.0.2.0/120"), Dev: "wg0"},
		},
		{
			name:  "dst host bits",
			route: Route{Dst: netip.PrefixFrom(netip.MustParseAddr("2001:db8::1"), 64), Dev: "wg0"},
		},
		{
			name:  "dst zone",
			route: Route{Dst: netip.PrefixFrom(netip.MustParseAddr("fe80::1%eth0"), 64), Dev: "wg0"},
		},
		{
			name:  "ipv4 via",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Via: netip.MustParseAddr("192.0.2.1")},
		},
		{
			name:  "ipv4 mapped via",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Via: netip.MustParseAddr("::ffff:192.0.2.1")},
		},
		{
			name:  "unspecified via",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Via: netip.MustParseAddr("::")},
		},
		{
			name:  "multicast via",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Via: netip.MustParseAddr("ff02::1")},
		},
		{
			name:  "zoned via",
			route: Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Via: netip.MustParseAddr("fe80::1%eth0")},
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
		t.Run("invalid route "+tc.name, func(t *testing.T) {
			if args, err := routeArgs("add", tc.route); err == nil {
				t.Fatalf("routeArgs accepted %+v: %q", tc.route, args)
			}
		})
	}

	for _, verb := range []string{"", "replace", "ADD"} {
		t.Run("invalid verb "+verb, func(t *testing.T) {
			route := Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0"}
			if _, err := routeArgs(verb, route); err == nil {
				t.Fatalf("routeArgs accepted verb %q", verb)
			}
		})
	}

	dst := netip.MustParsePrefix("2001:db8::/64")
	for _, payload := range injectionPayloads {
		route := Route{Dst: dst, Dev: payload}
		if args, err := routeArgs("add", route); err == nil {
			t.Errorf("routeArgs accepted dev %q: %q", payload, args)
		}
	}
}

func TestGatewayInjectionPayloads_NFR005(t *testing.T) {
	unparseable := []string{
		"fe80::1; rm -rf /",
		"fe80::1 ; rm -rf /",
		"fe80::1 rm -rf /",
		"fe80::1\n",
		"not-an-address",
	}
	for _, payload := range unparseable {
		if _, err := netip.ParseAddr(payload); err == nil {
			t.Errorf("netip.ParseAddr(%q) succeeded; gateway must be rejected before runner", payload)
		}
	}
	parsedButInvalid := []string{
		"fe80::1%eth0",
		"192.0.2.1",
		"::ffff:192.0.2.1",
		"::",
		"ff02::1",
	}
	for _, raw := range parsedButInvalid {
		via, err := netip.ParseAddr(raw)
		if err != nil {
			t.Fatalf("netip.ParseAddr(%q): %v", raw, err)
		}
		route := Route{Dst: netip.MustParsePrefix("::/0"), Dev: "wg0", Via: via}
		if args, err := routeArgs("add", route); err == nil {
			t.Errorf("routeArgs accepted gateway %q: %q", raw, args)
		}
	}
}

func TestCommandError_T005(t *testing.T) {
	base := errors.New("exit status 2")
	args := []string{"-6", "addr", "add", "2001:db8::1/64", "dev", "lo"}

	err := commandError("ip", args, base, "  RTNETLINK answers: File exists\n")
	if !errors.Is(err, base) {
		t.Fatalf("error does not wrap base: %v", err)
	}
	msg := err.Error()
	for _, want := range []string{
		"ip -6 addr add 2001:db8::1/64 dev lo",
		"exit status 2",
		"RTNETLINK answers: File exists",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q missing %q", msg, want)
		}
	}
	if strings.Contains(msg, "\n") {
		t.Errorf("error contains raw newline: %q", msg)
	}

	empty := commandError("ip", args, base, " \n\t ")
	if strings.HasSuffix(empty.Error(), ":") {
		t.Errorf("empty stderr left trailing colon: %q", empty.Error())
	}
	if !errors.Is(empty, base) {
		t.Fatalf("empty stderr error does not wrap base: %v", empty)
	}

	long := strings.Repeat("x", 2000)
	truncated := commandError("ip", args, base, long)
	if !strings.Contains(truncated.Error(), "(truncated)") {
		t.Errorf("long stderr was not marked truncated: %q", truncated.Error())
	}
	if strings.Contains(truncated.Error(), strings.Repeat("x", maxStderrLen+1)) {
		t.Errorf("long stderr was not truncated to %d bytes", maxStderrLen)
	}

	// A multi-byte rune straddling the cutoff must not leave invalid UTF-8.
	unicodeStderr := strings.Repeat("a", maxStderrLen-1) + "é" + "tail"
	unicodeErr := commandError("ip", args, base, unicodeStderr)
	if !utf8.ValidString(unicodeErr.Error()) {
		t.Fatalf("truncation produced invalid UTF-8: %q", unicodeErr.Error())
	}
	if !strings.Contains(unicodeErr.Error(), "(truncated)") {
		t.Errorf("unicode stderr was not marked truncated: %q", unicodeErr.Error())
	}
}

func TestErrorType_T005(t *testing.T) {
	domainErr := &Error{Code: CodePermissionDenied, Message: "ditolak"}
	if domainErr.Error() != "ditolak" {
		t.Fatalf("Error() = %q", domainErr.Error())
	}
	if got := domainErr.ErrorCode(); got != CodePermissionDenied {
		t.Fatalf("ErrorCode() = %q", got)
	}
	if got := ErrorCode(domainErr); got != CodePermissionDenied {
		t.Fatalf("ErrorCode(err) = %q", got)
	}
	wrapped := fmt.Errorf("bungkus: %w", domainErr)
	if got := ErrorCode(wrapped); got != CodePermissionDenied {
		t.Fatalf("ErrorCode(wrapped) = %q", got)
	}
	if got := ErrorCode(errors.New("lain")); got != "" {
		t.Fatalf("ErrorCode(plain) = %q; want empty", got)
	}
}
