package cli

import (
	"strings"
	"testing"
	"time"
)

func TestWatch_FR030(t *testing.T) {
	dir := t.TempDir()
	cfg := baseConfig()
	cfg.Features.ResetSchedule = "17:00"
	saveConfig(t, dir, cfg)
	run := func(arg string) cliRun { return runCLI(t, []string{"--data-dir", dir, "watch", arg}, true, cliTime) }
	r := run("--once")
	for _, part := range []string{"stopped", "0/16", "17:00", "default"} {
		if r.code != 0 || !strings.Contains(r.stdout, part) || strings.Contains(r.stdout, "\x1b") {
			t.Fatal(r)
		}
	}
	if run("--interval=0s").code != 2 {
		t.Fatal("invalid interval")
	}
	if byteRate(100, 500, 2*time.Second) != "200 B/s" || byteRate(200, 1, time.Second) != "-" {
		t.Fatal("counter reset")
	}
}
