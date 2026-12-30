package config

import (
	"net/netip"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"wgshift/internal/pool"
)

// Validate checks the E-01 Config schema and all nested E-02 routes.
func (c Config) Validate() error {
	if err := c.Features.validate(); err != nil {
		return err
	}
	if c.Version != Version {
		return errf(CodeInvalidConfig, "unsupported config version: %d; expected %d", c.Version, Version)
	}
	if _, err := pool.New(c.Prefix, c.LoopbackPrefixLen); err != nil {
		return errf(CodeInvalidConfig, "%s", err.Error())
	}
	if c.WireGuardConfig != "" && (!ValidTunnelName(c.Interface) || !ValidWireGuard(c.WireGuardConfig)) {
		return errf(CodeInvalidConfig, "invalid WireGuard configuration or tunnel name")
	}
	if !validInterfaceName(c.Interface) {
		return errf(CodeInvalidConfig, "invalid interface: %q", c.Interface)
	}
	if c.IntervalSeconds < 0 {
		return errf(CodeInvalidConfig, "interval_seconds must not be negative: %d", c.IntervalSeconds)
	}
	if c.TokenThresholdMillions < 0 {
		return errf(CodeInvalidConfig,
			"token_threshold_millions must not be negative: %d", c.TokenThresholdMillions)
	}
	if c.TokenThresholdMillions > int(^uint(0)>>1)/tokensPerMillion {
		return errf(CodeInvalidConfig,
			"token_threshold_millions is too large: %d", c.TokenThresholdMillions)
	}
	if c.AutoRotateTokens && c.TokenThresholdMillions == 0 {
		return errf(CodeInvalidConfig,
			"auto_rotate_tokens requires token_threshold_millions > 0")
	}
	if !validTimestamp(c.UpdatedAt) {
		return errf(CodeInvalidConfig, "updated_at must be RFC 3339 UTC: %q", c.UpdatedAt)
	}
	if len(c.Routes) > MaxRoutes {
		return errf(CodeInvalidConfig, "maximum %d routes", MaxRoutes)
	}
	seen := make(map[string]struct{}, len(c.Routes))
	for i, r := range c.Routes {
		if err := r.Validate(); err != nil {
			if e, ok := err.(*Error); ok {
				return errf(e.Code, "routes[%d]: %s", i, e.Message)
			}
			return err
		}
		if _, dup := seen[r.Dst]; dup {
			return errf(CodeInvalidConfig, "routes[%d] duplicate: %s", i, r.Dst)
		}
		seen[r.Dst] = struct{}{}
	}
	if len(c.BlockedHosts) > MaxBlockedHosts {
		return errf(CodeInvalidConfig, "maximum %d blocked hosts", MaxBlockedHosts)
	}
	seenHosts := make(map[string]struct{}, len(c.BlockedHosts))
	for i, host := range c.BlockedHosts {
		if !validBlock(host) {
			return errf(CodeInvalidHost, "blocked_hosts[%d]: invalid host: %q", i, host)
		}
		if _, dup := seenHosts[host]; dup {
			return errf(CodeInvalidConfig, "blocked_hosts[%d] duplicate: %s", i, host)
		}
		seenHosts[host] = struct{}{}
	}
	return validateMaps(c.HostMaps)
}

// Validate checks the E-02 RouteConfig rules.
func (r RouteConfig) Validate() error {
	if !validRouteDestination(r.Dst) {
		return errf(CodeInvalidRoute, "invalid route dst: %q", r.Dst)
	}
	if r.Via != "" && !validRouteGateway(r.Via) {
		return errf(CodeInvalidRoute, "invalid route via: %q", r.Via)
	}
	if r.Metric < 0 || r.Metric > 9999 {
		return errf(CodeInvalidRoute, "route metric must be 1..9999: %d", r.Metric)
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
// validHost accepts a canonical lowercase DNS hostname with at least two
// labels (FR-012). IP literals and single-label names are rejected.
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
