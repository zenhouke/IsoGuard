//go:build windows

package dns

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
)

// readSystemDNS 通过 netsh 读取 Windows 当前 DNS 配置
func readSystemDNS() ([]string, error) {
	out, err := exec.Command("netsh", "interface", "ip", "show", "dns").Output()
	if err != nil {
		return nil, fmt.Errorf("netsh show dns: %w", err)
	}

	var servers []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		// 格式: "DNS Servers:  8.8.8.8" 或续行 "              1.1.1.1"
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

// setSystemDNS 通过 netsh 将 DNS 设置为指定 IP（127.0.0.1）
// 注意：Windows 上需要指定网络接口名称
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

// restoreSystemDNS 恢复 DNS 为 DHCP 自动获取
func restoreSystemDNS(original []string) error {
	iface, err := primaryInterface()
	if err != nil {
		return err
	}
	if len(original) == 0 {
		// 恢复为 DHCP
		out, err := exec.Command("netsh", "interface", "ip", "set", "dns",
			"name="+iface, "dhcp").CombinedOutput()
		if err != nil {
			return fmt.Errorf("netsh restore dns: %w\n%s", err, out)
		}
		return nil
	}
	// 恢复为原始 DNS
	h, _, _ := net.SplitHostPort(original[0])
	out, err := exec.Command("netsh", "interface", "ip", "set", "dns",
		"name="+iface, "static", h, "primary").CombinedOutput()
	if err != nil {
		return fmt.Errorf("netsh restore dns: %w\n%s", err, out)
	}
	// 添加其余 DNS 服务器
	for i, addr := range original[1:] {
		h, _, _ := net.SplitHostPort(addr)
		_ = exec.Command("netsh", "interface", "ip", "add", "dns",
			"name="+iface, h, fmt.Sprintf("index=%d", i+2)).Run()
	}
	return nil
}

// primaryInterface 获取主要网络接口名称
func primaryInterface() (string, error) {
	out, err := exec.Command("netsh", "interface", "show", "interface").Output()
	if err != nil {
		return "", fmt.Errorf("netsh show interface: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "Connected") && strings.Contains(line, "Dedicated") {
			fields := strings.Fields(line)
			if len(fields) >= 4 {
				return strings.Join(fields[3:], " "), nil
			}
		}
	}
	return "Ethernet", nil // 兜底
}
