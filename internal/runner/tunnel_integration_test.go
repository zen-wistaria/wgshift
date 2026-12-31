//go:build integration

package runner

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"
)

// FR-018: a disposable interface with no endpoint, DNS, default routes or
// keepalive. Never load an operator's profile for integration testing.
func TestIntegrationTunnel_FR018(t *testing.T) {
	if err := CheckPrivilege(); err != nil {
		t.Skipf("administrator/root required: %v", err)
	}
	key := func() string {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(b)
	}
	name := fmt.Sprintf("ws%d", os.Getpid())
	if err := preflightTunnel(name); err != nil {
		t.Fatalf("WireGuard unavailable: %v", err)
	}
	dir := t.TempDir()
	data := "[Interface]\nPrivateKey = " + key() + "\nAddress = fd00:1234::2/128, 2001:db8:abcd::2/128\n[Peer]\nPublicKey = " + key() + "\nAllowedIPs = fd00:1234::1/128, 2001:db8:abcd::1/128\n"
	r := New()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	owned, err := r.TunnelUp(ctx, dir, name, data)
	if owned {
		defer func() {
			downCtx, stop := context.WithTimeout(context.Background(), 15*time.Second)
			defer stop()
			if err := r.TunnelDown(downCtx, dir, name); err != nil {
				t.Errorf("down: %v", err)
			}
			if exists, err := r.InterfaceExists(name); exists || err != nil {
				t.Errorf("interface after stop: %v, %v", exists, err)
			}
			path, _ := tunnelPath(dir, name)
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Error("runtime config not removed")
			}
		}()
	}
	if err != nil || !owned {
		t.Fatalf("up: %v", err)
	}
	if exists, err := r.InterfaceExists(name); err != nil || !exists {
		t.Fatalf("interface not ready: %v", err)
	}
	peers, err := TunnelPeers(name)
	if err != nil || len(peers) != 1 || !peers[0].Handshake.IsZero() {
		t.Fatalf("unexpected peer status: %v", err)
	}
	// FR-027: UDP connect selects a source without sending a packet.
	for _, ip := range []string{"2001:db8:1::2/64", "2001:db8:2::3/64"} {
		a := netip.MustParsePrefix(ip)
		if err := r.AddAddress(ctx, name, a); err != nil {
			t.Fatal(err)
		}
		for {
			c, err := net.DialUDP("udp6", nil, &net.UDPAddr{IP: net.ParseIP("2001:db8:abcd::1"), Port: 53})
			if err == nil {
				local := c.LocalAddr().(*net.UDPAddr).AddrPort().Addr()
				c.Close()
				if local == a.Addr() {
					break
				}
				err = fmt.Errorf("got %s, want %s", local, a.Addr())
			}
			select {
			case <-ctx.Done():
				t.Fatalf("FR-027: %v", err)
			case <-time.After(100 * time.Millisecond):
			}
		}
		if err := r.DeleteAddress(ctx, name, a); err != nil {
			t.Fatal(err)
		}
	}
}
