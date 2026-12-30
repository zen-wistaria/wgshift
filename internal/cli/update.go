package cli

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"
	"wgshift/internal/config"
	"wgshift/internal/state"
)

const releaseRepo = "zen-wistaria/wgshift"

type releaseAsset struct {
	Name   string
	Digest string
	Size   int64
}
type releaseInfo struct {
	Tag    string `json:"tag_name"`
	Assets []releaseAsset
}

func (r releaseInfo) asset() (releaseAsset, error) {
	name := "wgshift-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	for _, a := range r.Assets {
		if a.Name == name && a.Size > 0 && a.Size <= 100<<20 && strings.HasPrefix(a.Digest, "sha256:") && len(a.Digest) == 71 {
			return a, nil
		}
	}
	return releaseAsset{}, errors.New("verified binary unavailable for this platform")
}
func download(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "wgshift/"+Version)
	client := http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		host := r.URL.Hostname()
		if len(via) > 5 || r.URL.Scheme != "https" || (host != "github.com" && !strings.HasSuffix(host, ".githubusercontent.com")) {
			return errors.New("unexpected download redirect")
		}
		return nil
	}}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("release server returned %d", res.StatusCode)
	}
	return res.Body, nil
}

// FR-024. Verify size and release API digest before changing any executable.
func verifiedCopy(dst io.Writer, src io.Reader, a releaseAsset) error {
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, hash), io.LimitReader(src, a.Size+1))
	if err != nil {
		return err
	}
	if n != a.Size || fmt.Sprintf("sha256:%x", hash.Sum(nil)) != a.Digest {
		return errors.New("release size or checksum mismatch")
	}
	return nil
}
func updateCommand(c commandContext, args []string) int {
	if len(args) > 1 || len(args) == 1 && args[0] != "--apply" {
		return writeCLIError(c.stderr, "invalid_config", "expected update [--apply]", "")
	}
	fail := func(err error) int { return writeCLIError(c.stderr, "update_failed", err.Error(), "") }
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	body, err := download(ctx, "https://api.github.com/repos/"+releaseRepo+"/releases/latest")
	if err != nil {
		return fail(err)
	}
	defer body.Close()
	var release releaseInfo
	if json.NewDecoder(io.LimitReader(body, 2<<20)).Decode(&release) != nil || !semver.IsValid(release.Tag) || semver.Canonical(release.Tag) != release.Tag || semver.Prerelease(release.Tag) != "" || !semver.IsValid("v"+Version) {
		return fail(errors.New("invalid release version"))
	}
	fmt.Fprintln(c.stdout, "Installed: v"+Version, " Latest:", release.Tag)
	if semver.Compare(release.Tag, "v"+Version) <= 0 {
		fmt.Fprintln(c.stdout, "No newer release.")
		return 0
	}
	if len(args) == 0 {
		fmt.Fprintln(c.stdout, "Update available. Use update --apply for a portable binary.")
		return 0
	}
	exe, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	if exe == "/usr/bin/wgshift" || runtime.GOOS == "windows" && strings.EqualFold(filepath.Dir(exe), filepath.Join(os.Getenv("ProgramFiles"), "wgshift")) {
		return fail(errors.New("use the installer or package manager for this installation"))
	}
	a, err := release.asset()
	if err != nil {
		return fail(err)
	}
	stream, err := download(ctx, "https://github.com/"+releaseRepo+"/releases/download/"+release.Tag+"/"+a.Name)
	if err != nil {
		return fail(err)
	}
	defer stream.Close()
	f, err := os.CreateTemp(filepath.Dir(exe), ".wgshift-update-*")
	if err != nil {
		return fail(err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	err = verifiedCopy(f, stream, a)
	if err == nil {
		err = f.Chmod(0755)
	}
	if err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err != nil {
		return fail(err)
	}
	profiles, _, err := config.ListProfiles(c.baseDir)
	if err != nil {
		return fail(err)
	}
	for _, name := range profiles {
		dir := config.ProfileDataDir(c.baseDir, name)
		lock := state.NewLock(state.LockPath(dir))
		if err := lock.Acquire(); err != nil {
			return fail(errors.New("stop all sessions before updating"))
		}
		defer lock.Release()
		if _, err := os.Stat(state.SessionPath(dir)); !os.IsNotExist(err) {
			return fail(errors.New("clean up pending sessions before updating"))
		}
	}
	if runtime.GOOS == "windows" {
		old := tmp + ".old"
		if err := os.Rename(exe, old); err != nil {
			return fail(err)
		}
		if err := os.Rename(tmp, exe); err != nil {
			return fail(errors.Join(err, os.Rename(old, exe)))
		}
		if err := os.Remove(old); err != nil {
			fmt.Fprintln(c.stdout, "WARN Remove previous executable after exit:", old)
		}
	} else if err := os.Rename(tmp, exe); err != nil {
		return fail(err)
	}
	fmt.Fprintln(c.stdout, "Updated to", release.Tag)
	return 0
}
