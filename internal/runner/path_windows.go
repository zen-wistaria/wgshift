package runner

import (
	"golang.org/x/sys/windows"
	"net/netip"
)

// FR-033: Windows resolves metrics and longest-prefix matches.
func RouteIndex(ip netip.Addr) (int, error) {
	var index uint32
	err := windows.GetBestInterfaceEx(&windows.SockaddrInet6{Addr: ip.As16()}, &index)
	return int(index), err
}
