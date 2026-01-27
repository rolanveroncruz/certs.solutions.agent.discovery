//go:build windows

package system

import (
	"syscall"
	"unsafe"
)

func isAdmin() bool {
	var sid *syscall.SID

	// Although this looks complex, it is the standard "Microsoft Way" to check for admin:
	// We verify if the current process token contains the "Administrators" group SID.
	err := syscall.AllocateAndInitializeSid(
		&syscall.SECURITY_NT_AUTHORITY,
		2,
		syscall.SECURITY_BUILTIN_DOMAIN_RID,
		syscall.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0,
		&sid)
	if err != nil {
		return false
	}
	defer syscall.FreeSid(sid)

	// Connect to the Windows API (advapi32.dll)
	modAdvapi32 := syscall.NewLazyDLL("advapi32.dll")
	procCheckTokenMembership := modAdvapi32.NewProc("CheckTokenMembership")

	// Call CheckTokenMembership(NULL, sid, &isMember)
	// token=0 means "use the current process token"
	var isMember int32
	ret, _, _ := procCheckTokenMembership.Call(
		0,
		uintptr(unsafe.Pointer(sid)),
		uintptr(unsafe.Pointer(&isMember)),
	)

	// ret is non-zero on success, and isMember will be 1 if we are admin
	return ret != 0 && isMember != 0
}
