package main

import (
	"fmt"
	"log"

	_ "github.com/rolanveroncruz/certs.solutions.agent.discovery/internal/service"
	"github.com/rolanveroncruz/certs.solutions.agent.discovery/internal/system"
)

func main() {
	fmt.Println("--- Agent Discovery Tool Started ---")

	// 1. Get the scanner (Magic happens here via build tags)
	scanner := system.NewScanner()

	// 2. Get OS Information
	osInfo, err := scanner.GetOSInfo()
	if err != nil {
		log.Printf("Warning: Could not get OS info: %v", err)
	} else {
		fmt.Printf("System: %s %s (Kernel %s)\n", osInfo.Platform, osInfo.Version, osInfo.Kernel)
	}

	// 3.  Get Hardware Information
	hwInfo, err := scanner.GetHardwareInfo()
	if err != nil {
		log.Printf("Warning: Could not get Hardware info: %v", err)
	} else {
		ramGB := float64(hwInfo.TotalMemory) / (1024 * 1024 * 1024)
		fmt.Printf("CPU:    %s(%d Cores)\n", hwInfo.CPUModel, hwInfo.CPUCores)
		fmt.Printf("Memory: %.2f GB\n", ramGB)
	}
}
