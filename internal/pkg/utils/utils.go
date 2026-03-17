package utils

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const maxGroupIDLength = 64

var groupIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// CertFingerprint computes SHA-256 fingerprint from a PEM certificate file.
func CertFingerprint(pemPath string) (string, error) {
	data, err := os.ReadFile(pemPath)
	if err != nil {
		return "", err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return "", fmt.Errorf("no PEM block found")
	}
	sum := sha256.Sum256(block.Bytes)
	return FingerprintFromBytes(sum[:]), nil
}

// FingerprintFromBytes formats fingerprint bytes as colon-separated hex.
func FingerprintFromBytes(b []byte) string {
	parts := make([]string, len(b))
	for i, v := range b {
		parts[i] = hex.EncodeToString([]byte{v})
	}
	return strings.Join(parts, ":")
}

// BaseIPFromSubnet extracts first three octets from CIDR subnet.
// e.g. "10.10.1.0/24" -> "10.10.1"
func BaseIPFromSubnet(subnet string) string {
	ip, _, err := net.ParseCIDR(subnet)
	if err != nil {
		return "10.10.1"
	}
	parts := strings.Split(ip.String(), ".")
	if len(parts) != 4 {
		return "10.10.1"
	}
	return strings.Join(parts[:3], ".")
}

// SubnetMaskBits extracts mask bits from a CIDR subnet.
// e.g. "10.10.1.0/24" -> "24"
func SubnetMaskBits(subnet string) string {
	_, ipNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return "24"
	}
	ones, _ := ipNet.Mask.Size()
	return fmt.Sprintf("%d", ones)
}

// SafePrefix returns first n chars of s with ellipsis if truncated.
func SafePrefix(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// DetectPublicIP resolves public IP by querying common external services.
func DetectPublicIP(timeout time.Duration) string {
	services := []string{
		"https://ipecho.net/plain",
		"https://icanhazip.com",
		"https://api.ipify.org",
	}

	client := &http.Client{Timeout: timeout}
	for _, url := range services {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			continue
		}
		ip := strings.TrimSpace(string(body))
		if net.ParseIP(ip) != nil {
			return ip
		}
	}

	return ""
}

// GetDefaultRouteInterface returns host default egress interface name.
func GetDefaultRouteInterface() string {
	cmd := "ip route get 8.8.8.8 | grep -oP 'dev \\K\\S+' | head -1"
	out, err := exec.Command("sh", "-c", cmd).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ValidateGroupID validates a group identifier used by orchestration APIs.
func ValidateGroupID(groupID string) error {
	if groupID == "" {
		return fmt.Errorf("group_id is required")
	}
	if len(groupID) > maxGroupIDLength {
		return fmt.Errorf("group_id too long: %d (max %d)", len(groupID), maxGroupIDLength)
	}
	if !groupIDPattern.MatchString(groupID) {
		return fmt.Errorf("group_id contains invalid characters")
	}
	return nil
}

// GroupNetworkID creates a short deterministic suffix for interface/namespace names.
func GroupNetworkID(groupID string) string {
	if groupID == "" {
		return "000000"
	}
	h := sha1.Sum([]byte(groupID))
	return fmt.Sprintf("%x", h[:3])
}

// GroupNetworkIDFromInterface extracts the suffix from a wg interface name when possible.
func GroupNetworkIDFromInterface(interfaceName, fallbackGroupID string) string {
	if strings.HasPrefix(interfaceName, "wg-") {
		suffix := strings.TrimPrefix(interfaceName, "wg-")
		if suffix != "" {
			return suffix
		}
	}
	return GroupNetworkID(fallbackGroupID)
}
