//go:build windows

package certs

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// InstallCA installs the CA certificate into the Windows Root Certificate Store.
func InstallCA(certPath string) error {
	cmd := exec.Command("certutil.exe", "-addstore", "-f", "ROOT", certPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("certutil -addstore failed: %w (output: %s)", err, out.String())
	}
	return nil
}

// UninstallCA removes the CA certificate from the Windows Root Certificate Store.
func UninstallCA() error {
	cmd := exec.Command("certutil.exe", "-delstore", "ROOT", RootCAName)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("certutil -delstore failed: %w (output: %s)", err, out.String())
	}
	return nil
}

// IsCATrusted checks whether the Root CA is currently present in the Windows Root store.
func IsCATrusted() bool {
	cmd := exec.Command("certutil.exe", "-verifystore", "ROOT", RootCAName)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		return false
	}
	// Verify output does not report missing certificate
	return strings.Contains(out.String(), RootCAName)
}
