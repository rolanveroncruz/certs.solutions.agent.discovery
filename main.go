package main

import (
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/rolanveroncruz/certs.solutions.agent.discovery/internal/service"
	"github.com/rolanveroncruz/certs.solutions.agent.discovery/internal/system"
)

func main() {
	// 1. Setup logging
	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Error creating log directory: %v\n ", err)
		os.Exit(1)
	}
	logPath := filepath.Join(logDir, "agent.log")
	rollingLog := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    10, // Rotate after 10 MB
		MaxBackups: 5,
		MaxAge:     30,
		Compress:   true,
	}
	defer func(rollingLog *lumberjack.Logger) {
		err := rollingLog.Close()
		if err != nil {
			fmt.Printf("Error closing log file: %v\n", err)
		}
	}(rollingLog)
	//1b. Create the "MultiWriter"
	// This writer will push every byte to both the logFile and the console.
	multiWriter := io.MultiWriter(os.Stdout, rollingLog)

	// Set the global logger to use the MultiWriter

	//Optional: Add file/line number to logs for easier debugging
	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}
	logger := slog.New(slog.NewTextHandler(multiWriter, opts))
	slog.SetDefault(logger)

	// 2. Check for elevated privileges
	if !system.IsAdmin() {
		slog.Info("❌ CRITICAL ERROR: This agent requires superuser/administrator privileges.")
		slog.Info("   - Linux: Run with 'sudo'")
		slog.Info("   - Windows: Right-click and 'Run as Administrator'")
		os.Exit(1)
	}
	slog.Info("Running with elevated privileges.")
	slog.Info("--- Agent Discovery Tool Started ---")

	// 3. Get the scanner (Magic happens here via build tags)
	scanner := system.NewScanner()

	// 4. Get OS Information
	osInfo, err := scanner.GetOSInfo()
	if err != nil {
		slog.Info("Warning: Could not get OS info: %v", err)
	} else {
		slog.Info("Scanned hardware:", "Platform", osInfo.Platform, "Version", osInfo.Version, "Kernel", osInfo.Kernel)
	}

	// 5.  Get Hardware Information
	hwInfo, err := scanner.GetHardwareInfo()
	if err != nil {
		slog.Info("Warning: Could not get Hardware info", "error", err)
	} else {
		ramGB := float64(hwInfo.TotalMemory) / (1024 * 1024 * 1024)
		slog.Info("", "CPU Model", hwInfo.CPUModel, "CPU Cores", hwInfo.CPUCores)
		slog.Info("", "Memory(GB):", ramGB)
	}

	// 6. Get WebServer Information
	slog.Info("--- Attempting WebServer Discovery ---")
	activeServers := service.RunDiscovery()

	if len(activeServers) == 0 {
		slog.Info("No active supported WebServers Found")
	}
	// 2. Iterate and Remediate
	for _, srv := range activeServers {
		slog.Info("Processing ", "Webserver", srv.Name())

		configPath, _ := srv.GetConfigFile()
		slog.Info("", "Config File(path)", configPath)
		locations, _ := srv.FindCertPaths(configPath)
		if len(locations) == 0 {
			slog.Info("No certificates found in config file.")
			continue
		} else {
			for _, loc := range locations {
				slog.Info("Candidate certificate found", "location", loc.ConfigFile)
			}
		}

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
