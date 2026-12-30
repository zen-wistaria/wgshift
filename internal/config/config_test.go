package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"wgshift/internal/pool"
	"wgshift/internal/state"
)

func fixedTime() time.Time {
	return time.Date(2026, 12, 29, 10, 15, 30, 0, time.UTC)
}

func laterTime() time.Time {
	return time.Date(2026, 12, 29, 11, 0, 0, 0, time.UTC)
}

func intPtr(v int) *int          { return &v }
func stringPtr(v string) *string { return &v }

func validConfig() Config {
	return Config{
		Version:           Version,
		Prefix:            "2001:db8:abcd:1200::/60",
		LoopbackPrefixLen: 64,
		Interface:         "wg0",
		IntervalSeconds:   600,
		Routes:            []RouteConfig{},
		UpdatedAt:         "2026-12-29T10:15:30Z",
	}
}

func validInput() SetInput {
	return SetInput{
		Prefix:            stringPtr("2001:db8:abcd:1200::/60"),
		LoopbackPrefixLen: intPtr(64),
		Interface:         stringPtr("wg0"),
		IntervalSeconds:   intPtr(600),
	}
}

func writeStateInUse(t *testing.T, statePath string, nextIndex uint64) {
	t.Helper()
	fp := strings.Repeat("a", 64)
	if cfg, err := Load(ConfigPath(filepath.Dir(statePath))); err == nil {
		p, perr := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
		if perr != nil {
			t.Fatalf("pool.New: %v", perr)
		}
		fp = p.Fingerprint()
	}
	st := state.NewPoolState(fp, fixedTime())
	st.NextIndex = nextIndex
	if err := state.SavePoolState(statePath, st); err != nil {
		t.Fatalf("SavePoolState: %v", err)
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name     string
		mutate   func(*Config)
		wantCode string
	}{
		{name: "valid", mutate: func(c *Config) {}},
		{
			name: "valid with route",
			mutate: func(c *Config) {
				c.Routes = []RouteConfig{{Dst: "::/0", Via: "fe80::1", Metric: 100}}
			},
		},
		{name: "bad version", mutate: func(c *Config) { c.Version = 2 }, wantCode: CodeInvalidConfig},
		{name: "prefix host bits", mutate: func(c *Config) { c.Prefix = "2001:db8:abcd:1200::1/60" }, wantCode: CodeInvalidConfig},
		{name: "prefix noncanonical", mutate: func(c *Config) { c.Prefix = "2001:0db8:abcd:1200::/60" }, wantCode: CodeInvalidConfig},
		{name: "prefix ipv4", mutate: func(c *Config) { c.Prefix = "192.0.2.0/24" }, wantCode: CodeInvalidConfig},
		{name: "prefix multicast", mutate: func(c *Config) { c.Prefix = "ff00::/60" }, wantCode: CodeInvalidConfig},
		{name: "prefix unspecified", mutate: func(c *Config) { c.Prefix = "::/60" }, wantCode: CodeInvalidConfig},
		{name: "prefix loopback", mutate: func(c *Config) { c.Prefix = "::1/60" }, wantCode: CodeInvalidConfig},
		{name: "prefix link local", mutate: func(c *Config) { c.Prefix = "fe80::/60" }, wantCode: CodeInvalidConfig},
		{name: "loopback equals prefix", mutate: func(c *Config) { c.LoopbackPrefixLen = 60 }, wantCode: CodeInvalidConfig},
		{name: "loopback below prefix", mutate: func(c *Config) { c.LoopbackPrefixLen = 59 }, wantCode: CodeInvalidConfig},
		{name: "loopback above 128", mutate: func(c *Config) { c.LoopbackPrefixLen = 129 }, wantCode: CodeInvalidConfig},
		{name: "spread above 32", mutate: func(c *Config) { c.Prefix = "2001:db8::/32"; c.LoopbackPrefixLen = 65 }, wantCode: CodeInvalidConfig},
		{name: "empty interface", mutate: func(c *Config) { c.Interface = "" }, wantCode: CodeInvalidConfig},
		{name: "interface control char", mutate: func(c *Config) { c.Interface = "wg0\n" }, wantCode: CodeInvalidConfig},
		{name: "interface too long", mutate: func(c *Config) { c.Interface = strings.Repeat("i", 256) }, wantCode: CodeInvalidConfig},
		{name: "negative interval", mutate: func(c *Config) { c.IntervalSeconds = -1 }, wantCode: CodeInvalidConfig},
		{name: "zero interval valid", mutate: func(c *Config) { c.IntervalSeconds = 0 }},
		{name: "valid token rotate", mutate: func(c *Config) {
			c.AutoRotateTokens = true
			c.TokenThresholdMillions = 15
		}},
		{name: "negative token threshold", mutate: func(c *Config) { c.TokenThresholdMillions = -1 }, wantCode: CodeInvalidConfig},
		{name: "token rotate without threshold", mutate: func(c *Config) { c.AutoRotateTokens = true }, wantCode: CodeInvalidConfig},
		{name: "token threshold too large", mutate: func(c *Config) {
			c.TokenThresholdMillions = int(^uint(0)>>1)/tokensPerMillion + 1
		}, wantCode: CodeInvalidConfig},
		{name: "bad updated_at", mutate: func(c *Config) { c.UpdatedAt = "2026-12-29T10:15:30+07:00" }, wantCode: CodeInvalidConfig},
		{name: "empty updated_at", mutate: func(c *Config) { c.UpdatedAt = "" }, wantCode: CodeInvalidConfig},
		{
			name: "invalid route",
			mutate: func(c *Config) {
				c.Routes = []RouteConfig{{Dst: "192.0.2.0/24"}}
			},
			wantCode: CodeInvalidRoute,
		},
		{
			name: "duplicate route",
			mutate: func(c *Config) {
				c.Routes = []RouteConfig{
					{Dst: "::/0"},
					{Dst: "::/0"},
				}
			},
			wantCode: CodeInvalidConfig,
		},
		{
			name: "too many routes",
			mutate: func(c *Config) {
				c.Routes = make([]RouteConfig, MaxRoutes+1)
				for i := range c.Routes {
					c.Routes[i] = RouteConfig{Dst: fmt.Sprintf("2001:db8:%x::/48", i+1)}
				}
			},
			wantCode: CodeInvalidConfig,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := validConfig()
			tt.mutate(&c)
			err := c.Validate()
			if tt.wantCode == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if got := ErrorCode(err); got != tt.wantCode {
				t.Fatalf("ErrorCode(%v) = %q, want %q", err, got, tt.wantCode)
			}
		})
	}
}

