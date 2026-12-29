package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestBlockedHost_AddListRemove_FR012(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	if _, err := Set(configPath, filepath.Join(dir, "state.json"), validInput(), fixedTime()); err != nil {
		t.Fatalf("Set: %v", err)
	}
	cfg, err := AddBlockedHost(configPath, "fb.com", fixedTime())
	if err != nil {
		t.Fatalf("AddBlockedHost: %v", err)
	}
	if len(cfg.BlockedHosts) != 1 || cfg.BlockedHosts[0] != "fb.com" {
		t.Fatalf("BlockedHosts = %v", cfg.BlockedHosts)
	}
	if cfg.UpdatedAt != "2026-12-29T10:15:30Z" {
		t.Errorf("UpdatedAt = %q", cfg.UpdatedAt)
	}

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded.BlockedHosts) != 1 || loaded.BlockedHosts[0] != "fb.com" {
		t.Fatalf("loaded BlockedHosts = %v", loaded.BlockedHosts)
	}

	if _, err := AddBlockedHost(configPath, "fb.com", fixedTime()); ErrorCode(err) != CodeHostExists {
		t.Fatalf("duplicate add err = %v, want %s", err, CodeHostExists)
	}
	if _, err := RemoveBlockedHost(configPath, "missing.example", fixedTime()); ErrorCode(err) != CodeHostNotFound {
		t.Fatalf("remove missing err = %v, want %s", err, CodeHostNotFound)
	}
	cfg, err = RemoveBlockedHost(configPath, "fb.com", fixedTime())
	if err != nil {
		t.Fatalf("RemoveBlockedHost: %v", err)
	}
	if len(cfg.BlockedHosts) != 0 {
		t.Fatalf("BlockedHosts after remove = %v", cfg.BlockedHosts)
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(raw), `"blocked_hosts": []`) {
		t.Errorf("config.json does not persist empty blocked_hosts array: %s", raw)
	}
}

func TestBlockedHost_ValidationAndLimit_FR012(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	if _, err := Set(configPath, filepath.Join(dir, "state.json"), validInput(), fixedTime()); err != nil {
		t.Fatalf("Set: %v", err)
	}
	invalid := []string{
		"", "localhost", "fb", "FB.com", "fb.com.", "-fb.com", "fb-.com",
		"a..b", "127.0.0.1", "fb com", "fb.com;rm",
	}
	for _, host := range invalid {
		if _, err := AddBlockedHost(configPath, host, fixedTime()); ErrorCode(err) != CodeInvalidHost {
			t.Errorf("AddBlockedHost(%q) err = %v, want %s", host, err, CodeInvalidHost)
		}
	}
	for i := 0; i < MaxBlockedHosts; i++ {
		host := "h" + strconv.Itoa(i) + ".example"
		if _, err := AddBlockedHost(configPath, host, fixedTime()); err != nil {
			t.Fatalf("AddBlockedHost(%s): %v", host, err)
		}
	}
	if _, err := AddBlockedHost(configPath, "overflow.example", fixedTime()); ErrorCode(err) != CodeHostLimit {
		t.Fatalf("overflow err = %v, want %s", err, CodeHostLimit)
	}
}

func TestBlockedHost_LegacyConfigDefaultsEmpty_FR012(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	raw := `{"version":1,"prefix":"2001:db8:abcd:1200::/60","loopback_prefix_len":64,"interface":"wg0","interval_seconds":600,"routes":[],"updated_at":"2026-12-29T10:15:30Z"}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load legacy config: %v", err)
	}
	if cfg.BlockedHosts == nil || len(cfg.BlockedHosts) != 0 {
		t.Fatalf("legacy BlockedHosts = %#v, want empty non-nil slice", cfg.BlockedHosts)
	}
}

func TestBlockedHost_ValidateConfigEntries_FR012(t *testing.T) {
	c := validConfig()
	c.BlockedHosts = []string{"FB.com"}
	if err := c.Validate(); ErrorCode(err) != CodeInvalidHost {
		t.Errorf("invalid host err = %v, want %s", err, CodeInvalidHost)
	}
	c.BlockedHosts = []string{"fb.com", "fb.com"}
	if err := c.Validate(); ErrorCode(err) != CodeInvalidConfig {
		t.Errorf("duplicate host err = %v, want %s", err, CodeInvalidConfig)
	}
	c.BlockedHosts = make([]string, MaxBlockedHosts+1)
	for i := range c.BlockedHosts {
		c.BlockedHosts[i] = "h" + strconv.Itoa(i) + ".example"
	}
	if err := c.Validate(); ErrorCode(err) != CodeInvalidConfig {
		t.Errorf("host limit err = %v, want %s", err, CodeInvalidConfig)
	}
}
