package state

import (
	"net/netip"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// FormatTime formats t as UTC RFC 3339 (PRD §9).
func FormatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func validTimestamp(s string) bool {
	if !strings.HasSuffix(s, "Z") {
		return false
	}
	_, err := time.Parse(time.RFC3339, s)
	return err == nil
}

// validActiveAddress accepts a canonical IPv6 unicast CIDR with host bits
// preserved, such as 2001:db8:abcd:1200::1/64.
func validActiveAddress(s string) bool {
	p, err := netip.ParsePrefix(s)
	if err != nil {
		return false
	}
	if !validUnicastIPv6(p.Addr()) {
		return false
	}
	return p.String() == s
}

func validUnicastIPv6(a netip.Addr) bool {
	return a.Is6() && !a.Is4In6() && !a.IsUnspecified() && !a.IsMulticast() &&
		!a.IsLoopback() && !a.IsLinkLocalUnicast() && !a.IsLinkLocalMulticast() &&
		!a.IsInterfaceLocalMulticast()
}

// validHost mirrors the config blocked-host rule (FR-012).
func validHost(s string) bool {
	if len(s) == 0 || len(s) > 253 {
		return false
	}
	if _, err := netip.ParseAddr(s); err == nil {
		return false
	}
	labels := strings.Split(s, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if len(label) < 1 || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

// validRouteDestination accepts any canonical IPv6 prefix, including ::/0.
func validRouteDestination(s string) bool {
	p, err := netip.ParsePrefix(s)
	if err != nil {
		return false
	}
	if !p.Addr().Is6() || p.Addr().Is4In6() {
		return false
	}
	return p.Masked().String() == s
}

// validRouteGateway accepts a canonical IPv6 unicast address; link-local is
// allowed as a gateway (E-02).
func validRouteGateway(s string) bool {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return false
	}
	if !a.Is6() || a.Is4In6() || a.IsUnspecified() || a.IsMulticast() {
		return false
	}
	return a.String() == s
}

// validInterfaceName mirrors the E-01/E-02 interface rule: 1-255 characters
// without control characters.
func validInterfaceName(s string) bool {
	n := utf8.RuneCountInString(s)
	if n < 1 || n > 255 {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
