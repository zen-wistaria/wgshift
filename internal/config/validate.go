package config

import (
	"net/netip"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"wg-out-change/internal/pool"
)

// Validate checks the E-01 Config schema and all nested E-02 routes.
func (c Config) Validate() error {
	if c.Version != Version {
		return errf(CodeInvalidConfig, "versi config tidak didukung: %d; harapkan %d", c.Version, Version)
	}
	if _, err := pool.New(c.Prefix, c.PoolPrefixLen, c.LoopbackPrefixLen); err != nil {
		return errf(CodeInvalidConfig, "%s", err.Error())
	}
	if !validInterfaceName(c.Interface) {
		return errf(CodeInvalidConfig, "interface tidak valid: %q", c.Interface)
	}
	if c.IntervalSeconds < 0 {
		return errf(CodeInvalidConfig, "interval_seconds tidak boleh negatif: %d", c.IntervalSeconds)
	}
	if !validTimestamp(c.UpdatedAt) {
		return errf(CodeInvalidConfig, "updated_at bukan RFC 3339 UTC: %q", c.UpdatedAt)
	}
	if len(c.Routes) > MaxRoutes {
		return errf(CodeInvalidConfig, "routes maksimum %d route", MaxRoutes)
	}
	seen := make(map[[2]string]struct{}, len(c.Routes))
	for i, r := range c.Routes {
		if err := r.Validate(); err != nil {
			if e, ok := err.(*Error); ok {
				return errf(e.Code, "routes[%d]: %s", i, e.Message)
			}
			return err
		}
		key := [2]string{r.Dst, r.Dev}
		if _, dup := seen[key]; dup {
			return errf(CodeInvalidConfig, "routes[%d] duplikat: %s dev %s", i, r.Dst, r.Dev)
		}
		seen[key] = struct{}{}
	}
	return nil
}

// Validate checks the E-02 RouteConfig rules.
func (r RouteConfig) Validate() error {
	if !validRouteDestination(r.Dst) {
		return errf(CodeInvalidRoute, "dst route tidak valid: %q", r.Dst)
	}
	if !validInterfaceName(r.Dev) {
		return errf(CodeInvalidRoute, "dev route tidak valid: %q", r.Dev)
	}
	if r.Via != "" && !validRouteGateway(r.Via) {
		return errf(CodeInvalidRoute, "via route tidak valid: %q", r.Via)
	}
	if r.Metric < 0 || r.Metric > 9999 {
		return errf(CodeInvalidRoute, "metric route harus 1..9999: %d", r.Metric)
	}
	return nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func validTimestamp(s string) bool {
	if !strings.HasSuffix(s, "Z") {
		return false
	}
	_, err := time.Parse(time.RFC3339, s)
	return err == nil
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
	if !a.Is6() || a.Is4In6() || a.IsUnspecified() || a.IsMulticast() || a.Zone() != "" {
		return false
	}
	return a.String() == s
}
