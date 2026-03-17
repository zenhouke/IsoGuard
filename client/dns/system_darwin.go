package dns

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const resolverDir = "/etc/resolver"

func readSystemDNS() ([]string, error) {
	out, err := exec.Command("scutil", "--dns").Output()
	if err != nil {
		return nil, fmt.Errorf("scutil --dns: %w", err)
	}
	var servers []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "nameserver[") {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		ip := strings.TrimSpace(parts[1])
		if net.ParseIP(ip) != nil && !seen[ip] {
			seen[ip] = true
			servers = append(servers, net.JoinHostPort(ip, "53"))
		}
	}
	return servers, nil
}

func setSystemDNS(dnsIP string) error {
	service, err := currentNetworkService()
	if err != nil {
		return err
	}
	out, err := exec.Command("networksetup", "-setdnsservers", service, dnsIP).CombinedOutput()
	if err != nil {
		return fmt.Errorf("networksetup: %w\n%s", err, out)
	}
	return nil
}

func restoreSystemDNS(original []string) error {
	service, err := currentNetworkService()
	if err != nil {
		return err
	}
	if len(original) == 0 {

		out, err := exec.Command("networksetup", "-setdnsservers", service, "empty").CombinedOutput()
		if err != nil {
			return fmt.Errorf("networksetup restore: %w\n%s", err, out)
		}
		return nil
	}
	args := append([]string{"-setdnsservers", service}, original...)
	out, err := exec.Command("networksetup", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("networksetup restore: %w\n%s", err, out)
	}
	return nil
}

func addResolverEntry(domain, dnsIP string) error {
	if err := os.MkdirAll(resolverDir, 0755); err != nil {
		return err
	}
	content := fmt.Sprintf("nameserver %s\n", dnsIP)
	return os.WriteFile(filepath.Join(resolverDir, domain), []byte(content), 0644)
}

func removeResolverEntry(domain string) error {
	path := filepath.Join(resolverDir, domain)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func currentNetworkService() (string, error) {
	out, err := exec.Command("networksetup", "-listallnetworkservices").Output()
	if err != nil {
		return "", fmt.Errorf("list network services: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "*") || strings.Contains(strings.ToLower(line), "denotes") {
			continue
		}

		return line, nil
	}
	return "Wi-Fi", nil
}
