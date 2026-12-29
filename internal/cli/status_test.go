package cli

// T-103 / FR-006 / FR-009: read-only `status` tests.

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"wg-out-change/internal/config"
	"wg-out-change/internal/pool"
	"wg-out-change/internal/state"
)

func summaryLine(label, value string) string {
	return fmt.Sprintf("  %-18s%s", label, value)
}

func routeRowFields(stdout string) [][]string {
	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	start := -1
	for i, line := range lines {
		if line == "Routes" {
			start = i + 1
			break
		}
	}
	if start < 0 || start >= len(lines) {
		return nil
	}
	var rows [][]string
	for _, line := range lines[start:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		rows = append(rows, strings.Fields(line))
	}
	return rows
}

func TestStatus_StatesReadOnly(t *testing.T) {
	const (
		activeAddr = "2001:db8:abcd:1210::1/64"
		routeDst   = "::/0"
	)
	owned := state.OwnedRoute{Dst: routeDst, Dev: "wg0", Via: "fe80::1", Metric: 100}
	cfgRoute := config.RouteConfig{Dst: routeDst, Dev: "wg0", Via: "fe80::1", Metric: 100}
	cfgRoute2 := config.RouteConfig{Dst: "2001:db8:ff00::/48", Dev: "wg0", Via: "fe80::2", Metric: 200}
	setupConfig := func(t *testing.T, dir string) config.Config {
		cfg := baseConfig(cfgRoute, cfgRoute2)
		saveConfig(t, dir, cfg)
		return cfg
	}

	tests := []struct {
		name         string
		setup        func(t *testing.T, dir string)
		wantState    string
		wantPID      string
		wantActive   string
		wantRecovery string
		wantOwner    string
		wantRows     int
	}{
		{
			name: "stopped",
			setup: func(t *testing.T, dir string) {
				cfg := setupConfig(t, dir)
				savePoolState(t, dir, cfg, 2, "")
			},
			wantState:    "stopped",
			wantPID:      "-",
			wantActive:   "-",
			wantRecovery: "none",
			wantOwner:    "config",
			wantRows:     2,
		},
		{
			name: "running",
			setup: func(t *testing.T, dir string) {
				cfg := setupConfig(t, dir)
				savePoolState(t, dir, cfg, 2, activeAddr)
				saveSession(t, dir, newTestSession(t, 4821, activeAddr, owned))
				acquireLock(t, dir)
			},
			wantState:    "running",
			wantPID:      "4821",
			wantActive:   activeAddr,
			wantRecovery: "none",
			wantOwner:    "sesi",
			wantRows:     1,
		},
		{
			name: "recovery_needed",
			setup: func(t *testing.T, dir string) {
				cfg := setupConfig(t, dir)
				savePoolState(t, dir, cfg, 2, activeAddr)
				saveSession(t, dir, newTestSession(t, 5150, activeAddr, owned))
			},
			wantState:    "recovery_needed",
			wantPID:      "5150",
			wantActive:   activeAddr,
			wantRecovery: "needed",
			wantOwner:    "sesi",
			wantRows:     1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			tt.setup(t, dir)
			before := snapshotTree(t, dir)
			res := invokeWithOpts([]string{"status", "--data-dir", dir}, runOptions{
				isAdmin: func() bool { return false },
				now:     fixedNow,
			})
			if res.code != 0 || res.stderr != "" {
				t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
			}
			if strings.ContainsRune(res.stdout, '\x1b') {
				t.Errorf("status output contains ANSI: %q", res.stdout)
			}
			assertTreeUnchanged(t, dir, before)
			for _, want := range []string{
				"Config\n",
				summaryLine("prefix", "2001:db8:abcd:1200::/56"),
				summaryLine("pool", "/60 (16 subnet)"),
				summaryLine("loopback prefix", "/64"),
				summaryLine("interface", "wg0"),
				summaryLine("interval", "10m0s"),
				"\nSession\n",
				summaryLine("state", tt.wantState),
				summaryLine("pid", tt.wantPID),
				summaryLine("active", tt.wantActive),
				summaryLine("pool used", "2/16"),
				summaryLine("recovery", tt.wantRecovery),
				"\nRoutes\n",
			} {
				if !strings.Contains(res.stdout, want) {
					t.Errorf("stdout missing %q:\n%s", want, res.stdout)
				}
			}
			rows := routeRowFields(res.stdout)
			if len(rows) != tt.wantRows+1 {
				t.Fatalf("route rows = %v, want header + %d data rows\n%s", rows, tt.wantRows, res.stdout)
			}
			wantHeader := []string{"dst", "dev", "via", "metric", "owner"}
			if fmt.Sprint(rows[0]) != fmt.Sprint(wantHeader) {
				t.Errorf("route header = %v, want %v", rows[0], wantHeader)
			}
			wantRow := []string{routeDst, "wg0", "fe80::1", "100", tt.wantOwner}
			if fmt.Sprint(rows[1]) != fmt.Sprint(wantRow) {
				t.Errorf("route row = %v, want %v", rows[1], wantRow)
			}
			if tt.wantRows == 2 {
				wantSecond := []string{"2001:db8:ff00::/48", "wg0", "fe80::2", "200", "config"}
				if fmt.Sprint(rows[2]) != fmt.Sprint(wantSecond) {
					t.Errorf("second route row = %v, want %v", rows[2], wantSecond)
				}
			}
		})
	}
}

