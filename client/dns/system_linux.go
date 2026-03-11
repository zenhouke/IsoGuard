//go:build linux

package dns

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

const resolvConf = "/etc/resolv.conf"
const resolvConfBackup = "/etc/resolv.conf.isoguard.bak"

// readSystemDNS 从 /etc/resolv.conf 读取当前 DNS 服务器列表
func readSystemDNS() ([]string, error) {
	f, err := os.Open(resolvConf)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var servers []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "nameserver") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		ip := fields[1]
		if net.ParseIP(ip) != nil {
			servers = append(servers, net.JoinHostPort(ip, "53"))
		}
	}
	return servers, scanner.Err()
}

// setSystemDNS 将 /etc/resolv.conf 中的 nameserver 替换为指定 IP（通常是 127.0.0.1）
// 操作前备份原始文件到 /etc/resolv.conf.isoguard.bak
func setSystemDNS(dnsIP string) error {
	// 读取原始内容
	content, err := os.ReadFile(resolvConf)
	if err != nil {
		return fmt.Errorf("read %s: %w", resolvConf, err)
	}

	// 备份原始文件
	if err := os.WriteFile(resolvConfBackup, content, 0644); err != nil {
		return fmt.Errorf("backup %s: %w", resolvConf, err)
	}

	// 构建新的 resolv.conf（替换所有 nameserver 行）
	var newLines []string
	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	replaced := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(strings.TrimSpace(line), "nameserver") {
			if !replaced {
				newLines = append(newLines, "nameserver "+dnsIP)
				replaced = true
			}
			// 跳过原有 nameserver 行
			continue
		}
		newLines = append(newLines, line)
	}
	if !replaced {
		newLines = append(newLines, "nameserver "+dnsIP)
	}

	newContent := strings.Join(newLines, "\n") + "\n"
	return os.WriteFile(resolvConf, []byte(newContent), 0644)
}

// restoreSystemDNS 从备份恢复 /etc/resolv.conf
func restoreSystemDNS(_ []string) error {
	if _, err := os.Stat(resolvConfBackup); os.IsNotExist(err) {
		return nil // 无备份，跳过
	}
	backup, err := os.ReadFile(resolvConfBackup)
	if err != nil {
		return fmt.Errorf("read backup: %w", err)
	}
	if err := os.WriteFile(resolvConf, backup, 0644); err != nil {
		return fmt.Errorf("restore %s: %w", resolvConf, err)
	}
	return os.Remove(resolvConfBackup)
}
