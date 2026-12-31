package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"wgshift/internal/config"
	"wgshift/internal/state"
)

func TestRestorePicker_FR024(t *testing.T) {
	base, dir := t.TempDir(), t.TempDir()
	saveConfig(t, base, baseConfig())
	run := func(tty bool, input string, args ...string) cliRun {
		return invokeWithOpts(append([]string{"--data-dir", base, "restore"}, args...), runOptions{
			stdin: strings.NewReader(input), stdinIsTTY: func() bool { return tty }, isAdmin: func() bool { return true },
			documents: func() (string, error) { return dir, nil },
		})
	}
	if r := run(true, ""); r.code != 0 || !strings.Contains(r.stdout, "No backups") {
		t.Fatal(r)
	}
	for _, name := range []string{"old.json", "recent copy.json"} {
		cfg := baseConfig()
		if name == "old.json" {
			cfg.Interface = "old"
		}
		p := poolFor(t, cfg)
		if _, err := config.Backup(filepath.Join(dir, name), "work", cfg, state.NewPoolState(p.Fingerprint(), cliTime)); err != nil {
			t.Fatal(err)
		}
	}
	old := filepath.Join(dir, "old.json")
	if err := os.Chtimes(old, time.Unix(1, 0), time.Unix(1, 0)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{"", "\n", "1\n\n"} {
		if r := run(true, input); r.code != 0 || !strings.Contains(r.stdout, "cancelled") {
			t.Fatal(r)
		}
	}
	for _, input := range []string{"-1\n", "3\n", "1\ndefault\n", "1\n../bad\n"} {
		if r := run(true, input); r.code != 2 {
			t.Fatal(r)
		}
	}
	if r := run(false, "1\nwork\n"); r.code != 2 || r.stdout != "" {
		t.Fatal(r)
	}
	r := run(true, "1\nwork\n")
	if r.code != 0 || !strings.Contains(r.stdout, "1. recent copy.json") || strings.Contains(r.stdout, "other.json") {
		t.Fatal(r)
	}
	cfg, err := config.Load(config.ConfigPath(config.ProfileDataDir(base, "work")))
	if err != nil || cfg.Interface != "wg0" {
		t.Fatal(err, cfg.Interface)
	}
	if r := run(true, "2\n", dir, "--as", "work"); r.code == 0 {
		t.Fatal(r)
	}
	if r := run(true, "2\n", dir, "--as", "copy"); r.code != 0 {
		t.Fatal(r)
	}
	if r := run(true, "manual\n", old); r.code != 0 {
		t.Fatal(r)
	}
	if r := run(false, "", old, "--as", "script"); r.code != 0 {
		t.Fatal(r)
	}
	if _, ok, err := config.LoadSelectedProfile(base); ok || err != nil {
		t.Fatal("selection changed", err)
	}
}
