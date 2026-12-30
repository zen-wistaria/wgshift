package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FR-017: named profiles and the selected default profile.
const (
	ProfileVersion  = 1
	DefaultProfile  = "default"
	ProfileFileName = "profile.json"
	maxProfileLen   = 32
)

// ProfileSelection is E-06 profile.json: the selected default profile.
type ProfileSelection struct {
	Version int    `json:"version"`
	Name    string `json:"name"`
}

// ProfilePath returns the profile selection file path under dataDir.
func ProfilePath(dataDir string) string {
	return filepath.Join(dataDir, ProfileFileName)
}

// ValidProfileName reports whether name is a safe profile name (FR-017).
func ValidProfileName(name string) bool {
	if name == "" || len(name) > maxProfileLen {
		return false
	}
	switch name {
	case "con", "prn", "aux", "nul":
		return false
	}
	if len(name) == 4 && name[3] >= '1' && name[3] <= '9' &&
		(strings.HasPrefix(name, "com") || strings.HasPrefix(name, "lpt")) {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			continue
		}
		if i > 0 && (c == '-' || c == '_') {
			continue
		}
		return false
	}
	return true
}

// ProfileDataDir maps a profile name to its data directory. The default
// profile keeps the root layout for compatibility with existing installs.
func ProfileDataDir(dataDir, profile string) string {
	if profile == "" || profile == DefaultProfile {
		return dataDir
	}
	return filepath.Join(dataDir, "profiles", profile)
}

// LoadSelectedProfile reads profile.json. Missing file returns "", false, nil.
func LoadSelectedProfile(dataDir string) (string, bool, error) {
	data, err := os.ReadFile(ProfilePath(dataDir))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", false, nil
		}
		if errors.Is(err, fs.ErrPermission) {
			return "", false, errf(CodePermissionDenied, "read profile selection: %v", err)
		}
		return "", false, fmt.Errorf("read profile selection: %w", err)
	}
	var sel ProfileSelection
	if err := json.Unmarshal(data, &sel); err != nil {
		return "", false, errf(CodeInvalidConfig, "invalid profile selection: %v", err)
	}
	if sel.Version != ProfileVersion || !ValidProfileName(sel.Name) {
		return "", false, errf(CodeInvalidConfig,
			"invalid profile selection: version=%d name=%q", sel.Version, sel.Name)
	}
	return sel.Name, true, nil
}

// SaveSelectedProfile writes profile.json atomically.
func SaveSelectedProfile(dataDir, name string) error {
	if !ValidProfileName(name) {
		return errf(CodeInvalidConfig, "invalid profile name %q", name)
	}
	return writeJSONAtomic(ProfilePath(dataDir), ProfileSelection{Version: ProfileVersion, Name: name})
}

// ListProfiles returns existing profile names sorted, plus the selected
// default profile (empty when none is selected). A profile exists when its
// config.json exists; legacy root config counts as the default profile.
func ListProfiles(dataDir string) ([]string, string, error) {
	selected, ok, err := LoadSelectedProfile(dataDir)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		if _, err := os.Stat(ConfigPath(dataDir)); err == nil {
			selected = DefaultProfile
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, "", fmt.Errorf("read default profile config: %w", err)
		}
	}
	names := make([]string, 0)
	if _, err := os.Stat(ConfigPath(dataDir)); err == nil {
		names = append(names, DefaultProfile)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, "", fmt.Errorf("read default profile config: %w", err)
	}
	entries, err := os.ReadDir(filepath.Join(dataDir, "profiles"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, "", fmt.Errorf("list profiles: %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || !ValidProfileName(name) {
			continue
		}
		if _, err := os.Stat(ConfigPath(ProfileDataDir(dataDir, name))); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, "", fmt.Errorf("read profile %s config: %w", name, err)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, selected, nil
}
