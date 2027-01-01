package cli

import (
	"errors"
	"testing"
)

func TestLinuxInstall_FR024(t *testing.T) {
	for _, tc := range []struct {
		exe, dpkg, rpmOwner string
		want                installKind
	}{
		{"/usr/local/bin/wgshift", "", "", portable},
		{"/usr/bin/wgshift", "wgshift: /usr/bin/wgshift", "", deb},
		{"/usr/bin/wgshift", "wgshift:arm64: /usr/bin/wgshift", "", deb},
		{"/usr/bin/wgshift", "", "wgshift", rpm},
		{"/usr/bin/wgshift", "", "", ""},
		{"/usr/bin/wgshift", "other: /usr/bin/wgshift", "", ""},
		{"/usr/bin/wgshift", "wgshift: /usr/bin/wgshift", "wgshift", ""},
	} {
		kind, err := linuxInstall(tc.exe, func(path string, args ...string) ([]byte, error) {
			if tc.want == portable || args[len(args)-1] != tc.exe {
				t.Fatal(path, args)
			}
			s := map[string]string{"/usr/bin/dpkg-query": tc.dpkg, "/usr/bin/rpm": tc.rpmOwner}[path]
			if s == "" {
				return nil, errors.New("not owned")
			}
			return []byte(s + "\n"), nil
		})
		if kind != tc.want || (err != nil) != (tc.want == "") {
			t.Error(tc, kind, err)
		}
	}
}
