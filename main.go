package main

import (
	"fmt"
	"log"
	"os"

	"github.com/rolanveroncruz/certs.solutions.agent.discovery/internal/service"
	"github.com/rolanveroncruz/certs.solutions.agent.discovery/internal/system"
)

func main() {
	if !system.IsAdmin() {
		fmt.Println("❌ CRITICAL ERROR: This agent requires superuser/administrator privileges.")
		fmt.Println("   - Linux: Run with 'sudo'")
		fmt.Println("   - Windows: Right-click and 'Run as Administrator'")
		os.Exit(1)
	}
	fmt.Println("Running with elevated privileges.")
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

	// 4. Get WebServer Information
	fmt.Println("--- Attempting WebServer Discovery ---")
	activeServers := service.RunDiscovery()

	if len(activeServers) == 0 {
		fmt.Println("No active supported WebServers Found")
	}
	// 2. Iterate and Remediate
	for _, srv := range activeServers {
		fmt.Printf("Processing %s...\n", srv.Name())

		configPath, _ := srv.GetConfigFile()
		locations, _ := srv.FindCertPaths(configPath)

		for _, loc := range locations {
			// Assume we fetched these bytes from your central server
			newCert := []byte("...new cert data...")
			newKey := []byte("...new key data...")

			// POLYMORPHISM IN ACTION:
			// If this is Linux, it writes a file.
			// If this is Windows IIS, it imports to the store.
			// Main doesn't care.
			err := srv.InstallCertificate(newCert, newKey, loc)

			if err != nil {
				log.Printf("❌ Failed to update %s: %v\n", srv.Name(), err)
			} else {
				fmt.Printf("✅ Successfully updated %s\n", srv.Name())
			}
		}
	}
}
