package config

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"wgshift/internal/pool"
	"wgshift/internal/state"
)

type snapshot struct {
	Version int             `json:"version"`
	Config  Config          `json:"config"`
	State   state.PoolState `json:"state"`
}

// Backup publishes a user-owned snapshot without replacing an existing file (FR-024).
func Backup(path, profile string, c Config, s state.PoolState) (string, error) {
	if !ValidProfileName(profile) {
		return "", errf(CodeInvalidConfig, "invalid backup profile")
	}
	owner, err := backupOwner()
	if err != nil {
		return "", err
	}
	if path == "" {
		path, err = owner.documents()
		if err != nil {
			return "", err
		}
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		stamp := time.Now().UTC().Format("20060102T150405Z")
		path = filepath.Join(path, "wgshift-"+profile+"-"+stamp+"-"+rand.Text()[:8]+".json")
	} else if err != nil && (!errors.Is(err, os.ErrNotExist) || os.IsPathSeparator(path[len(path)-1])) {
		return "", err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	// Apply private permissions to the open file before writing any key material.
	tmp := filepath.Join(filepath.Dir(path), ".wgshift-backup-"+rand.Text())
	f, err := owner.create(tmp)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = enc.Encode(snapshot{1, c, s}); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	if err := publishBackup(tmp, path); err != nil {
		return "", err
	}
	return path, nil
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
