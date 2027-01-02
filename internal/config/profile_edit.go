package config

import (
	"crypto/rand"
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

// FR-035: the root holds all named profiles, so it cannot be renamed.
func RenameProfile(base, from, to string) error {
	if from == DefaultProfile || to == DefaultProfile {
		return errf(CodeInvalidConfig, "default is the fixed data directory")
	}
	src, err := profileEditDir(base, from)
	if err != nil {
		return err
	}
	dst, err := profileEditDir(base, to)
	if err != nil {
		return err
	}
	if from == to {
		return errf(CodeInvalidConfig, "source and destination are the same profile")
	}
	if status, err := ProfileStatus(src); err != nil || status == "" {
		return errf(CodeInvalidConfig, "source profile is unavailable")
	}
	selected, _, err := LoadSelectedProfile(base)
	if err != nil {
		return err
	}
	lock := state.NewLock(state.LockPath(src))
	if err := lock.Acquire(); err != nil {
		return err
	}
	err = moveProfileFiles(base, src, dst, selected == from, to)
	if err = errors.Join(err, lock.Release()); err != nil {
		return err
	}
	if err := os.Remove(state.LockPath(src)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errf(CodeInvalidConfig, "profile renamed, but the old lock could not be removed: %v", err)
	}
	if err := os.Remove(src); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errf(CodeInvalidConfig, "profile renamed, but the old directory could not be removed: %v", err)
	}
	return nil
}

// FR-035: older builds left empty runtime directories or WireGuard's
// tunnel/log.bin behind. Never merge another profile, link or unknown file.
func prepareRenameTarget(src, dst string) (string, error) {
	entries, err := os.ReadDir(dst)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	conflict := errf(CodeInvalidConfig, "destination already contains a profile or unrelated files")
	hasLog := false
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || (name != "tunnel" && name != state.ControlDirName) {
			return "", conflict
		}
		children, err := os.ReadDir(filepath.Join(dst, name))
		if err != nil {
			return "", err
		}
		for _, child := range children {
			if name != "tunnel" || child.Name() != "log.bin" || !child.Type().IsRegular() {
				return "", conflict
			}
			hasLog = true
		}
	}
	if hasLog {
		archive := filepath.Join(src, "previous-"+rand.Text())
		return archive, os.Rename(dst, archive)
	}
	for _, entry := range entries {
		if err := os.Remove(filepath.Join(dst, entry.Name())); err != nil {
			return "", err
		}
	}
	return "", os.Remove(dst)
}

// Windows refuses to rename a directory containing a held run.lock.
// Stage the entire named profile except that lock, including tunnel logs.
func moveProfileFiles(base, src, dst string, selected bool, to string) (err error) {
	if _, e := os.Lstat(state.SessionPath(src)); !errors.Is(e, fs.ErrNotExist) {
		return &state.Error{Code: state.CodeInvalidState, Message: "recover the unfinished session before renaming this profile"}
	}
	archive, err := prepareRenameTarget(src, dst)
	if err != nil {
		return err
	}
	if archive != "" {
		defer func() {
			if err != nil {
				err = errors.Join(err, os.Rename(archive, dst))
			}
		}()
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(dst), ".rename-")
	if err != nil {
		return err
	}
	var moved []string
	defer func() {
		if err == nil {
			return
		}
		for _, file := range moved {
			err = errors.Join(err, os.Rename(filepath.Join(stage, file), filepath.Join(src, file)))
		}
		_ = os.Remove(stage)
	}()
	for _, entry := range entries {
		file := entry.Name()
		if file == state.LockFileName {
			continue
		}
		if e := os.Rename(filepath.Join(src, file), filepath.Join(stage, file)); e != nil {
			return e
		}
		moved = append(moved, file)
	}
	if err = os.Rename(stage, dst); err != nil {
		return err
	}
	stage = dst
	if selected {
		return SaveSelectedProfile(base, to)
	}
	return nil
}
