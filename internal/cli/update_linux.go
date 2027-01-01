package cli

import (
	"context"
	"errors"
	"os/exec"
	"strings"
)

// FR-024: query ownership of the path installed by packaging/linux/nfpm.yaml.
// Both package managers may exist on the same host.
func detectInstall(ctx context.Context, exe string) (installKind, error) {
	return linuxInstall(exe, func(path string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, path, args...).Output()
	})
}

func linuxInstall(exe string, query func(string, ...string) ([]byte, error)) (installKind, error) {
	if exe != "/usr/bin/wgshift" {
		return portable, nil
	}
	d, de := query("/usr/bin/dpkg-query", "--search", exe)
	r, re := query("/usr/bin/rpm", "-qf", "--queryformat", "%{NAME}", exe)
	owner, path, ok := strings.Cut(strings.TrimSpace(string(d)), ": ")
	pkg, _, _ := strings.Cut(owner, ":")
	if de == nil && re != nil && ok && path == exe && pkg == "wgshift" {
		return deb, nil
	}
	if re == nil && de != nil && strings.TrimSpace(string(r)) == "wgshift" {
		return rpm, nil
	}
	return "", errors.New("cannot confirm package ownership of /usr/bin/wgshift; update it manually")
}

// Only Windows needs to defer deletion of a running image.
func deferUpdateCleanup(string) bool { return false }
