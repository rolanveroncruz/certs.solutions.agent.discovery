package service

import "fmt"

// Service represents a generic system service
type Service struct {
	Name   string
	Status string // e.g., "Running", "Stopped"
	PID    int    // Process ID (if applicable)
}

// String makes it easy to print
func (s Service) String() string {
	return fmt.Sprintf("[%s] %s (PID: %d)", s.Status, s.Name, s.PID)
}
