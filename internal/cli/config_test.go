package cli

// T-003 / FR-001 / FR-002 / FR-006: config CLI tests (API-01..API-05).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

var (
	cliTime  = time.Date(2026, 12, 29, 10, 15, 30, 0, time.UTC)
	cliTime2 = time.Date(2026, 12, 29, 11, 0, 0, 0, time.UTC)
	cliTime3 = time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
)

type cliRun struct {
	code   int
	stdout string
	stderr string
}

func runCLI(t *testing.T, args []string, admin bool, now time.Time) cliRun {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := runWith(args, &stdout, &stderr, runOptions{
		isAdmin: func() bool { return admin },
		now:     func() time.Time { return now },
	})
	if strings.ContainsRune(stdout.String(), '\x1b') {
		t.Errorf("stdout contains ANSI escape: %q", stdout.String())
	}
	if strings.ContainsRune(stderr.String(), '\x1b') {
		t.Errorf("stderr contains ANSI escape: %q", stderr.String())
	}
	return cliRun{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func baseSetArgs(dataDir string) []string {
	return []string{
		"config", "set",
		"--profile", "default",
		"--prefix", "2001:db8:abcd:1200::/60",
		"--loopback-prefix", "64",
		"--interface", "wg0",
		"--interval", "10m",
		"--data-dir", dataDir,
	}
}

func mustConfig(t *testing.T, dataDir string) {
	t.Helper()
	res := runCLI(t, baseSetArgs(dataDir), true, cliTime)
	if res.code != 0 {
		t.Fatalf("config set failed: code=%d stderr=%q", res.code, res.stderr)
	}
}

func snapshotFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	return data
}

func TestConfigCLI_SetShowGolden(t *testing.T) {
	dir := t.TempDir()
	configPath := config.ConfigPath(dir)

	res := runCLI(t, baseSetArgs(dir), true, cliTime)
	if res.code != 0 {
		t.Fatalf("config set exit = %d, stderr = %q", res.code, res.stderr)
	}
	if res.stderr != "" {
		t.Errorf("stderr = %q, want empty", res.stderr)
	}
	wantSummary := fmt.Sprintf("Profile: default\nConfig: %s\n\n"+
		"  prefix            2001:db8:abcd:1200::/60\n"+
		"  loopback prefix   /64\n"+
		"  pool size         16 subnets\n"+
		"  interface         wg0\n"+
		"  WireGuard         not imported\n"+
		"  interval          10m0s\n"+
		"  token rotate      false\n"+
		"  token threshold   0m\n"+
		"  routes            0\n"+
		"  blocked hosts     0\n", configPath)
	options := "\nAutomation and DNS\n" +
		"  rotate local      off\n" +
		"  reset local       off\n" +
		"  recycle           false\n" +
		"  recycle delay     off\n" +
		"  health            0s\n" +
		"  reconnect         false\n" +
		"  rotate failure    false\n" +
		"  public IP probe   false\n" +
		"  DNS cache         false\n" +
		"  DoH               false\n" +
		"  route domains     0  (wgshift config domain list)\n" +
		"  protected IPv6    0  (wgshift config protect list)\n" +
		"  blacklist         0  (wgshift config blacklist list)\n"
	want := "Saving config...\n" + wantSummary
	if res.stdout != want {
		t.Errorf("config set stdout:\n%q\nwant:\n%q", res.stdout, want)
	}

	res = runCLI(t, []string{"config", "show", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("config show exit = %d, stderr = %q", res.code, res.stderr)
	}
	wantSummary += options
	if res.stdout != wantSummary {
		t.Errorf("config show stdout:\n%q\nwant:\n%q", res.stdout, wantSummary)
	}
	if res.stderr != "" {
		t.Errorf("config show stderr = %q", res.stderr)
	}

	raw := snapshotFile(t, configPath)
	var persisted struct {
		Version           int    `json:"version"`
		IntervalSeconds   int    `json:"interval_seconds"`
		UpdatedAt         string `json:"updated_at"`
		LoopbackPrefixLen int    `json:"loopback_prefix_len"`
	}
	if err := json.Unmarshal(raw, &persisted); err != nil {
		t.Fatalf("config.json invalid JSON: %v", err)
	}
	if persisted.Version != 1 || persisted.IntervalSeconds != 600 ||
		persisted.UpdatedAt != "2026-12-29T10:15:30Z" ||
		persisted.LoopbackPrefixLen != 64 {
		t.Errorf("persisted = %+v", persisted)
	}
}

func TestConfigCLI_SetRequiresBaseFlagsFirst(t *testing.T) {
	dir := t.TempDir()
	res := runCLI(t, []string{
		"config", "set", "--profile", "default",
		"--prefix", "2001:db8:abcd:1200::/60",
		"--loopback-prefix", "64",
		"--data-dir", dir,
	}, true, cliTime)
	if res.code != 2 {
		t.Fatalf("exit = %d, want 2; stderr = %q", res.code, res.stderr)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	if !strings.Contains(res.stderr, "error[invalid_config]:") {
		t.Errorf("stderr missing invalid_config: %q", res.stderr)
	}
	if !strings.Contains(res.stderr, "--interface") || strings.Contains(res.stderr, "--interval") {
		t.Errorf("stderr required flags wrong: %q", res.stderr)
	}
	if !strings.Contains(res.stderr, "hint ") || !strings.Contains(res.stderr, "config set") {
		t.Errorf("stderr missing hint: %q", res.stderr)
	}
	if _, err := os.Stat(config.ConfigPath(dir)); !os.IsNotExist(err) {
		t.Errorf("config.json created on invalid first set: %v", err)
	}
}

func TestConfigCLI_SetIntervalOptionalDefaultsZero(t *testing.T) {
	dir := t.TempDir()
	res := runCLI(t, []string{
		"config", "set", "--profile", "default",
		"--prefix", "2001:db8:abcd:1200::/60",
		"--loopback-prefix", "64",
		"--interface", "wg0",
		"--data-dir", dir,
	}, true, cliTime)
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("exit = %d, stderr = %q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "  interval          0s\n") {
		t.Errorf("stdout missing default interval 0s: %q", res.stdout)
	}
	cfg, err := config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.IntervalSeconds != 0 {
		t.Errorf("IntervalSeconds = %d, want 0", cfg.IntervalSeconds)
	}
}

func TestConfigCLI_PartialSetAndTimestamps(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)

	res := runCLI(t, []string{"config", "set", "--interval", "0", "--interface", "wg1", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("partial set exit = %d, stderr = %q", res.code, res.stderr)
	}
	want := fmt.Sprintf("Profile: default\nConfig: %s\n\n"+
		"  prefix            2001:db8:abcd:1200::/60\n"+
		"  loopback prefix   /64\n"+
		"  pool size         16 subnets\n"+
		"  interface         wg1\n"+
		"  WireGuard         not imported\n"+
		"  interval          0s\n"+
		"  token rotate      false\n"+
		"  token threshold   0m\n"+
		"  routes            0\n"+
		"  blocked hosts     0\n", config.ConfigPath(dir))
	if !strings.HasSuffix(res.stdout, want) {
		t.Errorf("partial set stdout = %q, want suffix %q", res.stdout, want)
	}

	cfg, err := config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Interface != "wg1" || cfg.IntervalSeconds != 0 || cfg.Prefix != "2001:db8:abcd:1200::/60" {
		t.Errorf("cfg = %+v", cfg)
	}
	if cfg.UpdatedAt != "2026-12-29T11:00:00Z" {
		t.Errorf("UpdatedAt = %q", cfg.UpdatedAt)
	}
}

func TestConfigCLI_SetInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "loopback equals prefix", args: []string{"--loopback-prefix", "60"}},
		{name: "interval negative", args: []string{"--interval", "-1s"}},
		{name: "interval sub-second", args: []string{"--interval", "500ms"}},
		{name: "interval fractional", args: []string{"--interval", "1.5s"}},
		{name: "interval invalid", args: []string{"--interval", "sepuluh"}},
		{name: "prefix noncanonical", args: []string{"--prefix", "2001:db8:abcd:1200::1/60"}},
		{name: "interface control char", args: []string{"--interface", "wg0\n"}},
		{name: "loopback not int", args: []string{"--loopback-prefix", "abc"}},
		{name: "unknown flag", args: []string{"--bogus", "1"}},
		{name: "extra arg", args: []string{"extra"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			mustConfig(t, dir)
			before := snapshotFile(t, config.ConfigPath(dir))
			args := append([]string{"config", "set"}, tt.args...)
			args = append(args, "--data-dir", dir)
			res := runCLI(t, args, true, cliTime2)
			if res.code != 2 {
				t.Fatalf("exit = %d, want 2; stderr = %q", res.code, res.stderr)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, want empty", res.stdout)
			}
			if !strings.Contains(res.stderr, "error[invalid_config]:") {
				t.Errorf("stderr = %q", res.stderr)
			}
			if !strings.Contains(res.stderr, "hint ") {
				t.Errorf("stderr missing hint: %q", res.stderr)
			}
			if after := snapshotFile(t, config.ConfigPath(dir)); !bytes.Equal(before, after) {
				t.Errorf("config.json changed after invalid set")
			}
		})
	}
}

