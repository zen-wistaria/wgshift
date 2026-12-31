package config

import (
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Features contains opt-in v1.3 profile settings (FR-021..025).
type Features struct {
	RecycleAfter  string   `json:"recycle_after,omitempty"`
	Recycle       bool     `json:"recycle,omitempty"`
	Blacklist     []string `json:"blacklist,omitempty"`
	Schedule      string   `json:"schedule,omitempty"`
	ResetSchedule string   `json:"reset_schedule,omitempty"`
	Health        int      `json:"health_seconds,omitempty"`
	Reconnect     bool     `json:"reconnect,omitempty"`
	RotateFailure bool     `json:"rotate_failure,omitempty"`
	Probe         string   `json:"probe,omitempty"`
	Cache         bool     `json:"cache,omitempty"`
	DoH           string   `json:"doh,omitempty"`
	Domains       []string `json:"domains,omitempty"`
	Protect       []string `json:"protect,omitempty"`
}

func validBlock(host string) bool  { return validHost(strings.TrimPrefix(host, "*.")) }
func ValidDomain(host string) bool { return validHost(host) }
func (f Features) validate() error {
	if f.RecycleAfter != "" {
		duration, err := time.ParseDuration(f.RecycleAfter)
		if err != nil || duration < 0 {
			return errf(CodeInvalidConfig, "invalid recycle delay")
		}
	}
	for _, option := range []struct{ name, value string }{{"schedule", f.Schedule}, {"reset-schedule", f.ResetSchedule}} {
		if option.value == "" {
			continue
		}
		t, err := time.Parse("15:04", option.value)
		if err != nil || t.Format("15:04") != option.value {
			return errf(CodeInvalidConfig, "%s must be HH:MM in local time", option.name)
		}
	}
	if f.Health != 0 && (f.Health < 10 || f.Health > 86400) {
		return errf(CodeInvalidConfig, "health interval must be 0 or 10..86400 seconds")
	}
	if (f.Reconnect || f.RotateFailure) && f.Health == 0 {
		return errf(CodeInvalidConfig, "automatic recovery requires --health")
	}
	if f.RotateFailure && f.Probe == "" {
		return errf(CodeInvalidConfig, "rotation on failure requires --probe")
	}
	for _, address := range []string{f.Probe, f.DoH} {
		if address == "" {
			continue
		}
		u, err := url.Parse(address)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" {
			return errf(CodeInvalidConfig, "expected HTTPS URL without credentials, query or fragment")
		}
	}
	if f.DoH != "" {
		u, _ := url.Parse(f.DoH)
		if _, err := netip.ParseAddr(u.Hostname()); err != nil {
			return errf(CodeInvalidConfig, "use a DoH IP literal with a valid TLS certificate to avoid DNS recursion")
		}
	}
	for _, list := range [][]string{f.Domains, f.Protect, f.Blacklist} {
		if len(list) > 1024 {
			return errf(CodeInvalidConfig, "too many rules")
		}
		for i, v := range list {
			if slices.Contains(list[:i], v) {
				return errf(CodeInvalidConfig, "duplicate rule")
			}
		}
	}
	for _, name := range f.Domains {
		if !validBlock(name) {
			return errf(CodeInvalidHost, "invalid route domain")
		}
	}
	for _, raw := range f.Protect {
		p, err := netip.ParsePrefix(raw)
		if err != nil || !p.Addr().Is6() || p.Addr().Is4In6() || p.Masked().String() != raw || p.Bits() == 0 {
			return errf(CodeInvalidConfig, "protect requires specific canonical IPv6 prefixes")
		}
	}
	for _, raw := range f.Blacklist {
		if ip, err := netip.ParseAddr(raw); err == nil && ip.Is6() && !ip.Is4In6() && ip.Zone() == "" {
			continue
		}
		p, err := netip.ParsePrefix(raw)
		if err != nil || !p.Addr().Is6() || p.Addr().Is4In6() || p.Masked().String() != raw {
			return errf(CodeInvalidConfig, "expected an IPv6 address or canonical IPv6 subnet")
		}
	}
	return nil
}
