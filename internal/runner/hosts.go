package runner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
)

// hostBlockMarker tags hosts-file lines owned by wgshift so cleanup removes
// only entries written by this tool (FR-012, R-4).
const hostBlockMarker = "# wgshift-block"

// hostBlocker edits the OS hosts file. path is overridable in tests; an empty
// path uses the platform hosts file.
type hostBlocker struct {
	path string
}

func (h hostBlocker) BlockHost(ctx context.Context, host string) error {
	return blockHost(ctx, h.pathOrDefault(), host)
}

func (h hostBlocker) UnblockHost(ctx context.Context, host string) error {
	return unblockHost(ctx, h.pathOrDefault(), host)
}

func (h hostBlocker) pathOrDefault() string {
	if h.path != "" {
		return h.path
	}
	return hostsFilePath()
}

func hostBlockLine(host string) string {
	return "0.0.0.0 " + host + " " + hostBlockMarker
}

// validHost accepts a canonical lowercase DNS hostname with at least two
// labels (FR-012). It mirrors the config and state validators.
func validHost(s string) bool {
	if len(s) == 0 || len(s) > 253 {
		return false
	}
	if _, err := netip.ParseAddr(s); err == nil {
		return false
	}
	labels := strings.Split(s, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if len(label) < 1 || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

func blockHost(ctx context.Context, path, host string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !validHost(host) {
		return fmt.Errorf("invalid host: %q", host)
	}
	target, data, mode, err := readHostsForBlock(path)
	if err != nil {
		return err
	}
	line := hostBlockLine(host)
	for _, raw := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(raw) == line {
			return nil
		}
	}
	text := string(data)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	text += line + "\n"
	return writeHostsFile(target, []byte(text), mode)
}

func unblockHost(ctx context.Context, path, host string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !validHost(host) {
		return fmt.Errorf("invalid host: %q", host)
	}
	target, err := resolveHostsTarget(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	line := hostBlockLine(host)
	lines := strings.SplitAfter(string(data), "\n")
	kept := make([]string, 0, len(lines))
	removed := false
	for _, raw := range lines {
		if strings.TrimSpace(raw) == line {
			removed = true
			continue
		}
		kept = append(kept, raw)
	}
	if !removed {
		return nil
	}
	return writeHostsFile(target, []byte(strings.Join(kept, "")), info.Mode().Perm())
}

func resolveHostsTarget(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolved, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		// A missing hosts file is created on block and treated as clean on
		// unblock; a dangling symlink still resolves to its link target.
		if target, linkErr := os.Readlink(path); linkErr == nil {
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(path), target)
			}
			return target, nil
		}
		return path, nil
	}
	return "", err
}

func readHostsForBlock(path string) (target string, data []byte, mode fs.FileMode, err error) {
	target, err = resolveHostsTarget(path)
	if err != nil {
		return "", nil, 0, err
	}
	info, err := os.Stat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return target, nil, 0o644, nil
	}
	if err != nil {
		return "", nil, 0, err
	}
	data, err = os.ReadFile(target)
	if err != nil {
		return "", nil, 0, err
	}
	return target, data, info.Mode().Perm(), nil
}

func writeHostsFile(target string, data []byte, mode fs.FileMode) (err error) {
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".wgshift-hosts-*")
	if err != nil {
		return fmt.Errorf("write hosts file %s: %w", target, err)
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()
	if err = tmp.Chmod(mode); err != nil {
		return fmt.Errorf("write hosts file %s: %w", target, err)
	}
	if _, err = tmp.Write(data); err != nil {
		return fmt.Errorf("write hosts file %s: %w", target, err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("write hosts file %s: %w", target, err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("write hosts file %s: %w", target, err)
	}
	if err = os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("write hosts file %s: %w", target, err)
	}
	return nil
}
