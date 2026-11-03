//go:build darwin

package certs

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// InstallCA installs the CA certificate into the macOS System Keychain.
func InstallCA(certPath string) error {
	cmd := exec.Command("security", "add-trusted-cert", "-d", "-r", "trustRoot", "-k", "/Library/Keychains/System.keychain", certPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("security add-trusted-cert failed: %w (output: %s)", err, out.String())
	}
	return nil
}

// UninstallCA removes the CA certificate from the macOS System Keychain.
func UninstallCA() error {
	cmd := exec.Command("security", "delete-certificate", "-c", RootCAName, "/Library/Keychains/System.keychain")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("security delete-certificate failed: %w (output: %s)", err, out.String())
	}
	return nil
}

// IsCATrusted checks whether the Root CA is present in the macOS Keychain.
func IsCATrusted() bool {
	cmd := exec.Command("security", "find-certificate", "-c", RootCAName, "/Library/Keychains/System.keychain")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		return false
	}
	return strings.Contains(out.String(), RootCAName)
}
