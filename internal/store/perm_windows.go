//go:build windows

package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

func currentUserSID() (*windows.SID, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return u.User.Sid, nil
}

// ownedByCurrentUser accepts the user's SID or the Administrators group
// when the process runs as an elevated member of that group.
func ownedByCurrentUser(owner, user *windows.SID) (bool, error) {
	if owner.Equals(user) {
		return true, nil
	}
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return false, err
	}
	if !owner.Equals(admins) {
		return false, nil
	}
	return windows.Token(0).IsMember(admins)
}

// checkOwnerOnly refuses a path that is not owned by the current user or
// whose DACL grants access to anyone else.
func checkOwnerOnly(path string, _ fs.FileInfo) error {
	sid, err := currentUserSID()
	if err != nil {
		return fmt.Errorf("%s: cannot determine the current user: %w", path, err)
	}
	var sd *windows.SECURITY_DESCRIPTOR
	err = retrySharing(func() (err error) {
		sd, err = windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
			windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
		return err
	})
	if err != nil {
		return fmt.Errorf("%s: cannot read the security descriptor: %w", path, err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return fmt.Errorf("%s has no owner", path)
	}
	if ok, err := ownedByCurrentUser(owner, sid); err != nil {
		return fmt.Errorf("%s: cannot check the owner: %w", path, err)
	} else if !ok {
		return fmt.Errorf("%s is owned by %s, not the current user (%s)", path, owner.String(), sid.String())
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return fmt.Errorf("%s has no access control list (everyone has access)", path)
	}
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return fmt.Errorf("%s: cannot read the access control list: %w", path, err)
		}
		switch ace.Header.AceType {
		case windows.ACCESS_DENIED_ACE_TYPE:
			continue
		case windows.ACCESS_ALLOWED_ACE_TYPE:
		default:
			// Callback and object ACEs can grant access too; only plain
			// entries are understood.
			return fmt.Errorf("%s has an access control entry of type %d; it must be accessible to the current user only", path, ace.Header.AceType)
		}
		aceSID := (*windows.SID)(unsafe.Pointer(&ace.SidStart)) //nolint:gosec // documented ACE layout: the SID follows the header
		if !aceSID.Equals(sid) {
			return fmt.Errorf("%s grants access to another account (%s); it must be accessible to the current user only", path, aceSID.String())
		}
	}
	return nil
}

// mkdirPrivate creates dir with its owner-only access list already in place,
// so another process never finds it open to others. Missing parents are
// created with inherited access; an existing dir is left as it is.
func mkdirPrivate(dir string) error {
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	sid, err := currentUserSID()
	if err != nil {
		return err
	}
	user := sid.String()
	sd, err := windows.SecurityDescriptorFromString("O:" + user + "D:P(A;OICI;GA;;;" + user + ")")
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	sa := &windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(*sa))
	if err := windows.CreateDirectory(name, sa); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return &fs.PathError{Op: "mkdir", Path: dir, Err: err}
	}
	return nil
}

// restrictToOwner replaces the DACL of the file at path with a protected one
// that grants access to the current user only, and makes the current user its
// owner.
func restrictToOwner(path string) error {
	sid, err := currentUserSID()
	if err != nil {
		return err
	}
	acl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{{
		AccessPermissions: windows.GENERIC_ALL,
		AccessMode:        windows.GRANT_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee: windows.TRUSTEE{
			TrusteeForm:  windows.TRUSTEE_IS_SID,
			TrusteeType:  windows.TRUSTEE_IS_USER,
			TrusteeValue: windows.TrusteeValueFromSID(sid),
		},
	}}, nil)
	if err != nil {
		return err
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil); err != nil {
		return err
	}
	// Set the owner to the user's SID.
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION, sid, nil, nil, nil)
}

// syncDir is a no-op on Windows; rename is already durable enough there.
func syncDir(string) error { return nil }
