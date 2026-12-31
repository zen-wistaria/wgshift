package config

import (
	"encoding/base64"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// FR-018: never include imported lines or WireGuard diagnostics in errors.
const maxWireGuardSize = 1 << 20

var tunnelName = regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_.-]*$")

// ValidTunnelName limits runtime paths to a single OS-safe filename.
func ValidTunnelName(name string) bool {
	max := 15
	if runtime.GOOS == "windows" {
		max = 32
	}
	return len(name) <= max && tunnelName.MatchString(name) && !strings.HasSuffix(name, ".") && filepath.IsLocal(name+".conf")
}

func readWireGuard(path string) (string, string, error) {
	ext := filepath.Ext(path)
	name := strings.TrimSuffix(filepath.Base(path), ext)
	if !strings.EqualFold(ext, ".conf") || !ValidTunnelName(name) {
		return "", "", errf(CodeInvalidConfig, "expected a .conf file with a valid tunnel name")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", "", errf(CodeInvalidConfig, "cannot open WireGuard configuration")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", "", errf(CodeInvalidConfig, "expected a regular WireGuard file")
	}
	b, err := io.ReadAll(io.LimitReader(f, maxWireGuardSize+1))
	if err != nil || len(b) > maxWireGuardSize {
		return "", "", errf(CodeInvalidConfig, "cannot read WireGuard configuration (maximum 1 MiB)")
	}
	data := strings.TrimPrefix(strings.ReplaceAll(string(b), "\r\n", "\n"), "\ufeff")
	if !ValidWireGuard(data) {
		return "", "", errf(CodeInvalidConfig, "invalid WireGuard configuration (scripts and SaveConfig are unsupported)")
	}
	return name, data, nil
}

// ValidWireGuard allows only declarative wg-quick directives. Check the persisted copy too:
// wg-quick can run hooks as root and interpret numeric options as expressions.
func ValidWireGuard(data string) bool {
	if len(data) > maxWireGuardSize || !utf8.ValidString(data) || strings.ContainsAny(data, "\x00\r") {
		return false
	}
	section := ""
	private, public := false, false
	for line := range strings.SplitSeq(data, "\n") {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		switch strings.ToLower(line) {
		case "":
			continue
		case "[interface]":
			if section != "" {
				return false
			}
			section = "interface"
			continue
		case "[peer]":
			if !private || section == "peer" && !public {
				return false
			}
			section = "peer"
			public = false
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		v = strings.TrimSpace(v)
		if !ok || v == "" {
			return false
		}
		key := section + "." + strings.ToLower(strings.TrimSpace(k))
		switch key {
		case "interface.privatekey", "peer.publickey", "peer.presharedkey":
			raw, err := base64.StdEncoding.DecodeString(v)
			if err != nil || len(raw) != 32 {
				return false
			}
			if key == "interface.privatekey" {
				if private {
					return false
				}
				private = true
			}
			if key == "peer.publickey" {
				if public {
					return false
				}
				public = true
			}
		case "interface.mtu", "interface.table":
			if key == "interface.table" && (v == "off" || v == "auto") {
				continue
			}
			if _, err := strconv.ParseUint(v, 10, 32); err != nil {
				return false
			}
		case "interface.address", "interface.listenport", "interface.dns", "interface.fwmark",
			"peer.allowedips", "peer.endpoint", "peer.persistentkeepalive":
		// The platform parser validates networking values before setup.
		default:
			return false
		}
	}
	return private && public
}

// RequireWireGuard prevents both CLI and direct daemon starts without an import.
func (c Config) RequireWireGuard() error {
	if c.WireGuardConfig == "" {
		return errf(CodeInvalidConfig, "the profile has no imported WireGuard configuration")
	}
	return nil
}

// WriteTunnelFile materializes the private copy used by the tunnel service.
func WriteTunnelFile(path, data string) error {
	if !ValidWireGuard(data) {
		return errf(CodeInvalidConfig, "invalid WireGuard configuration")
	}
	return writeFileAtomic(path, []byte(data))
}

func (c Config) HasDNSRules() bool {
	return len(c.Features.Domains) > 0 || c.Features.DoH != "" || c.Features.Cache || len(c.HostMaps) > 0 || len(c.BlockedHosts) > 0
}

const DNSLoopback = "127.0.0.85"

func (c Config) TunnelConfig() string { return c.tunnelConfigFor(runtime.GOOS) }

// FR-012: keep upstream servers in the imported copy. Linux installs DNS
// through the resolver manager after the tunnel routes are ready. WireGuard
// for Windows restricts DNS to the listed servers for single-peer /0 tunnels.
func (c Config) tunnelConfigFor(platform string) string {
	data := c.WireGuardConfig
	// FR-029: Windows installs the peer firewall only at tunnel startup.
	if platform != "windows" && !c.HasDNSRules() {
		return data
	}
	var b strings.Builder
	peers, dnsAt := 0, -1
	full := false
	for line := range strings.SplitAfterSeq(data, "\n") {
		content, _, _ := strings.Cut(line, "#")
		key, v, _ := strings.Cut(content, "=")
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "dns":
			if platform == "linux" {
				continue
			}
			for item := range strings.SplitSeq(v, ",") {
				if ip, err := netip.ParseAddr(strings.TrimSpace(item)); err == nil {
					if ip.Unmap().String() == DNSLoopback {
						return data
					}
					dnsAt = b.Len() + len(strings.TrimRight(content, " \t\n"))
				}
			}
		case "table":
			if platform == "windows" && strings.TrimSpace(v) == "off" {
				return data
			}
		case "[peer]":
			peers++
		case "allowedips":
			for item := range strings.SplitSeq(v, ",") {
				if prefix, err := netip.ParsePrefix(strings.TrimSpace(item)); err == nil && prefix.Bits() == 0 {
					full = true
				}
			}
		}
		b.WriteString(line)
	}
	if platform == "windows" && peers == 1 && full && dnsAt >= 0 {
		return data[:dnsAt] + ", " + DNSLoopback + data[dnsAt:]
	}
	return b.String()
}

