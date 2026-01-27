package system

// IsAdmin checks if the current process has superuser/administrator privileges.
// This function is implemented in identity_unix.go and identity_windows.go
func IsAdmin() bool {
	return isAdmin()
}