func TestConfigCLI_ShowMissing(t *testing.T) {
	dir := t.TempDir()
	selectProfile(t, dir, config.DefaultProfile)
	res := runCLI(t, []string{"config", "show", "--data-dir", dir}, true, cliTime)
	if res.code != 1 {
		t.Fatalf("exit = %d, want 1", res.code)
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want empty", res.stdout)
	}
	if !strings.Contains(res.stderr, "error[config_missing]:") {
		t.Errorf("stderr = %q", res.stderr)
	}
	if !strings.Contains(res.stderr, "hint ") || !strings.Contains(res.stderr, "config set") {
		t.Errorf("stderr missing config set hint: %q", res.stderr)
	}
}

func TestConfigSet_RejectAddressChangeWhenPoolUsed_CLI(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	cfg, err := config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		t.Fatalf("pool.New: %v", err)
	}
	st := state.NewPoolState(p.Fingerprint(), cliTime)
	st.NextIndex = 3
	if err := state.SavePoolState(state.StatePath(dir), st); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	before := snapshotFile(t, config.ConfigPath(dir))

	for _, change := range [][]string{
		{"--prefix", "2001:db8:abcd:1210::/60"},
		{"--loopback-prefix", "62"},
	} {
		args := append([]string{"config", "set"}, change...)
		args = append(args, "--data-dir", dir)
		res := runCLI(t, args, true, cliTime2)
		if res.code != 1 {
			t.Fatalf("%v exit = %d, want 1; stderr = %q", change, res.code, res.stderr)
		}
		if res.stdout != "" {
			t.Errorf("%v stdout = %q, want empty", change, res.stdout)
		}
		if !strings.Contains(res.stderr, "error[pool_in_use]:") {
			t.Errorf("%v stderr = %q", change, res.stderr)
		}
		if !strings.Contains(res.stderr, "reset") {
			t.Errorf("%v stderr missing reset hint: %q", change, res.stderr)
		}
		if after := snapshotFile(t, config.ConfigPath(dir)); !bytes.Equal(before, after) {
			t.Errorf("config.json changed after %v", change)
		}
	}

	res := runCLI(t, []string{"config", "set", "--interval", "20m", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("interval change exit = %d, stderr = %q", res.code, res.stderr)
	}
	cfg, err = config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.IntervalSeconds != 1200 || cfg.Prefix != "2001:db8:abcd:1200::/60" {
		t.Errorf("cfg = %+v", cfg)
	}
	if cfg.UpdatedAt != "2026-12-29T11:00:00Z" {
		t.Errorf("UpdatedAt = %q", cfg.UpdatedAt)
	}
}

