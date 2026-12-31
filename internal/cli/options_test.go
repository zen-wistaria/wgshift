package cli

import (
	"os"
	"strings"
	"testing"

	"wgshift/internal/config"
	"wgshift/internal/state"
)

func TestProfileOptions_FR026(t *testing.T) {
	dir := t.TempDir()
	args := append(baseSetArgs(dir), "--domains", "example.com,*.example.com", "--cache", "--doh", "https://1.1.1.1/private", "--schedule", "01:20", "--health", "60", "--rotate-failure", "--reconnect", "--probe", "https://example.com/private", "--recycle", "--recycle-after", "24h")
	if r := runCLI(t, args, true, cliTime); r.code != 0 {
		t.Fatal(r)
	}
	run := func(line string) string {
		t.Helper()
		r := runCLI(t, append([]string{"--data-dir", dir}, strings.Fields(line)...), true, cliTime2)
		if r.code != 0 {
			t.Fatal(line, r)
		}
		return r.stdout
	}
	out := run("config show")
	if !strings.Contains(out, "01:20") || !strings.Contains(out, "config domain list") || strings.Contains(out, "/private") {
		t.Fatal(out)
	}
	run("config set --cache=false --interval 30s")
	run("config unset health schedule doh")
	c, err := config.Load(config.ConfigPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	f := c.Features
	if f.RotateFailure || f.Reconnect || f.Health != 0 || f.Schedule != "" || f.DoH != "" || f.Cache || !f.Recycle || len(f.Domains) != 2 || f.Probe == "" || c.IntervalSeconds != 30 {
		t.Fatal(f)
	}
	run("config set --domains=")
	if strings.Contains(run("config domain list"), "example.com") {
		t.Fatal("domain clear failed")
	}
	run("config set --domains=*.example.com --cache")
	run("config unset domains probe recycle recycle-after interval")
	c, err = config.Load(config.ConfigPath(dir))
	if err != nil || len(c.Features.Domains) != 0 || !c.Features.Cache || c.Features.Recycle || c.IntervalSeconds != 0 {
		t.Fatal(c.Features, err)
	}
}

func TestConfigLists_FR026(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	run := func(line string, ok bool) string {
		t.Helper()
		r := runCLI(t, append([]string{"--data-dir", dir}, strings.Fields(line)...), true, cliTime)
		if (r.code == 0) != ok {
			t.Fatal(line, r)
		}
		return r.stdout
	}
	for _, tc := range []struct{ name, flag, a, b string }{
		{"domain", "--host", "abc.com", "*.abc.com"},
		{"protect", "--dst", "2001:db8:1::/64", "2001:db8:2::/64"},
		{"blacklist", "--ip", "2001:db8::1", "2001:db8::2"},
	} {
		cmd := "config " + tc.name + " "
		run(cmd+"add "+tc.flag+" "+tc.a+","+tc.b, true)
		run(cmd+"remove "+tc.flag+" "+tc.a, true)
		got := run(cmd+"list", true)
		if strings.Contains(got, "\n"+tc.a+"\n") || !strings.Contains(got, tc.b) {
			t.Fatal(got)
		}
		path := config.ConfigPath(dir)
		before, _ := os.ReadFile(path)
		run(cmd+"remove "+tc.flag+" "+tc.b+","+tc.a, false)
		run(cmd+"add "+tc.flag+" "+tc.b, false)
		run(cmd+"add "+tc.flag+" "+tc.a+",invalid", false)
		run(cmd+"clear extra", false)
		run("config unset domains bogus", false)
		run("config set --interval 3s --domains invalid", false)
		lock := state.NewLock(state.LockPath(dir))
		if err := lock.Acquire(); err != nil {
			t.Fatal(err)
		}
		run(cmd+"list", true)
		run(cmd+"clear", false)
		run("config set --cache", false)
		run("config unset cache", false)
		lock.Release()
		after, _ := os.ReadFile(path)
		if string(before) != string(after) {
			t.Fatal("failed edit changed the profile")
		}
		run(cmd+"clear", true)
		if strings.Contains(run(cmd+"list", true), tc.b) {
			t.Fatal("clear failed")
		}
	}
	run("config route add --dst 2001:db8:1::/64", true)
	run("config block add --host abc.com", true)
	run("config map add --host abc.com --ip 192.0.2.1", true)
	run("config route clear", true)
	saved, err := config.Load(config.ConfigPath(dir))
	if err != nil || len(saved.Routes) != 0 || len(saved.HostMaps) != 1 || len(saved.BlockedHosts) != 1 {
		t.Fatal("clear affected unrelated rules", err)
	}
	run("config block clear", true)
	run("config map clear", true)
	c, err := config.Load(config.ConfigPath(dir))
	if err != nil || len(c.Routes)+len(c.BlockedHosts)+len(c.HostMaps) != 0 {
		t.Fatal(err)
	}
}

func TestDailyResetOptions_FR021(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	run := func(line string, code int) string {
		t.Helper()
		r := runCLI(t, append([]string{"--data-dir", dir}, strings.Fields(line)...), true, cliTime)
		if r.code != code {
			t.Fatalf("%s: %+v", line, r)
		}
		return r.stdout
	}
	run("config set --reset-schedule 17:00 --schedule 17:30", 0)
	for _, bad := range []string{"24:00", "9:00", "00:60", "daily"} {
		run("config set --reset-schedule "+bad, 2)
	}
	if out := run("config show", 0); !strings.Contains(out, "17:00") || !strings.Contains(out, "17:30") {
		t.Fatal(out)
	}
	run("config unset reset-schedule", 0)
	if out := run("config show", 0); strings.Contains(out, "17:00") || !strings.Contains(out, "17:30") {
		t.Fatal(out)
	}
}
