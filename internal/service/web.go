package service

// CertLocation holds where the cert and key are currently located
type CertLocation struct {
	CertFile   string
	KeyFile    string
	ConfigFile string // Which config file defined this
}

// WebServer defines the contract for any server we want to manage
type WebServer interface {
	Name() string
	IsRunning() bool
	GetConfigFile() (string, error)
	FindCertPaths(configPath string) ([]CertLocation, error)
	ReloadService() error

	// InstallCertificate
	//NEW: The Remediation Method
	// This function takes the raw certificate and key data (bytes),
	// installs them effectively, and reloads the service.
	InstallCertificate(certData, keyData []byte, location CertLocation) error
}

func RunDiscovery() []WebServer {
	return discoverWebServers()
}