func TestConfigEdits_NonPrefixPreservePoolState_CLI(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	cfg, err := config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		t.Fatalf("pool.New: %v", err)
	}
	st := state.NewPoolState(p.Fingerprint(), cliTime)
	st.NextIndex = 3
	if err := state.SavePoolState(state.StatePath(dir), st); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
	before := snapshotFile(t, state.StatePath(dir))

	for _, args := range [][]string{
		{"config", "set", "--interface", "wg1", "--interval", "20m",
			"--auto-rotate-tokens", "--token-threshold", "15m", "--data-dir", dir},
		{"config", "route", "add", "--dst", "2001:db8:ffff::/48", "--data-dir", dir},
		{"config", "block", "add", "--host", "fb.com", "--data-dir", dir},
	} {
		res := runCLI(t, args, true, cliTime2)
		if res.code != 0 {
			t.Fatalf("%v exit = %d, stderr = %q", args, res.code, res.stderr)
		}
	}
	if after := snapshotFile(t, state.StatePath(dir)); !bytes.Equal(before, after) {
		t.Errorf("state.json changed after non-prefix config edits")
	}
	if _, err := state.LoadPoolStateFor(state.StatePath(dir), p); err != nil {
		t.Errorf("LoadPoolStateFor after non-prefix config edits: %v", err)
	}
}

