package config

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"wgshift/internal/state"
)

func TestBackupOwner_FR024(t *testing.T) {
	path, err := Backup(t.TempDir(), "work", Config{}, state.PoolState{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(path), "wgshift-work-") {
		t.Fatal(path)
	}
	token, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	owner, _, err := sd.Owner()
	if err != nil || !owner.Equals(token.User.Sid) {
		t.Fatalf("wrong backup owner: %s, %v", sd.String(), err)
	}
	dacl := sd.String()
	if !strings.Contains(dacl, "D:P") || strings.Count(dacl, "(A;") != 2 || !strings.Contains(dacl, "(A;;FA;;;SY)") || !strings.Contains(dacl, "(A;;FA;;;"+token.User.Sid.String()+")") {
		t.Fatalf("unexpected backup permissions: %s", dacl)
	}
}
