package runner

import (
	"os"
	"testing"
)

// FR-020: SCM launches the same executable, including in integration tests.
func TestMain(m *testing.M) {
	if RunTunnelService(os.Args[1:]) {
		return
	}
	os.Exit(m.Run())
}

func TestServiceOwnership_FR020(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	path := "C:\\Private Folder\\tunnel\\ws.conf"
	if !ownsService([]string{exe, serviceArg, path}, path) {
		t.Fatal("own service rejected")
	}
	for _, args := range [][]string{{exe, serviceArg, "other.conf"}, {exe, "other", path}, {"other.exe", serviceArg, path}, {exe}} {
		if ownsService(args, path) {
			t.Fatal("unrelated service accepted")
		}
	}
}