func TestRoute_AddListRemove(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	configPath := config.ConfigPath(dir)

	res := runCLI(t, []string{
		"config", "route", "add",
		"--dst", "::/0", "--via", "fe80::1", "--metric", "100",
		"--data-dir", dir,
	}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("route add exit = %d, stderr = %q", res.code, res.stderr)
	}
	wantAdd := "Profile: default\nRoute added:\n" +
		"  dst               ::/0\n" +
		"  dev               wg0\n" +
		"  via               fe80::1\n" +
		"  metric            100\n"
	if res.stdout != wantAdd {
		t.Errorf("route add stdout:\n%q\nwant:\n%q", res.stdout, wantAdd)
	}

	res = runCLI(t, []string{"config", "route", "list", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("route list exit = %d, stderr = %q", res.code, res.stderr)
	}
	wantList := "Profile: default\n\nDST   DEV  VIA      METRIC  OWNER\n" +
		"::/0  wg0  fe80::1     100  config\n"
	if res.stdout != wantList {
		t.Errorf("route list stdout:\n%q\nwant:\n%q", res.stdout, wantList)
	}

	// Duplicate identity.
	before := snapshotFile(t, configPath)
	res = runCLI(t, []string{
		"config", "route", "add", "--dst", "::/0",
		"--via", "fe80::2", "--data-dir", dir,
	}, true, cliTime2)
	if res.code != 1 {
		t.Fatalf("duplicate add exit = %d, want 1", res.code)
	}
	if !strings.Contains(res.stderr, "error[route_exists]:") {
		t.Errorf("stderr = %q", res.stderr)
	}
	if after := snapshotFile(t, configPath); !bytes.Equal(before, after) {
		t.Errorf("config.json changed after duplicate add")
	}

	// Second route without via/metric; list renders "-" and OWNER config.
	res = runCLI(t, []string{
		"config", "route", "add", "--dst", "2001:db8:ffff::/48",
		"--data-dir", dir,
	}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("second route add exit = %d, stderr = %q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "  via               -\n") ||
		!strings.Contains(res.stdout, "  metric            -\n") {
		t.Errorf("route add summary missing dash for omitted fields: %q", res.stdout)
	}
	res = runCLI(t, []string{"config", "route", "list", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("route list exit = %d, stderr = %q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "2001:db8:ffff::/48  wg0  -") ||
		!strings.Contains(res.stdout, "config\n") {
		t.Errorf("route list missing second route:\n%s", res.stdout)
	}

	// Changing the configured interface updates every configured route.
	res = runCLI(t, []string{
		"config", "set", "--interface", "wg1", "--data-dir", dir,
	}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("interface change exit = %d, stderr = %q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"config", "route", "list", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("route list after interface change exit = %d, stderr = %q", res.code, res.stderr)
	}
	if strings.Contains(res.stdout, "wg0") || strings.Count(res.stdout, "wg1") != 2 {
		t.Errorf("route list did not follow interface change:\n%s", res.stdout)
	}

	// Confirmation table has 2 rows and persisted updated_at.
	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Routes) != 2 || cfg.Interface != "wg1" {
		t.Errorf("cfg after adds = %+v", cfg)
	}
	if strings.Contains(string(snapshotFile(t, configPath)), `"dev"`) {
		t.Errorf("config.json stores route dev: %s", snapshotFile(t, configPath))
	}

	res = runCLI(t, []string{
		"config", "route", "remove", "--dst", "::/0",
		"--data-dir", dir,
	}, true, cliTime3)
	if res.code != 0 {
		t.Fatalf("route remove exit = %d, stderr = %q", res.code, res.stderr)
	}
	if res.stdout != "Profile: default\nRoute removed: ::/0 dev wg1\n" {
		t.Errorf("route remove stdout = %q", res.stdout)
	}
	cfg, err = config.Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].Dst != "2001:db8:ffff::/48" {
		t.Errorf("Routes after remove = %+v", cfg.Routes)
	}
	if cfg.UpdatedAt != "2026-12-29T12:00:00Z" {
		t.Errorf("UpdatedAt = %q", cfg.UpdatedAt)
	}

	before = snapshotFile(t, configPath)
	res = runCLI(t, []string{
		"config", "route", "remove", "--dst", "::/0",
		"--data-dir", dir,
	}, true, cliTime3)
	if res.code != 1 {
		t.Fatalf("missing remove exit = %d, want 1", res.code)
	}
	if !strings.Contains(res.stderr, "error[route_not_found]:") {
		t.Errorf("stderr = %q", res.stderr)
	}
	if !strings.Contains(res.stderr, "hint ") {
		t.Errorf("stderr missing hint: %q", res.stderr)
	}
	if after := snapshotFile(t, configPath); !bytes.Equal(before, after) {
		t.Errorf("config.json changed after missing remove")
	}
}

func TestRoute_Validation_CLI(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	configPath := config.ConfigPath(dir)
	before := snapshotFile(t, configPath)

	tests := []struct {
		name string
		args []string
	}{
		{name: "bad dst len", args: []string{"--dst", "2001:db8::/129"}},
		{name: "dst ipv4", args: []string{"--dst", "192.0.2.0/24"}},
		{name: "via ipv4", args: []string{"--dst", "::/0", "--via", "192.0.2.1"}},
		{name: "via multicast", args: []string{"--dst", "::/0", "--via", "ff02::1"}},
		{name: "metric zero", args: []string{"--dst", "::/0", "--metric", "0"}},
		{name: "metric too large", args: []string{"--dst", "::/0", "--metric", "10000"}},
		{name: "metric not int", args: []string{"--dst", "::/0", "--metric", "abc"}},
		{name: "missing dst", args: nil},
		{name: "empty dst", args: []string{"--dst", ""}},
		{name: "removed dev flag", args: []string{"--dst", "::/0", "--dev", "wg0"}},
		{name: "unknown flag", args: []string{"--dst", "::/0", "--bogus", "1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{"config", "route", "add"}, tt.args...)
			args = append(args, "--data-dir", dir)
			res := runCLI(t, args, true, cliTime2)
			if res.code != 2 {
				t.Fatalf("exit = %d, want 2; stderr = %q", res.code, res.stderr)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, want empty", res.stdout)
			}
			if !strings.Contains(res.stderr, "error[invalid_route]:") {
				t.Errorf("stderr = %q", res.stderr)
			}
			if !strings.Contains(res.stderr, "hint ") {
				t.Errorf("stderr missing hint: %q", res.stderr)
			}
			if after := snapshotFile(t, configPath); !bytes.Equal(before, after) {
				t.Errorf("config.json changed after invalid route")
			}
		})
	}

	for _, args := range [][]string{
		{"config", "route", "remove", "--data-dir", dir},
		{"config", "route", "remove", "--dev", "wg0", "--data-dir", dir},
		{"config", "route", "remove", "--dst", "::/0", "--dev", "wg0", "--data-dir", dir},
		{"config", "route", "remove", "--dst", "::/0", "extra", "--data-dir", dir},
	} {
		res := runCLI(t, args, true, cliTime2)
		if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_route]:") {
			t.Errorf("%v: code=%d stderr=%q", args, res.code, res.stderr)
		}
	}
}

func TestRoute_Limit_CLI(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		Version:           config.Version,
		Prefix:            "2001:db8:abcd:1200::/60",
		LoopbackPrefixLen: 64,
		Interface:         "wg0",
		IntervalSeconds:   600,
		Routes:            make([]config.RouteConfig, 0, config.MaxRoutes),
		UpdatedAt:         "2026-12-29T10:15:30Z",
	}
	for i := 1; i <= config.MaxRoutes; i++ {
		cfg.Routes = append(cfg.Routes, config.RouteConfig{
			Dst: fmt.Sprintf("2001:db8:%x::/48", i),
		})
	}
	if err := config.Save(config.ConfigPath(dir), cfg); err != nil {
		t.Fatalf("Save 64 routes: %v", err)
	}
	before := snapshotFile(t, config.ConfigPath(dir))

	res := runCLI(t, []string{
		"config", "route", "add", "--dst", "2001:db8:999::/48",
		"--data-dir", dir,
	}, true, cliTime2)
	if res.code != 1 {
		t.Fatalf("exit = %d, want 1; stderr = %q", res.code, res.stderr)
	}
	if !strings.Contains(res.stderr, "error[route_limit]:") {
		t.Errorf("stderr = %q", res.stderr)
	}
	if !strings.Contains(res.stderr, "hint ") {
		t.Errorf("stderr missing hint: %q", res.stderr)
	}
	if after := snapshotFile(t, config.ConfigPath(dir)); !bytes.Equal(before, after) {
		t.Errorf("config.json changed after route_limit")
	}
}

func TestRoute_CLI_ConfigMissing(t *testing.T) {
	dir := t.TempDir()
	selectProfile(t, dir, config.DefaultProfile)
	res := runCLI(t, []string{"config", "route", "list", "--data-dir", dir}, true, cliTime)
	if res.code != 1 || !strings.Contains(res.stderr, "error[config_missing]:") {
		t.Errorf("route list missing config: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"config", "route", "add", "--dst", "::/0", "--data-dir", dir}, true, cliTime)
	if res.code != 1 || !strings.Contains(res.stderr, "error[config_missing]:") {
		t.Errorf("route add missing config: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"config", "route", "remove", "--dst", "::/0", "--data-dir", dir}, true, cliTime)
	if res.code != 1 || !strings.Contains(res.stderr, "error[config_missing]:") {
		t.Errorf("route remove missing config: code=%d stderr=%q", res.code, res.stderr)
	}
}

func TestRoute_AddCommaList_CLI(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	configPath := config.ConfigPath(dir)

	res := runCLI(t, []string{
		"config", "route", "add",
		"--dst", "2001:db8:aaaa::/48, 2001:db8:bbbb::/48",
		"--via", "fe80::1", "--metric", "100",
		"--data-dir", dir,
	}, true, cliTime2)
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("route add list: code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "Routes added:\n") ||
		!strings.Contains(res.stdout, "  2001:db8:aaaa::/48\n") ||
		!strings.Contains(res.stdout, "  2001:db8:bbbb::/48\n") {
		t.Errorf("route add list stdout = %q", res.stdout)
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := []config.RouteConfig{
		{Dst: "2001:db8:aaaa::/48", Via: "fe80::1", Metric: 100},
		{Dst: "2001:db8:bbbb::/48", Via: "fe80::1", Metric: 100},
	}
	if len(cfg.Routes) != 2 || cfg.Routes[0] != want[0] || cfg.Routes[1] != want[1] {
		t.Errorf("Routes = %+v, want %+v", cfg.Routes, want)
	}

	before := snapshotFile(t, configPath)
	for _, tt := range []struct {
		name string
		dst  string
		code int
		err  string
	}{
		{"one invalid", "2001:db8:cccc::/48,192.0.2.0/24", 2, "error[invalid_route]:"},
		{"trailing comma", "2001:db8:cccc::/48,", 2, "error[invalid_route]:"},
		{"duplicate in list", "2001:db8:cccc::/48,2001:db8:cccc::/48", 1, "error[route_exists]:"},
		{"duplicate existing", "2001:db8:cccc::/48,2001:db8:aaaa::/48", 1, "error[route_exists]:"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := runCLI(t, []string{
				"config", "route", "add", "--dst", tt.dst, "--data-dir", dir,
			}, true, cliTime2)
			if res.code != tt.code || !strings.Contains(res.stderr, tt.err) {
				t.Fatalf("code=%d stderr=%q, want %d %q", res.code, res.stderr, tt.code, tt.err)
			}
			if after := snapshotFile(t, configPath); !bytes.Equal(before, after) {
				t.Errorf("config.json changed after rejected route list")
			}
		})
	}
}

func TestRoute_ListEmpty(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	res := runCLI(t, []string{"config", "route", "list", "--data-dir", dir}, true, cliTime)
	if res.code != 0 {
		t.Fatalf("exit = %d, stderr = %q", res.code, res.stderr)
	}
	if res.stdout != "Profile: default\n\nDST  DEV  VIA  METRIC  OWNER\n" {
		t.Errorf("empty route list stdout = %q", res.stdout)
	}
}

func TestPrivilege_NonAdminDenied(t *testing.T) {
	commands := [][]string{
		{"config", "set", "--prefix", "2001:db8:abcd:1200::/60", "--loopback-prefix", "64", "--interface", "wg0", "--interval", "10m"},
		{"config", "show"},
		{"config", "route", "add", "--dst", "::/0"},
		{"config", "route", "remove", "--dst", "::/0"},
		{"config", "route", "list"},
		{"config", "set", "--bogus", "1"},
	}
	for _, cmd := range commands {
		t.Run(strings.Join(cmd, " "), func(t *testing.T) {
			dir := t.TempDir()
			args := append(append([]string{}, cmd...), "--data-dir", dir)
			res := runCLI(t, args, false, cliTime)
			if res.code != 1 {
				t.Fatalf("exit = %d, want 1; stderr = %q", res.code, res.stderr)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, want empty", res.stdout)
			}
			if !strings.Contains(res.stderr, "error[permission_denied]:") {
				t.Errorf("stderr = %q", res.stderr)
			}
			if !strings.Contains(res.stderr, "hint ") {
				t.Errorf("stderr missing hint: %q", res.stderr)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("ReadDir: %v", err)
			}
			if len(entries) != 0 {
				t.Errorf("non-admin command touched data dir: %v", entries)
			}
		})
	}

	t.Run("non-admin leaves existing files unchanged", func(t *testing.T) {
		dir := t.TempDir()
		mustConfig(t, dir)
		before := snapshotFile(t, config.ConfigPath(dir))
		res := runCLI(t, []string{"config", "set", "--interval", "20m", "--data-dir", dir}, false, cliTime2)
		if res.code != 1 || !strings.Contains(res.stderr, "error[permission_denied]:") {
			t.Errorf("code=%d stderr=%q", res.code, res.stderr)
		}
		if after := snapshotFile(t, config.ConfigPath(dir)); !bytes.Equal(before, after) {
			t.Errorf("config.json changed by non-admin")
		}
	})

	t.Run("version, about, and help remain available", func(t *testing.T) {
		for _, args := range [][]string{{"version"}, {"about"}, {"help"}} {
			res := runCLI(t, args, false, cliTime)
			if res.code != 0 {
				t.Errorf("%v exit = %d, want 0; stderr = %q", args, res.code, res.stderr)
			}
			if res.stdout == "" {
				t.Errorf("%v produced empty stdout", args)
			}
		}
	})
}

func TestCLI_DataDirAnywhere(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	configPath := config.ConfigPath(dir)
	wantPrefix := "Profile: default\nConfig: " + configPath + "\n"

	variants := [][]string{
		{"--data-dir", dir, "config", "show"},
		{"config", "--data-dir", dir, "show"},
		{"config", "show", "--data-dir", dir},
		{"config", "show", "--data-dir=" + dir},
		{"config", "show"},
	}
	for i, args := range variants {
		if i == len(variants)-1 {
			args = append(args, "--data-dir="+dir)
		}
		res := runCLI(t, args, true, cliTime)
		if res.code != 0 {
			t.Fatalf("%v exit = %d, stderr = %q", args, res.code, res.stderr)
		}
		if !strings.HasPrefix(res.stdout, wantPrefix) {
			t.Errorf("%v stdout = %q, want prefix %q", args, res.stdout, wantPrefix)
		}
	}

	t.Run("set uses data-dir between args", func(t *testing.T) {
		other := t.TempDir()
		res := runCLI(t, []string{
			"config", "set", "--data-dir", other,
			"--profile", "default",
			"--prefix", "2001:db8:abcd:1200::/60",
			"--loopback-prefix", "64",
			"--interface", "wg0", "--interval", "10m",
		}, true, cliTime)
		if res.code != 0 {
			t.Fatalf("exit = %d, stderr = %q", res.code, res.stderr)
		}
		if _, err := os.Stat(filepath.Join(other, config.ConfigFileName)); err != nil {
			t.Errorf("config.json not in --data-dir: %v", err)
		}
	})

	for _, args := range [][]string{
		{"config", "show", "--data-dir"},
		{"config", "show", "--data-dir="},
	} {
		res := runCLI(t, args, true, cliTime)
		if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_config]:") {
			t.Errorf("%v: code=%d stderr=%q", args, res.code, res.stderr)
		}
	}

	res := runCLI(t, []string{"--data-dir", dir, "version"}, true, cliTime)
	if res.code != 0 || res.stdout != "wgshift "+Version+"\n" {
		t.Errorf("version with global flag: code=%d stdout=%q", res.code, res.stdout)
	}
}

func TestCLI_UnknownConfigCommand(t *testing.T) {
	tests := [][]string{
		{"config"},
		{"config", "bogus"},
		{"config", "route"},
		{"config", "route", "bogus"},
	}
	for _, args := range tests {
		res := runCLI(t, args, true, cliTime)
		if res.code != 2 {
			t.Errorf("%v exit = %d, want 2", args, res.code)
		}
		if !strings.Contains(res.stderr, "error[unknown_command]: ") {
			t.Errorf("%v stderr = %q", args, res.stderr)
		}
	}
}

func TestConfigCLI_TokenAutoRotate(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	res := runCLI(t, []string{
		"config", "set",
		"--auto-rotate-tokens", "--token-threshold", "15m",
		"--data-dir", dir,
	}, true, cliTime2)
	if res.code != 0 {
		t.Fatalf("token config exit = %d, stderr = %q", res.code, res.stderr)
	}
	cfg, err := config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.AutoRotateTokens || cfg.TokenThresholdMillions != 15 || cfg.TokenThresholdTokens() != 15_000_000 {
		t.Errorf("cfg token fields = %+v", cfg)
	}
	if !strings.Contains(res.stdout, "  token rotate      true\n") ||
		!strings.Contains(res.stdout, "  token threshold   15m\n") {
		t.Errorf("stdout missing token rows: %q", res.stdout)
	}

	res = runCLI(t, []string{
		"config", "set", "--token-threshold", "1000m", "--data-dir", dir,
	}, true, cliTime3)
	if res.code != 0 {
		t.Fatalf("1000m threshold exit = %d, stderr = %q", res.code, res.stderr)
	}
	cfg, err = config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.TokenThresholdMillions != 1000 || cfg.TokenThresholdTokens() != 1_000_000_000 {
		t.Errorf("1000m threshold = %+v", cfg)
	}

	res = runCLI(t, []string{
		"config", "set", "--auto-rotate-tokens=false", "--data-dir", dir,
	}, true, cliTime3)
	if res.code != 0 {
		t.Fatalf("disable token rotate exit = %d, stderr = %q", res.code, res.stderr)
	}
	cfg, err = config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.AutoRotateTokens || cfg.TokenThresholdMillions != 1000 {
		t.Errorf("partial token disable = %+v", cfg)
	}

	for _, bad := range [][]string{
		{"--token-threshold", "0m"},
		{"--token-threshold", "15"},
		{"--token-threshold", "1.5m"},
		{"--token-threshold", "15M"},
		{"--token-threshold", "-15m"},
		{"--token-threshold", "abc"},
		{"--token-threshold", "999999999999999999999999m"},
	} {
		before := snapshotFile(t, config.ConfigPath(dir))
		args := append([]string{"config", "set"}, bad...)
		args = append(args, "--data-dir", dir)
		res := runCLI(t, args, true, cliTime2)
		if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_config]:") {
			t.Errorf("%v: code=%d stderr=%q", bad, res.code, res.stderr)
		}
		if after := snapshotFile(t, config.ConfigPath(dir)); !bytes.Equal(before, after) {
			t.Errorf("config changed after invalid %v", bad)
		}
	}

	t.Run("first set auto true without threshold", func(t *testing.T) {
		fresh := t.TempDir()
		res := runCLI(t, []string{
			"config", "set", "--profile", "default",
			"--prefix", "2001:db8:abcd:1200::/60",
			"--loopback-prefix", "64",
			"--interface", "wg0", "--interval", "0",
			"--auto-rotate-tokens",
			"--data-dir", fresh,
		}, true, cliTime)
		if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_config]:") {
			t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
		}
		if _, err := os.Stat(config.ConfigPath(fresh)); !os.IsNotExist(err) {
			t.Errorf("config created on invalid token config: %v", err)
		}
	})
}
