package acl

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

// restrictedSDDL: owner Administrators; a protected DACL (P) that doesn't
// inherit from %ProgramData%, granting full control (FA) to SYSTEM (SY)
// and Administrators (BA), inherited by child files and folders (OICI).
const restrictedSDDL = "O:BAD:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"

// RestrictDir creates path if needed and applies restrictedSDDL to it.
// SetNamedSecurityInfo propagates the new inheritable ACEs to existing
// children, so a directory created by an older version with the default
// inherited ACL is fixed in place. Setting the owner matters too: a
// directory pre-created by a non-admin user would otherwise stay owned by
// them, and an owner can always rewrite the DACL.
func RestrictDir(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create %q: %w", path, err)
	}
	sd, err := windows.SecurityDescriptorFromString(restrictedSDDL)
	if err != nil {
		return fmt.Errorf("parse security descriptor: %w", err)
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return fmt.Errorf("read owner: %w", err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return fmt.Errorf("read DACL: %w", err)
	}
	err = windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		owner, nil, dacl, nil)
	if err != nil {
		return fmt.Errorf("set ACL on %q: %w", path, err)
	}
	return nil
}
