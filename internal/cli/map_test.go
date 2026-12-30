package cli

import (
	"strings"
	"testing"

	"wgshift/internal/config"
)

func TestMap_FR019(t *testing.T) {
	dir := t.TempDir()
	mustConfig(t, dir)
	run := func(code int, args ...string) string {
		t.Helper()
		a := append([]string{"config", "map"}, args...)
		res := runCLI(t, append(a, "--data-dir", dir), true, cliTime2)
		if res.code != code {
			t.Fatalf("%v: code=%d err=%s", args, res.code, res.stderr)
		}
		return res.stdout
	}
	run(0, "add", "--host", "site.example", "--ip", "2001:db8::1")
	run(0, "add", "--host", "site.example", "--ip", "192.0.2.1")
	run(1, "add", "--host", "site.example", "--ip", "2001:db8:0::1")
	run(2, "add", "--host", "site.example", "--ip", "fe80::1%en0")
	run(2, "add", "--host", "site.example", "--ip", "192.0.2.1/24")
	run(2, "add", "--host", "*.example", "--ip", "::1")
	run(2, "remove", "--host", "site.example", "--ip", "")
	out := run(0, "list")
	for _, s := range []string{"Profile: default", "HOST", "IP", "2001:db8::1", "192.0.2.1"} {
		if !strings.Contains(out, s) {
			t.Fatalf("list missing %q: %q", s, out)
		}
	}
	run(0, "remove", "--host", "site.example", "--ip", "192.0.2.1")
	cfg, err := config.Load(config.ConfigPath(dir))
	if err != nil || len(cfg.HostMaps) != 1 || cfg.HostMaps[0].IP != "2001:db8::1" {
		t.Fatal("wrong remaining mapping")
	}
	run(0, "remove", "--host", "site.example")
	run(1, "remove", "--host", "site.example")
	if strings.Contains(run(0, "list"), "site.example") {
		t.Fatal("removed mapping still listed")
	}
	if res := runCLI(t, []string{"config", "map", "list", "--data-dir", dir}, false, cliTime); res.code != 1 || !strings.Contains(res.stderr, "permission_denied") {
		t.Fatal("admin access required")
	}
	if !commandNeedsElevation([]string{"config", "map", "add", "--host", "site.example", "--ip", "::1"}) || commandNeedsElevation([]string{"config", "map", "add", "--help"}) {
		t.Fatal("incorrect UAC classification")
	}
}
