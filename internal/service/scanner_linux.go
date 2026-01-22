//go:build linux

package service

import "fmt"

type linuxScanner struct{}

func newPlatformScanner() Scanner {
	return &linuxScanner{}
}

func (l *linuxScanner) ListServices() ([]Service, error) {
	fmt.Println("🐧 Detect: Linux OS. Querying systemd...")

	// TODO: In the real version, use os/exec to run "systemctl list-units"
	// For now, we return dummy data to prove the build tag works.
	return []Service{
		{Name: "ssh", Status: "active", PID: 1022},
		{Name: "docker", Status: "active", PID: 4055},
	}, nil
}
