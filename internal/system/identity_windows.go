//go:build windows

package system

import (
	"golang.org/x/sys/windows"
)

func isAdmin() bool {
	var sid *windows.SID

	// 1. Create the SID for the Administrators group
	// We use the "windows" package instead of "syscall"
	err := windows.AllocateAndInitializeSid(
		&windows.SECURITY_NT_AUTHORITY,
		2,
		windows.SECURITY_BUILTIN_DOMAIN_RID,
		windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0,
		&sid)
	if err != nil {
		return false
	}

	// 2. Ensure we free the memory when done
	defer windows.FreeSid(sid)

	// 3. Check if the current process token (Token 0) belongs to that SID
	// The windows package provides a helper method .IsMember() on the token
	isMember, err := windows.Token(0).IsMember(sid)
	if err != nil {
		return false
	}

	return isMember
}
