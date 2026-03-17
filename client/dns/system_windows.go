package dns

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
)

func readSystemDNS() ([]string, error) {
	out, err := exec.Command("netsh", "interface", "ip", "show", "dns").Output()
	if err != nil {
		return nil, fmt.Errorf("netsh show dns: %w", err)
	}
	var servers []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)

		var ip string
		if strings.Contains(line, "DNS Servers") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				ip = strings.TrimSpace(parts[1])
			}
		} else if net.ParseIP(line) != nil {
			ip = line
		}
		if net.ParseIP(ip) != nil && !seen[ip] {
			seen[ip] = true
			servers = append(servers, net.JoinHostPort(ip, "53"))
		}
	}
	return servers, nil
}

func setSystemDNS(dnsIP string) error {
	iface, err := primaryInterface()
	if err != nil {
		return err
	}
	out, err := exec.Command("netsh", "interface", "ip", "set", "dns",
		"name="+iface, "static", dnsIP, "primary").CombinedOutput()
	if err != nil {
		return fmt.Errorf("netsh set dns: %w\n%s", err, out)
	}
	return nil
}

func restoreSystemDNS(original []string) error {
	iface, err := primaryInterface()
	if err != nil {
		return err
	}
	if len(original) == 0 {

		out, err := exec.Command("netsh", "interface", "ip", "set", "dns",
			"name="+iface, "dhcp").CombinedOutput()
		if err != nil {
			return fmt.Errorf("netsh restore dns: %w\n%s", err, out)
		}
		return nil
	}

	h, _, _ := net.SplitHostPort(original[0])
	out, err := exec.Command("netsh", "interface", "ip", "set", "dns",
		"name="+iface, "static", h, "primary").CombinedOutput()
	if err != nil {
		return fmt.Errorf("netsh restore dns: %w\n%s", err, out)
	}

	for i, addr := range original[1:] {
		h, _, _ := net.SplitHostPort(addr)
		_ = exec.Command("netsh", "interface", "ip", "add", "dns",
			"name="+iface, h, fmt.Sprintf("index=%d", i+2)).Run()
	}
	return nil
}

func primaryInterface() (string, error) {
	out, err := exec.Command("powershell", "-NoProfile", "-Command",
		"$route = Get-NetRoute -AddressFamily IPv4 -DestinationPrefix '0.0.0.0/0' | Sort-Object RouteMetric, InterfaceMetric | Select-Object -First 1; if ($null -eq $route) { exit 1 }; $adapter = Get-NetAdapter -InterfaceIndex $route.ifIndex; if ($null -eq $adapter) { exit 1 }; Write-Output $adapter.Name").Output()
	if err == nil {
		name := strings.TrimSpace(string(out))
		if name != "" {
			return name, nil
		}
	}
	return "Ethernet", nil
}
