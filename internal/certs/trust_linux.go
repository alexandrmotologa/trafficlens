//go:build linux

package certs

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	debianCertPath = "/usr/local/share/ca-certificates/trafficlens-ca.crt"
	rhelCertPath   = "/etc/pki/ca-trust/source/anchors/trafficlens-ca.crt"
)

// InstallCA installs the CA certificate into the Linux system trust store.
func InstallCA(certPath string) error {
	certData, err := os.ReadFile(certPath)
	if err != nil {
		return fmt.Errorf("failed to read cert file: %w", err)
	}

	// Debian / Ubuntu / Alpine
	if fileExists("/usr/local/share/ca-certificates") {
		if err := os.WriteFile(debianCertPath, certData, 0644); err != nil {
			return fmt.Errorf("failed to write certificate to %s: %w", debianCertPath, err)
		}
		cmd := exec.Command("update-ca-certificates")
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("update-ca-certificates failed: %w (output: %s)", err, out.String())
		}
		return nil
	}

	// RHEL / Fedora / CentOS
	if fileExists("/etc/pki/ca-trust/source/anchors") {
		if err := os.WriteFile(rhelCertPath, certData, 0644); err != nil {
			return fmt.Errorf("failed to write certificate to %s: %w", rhelCertPath, err)
		}
		cmd := exec.Command("update-ca-trust")
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("update-ca-trust failed: %w (output: %s)", err, out.String())
		}
		return nil
	}

	return fmt.Errorf("unsupported Linux distribution: standard ca-certificates directory not found")
}

// UninstallCA removes the CA certificate from the Linux system trust store.
func UninstallCA() error {
	var removed bool
	if fileExists(debianCertPath) {
		_ = os.Remove(debianCertPath)
		_ = exec.Command("update-ca-certificates", "--fresh").Run()
		removed = true
	}
	if fileExists(rhelCertPath) {
		_ = os.Remove(rhelCertPath)
		_ = exec.Command("update-ca-trust").Run()
		removed = true
	}
	if !removed {
		return fmt.Errorf("certificate was not found in standard system locations")
	}
	return nil
}

// IsCATrusted checks whether the certificate file is installed in the system ca-certificates directory.
func IsCATrusted() bool {
	return fileExists(debianCertPath) || fileExists(rhelCertPath)
}
