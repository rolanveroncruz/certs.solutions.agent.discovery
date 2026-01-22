//go:build windows

package system

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// 1. Define the C struct manually
// This matches the Windows API "MEMORYSTATUSEX" structure
type MEMORYSTATUSEX struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// 2. Load the Kernel32 DLL and the function we need
var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

type windowsScanner struct{}

func newPlatformScanner() Scanner {
	return &windowsScanner{}
}

func (w *windowsScanner) GetOSInfo() (*OSInfo, error) {
	// 1. Hostname
	hostname, _ := os.Hostname()

	// 2. Open the Registry Key for Windows Info
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return nil, fmt.Errorf("registry error: %v", err)
	}
	defer k.Close()

	// 3. Read Values
	productName, _, _ := k.GetStringValue("ProductName")       // e.g. "Windows 10 Pro"
	displayVersion, _, _ := k.GetStringValue("DisplayVersion") // e.g. "22H2"
	currentBuild, _, _ := k.GetStringValue("CurrentBuild")     // e.g. "19045"

	// Create a friendly version string
	fullVersion := fmt.Sprintf("%s (Build %s)", displayVersion, currentBuild)

	return &OSInfo{
		GoOS:     runtime.GOOS,
		Hostname: hostname,
		Platform: productName,
		Version:  fullVersion,
		Kernel:   "Windows NT", // Windows uses the NT kernel
	}, nil
}

func (w *windowsScanner) GetHardwareInfo() (*HardwareInfo, error) {
	// 1. CPU Model (From Registry)
	cpuModel := "Unknown CPU"
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err == nil {
		val, _, err := k.GetStringValue("ProcessorNameString")
		if err == nil {
			cpuModel = val
		}
		k.Close()
	}

	// 2. CPU Cores (Runtime is easiest here)
	cores := runtime.NumCPU()

	// 3. Memory (Win32 API Call)
	// We need to call GlobalMemoryStatusEx from kernel32.dll
	var memStatus MEMORYSTATUSEX
	memStatus.Length = uint32(unsafe.Sizeof(memStatus)) // Windows requires us to set the size

	r1, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&memStatus)))
	if r1 == 0 {
		return nil, fmt.Errorf("memory api error: %v", err)
	}

	return &HardwareInfo{
		CPUModel:    cpuModel,
		CPUCores:    cores,
		TotalMemory: memStatus.TotalPhys,
	}, nil
}
