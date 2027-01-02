package cli

// FR-017: named profiles, sticky default selection, and per-profile isolation.

import (
	"os"
	"path/filepath"
	"reflect"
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
	if res.code != 0 || res.stdout != "PROFILE  DEFAULT  CONFIG\n" {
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
	want := "PROFILE  DEFAULT  CONFIG\nalpha    no       saved\ndefault  no       saved\nwork     yes      saved\n"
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

func TestProfileLifecycle_FR017(t *testing.T) {
	dir := t.TempDir()
	run := func(line string, code int) string {
		t.Helper()
		r := runCLI(t, append([]string{"--data-dir", dir}, strings.Fields(line)...), true, cliTime)
		if r.code != code {
			t.Fatalf("%s: %+v", line, r)
		}
		return r.stdout + r.stderr
	}
	run("config profiles add work", 0)
	work := config.ProfileDataDir(dir, "work")
	for _, path := range []string{config.ConfigPath(work), state.StatePath(work)} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected file %s: %v", path, err)
		}
	}
	if out := run("config profiles list", 0); !strings.Contains(out, "work     yes      pending") || out != run("config profiles", 0) {
		t.Fatal(out)
	}
	run("config profiles add work", 2)
	run("config profiles add ../bad", 2)
	run("config profiles remove ../bad", 2)
	run("config profiles remove missing", 2)
	run("config set --interval 2m", 2)
	if out := run("start", 1); !strings.Contains(out, "config_missing") {
		t.Fatal(out)
	}
	run("config profiles add spare", 0)
	run("config use work", 0)
	file := filepath.Join(dir, "test.conf")
	if err := os.WriteFile(file, []byte(sampleTunnel()), 0600); err != nil {
		t.Fatal(err)
	}
	result := runCLI(t, []string{"--data-dir", dir, "config", "set", "--prefix", "2001:db8:abcd:1200::/60", "--loopback-prefix", "64", "--wg-config", file}, true, cliTime)
	if result.code != 0 || !strings.Contains(result.stdout, "Profile: work") {
		t.Fatal(result.stderr)
	}
	savePoolState(t, work, baseConfig(), 0, "")
	if out := run("config profiles list", 0); !strings.Contains(out, "work     yes      saved") {
		t.Fatal(out)
	}
	run("config profiles add work", 2)
	run("config profiles remove spare", 0)
	if out := run("config use", 0); out != "Default profile: work\n" {
		t.Fatal(out)
	}
	run("config set --profile home --prefix 2001:db8:abcd:1210::/60 --loopback-prefix 64 --interface wg1", 0)
	lock := state.NewLock(state.LockPath(work))
	if err := lock.Acquire(); err != nil {
		t.Fatal(err)
	}
	if out := run("config profiles remove work", 1); !strings.Contains(out, "run_active") {
		t.Fatal(out)
	}
	if err := lock.Release(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state.SessionPath(work), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	run("config profiles remove work", 1)
	if err := os.Remove(state.SessionPath(work)); err != nil {
		t.Fatal(err)
	}
	run("config profiles remove work", 0)
	if content, err := os.ReadFile(file); err != nil || string(content) != sampleTunnel() {
		t.Fatal("source configuration changed", err)
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Fatal("named directory was not removed", err)
	}
	run("config profiles remove home", 0)
	if out := run("config use", 0); out != "Default profile: none\n" {
		t.Fatal(out)
	}
}

func TestRemoveDefaultProfile_FR017(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	saveConfig(t, config.ProfileDataDir(dir, "other"), baseConfig())
	selectProfile(t, dir, "default")
	keep := filepath.Join(dir, "private-backup.json")
	if err := os.WriteFile(keep, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	r := runCLI(t, []string{"config", "profiles", "remove", "default", "--data-dir", dir}, true, cliTime)
	if r.code != 0 {
		t.Fatal(r)
	}
	if _, err := os.Stat(config.ConfigPath(dir)); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, path := range []string{keep, config.ConfigPath(config.ProfileDataDir(dir, "other"))} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestClone_FR034(t *testing.T) {
	dir := t.TempDir()
	cfg := importedConfig()
	saveConfig(t, dir, cfg)
	savePoolState(t, dir, cfg, 3, "")
	invoke := func() cliRun {
		return runCLI(t, []string{"--data-dir", dir, "config", "profiles", "clone", "default", "copy"}, true, cliTime)
	}
	lock := state.NewLock(state.LockPath(dir))
	if err := lock.Acquire(); err != nil {
		t.Fatal(err)
	}
	if r := invoke(); r.code != 1 {
		t.Fatal(r)
	}
	lock.Release()
	if r := invoke(); r.code != 0 || strings.Contains(r.stdout, "PrivateKey") {
		t.Fatal(r)
	}
	dest := config.ProfileDataDir(dir, "copy")
	got, err := config.Load(config.ConfigPath(dest))
	if err != nil || got.WireGuardConfig != cfg.WireGuardConfig {
		t.Fatal("missing import", err)
	}
	ps, err := state.LoadPoolState(state.StatePath(dest))
	if err != nil || ps.NextIndex != 3 {
		t.Fatal(ps, err)
	}
	if r := invoke(); r.code == 0 {
		t.Fatal("overwrite")
	}
	if _, ok, _ := config.LoadSelectedProfile(dir); ok {
		t.Fatal("selection changed")
	}
}

func TestRename_FR035(t *testing.T) {
	dir := t.TempDir()
	run := func(from, to string, code int) {
		t.Helper()
		r := runCLI(t, []string{"--data-dir", dir, "config", "profiles", "rename", from, to}, true, cliTime)
		if r.code != code {
			t.Fatal(r)
		}
	}
	if err := config.AddProfile(dir, "draft"); err != nil {
		t.Fatal(err)
	}
	run("draft", "lab", 0)
	lab := config.ProfileDataDir(dir, "lab")
	saveConfig(t, lab, importedConfig())
	savePoolState(t, lab, baseConfig(), 5, "")
	lock := state.NewLock(state.LockPath(lab))
	if err := lock.Acquire(); err != nil {
		t.Fatal(err)
	}
	run("lab", "other", 1)
	lock.Release()
	run("lab", "default", 2)
	run("lab", "renamed", 0)
	if name, _, err := config.LoadSelectedProfile(dir); err != nil || name != "renamed" {
		t.Fatal(name, err)
	}
	if ps, err := state.LoadPoolState(state.StatePath(config.ProfileDataDir(dir, "renamed"))); err != nil || ps.NextIndex != 5 {
		t.Fatal(ps, err)
	}
	if err := config.AddProfile(dir, "lab"); err != nil {
		t.Fatal(err)
	}
	run("renamed", "lab", 2)
}

func TestDiff_FR036(t *testing.T) {
	dir := t.TempDir()
	cfg := importedConfig()
	cfg.Features.Probe = "https://example.com/secret"
	cfg.Features.DoH = "https://1.1.1.1/private"
	saveConfig(t, dir, cfg)
	saveConfig(t, config.ProfileDataDir(dir, "lab"), baseConfig())
	run := func(name string) string {
		t.Helper()
		r := runCLI(t, []string{"--data-dir", dir, "config", "diff", "default", name}, true, cliTime)
		if r.code != 0 || strings.Contains(r.stdout, "PrivateKey") || strings.Contains(r.stdout, "private") || strings.Contains(r.stdout, "secret") {
			t.Fatal("unsafe diff")
		}
		return r.stdout
	}
	if !strings.Contains(run("lab"), "WireGuard changed (hidden)") || !strings.Contains(run("default"), "No configuration differences") {
		t.Fatal("diff mismatch")
	}
}

func TestProfileSwitchRunning_FR017(t *testing.T) {
	for _, name := range []string{"work", config.DefaultProfile} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			current := config.ProfileDataDir(dir, name)
			saveConfig(t, current, importedConfig())
			if name != config.DefaultProfile {
				selectProfile(t, dir, name)
			}
			saveConfig(t, config.ProfileDataDir(dir, "other"), baseConfig())
			lock := acquireLock(t, current)
			before := snapshotTree(t, dir)
			run := func(command string) cliRun {
				return runCLI(t, append([]string{"--data-dir", dir}, strings.Fields(command)...), true, cliTime)
			}
			for _, cmd := range []string{
				"config use other", "config profiles add new",
				"config set --profile other --interval 10m",
				"config set --profile=other --domains api.example",
				"config set --profile new --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --interface wg2",
			} {
				r := run(cmd)
				if r.code != 1 || !strings.Contains(r.stderr, "error[run_active]") || !strings.Contains(r.stderr, "wgshift stop") {
					t.Fatalf("%s: %+v", cmd, r)
				}
				if !reflect.DeepEqual(before, snapshotTree(t, dir)) {
					t.Fatalf("%s changed profile data", cmd)
				}
			}
			if r := run("config use"); r.code != 0 || !strings.Contains(r.stdout, "Default profile: "+name) {
				t.Fatal(r)
			}
			if r := run("config use " + name); r.code != 0 {
				t.Fatal(r)
			}
			if err := lock.Release(); err != nil {
				t.Fatal(err)
			}
			if r := run("config use other"); r.code != 0 {
				t.Fatal(r)
			}
		})
	}
}

