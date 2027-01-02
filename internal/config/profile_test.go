package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidProfileName_FR017(t *testing.T) {
	valid := []string{"default", "work", "work-1", "a_b", "0", strings.Repeat("a", 32)}
	for _, name := range valid {
		if !ValidProfileName(name) {
			t.Errorf("ValidProfileName(%q) = false, want true", name)
		}
	}
	invalid := []string{"", "Work", "-a", "_a", "a/b", "a.b", "a b", "con", "prn",
		"aux", "nul", "com1", "lpt9", strings.Repeat("a", 33)}
	for _, name := range invalid {
		if ValidProfileName(name) {
			t.Errorf("ValidProfileName(%q) = true, want false", name)
		}
	}
}

func TestProfileDataDir_FR017(t *testing.T) {
	root := filepath.Join("data", "root")
	if got := ProfileDataDir(root, DefaultProfile); got != root {
		t.Errorf("ProfileDataDir(default) = %q, want %q", got, root)
	}
	want := filepath.Join(root, "profiles", "work")
	if got := ProfileDataDir(root, "work"); got != want {
		t.Errorf("ProfileDataDir(work) = %q, want %q", got, want)
	}
}

func TestSelectedProfileRoundTrip_FR017(t *testing.T) {
	dir := t.TempDir()
	if name, ok, err := LoadSelectedProfile(dir); err != nil || ok || name != "" {
		t.Fatalf("missing selection = %q ok=%v err=%v", name, ok, err)
	}
	if err := SaveSelectedProfile(dir, "work"); err != nil {
		t.Fatalf("SaveSelectedProfile: %v", err)
	}
	name, ok, err := LoadSelectedProfile(dir)
	if err != nil || !ok || name != "work" {
		t.Fatalf("selection = %q ok=%v err=%v", name, ok, err)
	}
	if err := SaveSelectedProfile(dir, "Bad/Name"); ErrorCode(err) != CodeInvalidConfig {
		t.Errorf("invalid save err = %v, want %s", err, CodeInvalidConfig)
	}
}

func TestListProfiles_FR017(t *testing.T) {
	dir := t.TempDir()
	names, selected, err := ListProfiles(dir)
	if err != nil || len(names) != 0 || selected != "" {
		t.Fatalf("empty dir = %v %q %v", names, selected, err)
	}
	if err := SaveSelectedProfile(dir, "work"); err != nil {
		t.Fatalf("SaveSelectedProfile: %v", err)
	}
	for _, name := range []string{DefaultProfile, "work", "alpha"} {
		if err := os.MkdirAll(ProfileDataDir(dir, name), 0o700); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(filepath.Join(ProfileDataDir(dir, name), "config.json"), []byte("{}"), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}
	if err := os.MkdirAll(ProfileDataDir(dir, "empty"), 0o700); err != nil {
		t.Fatalf("MkdirAll empty: %v", err)
	}
	names, selected, err = ListProfiles(dir)
	if err != nil {
		t.Fatalf("ListProfiles: %v", err)
	}
	if got := strings.Join(names, ","); got != "alpha,default,work" || selected != "work" {
		t.Errorf("ListProfiles = %q selected %q, want alpha,default,work / work", got, selected)
	}
}

func TestLoadSelectedProfile_Invalid(t *testing.T) {
	cases := []string{
		"{",
		`{"version":2,"name":"work"}`,
		`{"version":1,"name":"Bad/Name"}`,
	}
	for _, content := range cases {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ProfileFileName), []byte(content), 0o600); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if _, _, err := LoadSelectedProfile(dir); ErrorCode(err) != CodeInvalidConfig {
			t.Errorf("content %q: err = %v, want %s", content, err, CodeInvalidConfig)
		}
	}
}

func TestProfileDirectoryLink_FR017(t *testing.T) {
	dir, other := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "profiles"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, ProfileDataDir(dir, "alias")); err != nil {
		t.Skip("directory symlinks unavailable", err)
	}
	if err := AddProfile(dir, "alias"); err == nil {
		t.Fatal("followed linked profile")
	}
	if err := AddProfile(other, DefaultProfile); err != nil {
		t.Fatal(err)
	}
	if err := RemoveProfile(dir, "alias"); err == nil {
		t.Fatal("removed linked profile")
	}
	if status, err := ProfileStatus(other); err != nil || status != "pending" {
		t.Fatal(status, err)
	}
}

func TestRenameRollback_FR035(t *testing.T) {
	base := t.TempDir()
	src, dst := ProfileDataDir(base, "work"), ProfileDataDir(base, "old")
	for _, dir := range []string{src, dst} {
		if err := os.MkdirAll(filepath.Join(dir, "tunnel"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "tunnel", "log.bin"), []byte(filepath.Base(dir)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// Force the selection write to fail after the staged files have moved.
	if err := os.Mkdir(ProfilePath(base), 0700); err != nil {
		t.Fatal(err)
	}
	if err := moveProfileFiles(base, src, dst, true, "old"); err == nil {
		t.Fatal("expected selection failure")
	}
	for _, dir := range []string{src, dst} {
		if data, err := os.ReadFile(filepath.Join(dir, "tunnel", "log.bin")); err != nil || string(data) != filepath.Base(dir) {
			t.Fatalf("log not restored in %s: got %q, error %v", dir, data, err)
		}
	}
}
