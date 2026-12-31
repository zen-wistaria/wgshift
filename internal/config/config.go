// Package config implements E-01 Config and E-02 RouteConfig persistence,
// boundary validation, and admin-only privilege checks (FR-001, FR-002, FR-006).
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"wgshift/internal/state"
)

// ConfigVersion is the E-01 Config schema version.
const ConfigVersion = 1

// MaxRoutes is the maximum number of E-02 routes per config (E-01, FR-002 AC4).
const MaxRoutes = 64

// MaxBlockedHosts is the maximum number of blocked hosts per config (E-01, FR-012).
const MaxBlockedHosts = 64

const tokensPerMillion = 1_000_000

// ConfigFileName is the config file name inside the data directory.
const ConfigFileName = "config.json"

// Version aliases ConfigVersion for callers reading E-01 schema version.
const Version = ConfigVersion

// RouteConfig is E-02: one persistent route entry. The device is always
// Config.Interface, so changing the configured interface updates all routes.
type RouteConfig struct {
	Dst    string `json:"dst"`
	Via    string `json:"via,omitempty"`
	Metric int    `json:"metric,omitempty"`
}

// Config is E-01: the persisted operator profile.
type Config struct {
	Features               Features      `json:"features,omitzero"`
	Version                int           `json:"version"`
	Prefix                 string        `json:"prefix"`
	LoopbackPrefixLen      int           `json:"loopback_prefix_len"`
	Interface              string        `json:"interface"`
	WireGuardConfig        string        `json:"wireguard_config,omitempty"`
	IntervalSeconds        int           `json:"interval_seconds"`
	AutoRotateTokens       bool          `json:"auto_rotate_tokens"`
	TokenThresholdMillions int           `json:"token_threshold_millions"`
	Routes                 []RouteConfig `json:"routes"`
	HostMaps               []HostMap     `json:"host_maps,omitempty"`
	BlockedHosts           []string      `json:"blocked_hosts"`
	UpdatedAt              string        `json:"updated_at"`
}

// TokenThresholdTokens converts the million-token threshold to exact tokens
// (FR-013). It returns 0 when no threshold is configured.
func (c Config) TokenThresholdTokens() uint64 {
	if c.TokenThresholdMillions <= 0 {
		return 0
	}
	return uint64(c.TokenThresholdMillions) * tokensPerMillion
}

// SetInput holds optional config fields for `config set`. A nil pointer keeps
// the stored value; all fields are required when no config exists yet.
type SetInput struct {
	Prefix                 *string
	LoopbackPrefixLen      *int
	Interface              *string
	WireGuardPath          *string
	IntervalSeconds        *int
	AutoRotateTokens       *bool
	TokenThresholdMillions *int
	// FR-026: apply edits to the current profile while holding its session lock.
	FeatureEdits []func(*Features)
}

// ConfigPath returns the config.json path under dataDir.
func ConfigPath(dataDir string) string {
	return filepath.Join(dataDir, ConfigFileName)
}

// DefaultDataDir returns the platform data directory (PRD §9): Linux
// /var/lib/wgshift, Windows %ProgramData%\wgshift.
func DefaultDataDir() string {
	return defaultDataDirFor(runtime.GOOS, os.Getenv)
}

func defaultDataDirFor(goos string, getenv func(string) string) string {
	if goos == "windows" {
		root := getenv("ProgramData")
		if root == "" {
			root = `C:\ProgramData`
		}
		return filepath.Join(root, "wgshift")
	}
	return "/var/lib/wgshift"
}

// Load reads and validates config.json. Missing files return
// error[config_missing]; malformed or invalid files return coded validation
// errors; permission errors return error[permission_denied].
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Config{}, errf(CodeConfigMissing, "config not found: %s", path)
		}
		if errors.Is(err, fs.ErrPermission) {
			return Config{}, errf(CodePermissionDenied, "cannot read config %s: %v", path, err)
		}
		return Config{}, errf(CodeInvalidConfig, "read config %s: %v", path, err)
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, errf(CodeInvalidConfig, "invalid config: %v", err)
	}
	if c.Routes == nil {
		c.Routes = []RouteConfig{}
	}
	if c.BlockedHosts == nil {
		c.BlockedHosts = []string{}
	}
	if err := c.Validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}

