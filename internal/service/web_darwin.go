//go:build darwin

package service

// discoverWebServers satisfies the compilation requirement but returns nothing.
func discoverWebServers() []WebServer {
	// We return an empty list because we don't support Mac servers.
	return []WebServer{}
}
