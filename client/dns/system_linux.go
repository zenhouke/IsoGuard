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

func setSystemDNS(dnsIP string) error {

	content, err := os.ReadFile(resolvConf)
	if err != nil {
		return fmt.Errorf("read %s: %w", resolvConf, err)
	}

	if err := os.WriteFile(resolvConfBackup, content, 0644); err != nil {
		return fmt.Errorf("backup %s: %w", resolvConf, err)
	}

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

func restoreSystemDNS(original []string) error {
	if _, err := os.Stat(resolvConfBackup); err == nil {
		backup, readErr := os.ReadFile(resolvConfBackup)
		if readErr != nil {
			return fmt.Errorf("read backup: %w", readErr)
		}
		if writeErr := os.WriteFile(resolvConf, backup, 0644); writeErr != nil {
			return fmt.Errorf("restore %s: %w", resolvConf, writeErr)
		}
		return os.Remove(resolvConfBackup)
	}

	var lines []string
	for _, addr := range original {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			host = addr
		}
		if ip := net.ParseIP(host); ip != nil {
			lines = append(lines, "nameserver "+host)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(resolvConf, []byte(content), 0644); err != nil {
		return fmt.Errorf("restore %s from passed servers: %w", resolvConf, err)
	}
	return nil
}
