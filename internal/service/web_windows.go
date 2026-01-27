//go:build windows

package service

import (
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// discoverWebServers is the Windows-specific entry point
func discoverWebServers() []WebServer {
	strategies := []WebServer{
		&IISStrategy{},
		&NginxWindowsStrategy{}, // Handles manually installed Nginx (e.g., C:\nginx)
	}

	var found []WebServer
	for _, server := range strategies {
		if server.IsRunning() {
			found = append(found, server)
		}
	}
	return found
}

// ============================================================================
// IIS STRATEGY (Native Windows Server)
// ============================================================================

type IISStrategy struct{}

func (i *IISStrategy) Name() string { return "Microsoft IIS" }

func (i *IISStrategy) IsRunning() bool {
	// Check if World Wide Web Publishing Service (W3SVC) is running
	cmd := exec.Command("sc", "query", "W3SVC")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "RUNNING")
}

func (i *IISStrategy) ReloadService() error {
	// IIS reset is heavy; recycling the AppPool is better, but 'iisreset /restart'
	// is the standard "reload everything" command for simplicity.
	return exec.Command("iisreset").Run()
}

func (i *IISStrategy) GetConfigFile() (string, error) {
	// IIS Main Config is always here
	path := os.ExpandEnv(`%systemroot%\System32\inetsrv\config\applicationHost.config`)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	return "", fmt.Errorf("applicationHost.config not found")
}

// IIS XML Structures for parsing appcmd output
type AppCmdResult struct {
	Sites []IISSite `xml:"SITE"`
}
type IISSite struct {
	Name     string       `xml:"name,attr"`
	Bindings []IISBinding `xml:"bindings>binding"`
}
type IISBinding struct {
	Protocol string `xml:"protocol,attr"`
	CertHash string `xml:"certificateHash,attr"` // The "Thumbprint"
	Store    string `xml:"certificateStoreName,attr"`
}

func (i *IISStrategy) FindCertPaths(configPath string) ([]CertLocation, error) {
	// We use appcmd to get the effective configuration in XML
	appCmdPath := os.ExpandEnv(`%systemroot%\system32\inetsrv\appcmd.exe`)

	cmd := exec.Command(appCmdPath, "list", "sites", "/xml")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to run appcmd: %v", err)
	}

	var result AppCmdResult
	if err := xml.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse IIS XML: %v", err)
	}

	var certs []CertLocation
	for _, site := range result.Sites {
		for _, binding := range site.Bindings {
			// We only care about bindings that have a certificate hash
			if binding.Protocol == "https" && binding.CertHash != "" {
				certs = append(certs, CertLocation{
					// ADAPTING TO INTERFACE:
					// CertFile -> Thumbprint
					// KeyFile  -> Store Name
					CertFile:   binding.CertHash,
					KeyFile:    binding.Store,
					ConfigFile: fmt.Sprintf("IIS Site: %s", site.Name),
				})
			}
		}
	}
	return certs, nil
}

func (i *IISStrategy) InstallCertificate(certData, keyData []byte, loc CertLocation) error {
	fmt.Println("   ⚠️ IIS Remediation Triggered")

	// COMPLEXITY ALERT:
	// 1. Combine certData + keyData into a PFX (PKCS#12) format.
	// 2. Import PFX into Windows Cert Store ("My") using syscalls or Powershell.
	// 3. Get the new Thumbprint (Hash) of the imported cert.
	// 4. Use `netsh` or `appcmd` to bind the new Thumbprint to the site.

	// For now, we stub this out or use a helper:
	return fmt.Errorf("IIS certificate installation requires PFX import logic (Not yet implemented)")
}

// ============================================================================
// NGINX WINDOWS STRATEGY (Manual Install)
// ============================================================================

type NginxWindowsStrategy struct {
	installPath string
}

func (n *NginxWindowsStrategy) Name() string { return "Nginx (Windows)" }

