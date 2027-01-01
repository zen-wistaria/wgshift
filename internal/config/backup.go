package config

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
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

// BackupDocuments uses the same account and location as backup (FR-024).
func BackupDocuments() (string, error) {
	owner, err := backupOwner()
	if err != nil {
		return "", err
	}
	return owner.documents()
}

// ListBackups skips unrelated files and never returns snapshot contents.
func ListBackups(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []os.FileInfo
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if _, err := readSnapshot(filepath.Join(dir, entry.Name())); err == nil {
			files = append(files, info)
		}
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].ModTime().After(files[j].ModTime()) })
	names := make([]string, len(files))
	for i, file := range files {
		names[i] = file.Name()
	}
	return names, nil
}

func readSnapshot(path string) (snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return snapshot{}, err
	}
	var snap snapshot
	if json.Unmarshal(data, &snap) != nil || snap.Version != 1 || snap.Config.Validate() != nil {
		return snapshot{}, errf(CodeInvalidConfig, "invalid profile backup")
	}
	p, err := pool.New(snap.Config.Prefix, snap.Config.LoopbackPrefixLen)
	if err != nil || snap.State.ValidateFor(p) != nil {
		return snapshot{}, errf(CodeInvalidConfig, "incompatible pool state")
	}
	return snap, nil
}

func Restore(base, path, name string) error {
	if !ValidProfileName(name) || name == DefaultProfile {
		return errf(CodeInvalidConfig, "invalid restore destination")
	}
	snap, err := readSnapshot(path)
	if err != nil {
		return err
	}
	return installSnapshot(base, name, snap)
}

// FR-034: take the same consistent snapshot as backup without exporting keys.
func CloneProfile(base, source, name string, now time.Time) error {
	dir, err := profileEditDir(base, source)
	if err != nil {
		return err
	}
	if _, err := profileEditDir(base, name); err != nil || name == DefaultProfile {
		return errf(CodeInvalidConfig, "invalid clone destination")
	}
	lock := state.NewLock(state.LockPath(dir))
	if err := lock.Acquire(); err != nil {
		return err
	}
	defer lock.Release()
	if _, err := os.Lstat(state.SessionPath(dir)); !errors.Is(err, os.ErrNotExist) {
		return errf(CodeInvalidConfig, "source has an unfinished session")
	}
	cfg, err := Load(ConfigPath(dir))
	if err != nil {
		return err
	}
	p, err := pool.New(cfg.Prefix, cfg.LoopbackPrefixLen)
	if err != nil {
		return err
	}
	ps, err := state.LoadPoolStateFor(state.StatePath(dir), p)
	if errors.Is(err, os.ErrNotExist) {
		ps = state.NewPoolState(p.Fingerprint(), now)
	} else if err != nil {
		return err
	}
	return installSnapshot(base, name, snapshot{1, cfg, ps})
}

func installSnapshot(base, name string, snap snapshot) error {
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
