package config

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

type backupUser struct{ sid *windows.SID }

// FR-024: the elevated token's default owner may be BUILTIN\Administrators.
// Use the account SID explicitly for both ownership and access.
func backupOwner() (backupUser, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return backupUser{}, err
	}
	return backupUser{u.User.Sid}, nil
}

func (backupUser) documents() (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_CREATE)
}

func (u backupUser) create(path string) (*os.File, error) {
	sid := u.sid.String()
	sd, err := windows.SecurityDescriptorFromString("O:" + sid + "D:P(A;;FA;;;" + sid + ")(A;;FA;;;SY)")
	if err != nil {
		return nil, err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE|windows.READ_CONTROL, 0, &sa, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(h), path)
	// Refuse filesystems that ignored the private security descriptor.
	actual, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil || actual.String() != sd.String() {
		f.Close()
		os.Remove(path)
		if err != nil {
			return nil, err
		}
		return nil, errf(CodePermissionDenied, "backup destination cannot enforce private access")
	}
	return f, nil
}
