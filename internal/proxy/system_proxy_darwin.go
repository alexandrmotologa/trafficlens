//go:build darwin

package proxy

import (
	"bytes"
	"fmt"
	"net"
	"os/exec"
	"strings"
)

// SetSystemProxy enables or disables the proxy in macOS network setup.
func SetSystemProxy(proxyAddr string, enable bool) error {
	networkService := getActiveNetworkService()

	if enable {
		host, port, err := net.SplitHostPort(proxyAddr)
		if err != nil {
			host = "127.0.0.1"
			port = "9090"
		}

		_ = exec.Command("networksetup", "-setwebproxy", networkService, host, port).Run()
		_ = exec.Command("networksetup", "-setsecurewebproxy", networkService, host, port).Run()
		_ = exec.Command("networksetup", "-setwebproxystate", networkService, "on").Run()
		_ = exec.Command("networksetup", "-setsecurewebproxystate", networkService, "on").Run()
		return nil
	}

	_ = exec.Command("networksetup", "-setwebproxystate", networkService, "off").Run()
	_ = exec.Command("networksetup", "-setsecurewebproxystate", networkService, "off").Run()
	return nil
}

// IsSystemProxyEnabled checks if macOS system proxy is turned on.
func IsSystemProxyEnabled() (bool, string, error) {
	networkService := getActiveNetworkService()
	cmd := exec.Command("networksetup", "-getwebproxy", networkService)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return false, "", err
	}

	text := out.String()
	enabled := strings.Contains(text, "Enabled: Yes")
	return enabled, "127.0.0.1:9090", nil
}

func getActiveNetworkService() string {
	return "Wi-Fi"
}
