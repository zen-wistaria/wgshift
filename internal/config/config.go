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

	"wg-out-change/internal/state"
)

// ConfigVersion is the E-01 Config schema version.
const ConfigVersion = 1

// MaxRoutes is the maximum number of E-02 routes per config (E-01, FR-002 AC4).
const MaxRoutes = 64

// ConfigFileName is the config file name inside the data directory.
const ConfigFileName = "config.json"

// Version aliases ConfigVersion for callers reading E-01 schema version.
const Version = ConfigVersion

// RouteConfig is E-02: one persistent route entry.
type RouteConfig struct {
	Dst    string `json:"dst"`
	Dev    string `json:"dev"`
	Via    string `json:"via,omitempty"`
	Metric int    `json:"metric,omitempty"`
}

// Config is E-01: the persisted operator profile.
type Config struct {
	Version           int           `json:"version"`
	Prefix            string        `json:"prefix"`
	PoolPrefixLen     int           `json:"pool_prefix_len"`
	LoopbackPrefixLen int           `json:"loopback_prefix_len"`
	Interface         string        `json:"interface"`
	IntervalSeconds   int           `json:"interval_seconds"`
	Routes            []RouteConfig `json:"routes"`
	UpdatedAt         string        `json:"updated_at"`
}

// SetInput holds optional config fields for `config set`. A nil pointer keeps
// the stored value; all fields are required when no config exists yet.
type SetInput struct {
	Prefix            *string
	PoolPrefixLen     *int
	LoopbackPrefixLen *int
	Interface         *string
	IntervalSeconds   *int
}

// ConfigPath returns the config.json path under dataDir.
func ConfigPath(dataDir string) string {
	return filepath.Join(dataDir, ConfigFileName)
}

// DefaultDataDir returns the platform data directory (PRD §9): Linux
// /var/lib/wg-out-change, Windows %ProgramData%\wg-out-change.
func DefaultDataDir() string {
	return defaultDataDirFor(runtime.GOOS, os.Getenv)
}

func defaultDataDirFor(goos string, getenv func(string) string) string {
	if goos == "windows" {
		root := getenv("ProgramData")
		if root == "" {
			root = `C:\ProgramData`
		}
		return filepath.Join(root, "wg-out-change")
	}
	return "/var/lib/wg-out-change"
}

// Load reads and validates config.json. Missing files return
// error[config_missing]; malformed or invalid files return coded validation
// errors; permission errors return error[permission_denied].
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Config{}, errf(CodeConfigMissing, "config belum ada: %s", path)
		}
		if errors.Is(err, fs.ErrPermission) {
			return Config{}, errf(CodePermissionDenied, "tidak dapat membaca config %s: %v", path, err)
		}
		return Config{}, errf(CodeInvalidConfig, "baca config %s: %v", path, err)
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, errf(CodeInvalidConfig, "config tidak valid: %v", err)
	}
	if c.Routes == nil {
		c.Routes = []RouteConfig{}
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
	if err := c.Validate(); err != nil {
		return err
	}
	return writeJSONAtomic(path, c)
}

// Set creates or partially updates config.json (FR-001). The first call
// requires every field; later calls retain omitted fields. Changing any
// address-space field while PoolState.next_index > 0 fails with pool_in_use
// and leaves files unchanged.
func Set(configPath, statePath string, in SetInput, now time.Time) (Config, error) {
	existing, err := Load(configPath)
	if err != nil {
		if ErrorCode(err) != CodeConfigMissing {
			return Config{}, err
		}
		missing := missingSetFlags(in)
		if len(missing) > 0 {
			return Config{}, errf(CodeInvalidConfig,
				"config belum ada; flag wajib diisi: %s", strings.Join(missing, ", "))
		}
		existing = Config{
			Version:           Version,
			Prefix:            *in.Prefix,
			PoolPrefixLen:     *in.PoolPrefixLen,
			LoopbackPrefixLen: *in.LoopbackPrefixLen,
			Interface:         *in.Interface,
			IntervalSeconds:   *in.IntervalSeconds,
			Routes:            []RouteConfig{},
			UpdatedAt:         formatTime(now),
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
	if in.Prefix != nil {
		merged.Prefix = *in.Prefix
	}
	if in.PoolPrefixLen != nil {
		merged.PoolPrefixLen = *in.PoolPrefixLen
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
	if err := merged.Validate(); err != nil {
		return Config{}, err
	}
	addressChanged := merged.Prefix != existing.Prefix ||
		merged.PoolPrefixLen != existing.PoolPrefixLen ||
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
	if in.PoolPrefixLen == nil {
		missing = append(missing, "--pool-prefix")
	}
	if in.LoopbackPrefixLen == nil {
		missing = append(missing, "--loopback-prefix")
	}
	if in.Interface == nil {
		missing = append(missing, "--interface")
	}
	if in.IntervalSeconds == nil {
		missing = append(missing, "--interval")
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
			return errf(CodePermissionDenied, "tidak dapat membaca state pool: %v", err)
		}
		return err
	}
	if st.NextIndex > 0 {
		return errf(CodePoolInUse,
			"ruang alamat tidak dapat diubah karena %d subnet sudah terpakai; jalankan reset lebih dulu", st.NextIndex)
	}
	return nil
}

// AddRoute validates r, appends it to config.json, and updates updated_at
// atomically (FR-002). Duplicate (dst, dev) returns route_exists; a full list
// returns route_limit.
func AddRoute(configPath string, r RouteConfig, now time.Time) (Config, error) {
	if err := r.Validate(); err != nil {
		return Config{}, err
	}
	cfg, err := Load(configPath)
	if err != nil {
		return Config{}, err
	}
	for _, existing := range cfg.Routes {
		if existing.Dst == r.Dst && existing.Dev == r.Dev {
			return Config{}, errf(CodeRouteExists, "route %s dev %s sudah ada", r.Dst, r.Dev)
		}
	}
	if len(cfg.Routes) >= MaxRoutes {
		return Config{}, errf(CodeRouteLimit, "maksimum %d route tersimpan", MaxRoutes)
	}
	cfg.Routes = append(cfg.Routes, r)
	cfg.UpdatedAt = formatTime(now)
	if err := Save(configPath, cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// RemoveRoute removes the route identified by (dst, dev) from config.json and
// updates updated_at atomically (FR-002). Missing routes return
// route_not_found.
func RemoveRoute(configPath, dst, dev string, now time.Time) (Config, error) {
	cfg, err := Load(configPath)
	if err != nil {
		return Config{}, err
	}
	idx := -1
	for i, r := range cfg.Routes {
		if r.Dst == dst && r.Dev == dev {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Config{}, errf(CodeRouteNotFound, "route %s dev %s tidak ditemukan", dst, dev)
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
		return wrapWriteError(fmt.Sprintf("buat direktori %s", dir), err)
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return wrapWriteError(fmt.Sprintf("buat file sementara untuk %s", path), err)
	}
	tmpPath := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	if err = tmp.Chmod(0o600); err != nil {
		return wrapWriteError(fmt.Sprintf("atur izin %s", tmpPath), err)
	}
	if _, err = tmp.Write(data); err != nil {
		return wrapWriteError(fmt.Sprintf("tulis %s", path), err)
	}
	if err = tmp.Sync(); err != nil {
		return wrapWriteError(fmt.Sprintf("sync %s", path), err)
	}
	if err = tmp.Close(); err != nil {
		return wrapWriteError(fmt.Sprintf("tutup %s", path), err)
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
