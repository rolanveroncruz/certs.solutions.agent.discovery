//go:build windows

package service

import "fmt"

type windowsScanner struct{}

func newPlatformScanner() Scanner {
	return &windowsScanner{}
}

func (w *windowsScanner) ListServices() ([]Service, error) {
	fmt.Println("🪟 Detect: Windows OS. Querying SCM...")

	// TODO: In the real version, use "golang.org/x/sys/windows/svc/mgr"
	// For now, we return dummy data to prove the build tag works.
	return []Service{
		{Name: "Spooler", Status: "Running", PID: 1200},
		{Name: "WindowsUpdate", Status: "Stopped", PID: 0},
	}, nil
}
