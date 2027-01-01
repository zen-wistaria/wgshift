package cli

import (
	"path/filepath"
	"testing"
)

func TestWindowsInstall_FR024(t *testing.T) {
	root := t.TempDir()
	for path, want := range map[string]installKind{
		"wgshift/WGSHIFT.exe":                 setup,
		"WGSHIFT/wgshift.exe":                 setup,
		"Downloads/wgshift.exe":               portable,
		"Downloads/wgshift-windows-amd64.exe": portable,
	} {
		if kind := windowsInstall(filepath.Join(root, path), root); kind != want {
			t.Error(path, kind)
		}
	}
}
