package runner

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

func TestTunnelWait_FR018(t *testing.T) {
	count := 0
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if err := waitTunnel(ctx, func() bool { count++; return count == 2 }); err != nil || count != 2 {
		t.Fatalf("readiness attempts=%d err=%v", count, err)
	}
	cancel()
	if err := waitTunnel(ctx, func() bool { return true }); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestTunnelPath_FR018(t *testing.T) {
	for _, name := range []string{"", "..", "-h", "a/b", "a\\b", "wg0;echo", strings.Repeat("x", 33)} {
		if _, err := tunnelPath(t.TempDir(), name); err == nil {
			t.Errorf("invalid interface %q", name)
		}
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, iface := range ifaces {
		if _, err := tunnelPath(t.TempDir(), iface.Name); err != nil {
			continue
		}
		owned, err := New().TunnelUp(t.Context(), t.TempDir(), iface.Name, "")
		if owned || ErrorCode(err) != "start_failed" {
			t.Fatalf("existing interface: owned=%v err=%v", owned, err)
		}
		return
	}
	t.Skip("no existing interface with a valid WireGuard name")
}
