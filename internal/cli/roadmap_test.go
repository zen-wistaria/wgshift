package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoadmap_FR021_FR024(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	run := func(args ...string) string {
		r := invokeWithOpts(append([]string{"--data-dir", dir}, args...), runOptions{isAdmin: func() bool { return true }})
		if r.code != 0 {
			t.Fatalf("%v: %+v", args, r)
		}
		return r.stdout
	}
	run("settings", "--recycle", "--schedule", "02:30", "--cache")
	run("settings", "--domains", "abc.com,*.abc.com")
	if !strings.Contains(run("settings"), "abc.com,*.abc.com") {
		t.Fatal("FR-025: missing domain patterns")
	}
	run("settings", "--domains=")
	if strings.Contains(run("settings"), "abc.com") {
		t.Fatal("FR-025: domain routes still enabled")
	}
	run("pool", "blacklist", "add", "--ip", "2001:db8:abcd:1200::1")
	if !strings.Contains(run("pool", "status"), "2001:db8:abcd:1200::1") {
		t.Fatal("missing blacklist")
	}
	run("history")
	file := filepath.Join(dir, "snapshot.json")
	run("backup", file)
	run("restore", file, "--as", "copy")
	for _, args := range [][]string{{"backup", file}, {"restore", file, "--as", "copy"}, {"settings", "--doh", "http://1.1.1.1/dns-query"}, {"settings", "--schedule", "25:00"}, {"settings", "--domains", "abc.*.com"}, {"settings", "--domains", "*.*.abc.com"}} {
		if result := invokeWithOpts(append([]string{"--data-dir", dir}, args...), runOptions{isAdmin: func() bool { return true }}); result.code == 0 {
			t.Fatal("unexpected success", args)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "profiles", "copy", "config.json")); err != nil {
		t.Fatal(err)
	}
}
