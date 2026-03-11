//go:build darwin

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

// readSystemDNS 通过 scutil 读取 macOS 当前 DNS 配置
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
		// 格式: nameserver[0] : 8.8.8.8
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

// setSystemDNS 在 macOS 上将主接口 DNS 设置为本地代理（127.0.0.1）
// 使用 networksetup 命令修改当前服务的 DNS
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

// restoreSystemDNS 恢复 macOS DNS 配置
func restoreSystemDNS(original []string) error {
	service, err := currentNetworkService()
	if err != nil {
		return err
	}
	if len(original) == 0 {
		// 清除 DNS 设置（使用 DHCP 自动获取）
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

// addResolverEntry 为指定域名写入 /etc/resolver/<domain> 文件（split-DNS）
// macOS 会自动读取此目录下的文件，为特定域名使用指定 DNS
func addResolverEntry(domain, dnsIP string) error {
	if err := os.MkdirAll(resolverDir, 0755); err != nil {
		return err
	}
	content := fmt.Sprintf("nameserver %s\n", dnsIP)
	return os.WriteFile(filepath.Join(resolverDir, domain), []byte(content), 0644)
}

// removeResolverEntry 删除 /etc/resolver/<domain> 文件
func removeResolverEntry(domain string) error {
	path := filepath.Join(resolverDir, domain)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// currentNetworkService 获取当前活跃的网络服务名称（用于 networksetup）
func currentNetworkService() (string, error) {
	out, err := exec.Command("networksetup", "-listallnetworkservices").Output()
	if err != nil {
		return "", fmt.Errorf("list network services: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "*") || strings.HasPrefix(line, "An") {
			continue
		}
		// 返回第一个有效网络服务（通常是 Wi-Fi 或 Ethernet）
		return line, nil
	}
	return "Wi-Fi", nil // 兜底
}