func TestRoute_Validation(t *testing.T) {
	tests := []struct {
		name     string
		route    RouteConfig
		wantCode string
	}{
		{name: "default route", route: RouteConfig{Dst: "::/0"}},
		{name: "with link-local via and metric", route: RouteConfig{Dst: "::/0", Via: "fe80::1", Metric: 100}},
		{name: "with global via", route: RouteConfig{Dst: "2001:db8:ffff::/48", Via: "2001:db8::1", Metric: 9999}},
		{name: "bad dst prefix len", route: RouteConfig{Dst: "2001:db8::/129"}, wantCode: CodeInvalidRoute},
		{name: "dst host bits", route: RouteConfig{Dst: "2001:db8::1/48"}, wantCode: CodeInvalidRoute},
		{name: "dst noncanonical", route: RouteConfig{Dst: "2001:0db8::/48"}, wantCode: CodeInvalidRoute},
		{name: "dst ipv4", route: RouteConfig{Dst: "192.0.2.0/24"}, wantCode: CodeInvalidRoute},
		{name: "via ipv4", route: RouteConfig{Dst: "::/0", Via: "192.0.2.1"}, wantCode: CodeInvalidRoute},
		{name: "via unspecified", route: RouteConfig{Dst: "::/0", Via: "::"}, wantCode: CodeInvalidRoute},
		{name: "via multicast", route: RouteConfig{Dst: "::/0", Via: "ff02::1"}, wantCode: CodeInvalidRoute},
		{name: "via zone", route: RouteConfig{Dst: "::/0", Via: "fe80::1%eth0"}, wantCode: CodeInvalidRoute},
		{name: "via noncanonical", route: RouteConfig{Dst: "::/0", Via: "fe80::0001"}, wantCode: CodeInvalidRoute},
		{name: "negative metric", route: RouteConfig{Dst: "::/0", Metric: -1}, wantCode: CodeInvalidRoute},
		{name: "metric too large", route: RouteConfig{Dst: "::/0", Metric: 10000}, wantCode: CodeInvalidRoute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.route.Validate()
			if tt.wantCode == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if got := ErrorCode(err); got != tt.wantCode {
				t.Fatalf("ErrorCode(%v) = %q, want %q", err, got, tt.wantCode)
			}
		})
	}
}

