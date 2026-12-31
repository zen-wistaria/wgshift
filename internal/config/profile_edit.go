package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"wgshift/internal/state"
)

// FR-017: never follow an alias to another profile when adding or removing.
func profileEditDir(base, name string) (string, error) {
	if !ValidProfileName(name) {
		return "", errf(CodeInvalidConfig, "invalid profile name %q", name)
	}
	dir := ProfileDataDir(base, name)
	if name != DefaultProfile {
		for _, path := range []string{filepath.Dir(dir), dir} {
			info, err := os.Lstat(path)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return "", err
			}
			if !info.IsDir() {
				return "", errf(CodeInvalidConfig, "invalid profile directory")
			}
		}
	}
	return dir, nil
}

// AddProfile reserves and selects the name without inventing a configuration.
func AddProfile(base, name string) error {
	dir, err := profileEditDir(base, name)
	if err != nil {
		return err
	}
	status, err := ProfileStatus(dir)
	if err != nil {
		return err
	}
	if status != "" {
		return errf(CodeInvalidConfig, "profile %q already exists", name)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, profileMarker)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if err = f.Close(); err == nil {
		err = SaveSelectedProfile(base, name)
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

// RemoveProfile only removes wgshift files. The default profile shares its
// directory with every named profile, and users can put backups there too.
func RemoveProfile(base, name string) error {
	dir, err := profileEditDir(base, name)
	if err != nil {
		return err
	}
	status, err := ProfileStatus(dir)
	if err != nil {
		return err
	}
	if status == "" {
		return errf(CodeInvalidConfig, "profile %q does not exist", name)
	}
	selected, _, err := LoadSelectedProfile(base)
	if err != nil {
		return err
	}
	lock := state.NewLock(state.LockPath(dir))
	if err := lock.Acquire(); err != nil {
		return err
	}
	err = removeProfileFiles(base, dir, name, selected, status)
	if err = errors.Join(err, lock.Release()); err != nil {
		return err
	}
	if err := os.Remove(state.LockPath(dir)); err != nil {
		return err
	}
	if name != DefaultProfile {
		_ = os.Remove(dir) // Only remove an empty directory.
	}
	return nil
}

// The session lock is held until both configuration and selection are gone.
func removeProfileFiles(base, dir, name, selected, status string) error {
	if _, err := os.Lstat(state.SessionPath(dir)); !errors.Is(err, fs.ErrNotExist) {
		if err != nil {
			return err
		}
		return &state.Error{Code: state.CodeInvalidState, Message: "recover the unfinished session before removing this profile"}
	}
	if status == "saved" {
		if _, err := Load(ConfigPath(dir)); err != nil {
			return err
		}
		control := filepath.Join(dir, state.ControlDirName)
		if info, err := os.Lstat(control); err == nil {
			if !info.IsDir() {
				return errf(CodeInvalidConfig, "invalid control directory")
			}
			if err := state.CleanupControl(state.ControlRequestPath(dir), state.ControlResponsePath(dir)); err != nil {
				return err
			}
			_ = os.Remove(control)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		for _, path := range []string{
			state.StartResultPath(dir), state.LogPath(dir), filepath.Join(dir, "rules.lock"),
			state.StatePath(dir), ConfigPath(dir),
		} {
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	if err := os.Remove(filepath.Join(dir, profileMarker)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if selected == name {
		if err := os.Remove(ProfilePath(base)); err != nil {
			return err
		}
	}
	return nil
}
