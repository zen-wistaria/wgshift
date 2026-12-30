package config

import (
	"net/netip"
	"time"
)

// HostMap is a single local DNS answer (E-01, FR-019).
type HostMap struct {
	Host string `json:"host"`
	IP   string `json:"ip"`
}

func parseMap(host, ip string) (HostMap, error) {
	if !validHost(host) {
		return HostMap{}, errf(CodeInvalidHost, "invalid host: %q", host)
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil || addr.Zone() != "" {
		return HostMap{}, errf(CodeInvalidConfig, "expected an IPv4 or IPv6 address without a zone or prefix")
	}
	return HostMap{Host: host, IP: addr.Unmap().String()}, nil
}

func validateMaps(maps []HostMap) error {
	seen := make(map[HostMap]bool)
	for _, m := range maps {
		parsed, err := parseMap(m.Host, m.IP)
		if err != nil {
			return err
		}
		if parsed != m || seen[m] {
			return errf(CodeInvalidConfig, "duplicate or non-canonical host mapping for %s", m.Host)
		}
		seen[m] = true
	}
	return nil
}

func AddHostMap(path, host, ip string, now time.Time) error {
	m, err := parseMap(host, ip)
	if err != nil {
		return err
	}
	c, err := Load(path)
	if err != nil {
		return err
	}
	for _, existing := range c.HostMaps {
		if existing == m {
			return errf(CodeHostExists, "mapping already exists for %s", host)
		}
	}
	c.HostMaps = append(c.HostMaps, m)
	c.UpdatedAt = formatTime(now)
	return Save(path, c)
}

// RemoveHostMap removes all addresses for host if ip is omitted.
func RemoveHostMap(path, host string, ip *string, now time.Time) error {
	if !validHost(host) {
		return errf(CodeInvalidHost, "invalid host: %q", host)
	}
	var target HostMap
	if ip != nil {
		m, err := parseMap(host, *ip)
		if err != nil {
			return err
		}
		target = m
	}
	c, err := Load(path)
	if err != nil {
		return err
	}
	kept := c.HostMaps[:0]
	for _, m := range c.HostMaps {
		if m.Host != host || ip != nil && m != target {
			kept = append(kept, m)
		}
	}
	if len(kept) == len(c.HostMaps) {
		return errf(CodeHostNotFound, "mapping not found for %s", host)
	}
	c.HostMaps = kept
	c.UpdatedAt = formatTime(now)
	return Save(path, c)
}