func TestConfigSet_Valid(t *testing.T) {
	// Verify the directory created by Set, not the test runner's umask.
	dir := filepath.Join(t.TempDir(), "data")
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")

	cfg, err := Set(configPath, statePath, validInput(), fixedTime())
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if cfg.Version != 1 || cfg.Prefix != "2001:db8:abcd:1200::/60" ||
		cfg.LoopbackPrefixLen != 64 ||
		cfg.Interface != "wg0" || cfg.IntervalSeconds != 600 {
		t.Errorf("Set returned %+v", cfg)
	}
	if cfg.UpdatedAt != "2026-12-29T10:15:30Z" {
		t.Errorf("UpdatedAt = %q", cfg.UpdatedAt)
	}
	if cfg.Routes == nil || len(cfg.Routes) != 0 {
		t.Errorf("Routes = %#v, want empty non-nil", cfg.Routes)
	}

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Prefix != cfg.Prefix || loaded.IntervalSeconds != cfg.IntervalSeconds {
		t.Errorf("Load = %+v, want %+v", loaded, cfg)
	}

	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("unmarshal raw: %v", err)
	}
	for _, key := range []string{
		"version", "prefix", "loopback_prefix_len",
		"interface", "interval_seconds", "auto_rotate_tokens",
		"token_threshold_millions", "routes", "updated_at",
	} {
		if _, ok := fields[key]; !ok {
			t.Errorf("config.json missing field %q", key)
		}
	}
	if got := string(fields["auto_rotate_tokens"]); got != "false" {
		t.Errorf("auto_rotate_tokens = %s, want false", got)
	}
	if got := string(fields["token_threshold_millions"]); got != "0" {
		t.Errorf("token_threshold_millions = %s, want 0", got)
	}
	if got := string(fields["routes"]); got != "[]" {
		t.Errorf("routes JSON = %s, want []", got)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != ConfigFileName {
		t.Errorf("dir entries = %v, want only %s", entries, ConfigFileName)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(configPath)
		if err != nil {
			t.Fatalf("Stat: %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("config file mode = %o, want 600", perm)
		}
		dirInfo, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("Stat dir: %v", err)
		}
		if perm := dirInfo.Mode().Perm(); perm != 0o700 {
			t.Errorf("data dir mode = %o, want 700", perm)
		}
	}
	if _, err := os.Stat(statePath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Set must not create state.json: %v", err)
	}
}

func TestConfigSet_IntervalOptionalDefaultsZero(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")
	in := validInput()
	in.IntervalSeconds = nil
	cfg, err := Set(configPath, statePath, in, fixedTime())
	if err != nil {
		t.Fatalf("Set without interval: %v", err)
	}
	if cfg.IntervalSeconds != 0 {
		t.Fatalf("IntervalSeconds = %d, want default 0", cfg.IntervalSeconds)
	}
	if _, err := Set(configPath, statePath, SetInput{IntervalSeconds: intPtr(600)}, laterTime()); err != nil {
		t.Fatalf("Set interval: %v", err)
	}
	cfg, err = Set(configPath, statePath, SetInput{Interface: stringPtr("wg1")}, laterTime())
	if err != nil {
		t.Fatalf("partial Set: %v", err)
	}
	if cfg.IntervalSeconds != 600 {
		t.Fatalf("IntervalSeconds = %d, want retained 600", cfg.IntervalSeconds)
	}
}

