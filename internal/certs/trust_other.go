//go:build !windows && !darwin && !linux

package certs

import "errors"

// InstallCA returns an unsupported error on other operating systems.
func InstallCA(certPath string) error {
	return errors.New("automatic CA installation is not supported on this operating system")
}

// UninstallCA returns an unsupported error on other operating systems.
func UninstallCA() error {
	return errors.New("automatic CA uninstallation is not supported on this operating system")
}

// IsCATrusted returns false on unsupported operating systems.
func IsCATrusted() bool {
	return false
}
