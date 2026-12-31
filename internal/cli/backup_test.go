package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupDirectory_FR024(t *testing.T) {
	dir := t.TempDir()
	saveConfig(t, dir, baseConfig())
	folder := filepath.Join(dir, "private copies")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		r := invokeWithOpts(append([]string{"--data-dir", dir}, args...), runOptions{isAdmin: func() bool { return true }})
		if r.code != 0 {
			t.Fatalf("%v: %+v", args, r)
		}
		return r.stdout
	}
	for i := 1; i <= 2; i++ {
		out := run("backup", folder)
		files, err := filepath.Glob(filepath.Join(folder, "wgshift-default-*.json"))
		if err != nil || len(files) != i {
			t.Fatalf("files: %v, %v", files, err)
		}
		path := strings.TrimSpace(strings.TrimPrefix(out, "Private backup created: "))
		if filepath.Dir(path) != folder {
			t.Fatalf("missing backup path: %q", out)
		}
		if i == 1 {
			run("restore", path, "--as", "restored")
		}
	}
	if help := run("backup", "--help"); !strings.Contains(help, "Documents") || !strings.Contains(help, "directory") {
		t.Fatal(help)
	}
	missing := filepath.Join(dir, "missing")
	r := invokeWithOpts([]string{"--data-dir", dir, "backup", missing + string(os.PathSeparator)}, runOptions{isAdmin: func() bool { return true }})
	if _, err := os.Stat(missing); r.code == 0 || !os.IsNotExist(err) {
		t.Fatalf("missing directory treated as a file: %+v, %v", r, err)
	}
}