func TestConfigSet_RequiresAllFieldsFirst(t *testing.T) {
	cases := []struct {
		name string
		make func() SetInput
	}{
		{name: "all missing", make: func() SetInput { return SetInput{} }},
		{name: "missing prefix", make: func() SetInput { in := validInput(); in.Prefix = nil; return in }},
		{name: "missing loopback", make: func() SetInput { in := validInput(); in.LoopbackPrefixLen = nil; return in }},
		{name: "missing interface", make: func() SetInput { in := validInput(); in.Interface = nil; return in }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			configPath := ConfigPath(dir)
			_, err := Set(configPath, filepath.Join(dir, "state.json"), tt.make(), fixedTime())
			if got := ErrorCode(err); got != CodeInvalidConfig {
				t.Fatalf("ErrorCode(%v) = %q, want %q", err, got, CodeInvalidConfig)
			}
			if _, statErr := os.Stat(configPath); !errors.Is(statErr, os.ErrNotExist) {
				t.Errorf("config.json created on rejected first set: %v", statErr)
			}
		})
	}
}

func TestConfigSet_Partial(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")
	if _, err := Set(configPath, statePath, validInput(), fixedTime()); err != nil {
		t.Fatalf("initial Set: %v", err)
	}
	if _, err := AddRoute(configPath, RouteConfig{Dst: "::/0", Via: "fe80::1", Metric: 100}, fixedTime()); err != nil {
		t.Fatalf("AddRoute: %v", err)
	}

	cfg, err := Set(configPath, statePath, SetInput{
		Interface:       stringPtr("wg1"),
		IntervalSeconds: intPtr(0),
	}, laterTime())
	if err != nil {
		t.Fatalf("partial Set: %v", err)
	}
	if cfg.Prefix != "2001:db8:abcd:1200::/60" || cfg.LoopbackPrefixLen != 64 {
		t.Errorf("address fields lost on partial set: %+v", cfg)
	}
	if cfg.Interface != "wg1" || cfg.IntervalSeconds != 0 {
		t.Errorf("partial fields not applied: %+v", cfg)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].Via != "fe80::1" {
		t.Errorf("routes lost on partial set: %+v", cfg.Routes)
	}
	if cfg.UpdatedAt != "2026-12-29T11:00:00Z" {
		t.Errorf("UpdatedAt = %q, want later timestamp", cfg.UpdatedAt)
	}

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Interface != "wg1" || loaded.IntervalSeconds != 0 || len(loaded.Routes) != 1 {
		t.Errorf("persisted = %+v", loaded)
	}
}

func TestConfigSet_RejectInvalid(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*SetInput)
	}{
		{name: "loopback equals prefix", mutate: func(in *SetInput) { in.LoopbackPrefixLen = intPtr(60) }},
		{name: "prefix not canonical", mutate: func(in *SetInput) { in.Prefix = stringPtr("2001:db8:abcd:1200::1/60") }},
		{name: "prefix multicast", mutate: func(in *SetInput) { in.Prefix = stringPtr("ff00::/60") }},
		{name: "negative interval", mutate: func(in *SetInput) { in.IntervalSeconds = intPtr(-1) }},
		{name: "negative token threshold", mutate: func(in *SetInput) { in.TokenThresholdMillions = intPtr(-1) }},
		{name: "token rotate without threshold", mutate: func(in *SetInput) {
			yes := true
			in.AutoRotateTokens = &yes
		}},
		{name: "empty interface", mutate: func(in *SetInput) { in.Interface = stringPtr("") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			configPath := ConfigPath(dir)
			statePath := filepath.Join(dir, "state.json")
			if _, err := Set(configPath, statePath, validInput(), fixedTime()); err != nil {
				t.Fatalf("initial Set: %v", err)
			}
			before, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			in := validInput()
			tt.mutate(&in)
			_, err = Set(configPath, statePath, in, laterTime())
			if got := ErrorCode(err); got != CodeInvalidConfig {
				t.Fatalf("ErrorCode(%v) = %q, want %q", err, got, CodeInvalidConfig)
			}
			after, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if !bytes.Equal(before, after) {
				t.Errorf("config.json changed after invalid set")
			}
		})
	}
}

