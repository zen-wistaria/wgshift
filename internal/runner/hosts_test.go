package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyHostsCleanup_FR012(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts")
	original := "# user hosts\n127.0.0.1 localhost\n0.0.0.0 fb.com\n"
	data := original + "0.0.0.0 fb.com # wgshift-block\n0.0.0.0 other.example # wgshift-block\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	b := hostBlocker{path: path}
	for _, host := range []string{"fb.com", "fb.com", "other.example"} {
		if err := b.UnblockHost(t.Context(), host); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != original {
		t.Fatalf("legacy cleanup changed user entries: %v", err)
	}
	if err := (hostBlocker{path: path + ".missing"}).UnblockHost(t.Context(), "fb.com"); err != nil {
		t.Fatal(err)
	}
}

func TestHostsBlock_InvalidHostAndContext_FR012(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hosts")
	b := hostBlocker{path: path}
	ctx := context.Background()
	for _, host := range []string{"", "localhost", "FB.com", "a..b", "fb.com\n0.0.0.0 x"} {
		if err := b.UnblockHost(ctx, host); err == nil {
			t.Errorf("UnblockHost(%q) succeeded, want error", host)
		}
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("hosts file created by invalid input: %v", err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.UnblockHost(canceled, "fb.com"); !errors.Is(err, context.Canceled) {
		t.Errorf("UnblockHost canceled err = %v, want context.Canceled", err)
	}
}

func TestHostsBlock_FollowsSymlink_FR012(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real-hosts")
	if err := os.WriteFile(target, []byte("127.0.0.1 localhost\n0.0.0.0 fb.com # wgshift-block\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	link := filepath.Join(dir, "hosts-link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	b := hostBlocker{path: link}
	if err := b.UnblockHost(context.Background(), "fb.com"); err != nil {
		t.Fatalf("UnblockHost through symlink: %v", err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink replaced")
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile target after unblock: %v", err)
	}
	if string(data) != "127.0.0.1 localhost\n" {
		t.Fatalf("target after unblock = %q", data)
	}
}
