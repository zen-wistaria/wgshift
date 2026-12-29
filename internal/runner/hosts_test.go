package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostsBlock_AppendAndRemovePreservesUserContent_FR012(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hosts")
	original := "# user hosts\n127.0.0.1 localhost\n10.0.0.5 intranet.local\n"
	if err := os.WriteFile(path, []byte(original), 0o640); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	beforeInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat before: %v", err)
	}
	b := hostBlocker{path: path}
	ctx := context.Background()

	if err := b.BlockHost(ctx, "fb.com"); err != nil {
		t.Fatalf("BlockHost: %v", err)
	}
	if err := b.BlockHost(ctx, "fb.com"); err != nil {
		t.Fatalf("BlockHost duplicate: %v", err)
	}
	if err := b.BlockHost(ctx, "www.example.com"); err != nil {
		t.Fatalf("BlockHost second: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile after block: %v", err)
	}
	want := original +
		"0.0.0.0 fb.com # wgshift-block\n" +
		"0.0.0.0 www.example.com # wgshift-block\n"
	if string(data) != want {
		t.Fatalf("hosts after block:\n%q\nwant:\n%q", data, want)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != beforeInfo.Mode().Perm() {
		t.Errorf("mode = %o, want %o", info.Mode().Perm(), beforeInfo.Mode().Perm())
	}

	if err := b.UnblockHost(ctx, "fb.com"); err != nil {
		t.Fatalf("UnblockHost: %v", err)
	}
	if err := b.UnblockHost(ctx, "fb.com"); err != nil {
		t.Fatalf("UnblockHost absent should be clean: %v", err)
	}
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile after unblock: %v", err)
	}
	want = original + "0.0.0.0 www.example.com # wgshift-block\n"
	if string(data) != want {
		t.Fatalf("hosts after unblock:\n%q\nwant:\n%q", data, want)
	}

	if err := b.UnblockHost(ctx, "www.example.com"); err != nil {
		t.Fatalf("UnblockHost second: %v", err)
	}
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile final: %v", err)
	}
	if string(data) != original {
		t.Fatalf("hosts after full unblock = %q, want %q", data, original)
	}
}

func TestHostsBlock_MissingFileAndNoTrailingNewline_FR012(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "hosts")
	b := hostBlocker{path: missing}
	ctx := context.Background()

	if err := b.UnblockHost(ctx, "fb.com"); err != nil {
		t.Fatalf("UnblockHost missing file should be clean: %v", err)
	}
	if err := b.BlockHost(ctx, "fb.com"); err != nil {
		t.Fatalf("BlockHost missing file: %v", err)
	}
	data, err := os.ReadFile(missing)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "0.0.0.0 fb.com # wgshift-block\n" {
		t.Fatalf("created hosts = %q", data)
	}

	path := filepath.Join(dir, "hosts2")
	if err := os.WriteFile(path, []byte("127.0.0.1 localhost"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := (hostBlocker{path: path}).BlockHost(ctx, "fb.com"); err != nil {
		t.Fatalf("BlockHost no newline: %v", err)
	}
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	want := "127.0.0.1 localhost\n0.0.0.0 fb.com # wgshift-block\n"
	if string(data) != want {
		t.Fatalf("hosts = %q, want %q", data, want)
	}
}

func TestHostsBlock_InvalidHostAndContext_FR012(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hosts")
	b := hostBlocker{path: path}
	ctx := context.Background()
	for _, host := range []string{"", "localhost", "FB.com", "a..b", "fb.com\n0.0.0.0 x"} {
		if err := b.BlockHost(ctx, host); err == nil {
			t.Errorf("BlockHost(%q) succeeded, want error", host)
		}
		if err := b.UnblockHost(ctx, host); err == nil {
			t.Errorf("UnblockHost(%q) succeeded, want error", host)
		}
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("hosts file created by invalid input: %v", err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.BlockHost(canceled, "fb.com"); !errors.Is(err, context.Canceled) {
		t.Errorf("BlockHost canceled err = %v, want context.Canceled", err)
	}
}

func TestHostsBlock_FollowsSymlink_FR012(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real-hosts")
	if err := os.WriteFile(target, []byte("127.0.0.1 localhost\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	link := filepath.Join(dir, "hosts-link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	b := hostBlocker{path: link}
	if err := b.BlockHost(context.Background(), "fb.com"); err != nil {
		t.Fatalf("BlockHost through symlink: %v", err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink was replaced: fi=%v err=%v", fi, err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile target: %v", err)
	}
	if !strings.Contains(string(data), "0.0.0.0 fb.com # wgshift-block") {
		t.Fatalf("target = %q", data)
	}
	if err := b.UnblockHost(context.Background(), "fb.com"); err != nil {
		t.Fatalf("UnblockHost through symlink: %v", err)
	}
	data, err = os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile target after unblock: %v", err)
	}
	if string(data) != "127.0.0.1 localhost\n" {
		t.Fatalf("target after unblock = %q", data)
	}
}

func TestFakeRunner_BlockHost_FR012(t *testing.T) {
	f := &Fake{BlockHostErr: errors.New("boom")}
	ctx := context.Background()
	if err := f.BlockHost(ctx, "fb.com"); err == nil {
		t.Fatal("BlockHost err = nil")
	}
	if err := f.UnblockHost(ctx, "fb.com"); err != nil {
		t.Fatalf("UnblockHost: %v", err)
	}
	calls := f.Calls()
	if len(calls) != 2 || calls[0].Op != OpBlockHost || calls[1].Op != OpUnblockHost {
		t.Fatalf("calls = %+v", calls)
	}
	if calls[0].Host != "fb.com" || calls[1].Host != "fb.com" {
		t.Fatalf("calls hosts = %+v", calls)
	}
}