func TestConfigSet_RejectAddressChangeWhenPoolUsed(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")
	if _, err := Set(configPath, statePath, validInput(), fixedTime()); err != nil {
		t.Fatalf("initial Set: %v", err)
	}
	writeStateInUse(t, statePath, 3)
	before, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	changes := []struct {
		name string
		in   SetInput
	}{
		{name: "prefix", in: SetInput{Prefix: stringPtr("2001:db8:abcd:1300::/60")}},
		{name: "loopback len", in: SetInput{LoopbackPrefixLen: intPtr(62)}},
	}
	for _, tt := range changes {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Set(configPath, statePath, tt.in, laterTime())
			if got := ErrorCode(err); got != CodePoolInUse {
				t.Fatalf("ErrorCode(%v) = %q, want %q", err, got, CodePoolInUse)
			}
			after, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			if !bytes.Equal(before, after) {
				t.Errorf("config.json changed after pool_in_use rejection")
			}
		})
	}

	t.Run("same address values allowed", func(t *testing.T) {
		in := SetInput{Prefix: stringPtr("2001:db8:abcd:1200::/60")}
		if _, err := Set(configPath, statePath, in, laterTime()); err != nil {
			t.Fatalf("Set same prefix: %v", err)
		}
	})

	t.Run("interval allowed while pool used", func(t *testing.T) {
		cfg, err := Set(configPath, statePath, SetInput{IntervalSeconds: intPtr(1200)}, laterTime())
		if err != nil {
			t.Fatalf("Set interval: %v", err)
		}
		if cfg.IntervalSeconds != 1200 || cfg.Prefix != "2001:db8:abcd:1200::/60" {
			t.Errorf("cfg = %+v", cfg)
		}
	})

	t.Run("interface allowed while pool used", func(t *testing.T) {
		cfg, err := Set(configPath, statePath, SetInput{Interface: stringPtr("wg9")}, laterTime())
		if err != nil {
			t.Fatalf("Set interface: %v", err)
		}
		if cfg.Interface != "wg9" {
			t.Errorf("Interface = %q", cfg.Interface)
		}
	})
}

func TestConfigSet_AddressChangeAllowedWhenPoolUnused(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")
	if _, err := Set(configPath, statePath, validInput(), fixedTime()); err != nil {
		t.Fatalf("initial Set: %v", err)
	}
	writeStateInUse(t, statePath, 0)
	cfg, err := Set(configPath, statePath, SetInput{Prefix: stringPtr("2001:db8:abcd:1300::/60")}, laterTime())
	if err != nil {
		t.Fatalf("Set with unused pool: %v", err)
	}
	if cfg.Prefix != "2001:db8:abcd:1300::/60" {
		t.Errorf("Prefix = %q", cfg.Prefix)
	}
}

func TestConfigSet_FirstSetRejectsPoolInUse(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")
	writeStateInUse(t, statePath, 1)
	_, err := Set(configPath, statePath, validInput(), fixedTime())
	if got := ErrorCode(err); got != CodePoolInUse {
		t.Fatalf("ErrorCode(%v) = %q, want %q", err, got, CodePoolInUse)
	}
	if _, statErr := os.Stat(configPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("config.json created despite pool_in_use: %v", statErr)
	}
}

