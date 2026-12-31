package config

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"wgshift/internal/state"
)

func TestBackupDocuments_FR024(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SUDO_UID", "")
	path, err := Backup("", "work", Config{}, state.PoolState{})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != filepath.Join(home, "Documents") {
		t.Fatal(path)
	}
	f, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Mode().Perm() != 0600 || int(f.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		t.Fatalf("unexpected backup permissions: %+v", f)
	}
}

func TestBackupSudo_FR024(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root")
	}
	t.Setenv("SUDO_UID", "65534")
	t.Setenv("SUDO_GID", "65534")
	path, err := Backup(t.TempDir(), "work", Config{}, state.PoolState{})
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	st := f.Sys().(*syscall.Stat_t)
	if st.Uid != 65534 || st.Gid != 65534 || f.Mode().Perm() != 0600 {
		t.Fatalf("unexpected owner or mode: %+v", f)
	}
}