func TestRenameRoundTrip_FR035(t *testing.T) {
	base := t.TempDir()
	src, dst := config.ProfileDataDir(base, "home"), config.ProfileDataDir(base, "office")
	saveConfig(t, src, importedConfig())
	savePoolState(t, src, baseConfig(), 4, "")
	selectProfile(t, base, "home")
	for _, dir := range []string{src, dst} {
		for _, sub := range []string{"tunnel", state.ControlDirName} {
			if err := os.MkdirAll(filepath.Join(dir, sub), 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "tunnel", "log.bin"), []byte(filepath.Base(dir)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, pair := range [][2]string{{"home", "office"}, {"office", "home"}, {"home", "office"}} {
		r := runCLI(t, []string{"--data-dir", base, "config", "profiles", "rename", pair[0], pair[1]}, true, cliTime)
		if r.code != 0 {
			t.Fatal(r)
		}
		if _, err := os.Stat(config.ProfileDataDir(base, pair[0])); !os.IsNotExist(err) {
			t.Fatal("old profile directory left behind", err)
		}
		if name, _, err := config.LoadSelectedProfile(base); err != nil || name != pair[1] {
			t.Fatal(name, err)
		}
	}
	if got, err := os.ReadFile(filepath.Join(dst, "tunnel", "log.bin")); err != nil || string(got) != "home" {
		t.Fatal("current log", err)
	}
	files, err := filepath.Glob(filepath.Join(dst, "previous-*", "tunnel", "log.bin"))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	if got, err := os.ReadFile(files[0]); err != nil || string(got) != "office" {
		t.Fatal("legacy log", err)
	}
	if ps, err := state.LoadPoolState(state.StatePath(dst)); err != nil || ps.NextIndex != 4 {
		t.Fatal(ps, err)
	}
}

func TestRenameDirectoryConflict_FR035(t *testing.T) {
	base := t.TempDir()
	if err := config.AddProfile(base, "work"); err != nil {
		t.Fatal(err)
	}
	dst := config.ProfileDataDir(base, "spare")
	path := filepath.Join(dst, "tunnel", "backup.conf")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := config.RenameProfile(base, "work", "spare"); err == nil {
		t.Fatal("accepted unrelated contents")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
		t.Fatal("changed backup", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := config.RenameProfile(base, "work", "spare"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(config.ProfileDataDir(base, "work"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := config.RenameProfile(base, "spare", "work"); err != nil {
		t.Fatal(err)
	}
}
