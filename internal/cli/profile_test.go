package cli

// FR-017: named profiles, sticky default selection, and per-profile isolation.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wgshift/internal/config"
	"wgshift/internal/runner"
	"wgshift/internal/state"
)

func profileSetArgs(dataDir, profile, prefix, iface string) []string {
	return []string{
		"config", "set", "--profile", profile,
		"--prefix", prefix,
		"--loopback-prefix", "64",
		"--interface", iface,
		"--data-dir", dataDir,
	}
}

func TestProfile_DefaultAndNamedDirs_FR017(t *testing.T) {
	dir := t.TempDir()
	res := runCLI(t, profileSetArgs(dir, "default", "2001:db8:abcd:1200::/60", "wg0"), true, cliTime)
	if res.code != 0 {
		t.Fatalf("default config set: code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "Profile: default\n") {
		t.Errorf("default config set stdout = %q", res.stdout)
	}
	if _, err := os.Stat(config.ConfigPath(dir)); err != nil {
		t.Fatalf("default config not in data dir root: %v", err)
	}

	res = runCLI(t, profileSetArgs(dir, "work-1", "2001:db8:ef00::/60", "wg1"), true, cliTime)
	if res.code != 0 {
		t.Fatalf("work config set: code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "Profile: work-1\n") {
		t.Errorf("work config set stdout = %q", res.stdout)
	}
	workDir := config.ProfileDataDir(dir, "work-1")
	if _, err := os.Stat(config.ConfigPath(workDir)); err != nil {
		t.Fatalf("named config not under profiles/: %v", err)
	}

	selected, ok, err := config.LoadSelectedProfile(dir)
	if err != nil || !ok || selected != "work-1" {
		t.Fatalf("selected profile = %q ok=%v err=%v", selected, ok, err)
	}

	res = runCLI(t, []string{"config", "show", "--data-dir", dir}, true, cliTime)
	if res.code != 0 {
		t.Fatalf("work config show: code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "Profile: work-1\n") ||
		!strings.Contains(res.stdout, config.ConfigPath(workDir)) ||
		!strings.Contains(res.stdout, "2001:db8:ef00::/60") {
		t.Errorf("work config show stdout = %q", res.stdout)
	}

	res = runCLI(t, []string{"status", "--data-dir", dir}, true, cliTime)
	if res.code != 0 {
		t.Fatalf("work status: code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stdout, "work-1") || !strings.Contains(res.stdout, "wg1") ||
		strings.Contains(res.stdout, "wg0") {
		t.Errorf("work status stdout = %q", res.stdout)
	}
}

func TestProfile_StickySelection_FR017(t *testing.T) {
	dir := t.TempDir()
	if res := runCLI(t, profileSetArgs(dir, "work", "2001:db8:ef00::/60", "wg1"), true, cliTime); res.code != 0 {
		t.Fatalf("initial set: code=%d stderr=%q", res.code, res.stderr)
	}

	res := runCLI(t, []string{
		"config", "set", "--interval", "20m", "--data-dir", dir,
	}, true, cliTime2)
	if res.code != 0 || !strings.Contains(res.stdout, "Profile: work\n") {
		t.Fatalf("follow-up set: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	workDir := filepath.Join(dir, "profiles", "work")
	cfg, err := config.Load(config.ConfigPath(workDir))
	if err != nil {
		t.Fatalf("load work profile: %v", err)
	}
	if cfg.Interface != "wg1" || cfg.IntervalSeconds != 1200 {
		t.Errorf("work config = %+v", cfg)
	}
	if _, err := os.Stat(config.ConfigPath(dir)); !os.IsNotExist(err) {
		t.Errorf("root default config was created/overridden: %v", err)
	}

	res = runCLI(t, []string{"config", "route", "add", "--dst", "::/0", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 || !strings.Contains(res.stdout, "Profile: work\n") {
		t.Fatalf("route add: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	if _, err := os.Stat(config.ConfigPath(dir)); !os.IsNotExist(err) {
		t.Errorf("route add created/edited root default config: %v", err)
	}

	if res := runCLI(t, []string{"config", "use", "default", "--data-dir", dir}, true, cliTime2); res.code != 1 {
		t.Fatalf("use missing profile: code=%d stderr=%q", res.code, res.stderr)
	}
	selected, ok, err := config.LoadSelectedProfile(dir)
	if err != nil || !ok || selected != "work" {
		t.Errorf("selection changed by failed use: %q ok=%v err=%v", selected, ok, err)
	}
}

func TestProfile_UseSwitchesDefault_FR017(t *testing.T) {
	dir := t.TempDir()
	if res := runCLI(t, profileSetArgs(dir, "default", "2001:db8:abcd:1200::/60", "wg0"), true, cliTime); res.code != 0 {
		t.Fatalf("default set: %+v", res)
	}
	if res := runCLI(t, profileSetArgs(dir, "work", "2001:db8:ef00::/60", "wg1"), true, cliTime); res.code != 0 {
		t.Fatalf("work set: %+v", res)
	}

	res := runCLI(t, []string{"config", "use", "default", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 || res.stdout != "Default profile: default\n" {
		t.Fatalf("use default: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	res = runCLI(t, []string{"config", "use", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 || res.stdout != "Default profile: default\n" {
		t.Errorf("show default: code=%d stdout=%q", res.code, res.stdout)
	}
	res = runCLI(t, []string{"config", "show", "--data-dir", dir}, true, cliTime2)
	if res.code != 0 || !strings.Contains(res.stdout, "Profile: default\n") ||
		!strings.Contains(res.stdout, "2001:db8:abcd:1200::/60") {
		t.Errorf("show selected default: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
}

func TestProfile_LegacyRootConfig_FR017(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	res := runCLI(t, []string{"config", "show", "--data-dir", dir}, true, cliTime)
	if res.code != 0 || !strings.Contains(res.stdout, "Profile: default\n") {
		t.Fatalf("legacy show: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	res = runCLI(t, []string{"config", "use", "--data-dir", dir}, true, cliTime)
	if res.code != 0 || res.stdout != "Default profile: default\n" {
		t.Errorf("legacy use: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
}

func TestProfile_RequiredBeforeConfig_FR017(t *testing.T) {
	cases := [][]string{
		{"config", "set", "--prefix", "2001:db8:abcd:1200::/60", "--loopback-prefix", "64", "--interface", "wg0"},
		{"config", "show"},
		{"config", "route", "list"},
		{"config", "block", "list"},
		{"status"},
		{"start"},
		{"stop"},
		{"rotate"},
		{"reset", "--yes"},
	}
	for _, base := range cases {
		dir := t.TempDir()
		args := append(append([]string{}, base...), "--data-dir", dir)
		res := runCLI(t, args, true, cliTime)
		if res.code != 2 || !strings.Contains(res.stderr, "error[profile_required]:") ||
			!strings.Contains(res.stderr, "hint ") {
			t.Errorf("%v: code=%d stderr=%q", args, res.code, res.stderr)
		}
		if res.stdout != "" {
			t.Errorf("%v stdout = %q, want empty", args, res.stdout)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir: %v", err)
		}
		if len(entries) != 0 {
			t.Errorf("%v touched data dir: %v", args, entries)
		}
	}
}

func TestProfile_ListProfiles_FR017(t *testing.T) {
	dir := t.TempDir()
	res := runCLI(t, []string{"config", "profiles", "--data-dir", dir}, true, cliTime)
	if res.code != 0 || res.stdout != "PROFILE  DEFAULT\n" {
		t.Fatalf("empty list: code=%d stdout=%q stderr=%q", res.code, res.stdout, res.stderr)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("empty list touched data dir: %v %v", entries, err)
	}

	for _, args := range [][]string{
		profileSetArgs(dir, "work", "2001:db8:ef00::/60", "wg1"),
		profileSetArgs(dir, "default", "2001:db8:abcd:1200::/60", "wg0"),
		profileSetArgs(dir, "alpha", "2001:db8:aa00::/60", "wg2"),
	} {
		if res := runCLI(t, args, true, cliTime); res.code != 0 {
			t.Fatalf("%v: code=%d stderr=%q", args, res.code, res.stderr)
		}
	}
	if res := runCLI(t, []string{"config", "use", "work", "--data-dir", dir}, true, cliTime); res.code != 0 {
		t.Fatalf("use work: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"config", "profiles", "--data-dir", dir}, true, cliTime)
	want := "PROFILE  DEFAULT\nalpha    no\ndefault  no\nwork     yes\n"
	if res.code != 0 || res.stdout != want {
		t.Errorf("profiles: code=%d stdout=%q want %q stderr=%q", res.code, res.stdout, want, res.stderr)
	}
}

func TestProfile_FlagOnlyForConfigSet_FR017(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	workDir := config.ProfileDataDir(dir, "work")
	saveConfig(t, workDir, baseConfig())
	selectProfile(t, dir, "default")

	spawned := false
	opts := runOptions{
		isAdmin:        func() bool { return true },
		now:            fixedNow,
		newRunner:      func() runner.Runner { return &runner.Fake{} },
		checkPrivilege: func() error { return nil },
		spawnBackground: func(string, []string, string) error {
			spawned = true
			return nil
		},
	}
	for _, args := range [][]string{
		{"start", "--profile", "work", "--data-dir", dir},
		{"stop", "--profile", "work", "--data-dir", dir},
		{"status", "--profile", "work", "--data-dir", dir},
		{"rotate", "--profile", "work", "--data-dir", dir},
		{"reset", "--yes", "--profile", "work", "--data-dir", dir},
		{"config", "show", "--profile", "work", "--data-dir", dir},
		{"config", "use", "--profile", "work", "--data-dir", dir},
		{"config", "profiles", "--profile", "work", "--data-dir", dir},
		{"config", "route", "list", "--profile", "work", "--data-dir", dir},
		{"config", "block", "list", "--profile", "work", "--data-dir", dir},
	} {
		res := invokeWithOpts(args, opts)
		if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_config]:") {
			t.Errorf("%v: code=%d stderr=%q", args, res.code, res.stderr)
		}
	}
	if spawned {
		t.Error("start --profile spawned a background session")
	}
	selected, ok, err := config.LoadSelectedProfile(dir)
	if err != nil || !ok || selected != "default" {
		t.Errorf("selection = %q ok=%v err=%v", selected, ok, err)
	}
}

func TestProfile_InvalidNames_FR017(t *testing.T) {
	dir := t.TempDir()
	cases := [][]string{
		{"config", "set", "--profile", "", "--data-dir", dir},
		{"config", "set", "--profile=", "--data-dir", dir},
		{"config", "set", "--profile", "../../x", "--data-dir", dir},
		{"config", "set", "--profile", "Work", "--data-dir", dir},
		{"config", "set", "--profile", "a/b", "--data-dir", dir},
		{"config", "set", "--profile", "-work", "--data-dir", dir},
		{"config", "set", "--profile", "con", "--data-dir", dir},
		{"config", "set", "--profile", "lpt1", "--data-dir", dir},
		{"config", "set", "--profile", strings.Repeat("a", 33), "--data-dir", dir},
		{"config", "set", "--profile", "--data-dir", dir},
		{"config", "set", "--profile"},
	}
	for _, args := range cases {
		res := runCLI(t, args, true, cliTime)
		if res.code != 2 || !strings.Contains(res.stderr, "error[invalid_config]:") {
			t.Errorf("%v: code=%d stderr=%q", args, res.code, res.stderr)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("invalid profile commands touched data dir: %v", entries)
	}
}

func TestStart_SelectedProfileUsesProfileDir_FR017(t *testing.T) {
	dir := t.TempDir()
	workDir := config.ProfileDataDir(dir, "work")
	saveConfig(t, workDir, importedConfig(config.RouteConfig{Dst: "::/0"}))
	selectProfile(t, dir, "work")

	var gotArgs []string
	res := invokeWithOpts([]string{"start", "--data-dir", dir}, runOptions{
		isAdmin:        func() bool { return true },
		now:            fixedNow,
		newRunner:      func() runner.Runner { return &runner.Fake{} },
		checkPrivilege: func() error { return nil },
		spawnBackground: func(exe string, args []string, logPath string) error {
			gotArgs = append([]string(nil), args...)
			if logPath != state.LogPath(workDir) {
				t.Errorf("logPath = %q, want %q", logPath, state.LogPath(workDir))
			}
			return state.WriteStartResult(state.StartResultPath(workDir), state.StartResult{OK: true})
		},
	})
	if res.code != 0 || res.stderr != "" {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	wantArgs := []string{"--data-dir", workDir, backgroundDaemonArg}
	if strings.Join(gotArgs, "|") != strings.Join(wantArgs, "|") {
		t.Errorf("spawn args = %q, want %q", gotArgs, wantArgs)
	}
	if !strings.Contains(res.stdout, "Profile: work\n") || !strings.Contains(res.stdout, state.LogPath(workDir)) {
		t.Errorf("stdout = %q, want profile work and log %q", res.stdout, state.LogPath(workDir))
	}
}

func TestProfile_IndependentLock_FR017(t *testing.T) {
	dir := t.TempDir()
	acquireLock(t, dir)
	workDir := config.ProfileDataDir(dir, "work")
	saveConfig(t, workDir, baseConfig())
	selectProfile(t, dir, "work")

	res := runCLI(t, []string{"rotate", "--data-dir", dir}, true, cliTime)
	if res.code != 1 || !strings.Contains(res.stderr, "error[not_running]:") {
		t.Errorf("work rotate with default lock held: code=%d stderr=%q", res.code, res.stderr)
	}
}