// FR-012, FR-019: extract the upstream before redirecting any OS queries.
// A DNS directive may mix IP addresses and search suffixes.
func WireGuardDNS(data string) (servers []netip.Addr, search []string) {
	for line := range strings.SplitSeq(data, "\n") {
		line, _, _ = strings.Cut(line, "#")
		k, v, ok := strings.Cut(line, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(k), "DNS") {
			continue
		}
		for part := range strings.SplitSeq(v, ",") {
			field := strings.TrimSpace(part)
			if a, err := netip.ParseAddr(field); err == nil {
				servers = append(servers, a)
			} else if field != "" {
				search = append(search, field)
			}
		}
	}
	return
}

// FR-028: import host routes without taking ownership of previous edits.
func (c *Config) importDNSRoutes() error {
	servers, _ := WireGuardDNS(c.WireGuardConfig)
	for _, ip := range servers {
		if !ip.Is6() || ip.Is4In6() || !ip.IsGlobalUnicast() || ip.Zone() != "" {
			continue
		}
		dst := netip.PrefixFrom(ip, 128).String()
		if slices.ContainsFunc(c.Routes, func(r RouteConfig) bool { return r.Dst == dst }) {
			continue
		}
		if len(c.Routes) >= MaxRoutes {
			return errf(CodeRouteLimit, "DNS routes would exceed the limit of %d routes", MaxRoutes)
		}
		c.Routes = append(c.Routes, RouteConfig{Dst: dst})
	}
	return nil
}

// IsDirectDNSRoute reports whether a plain host route can reuse a route
// already provided on the same tunnel by WireGuard AllowedIPs.
func (c Config) IsDirectDNSRoute(r RouteConfig) bool {
	if r.Via != "" || r.Metric != 0 {
		return false
	}
	p, err := netip.ParsePrefix(r.Dst)
	if err != nil || p.Bits() != 128 {
		return false
	}
	servers, _ := WireGuardDNS(c.WireGuardConfig)
	return slices.Contains(servers, p.Addr())
}
