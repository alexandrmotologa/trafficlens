//go:build !windows && !darwin

package proxy

import "errors"

// SetSystemProxy returns an unsupported error on Linux/other OS where manual env or GNOME settings are used.
func SetSystemProxy(proxyAddr string, enable bool) error {
	return errors.New("automatic system proxy configuration is not supported on this OS; set HTTP_PROXY environment variables")
}

// IsSystemProxyEnabled returns false on unsupported operating systems.
func IsSystemProxyEnabled() (bool, string, error) {
	return false, "", nil
}