// Save validates c and writes it atomically: temp file in the same directory,
// fsync, close, then rename over the destination (NFR-002).
func Save(path string, c Config) error {
	if c.Routes == nil {
		c.Routes = []RouteConfig{}
	}
	if c.BlockedHosts == nil {
		c.BlockedHosts = []string{}
	}
	if err := c.Validate(); err != nil {
		return err
	}
	return writeJSONAtomic(path, c)
}

// Set creates or partially updates config.json (FR-001). The first call
// requires prefix, loopback prefix, and interface (interval defaults to 0);
// later calls retain omitted fields. Changing any address-space field while
// PoolState.next_index > 0 fails with pool_in_use and leaves files unchanged.
func Set(configPath, statePath string, in SetInput, now time.Time) (Config, error) {
	var wireGuard string
	if in.WireGuardPath != nil {
		if in.Interface != nil {
			return Config{}, errf(CodeInvalidConfig, "--wg-config sets the interface automatically; omit --interface")
		}
		name, data, err := readWireGuard(*in.WireGuardPath)
		if err != nil {
			return Config{}, err
		}
		in.Interface = &name
		wireGuard = data
	}
	if in.WireGuardPath != nil || len(in.FeatureEdits) > 0 {
		dir := filepath.Dir(configPath)
		if _, err := os.Stat(dir); err == nil {
			lock := state.NewLock(state.LockPath(dir))
			if err := lock.Acquire(); err != nil {
				return Config{}, err
			}
			defer lock.Release()
		}
	}
	existing, err := Load(configPath)
	if err != nil {
		if ErrorCode(err) != CodeConfigMissing {
			return Config{}, err
		}
		missing := missingSetFlags(in)
		if len(missing) > 0 {
			return Config{}, errf(CodeInvalidConfig,
				"config not found; required flags: %s", strings.Join(missing, ", "))
		}
		intervalSeconds := 0
		if in.IntervalSeconds != nil {
			intervalSeconds = *in.IntervalSeconds
		}
		existing = Config{
			Version:           Version,
			Prefix:            *in.Prefix,
			LoopbackPrefixLen: *in.LoopbackPrefixLen,
			Interface:         *in.Interface,
			WireGuardConfig:   wireGuard,
			IntervalSeconds:   intervalSeconds,
			Routes:            []RouteConfig{},
			BlockedHosts:      []string{},
			UpdatedAt:         formatTime(now),
		}
		if in.AutoRotateTokens != nil {
			existing.AutoRotateTokens = *in.AutoRotateTokens
		}
		if in.TokenThresholdMillions != nil {
			existing.TokenThresholdMillions = *in.TokenThresholdMillions
		}
		for _, edit := range in.FeatureEdits {
			edit(&existing.Features)
		}
		if err := existing.importDNSRoutes(); err != nil {
			return Config{}, err
		}
		if err := existing.Validate(); err != nil {
			return Config{}, err
		}
		if err := rejectIfPoolInUse(statePath); err != nil {
			return Config{}, err
		}
		if err := Save(configPath, existing); err != nil {
			return Config{}, err
		}
		return existing, nil
	}

	merged := existing
	if wireGuard != "" {
		merged.WireGuardConfig = wireGuard
		if err := merged.importDNSRoutes(); err != nil {
			return Config{}, err
		}
	} else if existing.WireGuardConfig != "" && in.Interface != nil {
		return Config{}, errf(CodeInvalidConfig, "interface follows the imported file; replace it with --wg-config")
	}
	if in.Prefix != nil {
		merged.Prefix = *in.Prefix
	}
	if in.LoopbackPrefixLen != nil {
		merged.LoopbackPrefixLen = *in.LoopbackPrefixLen
	}
	if in.Interface != nil {
		merged.Interface = *in.Interface
	}
	if in.IntervalSeconds != nil {
		merged.IntervalSeconds = *in.IntervalSeconds
	}
	if in.AutoRotateTokens != nil {
		merged.AutoRotateTokens = *in.AutoRotateTokens
	}
	if in.TokenThresholdMillions != nil {
		merged.TokenThresholdMillions = *in.TokenThresholdMillions
	}
	for _, edit := range in.FeatureEdits {
		edit(&merged.Features)
	}
	if err := merged.Validate(); err != nil {
		return Config{}, err
	}
	addressChanged := merged.Prefix != existing.Prefix ||
		merged.LoopbackPrefixLen != existing.LoopbackPrefixLen
	if addressChanged {
		if err := rejectIfPoolInUse(statePath); err != nil {
			return Config{}, err
		}
	}
	merged.UpdatedAt = formatTime(now)
	if err := Save(configPath, merged); err != nil {
		return Config{}, err
	}
	return merged, nil
}

