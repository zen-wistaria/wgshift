package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"wgshift/internal/pool"
	"wgshift/internal/state"
)

type snapshot struct {
	Version int             `json:"version"`
	Config  Config          `json:"config"`
	State   state.PoolState `json:"state"`
}

// FR-024. Publish a private file without replacing an existing path.
func Backup(path string, c Config, s state.PoolState) error {
	dir, err := os.MkdirTemp(filepath.Dir(path), ".wgshift-backup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "snapshot")
	if err := writeJSONAtomic(tmp, snapshot{1, c, s}); err != nil {
		return err
	}
	return publishBackup(tmp, path)
}
func Restore(base, path, name string) error {
	if !ValidProfileName(name) || name == DefaultProfile {
		return errf(CodeInvalidConfig, "invalid restore destination")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var snap snapshot
	if json.Unmarshal(data, &snap) != nil || snap.Version != 1 || snap.Config.Validate() != nil {
		return errf(CodeInvalidConfig, "invalid profile backup")
	}
	p, err := pool.New(snap.Config.Prefix, snap.Config.LoopbackPrefixLen)
	if err != nil || snap.State.ValidateFor(p) != nil {
		return errf(CodeInvalidConfig, "incompatible pool state")
	}
	dest := ProfileDataDir(base, name)
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		return errf(CodeInvalidConfig, "destination already exists or is unavailable")
	}
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, ".restore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := Save(ConfigPath(tmp), snap.Config); err != nil {
		return err
	}
	if err := state.SavePoolState(state.StatePath(tmp), snap.State); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}
