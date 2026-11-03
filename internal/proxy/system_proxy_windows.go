//go:build windows

package proxy

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

const regKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// SetSystemProxy enables or disables the proxy in Windows Internet Settings.
func SetSystemProxy(proxyAddr string, enable bool) error {
	if enable {
		if proxyAddr == "" {
			proxyAddr = "127.0.0.1:9090"
		}
		// Enable proxy
		cmd1 := exec.Command("reg", "add", regKey, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "1", "/f")
		if out, err := cmd1.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to enable proxy: %w (%s)", err, string(out))
		}

		// Set proxy server
		cmd2 := exec.Command("reg", "add", regKey, "/v", "ProxyServer", "/t", "REG_SZ", "/d", proxyAddr, "/f")
		if out, err := cmd2.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to set proxy server: %w (%s)", err, string(out))
		}
		return nil
	}

	// Disable proxy
	cmd := exec.Command("reg", "add", regKey, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "0", "/f")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to disable proxy: %w (%s)", err, string(out))
	}
	return nil
}

// IsSystemProxyEnabled checks if Windows system proxy is currently turned on.
func IsSystemProxyEnabled() (bool, string, error) {
	cmd := exec.Command("reg", "query", regKey, "/v", "ProxyEnable")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return false, "", err
	}

	enabled := strings.Contains(out.String(), "0x1")

	serverAddr := ""
	cmdServer := exec.Command("reg", "query", regKey, "/v", "ProxyServer")
	var outServer bytes.Buffer
	cmdServer.Stdout = &outServer
	if err := cmdServer.Run(); err == nil {
		lines := strings.Split(outServer.String(), "\n")
		for _, l := range lines {
			if strings.Contains(l, "ProxyServer") {
				fields := strings.Fields(l)
				if len(fields) >= 3 {
					serverAddr = fields[len(fields)-1]
				}
			}
		}
	}

	return enabled, serverAddr, nil
}