func TestConfigLoadErrors(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)

	if _, err := Load(configPath); ErrorCode(err) != CodeConfigMissing {
		t.Errorf("missing Load code = %q, want %q", ErrorCode(err), CodeConfigMissing)
	}

	if err := os.WriteFile(configPath, []byte("{not json"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := Load(configPath); ErrorCode(err) != CodeInvalidConfig {
		t.Errorf("malformed Load code = %q, want %q", ErrorCode(err), CodeInvalidConfig)
	}

	if err := os.WriteFile(configPath, []byte(`{"version":1,"prefix":"2001:db8::/60","loopback_prefix_len":60,"interface":"wg0","interval_seconds":0,"routes":[],"updated_at":"2026-12-29T10:15:30Z"}`), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := Load(configPath); ErrorCode(err) != CodeInvalidConfig {
		t.Errorf("invalid Load code = %q, want %q", ErrorCode(err), CodeInvalidConfig)
	}
}

func TestRoute_AddListRemove(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")
	if _, err := Set(configPath, statePath, validInput(), fixedTime()); err != nil {
		t.Fatalf("Set: %v", err)
	}

	route1 := RouteConfig{Dst: "::/0", Via: "fe80::1", Metric: 100}
	cfg, err := AddRoute(configPath, route1, laterTime())
	if err != nil {
		t.Fatalf("AddRoute: %v", err)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0] != route1 {
		t.Errorf("Routes after add = %+v", cfg.Routes)
	}
	if cfg.UpdatedAt != "2026-12-29T11:00:00Z" {
		t.Errorf("UpdatedAt = %q", cfg.UpdatedAt)
	}

	route2 := RouteConfig{Dst: "2001:db8:ffff::/48"}
	if _, err := AddRoute(configPath, route2, laterTime()); err != nil {
		t.Fatalf("AddRoute 2: %v", err)
	}

	before, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if _, err := AddRoute(configPath, route1, laterTime()); ErrorCode(err) != CodeRouteExists {
		t.Errorf("duplicate AddRoute code = %q, want %q", ErrorCode(err), CodeRouteExists)
	}
	after, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("config.json changed after duplicate route rejection")
	}

	if _, err := AddRoute(configPath, RouteConfig{Dst: "2001:db8::/129"}, laterTime()); ErrorCode(err) != CodeInvalidRoute {
		t.Errorf("invalid AddRoute code = %q, want %q", ErrorCode(err), CodeInvalidRoute)
	}

	removedAt := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	cfg, err = RemoveRoute(configPath, "::/0", removedAt)
	if err != nil {
		t.Fatalf("RemoveRoute: %v", err)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0] != route2 {
		t.Errorf("Routes after remove = %+v", cfg.Routes)
	}
	if cfg.UpdatedAt != "2026-12-29T12:00:00Z" {
		t.Errorf("UpdatedAt after remove = %q", cfg.UpdatedAt)
	}

	before, err = os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if _, err := RemoveRoute(configPath, "::/0", removedAt); ErrorCode(err) != CodeRouteNotFound {
		t.Errorf("missing RemoveRoute code = %q, want %q", ErrorCode(err), CodeRouteNotFound)
	}
	after, err = os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("config.json changed after missing route removal")
	}
	if strings.Contains(string(before), `"dev"`) {
		t.Errorf("config.json still stores route dev: %s", before)
	}

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded.Routes) != 1 || loaded.Routes[0] != route2 {
		t.Errorf("persisted routes = %+v", loaded.Routes)
	}
}

func TestRoute_AddRemoveMissingConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	if _, err := AddRoute(configPath, RouteConfig{Dst: "::/0"}, fixedTime()); ErrorCode(err) != CodeConfigMissing {
		t.Errorf("AddRoute missing config code = %q, want %q", ErrorCode(err), CodeConfigMissing)
	}
	if _, err := RemoveRoute(configPath, "::/0", fixedTime()); ErrorCode(err) != CodeConfigMissing {
		t.Errorf("RemoveRoute missing config code = %q, want %q", ErrorCode(err), CodeConfigMissing)
	}
}

func TestRoute_Limit64(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")
	if _, err := Set(configPath, statePath, validInput(), fixedTime()); err != nil {
		t.Fatalf("Set: %v", err)
	}
	cfg := validConfig()
	cfg.Routes = make([]RouteConfig, 0, MaxRoutes)
	for i := 1; i <= MaxRoutes; i++ {
		cfg.Routes = append(cfg.Routes, RouteConfig{
			Dst: fmt.Sprintf("2001:db8:%x::/48", i),
		})
	}
	if err := Save(configPath, cfg); err != nil {
		t.Fatalf("Save 64 routes: %v", err)
	}
	before, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	_, err = AddRoute(configPath, RouteConfig{Dst: "2001:db8:999::/48"}, laterTime())
	if got := ErrorCode(err); got != CodeRouteLimit {
		t.Fatalf("ErrorCode(%v) = %q, want %q", err, got, CodeRouteLimit)
	}
	after, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("config.json changed after route_limit rejection")
	}

	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load 64 routes: %v", err)
	}
	if len(loaded.Routes) != MaxRoutes {
		t.Errorf("len(Routes) = %d, want %d", len(loaded.Routes), MaxRoutes)
	}
}

