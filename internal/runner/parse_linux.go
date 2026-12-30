package runner

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"

	"wgshift/internal/config"
)

// FR-020: parse the declarative subset before creating a kernel device.
// Never propagate parser or resolver errors containing imported values.
type tunnelConfig struct {
	device     wgtypes.Config
	addresses  []net.IPNet
	mtu, table int
}

var errTunnelConfig = errors.New("invalid WireGuard network settings")

func parseTunnel(ctx context.Context, data string) (tunnelConfig, error) {
	var c tunnelConfig
	if !config.ValidWireGuard(data) {
		return c, errTunnelConfig
	}
	c.device.ReplacePeers = true
	var peer *wgtypes.PeerConfig
	for line := range strings.SplitSeq(data, "\n") {
		line, _, _ = strings.Cut(line, "#")
		key, value, _ := strings.Cut(line, "=")
		value = strings.TrimSpace(value)
		key = strings.ToLower(strings.TrimSpace(key))
		switch key {
		case "[peer]":
			c.device.Peers = append(c.device.Peers, wgtypes.PeerConfig{ReplaceAllowedIPs: true})
			peer = &c.device.Peers[len(c.device.Peers)-1]
		case "privatekey", "publickey", "presharedkey":
			k, err := wgtypes.ParseKey(value)
			if err != nil || k == (wgtypes.Key{}) && key != "presharedkey" {
				return c, errTunnelConfig
			}
			switch key {
			case "privatekey":
				c.device.PrivateKey = &k
			case "publickey":
				peer.PublicKey = k
			case "presharedkey":
				peer.PresharedKey = &k
			}
		case "listenport", "mtu", "persistentkeepalive":
			if key == "persistentkeepalive" && value == "off" {
				value = "0"
			}
			n, err := strconv.ParseUint(value, 10, 16)
			if err != nil {
				return c, errTunnelConfig
			}
			v := int(n)
			switch key {
			case "listenport":
				c.device.ListenPort = &v
			case "mtu":
				if v < 68 {
					return c, errTunnelConfig
				}
				c.mtu = v
			case "persistentkeepalive":
				d := time.Duration(n) * time.Second
				peer.PersistentKeepaliveInterval = &d
			}
		case "fwmark":
			if value == "off" {
				value = "0"
			}
			n, err := strconv.ParseUint(value, 0, 32)
			if err != nil {
				return c, errTunnelConfig
			}
			mark := int(n)
			c.device.FirewallMark = &mark
		case "table":
			switch value {
			case "auto":
				c.table = 0
			case "off":
				c.table = -1
			default:
				n, err := strconv.ParseUint(value, 10, 32)
				if err != nil || n == 0 {
					return c, errTunnelConfig
				}
				c.table = int(n)
			}
		case "endpoint":
			host, port, err := net.SplitHostPort(value)
			n, numErr := strconv.ParseUint(port, 10, 16)
			if err != nil || host == "" || numErr != nil || n == 0 {
				return c, errTunnelConfig
			}
			ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
			if err != nil || len(ips) == 0 {
				return c, errTunnelConfig
			}
			peer.Endpoint = net.UDPAddrFromAddrPort(netip.AddrPortFrom(ips[0].Unmap(), uint16(n)))
		case "address", "allowedips":
			for item := range strings.SplitSeq(value, ",") {
				item = strings.TrimSpace(item)
				if key == "address" && !strings.Contains(item, "/") {
					ip, err := netip.ParseAddr(item)
					if err != nil {
						return c, errTunnelConfig
					}
					item = netip.PrefixFrom(ip, ip.BitLen()).String()
				}
				ip, prefix, err := net.ParseCIDR(item)
				if err != nil {
					return c, errTunnelConfig
				}
				if key == "address" {
					prefix.IP = ip
					c.addresses = append(c.addresses, *prefix)
				} else {
					peer.AllowedIPs = append(peer.AllowedIPs, *prefix)
				}
			}
		}
	}
	return c, nil
}