func TestStatus_ConfigMissing(t *testing.T) {
	dir := t.TempDir()
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"status", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return false },
		now:     fixedNow,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[config_missing]:") ||
		!strings.Contains(res.stderr, "saran:") || !strings.Contains(res.stderr, "config set") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}

func TestStatus_CorruptAndMismatchState(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(t *testing.T, dir string)
		wantCode string
	}{
		{
			name: "corrupt state",
			setup: func(t *testing.T, dir string) {
				saveConfig(t, dir, baseConfig())
				if err := os.WriteFile(state.StatePath(dir), []byte("{"), 0o600); err != nil {
					t.Fatalf("WriteFile: %v", err)
				}
			},
			wantCode: "invalid_state",
		},
		{
			name: "state mismatch",
			setup: func(t *testing.T, dir string) {
				saveConfig(t, dir, baseConfig())
				other, err := pool.New("2001:db8:abcd:1200::/56", 64, 64)
				if err != nil {
					t.Fatalf("pool.New: %v", err)
				}
				ps := state.NewPoolState(other.Fingerprint(), cliTime)
				ps.NextIndex = 1
				if err := state.SavePoolState(state.StatePath(dir), ps); err != nil {
					t.Fatalf("SavePoolState: %v", err)
				}
			},
			wantCode: "state_mismatch",
		},
		{
			name: "corrupt session",
			setup: func(t *testing.T, dir string) {
				cfg := baseConfig()
				saveConfig(t, dir, cfg)
				savePoolState(t, dir, cfg, 1, "")
				if err := os.WriteFile(state.SessionPath(dir), []byte("{"), 0o600); err != nil {
					t.Fatalf("WriteFile: %v", err)
				}
			},
			wantCode: "invalid_state",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			tt.setup(t, dir)
			before := snapshotTree(t, dir)
			res := invokeWithOpts([]string{"status", "--data-dir", dir}, runOptions{
				isAdmin: func() bool { return true },
				now:     fixedNow,
			})
			if res.code != 1 || !strings.Contains(res.stderr, "error["+tt.wantCode+"]:") ||
				!strings.Contains(res.stderr, "saran:") {
				t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, want empty", res.stdout)
			}
			assertTreeUnchanged(t, dir, before)
		})
	}
}

func TestStatus_PermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod does not reliably deny read on Windows")
	}
	dir := t.TempDir()
	cfg := baseConfig()
	saveConfig(t, dir, cfg)
	path := config.ConfigPath(dir)
	if err := os.Chmod(path, 0); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
	if _, err := os.ReadFile(path); err == nil {
		t.Skip("process can read chmod 000 file (root)")
	}
	res := invokeWithOpts([]string{"status", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return false },
		now:     fixedNow,
	})
	if res.code != 1 || !strings.Contains(res.stderr, "error[permission_denied]:") ||
		!strings.Contains(res.stderr, "saran:") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestStatus_MissingStateAndSessionIsReadOnly(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	before := snapshotTree(t, dir)
	res := invokeWithOpts([]string{"status", "--data-dir", dir}, runOptions{
		isAdmin: func() bool { return false },
		now:     func() time.Time { return cliTime },
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, summaryLine("pool used", "0/16")) {
		t.Errorf("stdout missing 0/16: %s", res.stdout)
	}
	assertTreeUnchanged(t, dir, before)
}
