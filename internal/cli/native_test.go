package cli

import (
	"bytes"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"wgshift/internal/runner"
)

func TestInterfaceStatus_FR020(t *testing.T) {
	for _, tc := range []struct {
		iface *net.Interface
		want  string
	}{{nil, "unavailable"}, {&net.Interface{}, "down"}, {&net.Interface{Flags: net.FlagUp}, "up"}} {
		if got := interfaceStatus(tc.iface); got != tc.want {
			t.Errorf("interface state %q, want %q", got, tc.want)
		}
	}
}

func TestPeerStatus_FR020(t *testing.T) {
	rows := peerRows("wg0", []runner.PeerStatus{{Endpoint: "[2001:db8::1]:51820", Keepalive: 25, Sent: 7, Received: 9}, {Handshake: time.Unix(1, 0)}}, nil)
	var out bytes.Buffer
	if err := WriteSummary(&out, rows); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"wg0", "[2001:db8::1]:51820", "25s", "1970-01-01T00:00:01Z", "handshake", "7 B", "9 B"} {
		if !strings.Contains(out.String(), s) {
			t.Errorf("missing %s in %s", s, out.String())
		}
	}
	if rows := peerRows("wg0", nil, errors.New("private detail")); len(rows) != 2 || rows[1].Value != "unavailable" {
		t.Fatal("failed telemetry must not disclose details")
	}
}

func TestMaintenance_FR020(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 1, "")
	before := snapshotTree(t, dir)
	args := []string{"--wgshift-maintenance", "--data-dir", dir}
	if res := invokeWithOpts(args, runOptions{isAdmin: func() bool { return false }}); res.code != 1 {
		t.Fatalf("permission: %+v", res)
	}
	if res := invokeWithOpts(args, runOptions{isAdmin: func() bool { return true }}); res.code != 0 {
		t.Fatalf("maintenance: %+v", res)
	}
	assertTreeUnchanged(t, dir, before)
}