func TestAtomic_NoTempFilesLeft(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	for i := 0; i < 3; i++ {
		if _, err := Set(configPath, filepath.Join(dir, "state.json"), validInput(), fixedTime().Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatalf("Set %d: %v", i, err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("temporary file left behind: %s", e.Name())
		}
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatalf("config.json not valid JSON: %v", err)
	}
}

func TestAtomic_FailedRenameCleansTemp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "not-a-file")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := writeFileAtomic(target, []byte("data")); err == nil {
		t.Fatalf("writeFileAtomic over directory succeeded, want error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("temporary file left behind after failed rename: %s", e.Name())
		}
	}
}

func TestWriteJSONAtomic_MarshalError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.json")
	if err := writeJSONAtomic(path, make(chan int)); err == nil {
		t.Fatalf("writeJSONAtomic(chan) succeeded, want error")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("file created after marshal error: %v", err)
	}
}

func TestDefaultDataDir(t *testing.T) {
	t.Run("linux", func(t *testing.T) {
		got := defaultDataDirFor("linux", func(string) string { return "/ignored" })
		if got != "/var/lib/wgshift" {
			t.Errorf("got %q", got)
		}
	})
	t.Run("windows ProgramData", func(t *testing.T) {
		got := defaultDataDirFor("windows", func(key string) string {
			if key == "ProgramData" {
				return "D:/ProgramData"
			}
			return ""
		})
		want := filepath.Join("D:/ProgramData", "wgshift")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("windows fallback", func(t *testing.T) {
		got := defaultDataDirFor("windows", func(string) string { return "" })
		want := filepath.Join(`C:\ProgramData`, "wgshift")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	if got := ConfigPath("/data"); got != filepath.Join("/data", ConfigFileName) {
		t.Errorf("ConfigPath = %q", got)
	}
}

func TestErrorCode(t *testing.T) {
	if got := ErrorCode(nil); got != "" {
		t.Errorf("ErrorCode(nil) = %q", got)
	}
	if got := ErrorCode(errors.New("plain")); got != "" {
		t.Errorf("ErrorCode(plain) = %q", got)
	}
	wrapped := fmt.Errorf("wrap: %w", &Error{Code: CodePoolInUse, Message: "x"})
	if got := ErrorCode(wrapped); got != CodePoolInUse {
		t.Errorf("ErrorCode(wrapped) = %q, want %q", got, CodePoolInUse)
	}
	var e *Error
	if errors.As(wrapped, &e) && e.Error() != "x" {
		t.Errorf("Error() = %q", e.Error())
	}
}

func TestConfigSet_TokenFields(t *testing.T) {
	dir := t.TempDir()
	configPath := ConfigPath(dir)
	statePath := filepath.Join(dir, "state.json")
	auto := true
	in := validInput()
	in.AutoRotateTokens = &auto
	in.TokenThresholdMillions = intPtr(15)
	cfg, err := Set(configPath, statePath, in, fixedTime())
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if !cfg.AutoRotateTokens || cfg.TokenThresholdMillions != 15 || cfg.TokenThresholdTokens() != 15_000_000 {
		t.Fatalf("cfg token fields = %+v", cfg)
	}
	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !loaded.AutoRotateTokens || loaded.TokenThresholdMillions != 15 {
		t.Errorf("loaded token fields = %+v", loaded)
	}

	auto = false
	cfg, err = Set(configPath, statePath, SetInput{AutoRotateTokens: &auto}, laterTime())
	if err != nil {
		t.Fatalf("partial Set: %v", err)
	}
	if cfg.AutoRotateTokens || cfg.TokenThresholdMillions != 15 {
		t.Errorf("partial token update = %+v", cfg)
	}
}
