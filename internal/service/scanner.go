package service

// Scanner defines the behavior we expect from a discovery agent
type Scanner interface {
	ListServices() ([]Service, error)
}

// NewScanner returns the correct Scanner implementation for the current OS.
// The implementation of 'newPlatformScanner' will be decided by build tags.
func NewScanner() Scanner {
	return newPlatformScanner()
}
