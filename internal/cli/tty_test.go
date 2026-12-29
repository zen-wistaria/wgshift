package cli

import (
	"os"
	"testing"
)

// FR-014 / FR-015: regular files and the null device are not terminals on any
// platform (Windows NUL used to match console handles via os.SameFile).
func TestIsTTYFile_RegularAndNullNotTTY_FR014(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "tty")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	defer f.Close()
	if isTTYFile(f) {
		t.Error("regular file reported as TTY")
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}
	defer null.Close()
	if isTTYFile(null) {
		t.Errorf("%s reported as TTY", os.DevNull)
	}
}
