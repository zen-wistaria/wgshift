package config

import (
	"os"
	"os/user"
	"path/filepath"
	"strconv"
)

type backupUser struct{ uid, gid int }

// FR-024: sudo may set HOME to /root. Resolve the original user's home by UID.
func backupOwner() (backupUser, error) {
	if os.Geteuid() != 0 || os.Getenv("SUDO_UID") == "" {
		return backupUser{os.Geteuid(), os.Getegid()}, nil
	}
	uid, err := strconv.ParseUint(os.Getenv("SUDO_UID"), 10, 32)
	gid, gerr := strconv.ParseUint(os.Getenv("SUDO_GID"), 10, 32)
	if err != nil || gerr != nil || uid == 1<<32-1 || gid == 1<<32-1 {
		return backupUser{}, errf(CodeInvalidConfig, "invalid sudo user or group")
	}
	return backupUser{int(uid), int(gid)}, nil
}

func (u backupUser) documents() (string, error) {
	home, err := os.UserHomeDir()
	if u.uid != os.Geteuid() {
		account, lookupErr := user.LookupId(strconv.Itoa(u.uid))
		if lookupErr != nil {
			return "", lookupErr
		}
		home, err = account.HomeDir, nil
	}
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(home) {
		return "", errf(CodeInvalidConfig, "invalid user home directory")
	}
	dir := filepath.Join(home, "Documents")
	if err := os.Mkdir(dir, 0700); err == nil {
		if u.uid != os.Geteuid() {
			if err := os.Lchown(dir, u.uid, u.gid); err != nil {
				return "", err
			}
		}
	} else if !os.IsExist(err) {
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errf(CodeInvalidConfig, "Documents is not a directory")
	}
	return dir, nil
}

func (u backupUser) create(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	if u.uid != os.Geteuid() {
		if err := f.Chown(u.uid, u.gid); err != nil {
			f.Close()
			os.Remove(path)
			return nil, err
		}
	}
	return f, nil
}

func publishBackup(tmp, path string) error { return os.Link(tmp, path) }
