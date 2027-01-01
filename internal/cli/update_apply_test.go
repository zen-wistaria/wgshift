package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"wgshift/internal/state"
)

func TestUpdateAssets_FR024(t *testing.T) {
	for _, tc := range []struct {
		kind           installKind
		os, arch, name string
	}{
		{portable, "windows", "amd64", "wgshift-windows-amd64.exe"},
		{portable, "linux", "arm64", "wgshift-linux-arm64"},
		{setup, "windows", "amd64", "wgshift-setup-windows-amd64.exe"},
		{deb, "linux", "amd64", "wgshift-amd64.deb"},
		{rpm, "linux", "arm64", "wgshift-arm64.rpm"},
	} {
		if name := tc.kind.assetName(tc.os, tc.arch); name != tc.name {
			t.Errorf("%s: %q", tc.kind, name)
		}
	}
	res := invokeWithOpts([]string{"update", "--help"}, runOptions{isAdmin: func() bool { return false }})
	for _, key := range []string{"--apply", "portable", "Windows", "DEB", "RPM", "SHA-256"} {
		if res.code != 0 || !strings.Contains(res.stdout, key) {
			t.Fatal(key, res)
		}
	}
}

func TestApplyUpdate_FR024(t *testing.T) {
	for _, kind := range []installKind{portable, setup, deb, rpm} {
		for _, scenario := range []string{"success", "corrupt", "busy", "pending", "failure", "missing", "system-busy"} {
			if kind == portable && (scenario == "failure" || scenario == "system-busy") {
				continue
			}
			t.Run(string(kind)+"/"+scenario, func(t *testing.T) {
				dir := t.TempDir()
				exe := filepath.Join(dir, "wgshift.exe")
				if err := os.WriteFile(exe, []byte("old"), 0755); err != nil {
					t.Fatal(err)
				}
				base := t.TempDir()
				saveConfig(t, base, baseConfig())
				systemDir := t.TempDir()
				saveConfig(t, systemDir, baseConfig())
				switch scenario {
				case "system-busy":
					lock := state.NewLock(state.LockPath(systemDir))
					if err := lock.Acquire(); err != nil {
						t.Fatal(err)
					}
					defer lock.Release()
				case "busy":
					lock := state.NewLock(state.LockPath(base))
					if err := lock.Acquire(); err != nil {
						t.Fatal(err)
					}
					defer lock.Release()
				case "pending":
					if err := os.WriteFile(state.SessionPath(base), []byte("{}"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				name := kind.assetName(runtime.GOOS, runtime.GOARCH)
				a := releaseAsset{Name: name, Size: 3, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("new")))}
				rel := releaseInfo{Tag: "v9.0.0", Assets: []releaseAsset{a}}
				if scenario == "missing" {
					rel.Assets = nil
				}
				started := false
				u := updater{exe: exe, kind: kind, systemDir: systemDir, fetch: func(ctx context.Context, url string) (io.ReadCloser, error) {
					if !strings.HasSuffix(url, "/v9.0.0/"+name) {
						t.Fatal(url)
					}
					data := "new"
					if scenario == "corrupt" {
						data = "bad"
					}
					return io.NopCloser(strings.NewReader(data)), nil
				}, run: func(cmd string, args ...string) error {
					started = true
					var path string
					switch kind {
					case setup:
						if !strings.HasSuffix(cmd, ".exe") || !strings.Contains(strings.Join(args, " "), "/NORESTART") {
							t.Fatal(cmd, args)
						}
						path = cmd
					case deb, rpm:
						if held, err := state.NewLock(state.LockPath(systemDir)).Held(); err != nil || held {
							t.Fatal("package maintenance lock blocked")
						}
						if cmd != "/usr/bin/"+map[installKind]string{deb: "dpkg", rpm: "rpm"}[kind] || len(args) != 2 || args[0] != map[installKind]string{deb: "--install", rpm: "--upgrade"}[kind] {
							t.Fatal(cmd, args)
						}
						path = args[1]
					default:
						t.Fatal("portable cannot invoke a package manager")
					}
					content, err := os.ReadFile(path)
					if err != nil || string(content) != "new" {
						t.Fatal(path, err)
					}
					if scenario == "failure" {
						if kind == setup {
							if err := os.WriteFile(exe, []byte("partial"), 0755); err != nil {
								t.Fatal(err)
							}
						}
						return errors.New("installation failed")
					}
					return os.WriteFile(exe, content, 0755)
				}}
				var out bytes.Buffer
				updated := false
				c := commandContext{baseDir: base, stdout: &out, opts: runOptions{onUpdated: func() { updated = true }}}
				err := u.update(t.Context(), c, rel, true)
				success := scenario == "success"
				if updated != success || (err == nil) != success || started != (kind != portable && (success || scenario == "failure")) {
					t.Fatalf("started=%v err=%v", started, err)
				}
				got, err := os.ReadFile(exe)
				if err != nil || string(got) != map[bool]string{true: "new", false: "old"}[success] {
					t.Fatal(string(got), err)
				}
				if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
					t.Fatal(files, err)
				}
			})
		}
	}
}

func TestCheckUpdate_FR024(t *testing.T) {
	for _, kind := range []installKind{setup, deb, rpm, portable} {
		u := updater{kind: kind}
		var out bytes.Buffer
		rel := releaseInfo{Tag: "v9.0.0", Assets: []releaseAsset{{Name: kind.assetName(runtime.GOOS, runtime.GOARCH), Size: 3, Digest: "sha256:" + strings.Repeat("a", 64)}}}
		if err := u.update(t.Context(), commandContext{stdout: &out}, rel, false); err != nil || !strings.Contains(out.String(), string(kind)) || !strings.Contains(out.String(), "update --apply") {
			t.Fatal(out.String(), err)
		}
	}
}
