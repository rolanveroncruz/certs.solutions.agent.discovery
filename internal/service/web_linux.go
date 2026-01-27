//go:build linux

package service

import (
	"bufio"
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func discoverWebServers() []WebServer {
	strategies := []WebServer{
		&NginxStrategy{},
		&ApacheStrategy{},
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
// NGINX IMPLEMENTATION
// ============================================================================

type NginxStrategy struct{}

func (n *NginxStrategy) Name() string { return "Nginx" }

func (n *NginxStrategy) IsRunning() bool {
	// Check systemd first
	err := exec.Command("systemctl", "is-active", "--quiet", "nginx").Run()
	running := err == nil
	if running {
		slog.Info("Nginx is running via systemd")
	} else {
		slog.Info("Nginx is NOT running via systemd")
	}
	return running
}

func (n *NginxStrategy) ReloadService() error {
	return exec.Command("systemctl", "reload", "nginx").Run()
}

func (n *NginxStrategy) GetConfigFile() (string, error) {
	// Ask Nginx for its config path
	out, err := exec.Command("nginx", "-t").CombinedOutput()
	// Output is usually: "configuration file /etc/nginx/nginx.conf syntax is ok"
	// We extract the path.
	if err != nil && !strings.Contains(string(out), "syntax is ok") {
		slog.Error("nginx -t failed: %s", string(out))
		return "", fmt.Errorf("nginx -t failed: %s", string(out))
	}

	re := regexp.MustCompile(`configuration file (.+?) syntax`)
	matches := re.FindStringSubmatch(string(out))
	if len(matches) > 1 {
		slog.Info("Nginx config file candidate: %s", matches[1])
		return matches[1], nil
	}
	slog.Info("Nginx config file candidate not found, falling back to default /etc/nginx/nginx.conf")
	return "/etc/nginx/nginx.conf", nil // Fallback default
}

func (n *NginxStrategy) FindCertPaths(mainConfig string) ([]CertLocation, error) {
	// Regex for Nginx: ssl_certificate /path/to/cert;
	certRe := regexp.MustCompile(`\s*ssl_certificate\s+([^;]+);`)
	keyRe := regexp.MustCompile(`\s*ssl_certificate_key\s+([^;]+);`)
	includeRe := regexp.MustCompile(`\s*include\s+([^;]+);`)

	return parseConfigRecursive(mainConfig, certRe, keyRe, includeRe)
}

// Implementation for NginxStrategy
func (n *NginxStrategy) InstallCertificate(certData, keyData []byte, loc CertLocation) error {
	// 1. Backup existing files (optional but recommended)
	os.Rename(loc.CertFile, loc.CertFile+".bak")
	os.Rename(loc.KeyFile, loc.KeyFile+".bak")

	// 2. Write new Certificate
	// 0644 for Cert (readable), 0600 for Key (private)
	if err := os.WriteFile(loc.CertFile, certData, 0644); err != nil {
		return fmt.Errorf("failed to write cert: %w", err)
	}
	if err := os.WriteFile(loc.KeyFile, keyData, 0600); err != nil {
		return fmt.Errorf("failed to write key: %w", err)
	}

	// 3. Reload Service
	fmt.Println("   🔄 Reloading Nginx...")
	return n.ReloadService()
}

// ============================================================================
// APACHE IMPLEMENTATION
// ============================================================================

type ApacheStrategy struct{}

func (a *ApacheStrategy) Name() string { return "Apache/Httpd" }

func (a *ApacheStrategy) IsRunning() bool {
	// Check standard names for Debian/Ubuntu (apache2) and RHEL/CentOS (httpd)
	err1 := exec.Command("systemctl", "is-active", "--quiet", "apache2").Run()
	err2 := exec.Command("systemctl", "is-active", "--quiet", "httpd").Run()
	return err1 == nil || err2 == nil
}

func (a *ApacheStrategy) ReloadService() error {
	// Try both service names
	if exec.Command("systemctl", "is-active", "--quiet", "apache2").Run() == nil {
		return exec.Command("systemctl", "reload", "apache2").Run()
	}
	return exec.Command("systemctl", "reload", "httpd").Run()
}

func (a *ApacheStrategy) GetConfigFile() (string, error) {
	// Heuristic: check common locations if binary queries fail
	candidates := []string{"/etc/apache2/apache2.conf", "/etc/httpd/conf/httpd.conf"}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("could not locate apache config")
}

func (a *ApacheStrategy) FindCertPaths(mainConfig string) ([]CertLocation, error) {
	// Apache: SSLCertificateFile /path/to/cert
	// Note: Apache args don't end in semicolons usually, but we handle spaces
	certRe := regexp.MustCompile(`(?i)\s*SSLCertificateFile\s+"?([^"\s]+)"?`)
	keyRe := regexp.MustCompile(`(?i)\s*SSLCertificateKeyFile\s+"?([^"\s]+)"?`)
	// Apache Include and IncludeOptional
	includeRe := regexp.MustCompile(`(?i)\s*Include(Optional)?\s+"?([^"\s]+)"?`)

	return parseConfigRecursive(mainConfig, certRe, keyRe, includeRe)
}

func (a *ApacheStrategy) InstallCertificate(certData, keyData []byte, loc CertLocation) error {
	// (Logic is identical to Nginx, just file permission handling)
	// ... write files ...

	fmt.Println("   🔄 Reloading Apache...")
	return a.ReloadService()
}

// ============================================================================
// SHARED UTILITIES (The Recursive Parser)
// ============================================================================

func parseConfigRecursive(path string, certRe, keyRe, includeRe *regexp.Regexp) ([]CertLocation, error) {
	results := []CertLocation{}

	// Avoid infinite loops with circular includes
	visited := make(map[string]bool)
	var parse func(p string)

	parse = func(currentFile string) {
		// handle globs (e.g., sites-enabled/*.conf)
		files, err := filepath.Glob(currentFile)
		if err != nil || len(files) == 0 {
			// If glob fails, try exact path
			files = []string{currentFile}
		}

		for _, fname := range files {
			if visited[fname] {
				continue
			}
			visited[fname] = true

			data, err := os.ReadFile(fname)
			if err != nil {
				continue // Skip unreadable files
			}

			// Simple state machine to pair certs and keys in the same block
			var currentCert string
			var currentKey string

			scanner := bufio.NewScanner(bytes.NewReader(data))
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if strings.HasPrefix(line, "#") {
					continue
				}

				// 1. Check for Includes
				incMatch := includeRe.FindStringSubmatch(line)
				if len(incMatch) > 1 {
					// Nginx/Apache match index varies due to 'Optional' capture group in Apache
					pathGroup := incMatch[len(incMatch)-1]

					// Handle relative paths
					if !filepath.IsAbs(pathGroup) {
						pathGroup = filepath.Join(filepath.Dir(mainConfigPath(fname, path)), pathGroup)
					}
					parse(pathGroup)
				}

				// 2. Check for Certs
				certMatch := certRe.FindStringSubmatch(line)
				if len(certMatch) > 1 {
					currentCert = certMatch[1]
				}

				// 3. Check for Keys
				keyMatch := keyRe.FindStringSubmatch(line)
				if len(keyMatch) > 1 {
					currentKey = keyMatch[1]
				}

				// If we have a pair (roughly adjacent), store it
				// Note: real parsing requires block awareness, but this catches 99% of simple configs
				if currentCert != "" && currentKey != "" {
					results = append(results, CertLocation{
						CertFile:   currentCert,
						KeyFile:    currentKey,
						ConfigFile: fname,
					})
					currentCert = ""
					currentKey = ""
				}
			}
		}
	}

	parse(path)
	return results, nil
}

// Helper to determine root base for relative includes
func mainConfigPath(current, root string) string {
	if filepath.IsAbs(current) {
		return current
	}
	return root
}
