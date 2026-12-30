package cli

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wgshift/internal/config"
	"wgshift/internal/state"
)

func sampleTunnel() string {
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", 32)))
	return "[Interface]\nPrivateKey = " + key + "\nAddress = fd00::1/64\n[Peer]\nPublicKey = " + key + "\nAllowedIPs = ::/0\n"
}

func importedConfig(routes ...config.RouteConfig) config.Config {
	cfg := baseConfig(routes...)
	cfg.WireGuardConfig = sampleTunnel()
	return cfg
}

func TestImport_FR018(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "office.conf")
	data := sampleTunnel()
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) cliRun {
		res := runCLI(t, append(args, "--data-dir", dir), true, cliTime)
		if strings.Contains(res.stdout+res.stderr, "PrivateKey") || strings.Contains(res.stdout+res.stderr, "YWFhYWFh") {
			t.Fatal("secret leaked")
		}
		return res
	}
	res := run("config", "set", "--profile", "work", "--prefix", "2001:db8::/60", "--loopback-prefix", "64", "--wg-config", file)
	if res.code != 0 || !strings.Contains(res.stdout, "office") {
		t.Fatalf("import failed: %s", res.stderr)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if res := run("config", "show"); res.code != 0 || !strings.Contains(res.stdout, "imported") {
		t.Fatal("import not persisted")
	}
	if res := run("config", "set", "--interface", "other"); res.code != 2 {
		t.Fatal("interface override allowed")
	}
	prof := config.ProfileDataDir(dir, "work")
	path := config.ConfigPath(prof)
	read := func() config.Config {
		c, err := config.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	file = filepath.Join(dir, "other.conf")
	for _, bad := range []string{"", "[Interface]\nPrivateKey = invalid\n", data + "PostUp = echo bad\n", strings.Replace(data, "Address", "pReDoWn", 1), strings.Replace(data, "Address", "SaveConfig", 1), data + "[Interface]\n"} {
		if err := os.WriteFile(file, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if res := run("config", "set", "--wg-config", file); res.code != 2 {
			t.Fatal("invalid import allowed")
		}
		if c := read(); c.Interface != "office" || c.WireGuardConfig != data {
			t.Fatal("previous import changed")
		}
	}
	data = strings.Replace(data, "fd00::1", "fd00::2", 1)
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	lock := state.NewLock(state.LockPath(prof))
	if err := lock.Acquire(); err != nil {
		t.Fatal(err)
	}
	if res := run("config", "set", "--wg-config", file); res.code != 1 || !strings.Contains(res.stderr, "run_active") {
		t.Fatal("active import allowed")
	}
	if err := lock.Release(); err != nil {
		t.Fatal(err)
	}
	if res := run("config", "set", "--wg-config", file); res.code != 0 {
		t.Fatal(res.stderr)
	}
	if c := read(); c.Interface != "other" || c.WireGuardConfig != data {
		t.Fatal("replacement failed")
	}
}