func missingSetFlags(in SetInput) []string {
	var missing []string
	if in.Prefix == nil {
		missing = append(missing, "--prefix")
	}
	if in.LoopbackPrefixLen == nil {
		missing = append(missing, "--loopback-prefix")
	}
	if in.Interface == nil {
		missing = append(missing, "--wg-config (or --interface for setup only)")
	}
	return missing
}

func rejectIfPoolInUse(statePath string) error {
	st, err := state.LoadPoolState(statePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if errors.Is(err, fs.ErrPermission) {
			return errf(CodePermissionDenied, "cannot read pool state: %v", err)
		}
		return err
	}
	if st.NextIndex > 0 {
		return errf(CodePoolInUse,
			"address space cannot be changed while %d subnets are in use; run reset first", st.NextIndex)
	}
	return nil
}

// AddRoutes validates routes, appends all of them to config.json, and updates
// updated_at atomically (FR-002). All routes are validated before any write so
// a bad or duplicate entry leaves config unchanged.
func AddRoutes(configPath string, routes []RouteConfig, now time.Time) (Config, error) {
	if len(routes) == 0 {
		return Config{}, errf(CodeInvalidRoute, "no routes provided")
	}
	for _, r := range routes {
		if err := r.Validate(); err != nil {
			return Config{}, err
		}
	}
	cfg, err := Load(configPath)
	if err != nil {
		return Config{}, err
	}
	seen := make(map[string]struct{}, len(cfg.Routes)+len(routes))
	for _, existing := range cfg.Routes {
		seen[existing.Dst] = struct{}{}
	}
	for _, r := range routes {
		if _, dup := seen[r.Dst]; dup {
			return Config{}, errf(CodeRouteExists, "route %s already exists", r.Dst)
		}
		seen[r.Dst] = struct{}{}
	}
	if len(cfg.Routes)+len(routes) > MaxRoutes {
		return Config{}, errf(CodeRouteLimit, "maximum %d routes stored", MaxRoutes)
	}
	cfg.Routes = append(cfg.Routes, routes...)
	cfg.UpdatedAt = formatTime(now)
	if err := Save(configPath, cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// AddRoute validates r, appends it to config.json, and updates updated_at
// atomically (FR-002). The config must already exist with an interface set.
// Duplicate dst returns route_exists; a full list returns route_limit.
func AddRoute(configPath string, r RouteConfig, now time.Time) (Config, error) {
	return AddRoutes(configPath, []RouteConfig{r}, now)
}

// RemoveRoute removes the route identified by dst from config.json and updates
// updated_at atomically (FR-002). Missing routes return route_not_found.
func RemoveRoute(configPath, dst string, now time.Time) (Config, error) {
	cfg, err := Load(configPath)
	if err != nil {
		return Config{}, err
	}
	idx := -1
	for i, r := range cfg.Routes {
		if r.Dst == dst {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Config{}, errf(CodeRouteNotFound, "route %s not found", dst)
	}
	cfg.Routes = append(cfg.Routes[:idx], cfg.Routes[idx+1:]...)
	if cfg.Routes == nil {
		cfg.Routes = []RouteConfig{}
	}
	cfg.UpdatedAt = formatTime(now)
	if err := Save(configPath, cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// AddBlockedHosts validates hosts, appends all of them to config.json, and
// updates updated_at atomically (FR-012). A bad or duplicate entry leaves
// config unchanged.
func AddBlockedHosts(configPath string, hosts []string, now time.Time) (Config, error) {
	if len(hosts) == 0 {
		return Config{}, errf(CodeInvalidHost, "no hosts provided")
	}
	for _, host := range hosts {
		if !validBlock(host) {
			return Config{}, errf(CodeInvalidHost, "invalid host: %q", host)
		}
	}
	cfg, err := Load(configPath)
	if err != nil {
		return Config{}, err
	}
	seen := make(map[string]struct{}, len(cfg.BlockedHosts)+len(hosts))
	for _, existing := range cfg.BlockedHosts {
		seen[existing] = struct{}{}
	}
	for _, host := range hosts {
		if _, dup := seen[host]; dup {
			return Config{}, errf(CodeHostExists, "blocked host %s already exists", host)
		}
		seen[host] = struct{}{}
	}
	if len(cfg.BlockedHosts)+len(hosts) > MaxBlockedHosts {
		return Config{}, errf(CodeHostLimit, "maximum %d blocked hosts stored", MaxBlockedHosts)
	}
	cfg.BlockedHosts = append(cfg.BlockedHosts, hosts...)
	cfg.UpdatedAt = formatTime(now)
	if err := Save(configPath, cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// AddBlockedHost validates host, appends it to config.json, and updates
// updated_at atomically (FR-012). Duplicate hosts return host_exists; a full
// list returns host_limit.
func AddBlockedHost(configPath, host string, now time.Time) (Config, error) {
	return AddBlockedHosts(configPath, []string{host}, now)
}

// RemoveBlockedHost removes host from config.json and updates updated_at
// atomically (FR-012). Missing hosts return host_not_found.
func RemoveBlockedHost(configPath, host string, now time.Time) (Config, error) {
	cfg, err := Load(configPath)
	if err != nil {
		return Config{}, err
	}
	idx := -1
	for i, existing := range cfg.BlockedHosts {
		if existing == host {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Config{}, errf(CodeHostNotFound, "blocked host %s not found", host)
	}
	cfg.BlockedHosts = append(cfg.BlockedHosts[:idx], cfg.BlockedHosts[idx+1:]...)
	if cfg.BlockedHosts == nil {
		cfg.BlockedHosts = []string{}
	}
	cfg.UpdatedAt = formatTime(now)
	if err := Save(configPath, cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func writeJSONAtomic(path string, v any) (err error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", filepath.Base(path), err)
	}
	data = append(data, '\n')
	return writeFileAtomic(path, data)
}

func writeFileAtomic(path string, data []byte) (err error) {
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return wrapWriteError(fmt.Sprintf("create directory %s", dir), err)
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return wrapWriteError(fmt.Sprintf("create temporary file for %s", path), err)
	}
	tmpPath := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	if err = protectPrivateFile(tmpPath); err != nil {
		return wrapWriteError("protect private file", err)
	}
	if _, err = tmp.Write(data); err != nil {
		return wrapWriteError(fmt.Sprintf("write %s", path), err)
	}
	if err = tmp.Sync(); err != nil {
		return wrapWriteError(fmt.Sprintf("sync %s", path), err)
	}
	if err = tmp.Close(); err != nil {
		return wrapWriteError(fmt.Sprintf("close %s", path), err)
	}
	if err = os.Rename(tmpPath, path); err != nil {
		return wrapWriteError(fmt.Sprintf("rename %s", path), err)
	}
	return nil
}

func wrapWriteError(what string, err error) error {
	if errors.Is(err, fs.ErrPermission) {
		return errf(CodePermissionDenied, "%s: %v", what, err)
	}
	return fmt.Errorf("%s: %w", what, err)
}
