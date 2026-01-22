//go:build darwin

package service

import "fmt"

type darwinScanner struct{}

func newPlatformScanner() Scanner {
	return &darwinScanner{}
}

func (d *darwinScanner) ListServices() ([]Service, error) {
	fmt.Println("🍎 Detect: macOS (Darwin). Querying launchd...")

	// Dummy data for Mac
	return []Service{
		{Name: "Spotlight", Status: "Running", PID: 450},
		{Name: "Finder", Status: "Running", PID: 512},
	}, nil
}
