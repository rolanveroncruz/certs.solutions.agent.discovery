package system

// OSInfo holds the "Identity" data
type OSInfo struct {
	GoOS     string // "linux", "windows", "darwin" (from runtime.GOOS)
	Hostname string // e.g., "prod-server-01"
	Platform string // e.g., "Ubuntu", "Windows Server 2019", "macOS"
	Version  string // e.g., "22.04", "10.0.19045", "14.2"
	Kernel   string // e.g., "5.15.0-91-generic"
}

// HardwareInfo holds the "Resources" data
type HardwareInfo struct {
	CPUModel    string // e.g., "AMD Ryzen 9 5950X"
	CPUCores    int    // e.g., 16
	TotalMemory uint64 // Bytes, e.g., 34359738368
}

// Scanner defines the behavior we expect from a discovery agent
type Scanner interface {
	GetOSInfo() (*OSInfo, error)
	GetHardwareInfo() (*HardwareInfo, error)
}

// NewScanner returns the correct Scanner implementation for the current OS.
// The implementation of 'newPlatformScanner' will be decided by build tags.
func NewScanner() Scanner {
	return newPlatformScanner()
}
