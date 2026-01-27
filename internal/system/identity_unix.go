//go:build linux || darwin

package system

import "os"

func isAdmin() bool {
	// In Unix, UID 0 is the root user.
	return os.Geteuid() == 0
}
