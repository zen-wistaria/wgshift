package config

import (
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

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
	if !hasPrivateBackupACL(sd, token.User.Sid) {
		t.Fatalf("unexpected backup permissions: %s", sd.String())
	}
}

// FR-024: GitHub's Windows runner can render the account SID as LA.
func TestBackupOwnerAlias_FR024(t *testing.T) {
	for _, tc := range []struct {
		sddl string
		want bool
	}{
		{"O:LAD:P(A;;FA;;;LA)(A;;FA;;;SY)", true},
		{"O:LAD:P(A;;FA;;;LA)(A;;FA;;;LA)", false},
		{"O:LAD:P(A;;FA;;;BA)(A;;FA;;;SY)", false},
		{"O:LAD:P(A;;FA;;;LA)(A;;FA;;;SY)(A;;FR;;;WD)", false},
		{"O:LAD:P(A;;FR;;;LA)(A;;FA;;;SY)", false},
		{"O:LAD:(A;;FA;;;LA)(A;;FA;;;SY)", false},
	} {
		sd, err := windows.SecurityDescriptorFromString(tc.sddl)
		if err != nil {
			t.Fatal(err)
		}
		owner, _, err := sd.Owner()
		if err != nil {
			t.Fatal(err)
		}
		if got := hasPrivateBackupACL(sd, owner); got != tc.want {
			t.Errorf("private ACL for %s = %v, want %v", tc.sddl, got, tc.want)
		}
	}
}

func hasPrivateBackupACL(sd *windows.SECURITY_DESCRIPTOR, user *windows.SID) bool {
	control, _, err := sd.Control()
	if err != nil || control&windows.SE_DACL_PROTECTED == 0 {
		return false
	}
	acl, _, err := sd.DACL()
	if err != nil || acl == nil || acl.AceCount != 2 {
		return false
	}

	const fileAllAccess = windows.STANDARD_RIGHTS_REQUIRED | windows.SYNCHRONIZE | 0x1ff
	var account, system bool
	for i := range uint32(acl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, i, &ace); err != nil || ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE ||
			ace.Header.AceFlags != 0 || ace.Mask != fileAllAccess {
			return false
		}
		// SidStart is the first word of the variable-length SID in the ACE.
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		switch {
		case !account && sid.Equals(user):
			account = true
		case !system && sid.IsWellKnown(windows.WinLocalSystemSid):
			system = true
		default:
			return false
		}
	}
	return account && system
}
