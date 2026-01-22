//go:build linux

package system

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
)

type linuxScanner struct{}

func newPlatformScanner() Scanner {
	return &linuxScanner{}
}

func (l *linuxScanner) GetOSInfo() (*OSInfo, error) {
	// 1. Hostname
	hostname, _ := os.Hostname()

	// 2. Kernel Version
	// Reading /proc/sys/kernel/osrelease is faster/safer than running "uname -r"
	kernelBytes, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	kernel := strings.TrimSpace(string(kernelBytes))

	// 3. Distro Information (from /etc/os-release)
	platform := "Linux"
	version := "Unknown"

	// Parse /etc/os-release which looks like:
	// NAME="Ubuntu"
	// VERSION="22.04.3 LTS (Jammy Jellyfish)"
	// PRETTY_NAME="Ubuntu 22.04.3 LTS"
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				// Clean up quotes: PRETTY_NAME="Ubuntu..." -> Ubuntu...
				val := strings.TrimPrefix(line, "PRETTY_NAME=")
				platform = strings.Trim(val, `"`)
			} else if strings.HasPrefix(line, "VERSION_ID=") {
				val := strings.TrimPrefix(line, "VERSION_ID=")
				version = strings.Trim(val, `"`)
			}
		}
	}

	return &OSInfo{
		GoOS:     runtime.GOOS,
		Hostname: hostname,
		Platform: platform,
		Version:  version,
		Kernel:   kernel,
	}, nil
}

func (l *linuxScanner) GetHardwareInfo() (*HardwareInfo, error) {
	cpuModel := "Unknown"
	coreCount := 0
	var totalMem uint64

	// 1. Parse CPU Info
	if file, err := os.Open("/proc/cpuinfo"); err == nil {
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			// Look for "model name" (Intel/AMD) or "Model" (ARM/Raspberry Pi)
			if strings.Contains(line, "model name") || strings.HasPrefix(line, "Model") {
				if parts := strings.Split(line, ":"); len(parts) > 1 {
					// Only set the model name once (from the first core)
					if cpuModel == "Unknown" {
						cpuModel = strings.TrimSpace(parts[1])
					}
					// Increment core count for every "model name" line found
					coreCount++
				}
			}
		}
		file.Close()
	}

	// Fallback if cpuinfo parsing failed (e.g. inside some containers)
	if coreCount == 0 {
		coreCount = runtime.NumCPU()
	}

	// 2. Parse Memory Info
	// /proc/meminfo looks like: "MemTotal:       16303284 kB"
	if file, err := os.Open("/proc/meminfo"); err == nil {
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "MemTotal:") {
				parts := strings.Fields(line) // Splits by any whitespace
				if len(parts) >= 2 {
					kb, _ := strconv.ParseUint(parts[1], 10, 64)
					totalMem = kb * 1024 // Convert kB to Bytes
				}
				break // We found what we needed
			}
		}
		file.Close()
	}

	return &HardwareInfo{
		CPUModel:    cpuModel,
		CPUCores:    coreCount,
		TotalMemory: totalMem,
	}, nil
}
