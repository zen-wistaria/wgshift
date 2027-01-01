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
	"os/exec"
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

func (r releaseInfo) asset(name string) (releaseAsset, error) {
	for _, a := range r.Assets {
		if a.Name == name && a.Size > 0 && a.Size <= 100<<20 && strings.HasPrefix(a.Digest, "sha256:") && len(a.Digest) == 71 {
			return a, nil
		}
	}
	return releaseAsset{}, errors.New("verified release asset unavailable: " + name)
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
	exe, err := os.Executable()
	if err != nil {
		return fail(err)
	}
	kind, err := detectInstall(ctx, exe)
	if err != nil {
		return fail(err)
	}
	u := updater{exe: exe, kind: kind, fetch: download, systemDir: config.DefaultDataDir(), run: func(path string, args ...string) error {
		// A download timeout must never kill a package manager mid-transaction.
		cmd := exec.CommandContext(context.Background(), path, args...)
		cmd.Stdout, cmd.Stderr = c.stdout, c.stderr
		return cmd.Run()
	}}
	if err := u.update(ctx, c, release, len(args) > 0); err != nil {
		return fail(err)
	}
	return 0
}

type installKind string

const (
	portable installKind = "portable"
	setup    installKind = "Windows installer"
	deb      installKind = "DEB"
	rpm      installKind = "RPM"
)

func (k installKind) assetName(goos, arch string) string {
	switch k {
	case setup:
		return "wgshift-setup-windows-" + arch + ".exe"
	case deb, rpm:
		return "wgshift-" + arch + "." + strings.ToLower(string(k))
	}
	name := "wgshift-" + goos + "-" + arch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

type updater struct {
	exe, systemDir string
	kind           installKind
	fetch          func(context.Context, string) (io.ReadCloser, error)
	run            func(string, ...string) error
}

func (u updater) update(ctx context.Context, c commandContext, release releaseInfo, apply bool) error {
	fmt.Fprintln(c.stdout, "Installation:", u.kind)
	a, err := release.asset(u.kind.assetName(runtime.GOOS, runtime.GOARCH))
	if err != nil {
		return err
	}
	if !apply {
		fmt.Fprintln(c.stdout, "Update available. Stop all sessions, then run update --apply.")
		return nil
	}
	if err := u.apply(ctx, c, release.Tag, a); err != nil {
		return err
	}
	fmt.Fprintln(c.stdout, "Updated to", release.Tag)
	if c.opts.onUpdated != nil {
		fmt.Fprintln(c.stdout, "Reopen wgshift to use the new version.")
		c.opts.onUpdated()
	}
	return nil
}

// FR-024: stage next to the executable so replacement stays on one filesystem.
func (u updater) apply(ctx context.Context, c commandContext, tag string, a releaseAsset) error {
	fmt.Fprintln(c.stdout, "Downloading", a.Name)
	stream, err := u.fetch(ctx, "https://github.com/"+releaseRepo+"/releases/download/"+tag+"/"+a.Name)
	if err != nil {
		return err
	}
	defer stream.Close()
	f, err := os.CreateTemp(filepath.Dir(u.exe), ".wgshift-update-*"+filepath.Ext(a.Name))
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	err = verifiedCopy(f, stream, a)
	if err == nil && u.kind == portable {
		err = f.Chmod(0755)
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	fmt.Fprintln(c.stdout, "Verified size and SHA-256.")
	roots := []string{c.baseDir}
	if u.kind != portable && u.systemDir != "" && !sameDirectory(c.baseDir, u.systemDir) {
		roots = append(roots, u.systemDir)
	}
	for _, base := range roots {
		profiles, _, err := config.ListProfiles(base)
		if err != nil {
			return err
		}
		for _, name := range profiles {
			dir := config.ProfileDataDir(base, name)
			lock := state.NewLock(state.LockPath(dir))
			if err := lock.Acquire(); err != nil {
				return errors.New("stop all sessions before updating")
			}
			// DEB and RPM hooks invoke --wgshift-maintenance, which must
			// acquire these locks itself before replacing /usr/bin/wgshift.
			if (u.kind == deb || u.kind == rpm) && sameDirectory(base, u.systemDir) {
				if err := lock.Release(); err != nil {
					return err
				}
			} else {
				defer lock.Release()
			}
			if _, err := os.Stat(state.SessionPath(dir)); !os.IsNotExist(err) {
				return errors.New("clean up pending sessions before updating")
			}
		}
	}
	fmt.Fprintln(c.stdout, "Installing", tag)
	switch u.kind {
	case deb:
		return u.run("/usr/bin/dpkg", "--install", tmp)
	case rpm:
		return u.run("/usr/bin/rpm", "--upgrade", tmp)
	case portable:
		if runtime.GOOS != "windows" {
			return os.Rename(tmp, u.exe)
		}
	case setup:
	default:
		return errors.New("unsupported installation")
	}

	// Windows keeps the running image open. Move it aside so setup can
	// write wgshift.exe, and keep it available until setup has succeeded.
	old := tmp + ".old"
	if err := os.Rename(u.exe, old); err != nil {
		return err
	}
	if u.kind == setup {
		err = u.run(tmp, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/NOCLOSEAPPLICATIONS")
		if err == nil {
			if fi, e := os.Stat(u.exe); e != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
				err = errors.New("installer did not install wgshift.exe")
			}
		}
	} else {
		err = os.Rename(tmp, u.exe)
	}
	if err != nil {
		if restore := os.Rename(old, u.exe); restore != nil {
			return fmt.Errorf("%w; restore %s manually: %v", err, old, restore)
		}
		return err
	}
	if err := os.Remove(old); err != nil && !deferUpdateCleanup(old) {
		fmt.Fprintln(c.stdout, "WARN Remove previous executable after exit:", old)
	}
	return nil
}

func sameDirectory(a, b string) bool {
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}