func (n *NginxWindowsStrategy) IsRunning() bool {
	// 1. Check process list
	cmd := exec.Command("tasklist", "/FI", "IMAGENAME eq nginx.exe")
	out, _ := cmd.CombinedOutput()
	if !strings.Contains(string(out), "nginx.exe") {
		return false
	}

	// 2. Try to find where it is installed.
	// Common locations: C:\nginx, C:\Program Files\nginx
	candidates := []string{`C:\nginx`, `C:\Program Files\nginx`, `C:\Tools\nginx`}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "nginx.exe")); err == nil {
			n.installPath = c
			return true
		}
	}
	return false // Running, but we can't find the folder
}

func (n *NginxWindowsStrategy) ReloadService() error {
	if n.installPath == "" {
		return fmt.Errorf("nginx path unknown")
	}
	// Nginx on Windows is controlled via the binary
	exe := filepath.Join(n.installPath, "nginx.exe")
	return exec.Command(exe, "-s", "reload").Run()
}

func (n *NginxWindowsStrategy) GetConfigFile() (string, error) {
	if n.installPath == "" {
		return "", fmt.Errorf("nginx path unknown")
	}
	return filepath.Join(n.installPath, "conf", "nginx.conf"), nil
}

func (n *NginxWindowsStrategy) FindCertPaths(mainConfig string) ([]CertLocation, error) {
	// Re-use the regex logic, but we need a Windows-compatible file reader
	// because Windows paths use backslashes.

	// Regex needs to handle Windows paths (e.g. C:\...)
	// Note: Nginx config on Windows often still uses forward slashes, but might use backslashes.
	certRe := regexp.MustCompile(`(?i)\s*ssl_certificate\s+([^;]+);`)
	keyRe := regexp.MustCompile(`(?i)\s*ssl_certificate_key\s+([^;]+);`)
	includeRe := regexp.MustCompile(`(?i)\s*include\s+([^;]+);`)

	return parseConfigRecursiveWindows(mainConfig, certRe, keyRe, includeRe, n.installPath)
}

func (n *NginxWindowsStrategy) InstallCertificate(certData, keyData []byte, loc CertLocation) error {
	// Nginx on Windows still uses files, just like Linux!
	// We just need to handle Windows file paths.

	if err := os.WriteFile(loc.CertFile, certData, 0644); err != nil {
		return err
	}
	if err := os.WriteFile(loc.KeyFile, keyData, 0600); err != nil {
		return err
	}
	return n.ReloadService()
}

// Recursive parser adapted for Windows path joining
func parseConfigRecursiveWindows(path string, certRe, keyRe, includeRe *regexp.Regexp, rootDir string) ([]CertLocation, error) {
	results := []CertLocation{}
	visited := make(map[string]bool)
	var parse func(p string)

	parse = func(currentFile string) {
		// Clean the path to OS standard
		currentFile = filepath.Clean(currentFile)

		files, err := filepath.Glob(currentFile)
		if err != nil || len(files) == 0 {
			files = []string{currentFile}
		}

		for _, fname := range files {
			if visited[fname] {
				continue
			}
			visited[fname] = true

			data, err := os.ReadFile(fname)
			if err != nil {
				continue
			}

			var currentCert, currentKey string
			// Scan lines
			lines := strings.Split(string(data), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "#") {
					continue
				}

				// Includes
				if match := includeRe.FindStringSubmatch(line); len(match) > 1 {
					incPath := match[1]
					// Handle Nginx relative paths (relative to install dir usually)
					if !filepath.IsAbs(incPath) {
						incPath = filepath.Join(rootDir, "conf", incPath)
					}
					parse(incPath)
				}

				// Certs
				if match := certRe.FindStringSubmatch(line); len(match) > 1 {
					currentCert = match[1]
				}
				// Keys
				if match := keyRe.FindStringSubmatch(line); len(match) > 1 {
					currentKey = match[1]
				}

				if currentCert != "" && currentKey != "" {
					// Clean up paths if they are relative
					if !filepath.IsAbs(currentCert) {
						currentCert = filepath.Join(rootDir, "conf", currentCert)
					}
					if !filepath.IsAbs(currentKey) {
						currentKey = filepath.Join(rootDir, "conf", currentKey)
					}

					results = append(results, CertLocation{
						CertFile: currentCert, KeyFile: currentKey, ConfigFile: fname,
					})
					currentCert, currentKey = "", ""
				}
			}
		}
	}
	parse(path)
	return results, nil
}
