package config

import "golang.org/x/sys/windows"

// chmod does not restrict Windows read access. Protect the empty temporary
// file before writing any secrets, including on subsequent profile edits.
func protectPrivateFile(path string) error {
	sddl := "D:P(A;;FA;;;SY)(A;;FA;;;BA)"
	if !windows.GetCurrentProcessToken().IsElevated() {
		// Non-elevated callers retain access to their own private test files.
		sddl += "(A;;FA;;;OW)"
	}
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

// MoveFile preserves the private ACL and refuses an existing destination.
func publishBackup(tmp, path string) error {
	from, err := windows.UTF16PtrFromString(tmp)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.MoveFile(from, to)
}
