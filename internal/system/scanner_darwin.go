//go:build darwin

package system

import (
	"bytes"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"golang.org/x/sys/unix"
)

type darwinScanner struct{}

func newPlatformScanner() Scanner {
	return &darwinScanner{}
}

func (d *darwinScanner) GetOSInfo() (*OSInfo, error) {
	// 1. Hostname
	hostname, _ := os.Hostname()

	// 2. Kernel Version (Using Syscall)
	// "kern.osrelease" gives us the Darwin kernel version (e.g., "23.2.0")
	kernel, _ := unix.Sysctl("kern.osrelease")

	// 3. OS Version (Using Command)
	// While we can get "14.2" from syscalls on new Macs, `sw_vers` is the
	// most reliable way to get the friendly "macOS" name and version across all years.
	platform := getCommandOutput("sw_vers", "-productName")
	version := getCommandOutput("sw_vers", "-productVersion")

	return &OSInfo{
		GoOS:     runtime.GOOS,
		Hostname: hostname,
		Platform: platform, // e.g., "macOS"
		Version:  version,  // e.g., "14.2.1"
		Kernel:   kernel,
	}, nil
}

func (d *darwinScanner) GetHardwareInfo() (*HardwareInfo, error) {
	// 1. CPU Model
	// "machdep.cpu.brand_string" gives the marketing name (e.g. "Apple M1")
	cpuModel, err := unix.Sysctl("machdep.cpu.brand_string")
	if err != nil {
		cpuModel = "Unknown CPU"
	}

	// 2. CPU Cores
	// "machdep.cpu.core_count" gives physical cores
	cores, err := unix.SysctlUint32("machdep.cpu.core_count")
	if err != nil {
		cores = 0
	}

	// 3. Total Memory
	// "hw.memsize" gives total RAM in bytes
	memBytes, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		memBytes = 0
	}

	return &HardwareInfo{
		CPUModel:    cpuModel,
		CPUCores:    int(cores),
		TotalMemory: memBytes,
	}, nil
}

// Helper to run simple commands like "sw_vers"
func getCommandOutput(name string, args ...string) string {
	cmd := exec.Command(name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "Unknown"
	}
	return strings.TrimSpace(out.String())
}
