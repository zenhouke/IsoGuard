//go:build linux

package veth

import (
	"context"
	"crypto/sha1"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestEnvironment test environment
type TestEnvironment struct {
	Manager           VethManager
	CreatedNamespaces []string
	CreatedVethPairs  []string
	CleanupFunctions  []func() error
	t                 *testing.T
}

// NewTestEnvironment create new test environment
func NewTestEnvironment(t *testing.T) (*TestEnvironment, error) {
	if !isRootUser() {
		t.Skip("test requires root privileges")
		return nil, nil
	}
	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		return nil, fmt.Errorf("create veth manager failed: %w", err)
	}
	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		return nil, fmt.Errorf("failed to start veth manager: %w", err)
	}
	env := &TestEnvironment{
		Manager:           manager,
		CreatedNamespaces: []string{},
		CreatedVethPairs:  []string{},
		CleanupFunctions:  []func() error{},
		t:                 t,
	}
	// add manager cleanup function
	env.AddCleanupFunction(func() error {
		ctx := context.Background()
		if err := manager.Stop(ctx); err != nil {
			return fmt.Errorf("failed to stop manager: %w", err)
		}
		if err := manager.Cleanup(ctx); err != nil {
			return fmt.Errorf("failed to cleanup manager: %w", err)
		}
		return nil
	})
	return env, nil
}

// AddCleanupFunction add cleanup function
func (env *TestEnvironment) AddCleanupFunction(fn func() error) {
	env.CleanupFunctions = append(env.CleanupFunctions, fn)
}

// CreateTestNamespace create test namespace
func (env *TestEnvironment) CreateTestNamespace(name string) error {
	cmd := exec.Command("ip", "netns", "add", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create namespace %s: %w", name, err)
	}
	env.CreatedNamespaces = append(env.CreatedNamespaces, name)
	env.AddCleanupFunction(func() error {
		return env.deleteNamespace(name)
	})
	return nil
}

// CreateTestVethPair create test veth pair
func (env *TestEnvironment) CreateTestVethPair(config *VethPairConfig) (*VethPair, error) {
	ctx := context.Background()
	pair, err := env.Manager.CreateVethPair(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create veth pair: %w", err)
	}
	env.CreatedVethPairs = append(env.CreatedVethPairs, pair.ID)
	env.AddCleanupFunction(func() error {
		ctx := context.Background()
		return env.Manager.DeleteVethPair(ctx, config.Name1)
	})
	return pair, nil
}

// CreateTestNamespaceVethPair create test namespace veth pair
func (env *TestEnvironment) CreateTestNamespaceVethPair(config *NamespaceVethConfig) (*NamespaceVethPair, error) {
	ctx := context.Background()
	pair, err := env.Manager.CreateVethPairInNamespaces(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create namespace veth pair: %w", err)
	}
	env.AddCleanupFunction(func() error {
		ctx := context.Background()
		return env.Manager.DeleteNamespaceVethPair(ctx, pair.ID)
	})
	return pair, nil
}

// Cleanup cleanup test environment
func (env *TestEnvironment) Cleanup() {
	// execute cleanup functions in reverse order
	for i := len(env.CleanupFunctions) - 1; i >= 0; i-- {
		if err := env.CleanupFunctions[i](); err != nil {
			env.t.Logf("cleanup function execution failed: %v", err)
		}
	}
}

// deleteNamespace delete namespace
func (env *TestEnvironment) deleteNamespace(name string) error {
	cmd := exec.Command("ip", "netns", "delete", name)
	return cmd.Run()
}

// WaitForInterface wait for interface to appear
func (env *TestEnvironment) WaitForInterface(name string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if interfaceExists(name) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("interface %s did not appear within %v", name, timeout)
}

// WaitForInterfaceInNamespace wait for interface to appear in namespace
func (env *TestEnvironment) WaitForInterfaceInNamespace(name, namespace string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if interfaceExistsInNamespace(name, namespace) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("interface %s did not appear in namespace %s within %v", name, namespace, timeout)
}

// TestNetworkConnectivity test network connectivity
func (env *TestEnvironment) TestNetworkConnectivity(sourceNS, targetIP string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var cmd *exec.Cmd
		if sourceNS == "" {
			cmd = exec.Command("ping", "-c", "1", "-W", "1", targetIP)
		} else {
			cmd = exec.Command("ip", "netns", "exec", sourceNS, "ping", "-c", "1", "-W", "1", targetIP)
		}
		if err := cmd.Run(); err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("connectivity test from %s to %s failed", sourceNS, targetIP)
}

// TestTCPConnectivity test TCP connectivity
func (env *TestEnvironment) TestTCPConnectivity(sourceNS, targetHost string, targetPort int, timeout time.Duration) error {
	var cmd *exec.Cmd
	target := fmt.Sprintf("%s:%d", targetHost, targetPort)
	if sourceNS == "" {
		cmd = exec.Command("timeout", fmt.Sprintf("%.0f", timeout.Seconds()), "nc", "-z", targetHost, strconv.Itoa(targetPort))
	} else {
		cmd = exec.Command("ip", "netns", "exec", sourceNS, "timeout", fmt.Sprintf("%.0f", timeout.Seconds()), "nc", "-z", targetHost, strconv.Itoa(targetPort))
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("TCP connection from %s to %s failed: %w", sourceNS, target, err)
	}
	return nil
}

// StartHTTPServerInNamespace start HTTP server in namespace
func (env *TestEnvironment) StartHTTPServerInNamespace(namespace, bindIP string, port int) (*exec.Cmd, error) {
	var cmd *exec.Cmd
	if namespace == "" {
		cmd = exec.Command("python3", "-c", fmt.Sprintf(
			"import http.server; import socketserver; socketserver.TCPServer(('%s', %d), http.server.SimpleHTTPRequestHandler).serve_forever()",
			bindIP, port))
	} else {
		cmd = exec.Command("ip", "netns", "exec", namespace, "python3", "-c", fmt.Sprintf(
			"import http.server; import socketserver; socketserver.TCPServer(('%s', %d), http.server.SimpleHTTPRequestHandler).serve_forever()",
			bindIP, port))
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start HTTP server: %w", err)
	}
	env.AddCleanupFunction(func() error {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		return nil
	})
	// wait for server to start
	time.Sleep(1 * time.Second)
	return cmd, nil
}

// StartHTTPFileServerInNamespace start an HTTP file server rooted at a directory.
func (env *TestEnvironment) StartHTTPFileServerInNamespace(namespace, bindIP string, port int, directory string) (*exec.Cmd, error) {
	var cmd *exec.Cmd
	if namespace == "" {
		cmd = exec.Command("python3", "-c", fmt.Sprintf(
			"import os; import http.server; import socketserver; os.chdir('%s'); socketserver.TCPServer(('%s', %d), http.server.SimpleHTTPRequestHandler).serve_forever()",
			directory, bindIP, port))
	} else {
		cmd = exec.Command("ip", "netns", "exec", namespace, "python3", "-c", fmt.Sprintf(
			"import os; import http.server; import socketserver; os.chdir('%s'); socketserver.TCPServer(('%s', %d), http.server.SimpleHTTPRequestHandler).serve_forever()",
			directory, bindIP, port))
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start HTTP file server: %w", err)
	}
	env.AddCleanupFunction(func() error {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		return nil
	})
	time.Sleep(1 * time.Second)
	return cmd, nil
}

// TestHTTPRequest test HTTP request
func (env *TestEnvironment) TestHTTPRequest(sourceNS, targetURL string, timeout time.Duration) ([]byte, error) {
	var cmd *exec.Cmd
	if sourceNS == "" {
		cmd = exec.Command("curl", "-m", fmt.Sprintf("%.0f", timeout.Seconds()), targetURL)
	} else {
		cmd = exec.Command("ip", "netns", "exec", sourceNS, "curl", "-m", fmt.Sprintf("%.0f", timeout.Seconds()), targetURL)
	}
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	return output, nil
}

// SetupRouting setup routing rules
func (env *TestEnvironment) SetupRouting(namespace, destNetwork, gateway string) error {
	var cmd *exec.Cmd
	if namespace == "" {
		cmd = exec.Command("ip", "route", "add", destNetwork, "via", gateway)
	} else {
		cmd = exec.Command("ip", "netns", "exec", namespace, "ip", "route", "add", destNetwork, "via", gateway)
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to setup routing: %w", err)
	}
	env.AddCleanupFunction(func() error {
		var cleanupCmd *exec.Cmd
		if namespace == "" {
			cleanupCmd = exec.Command("ip", "route", "del", destNetwork, "via", gateway)
		} else {
			cleanupCmd = exec.Command("ip", "netns", "exec", namespace, "ip", "route", "del", destNetwork, "via", gateway)
		}
		cleanupCmd.Run()
		return nil
	})
	return nil
}

// EnableIPForwarding enable IP forwarding
func (env *TestEnvironment) EnableIPForwarding(namespace string) error {
	var cmd *exec.Cmd
	if namespace == "" {
		cmd = exec.Command("sysctl", "-w", "net.ipv4.ip_forward=1")
	} else {
		cmd = exec.Command("ip", "netns", "exec", namespace, "sysctl", "-w", "net.ipv4.ip_forward=1")
	}
	return cmd.Run()
}

// TestBidirectionalConnectivity test bidirectional connectivity
func (env *TestEnvironment) TestBidirectionalConnectivity(ns1, ip1, ns2, ip2 string, timeout time.Duration) error {
	// test from ns1 to ns2
	if err := env.TestNetworkConnectivity(ns1, ip2, timeout); err != nil {
		return fmt.Errorf("connectivity test from %s to %s failed: %w", ns1, ip2, err)
	}
	// test from ns2 to ns1
	if err := env.TestNetworkConnectivity(ns2, ip1, timeout); err != nil {
		return fmt.Errorf("connectivity test from %s to %s failed: %w", ns2, ip1, err)
	}
	return nil
}

// RunCommandInNamespace run command in namespace
func (env *TestEnvironment) RunCommandInNamespace(namespace string, command string, args ...string) ([]byte, error) {
	var cmd *exec.Cmd
	if namespace == "" {
		cmd = exec.Command(command, args...)
	} else {
		fullArgs := append([]string{"netns", "exec", namespace, command}, args...)
		cmd = exec.Command("ip", fullArgs...)
	}
	return cmd.Output()
}

// TestDataTransfer test large data transfer
func (env *TestEnvironment) TestDataTransfer(sourceNS, targetNS, sourceIP, targetIP string, dataSize int) error {
	// create test data
	testData := make([]byte, dataSize)
	for i := range testData {
		testData[i] = byte(i % 256)
	}
	testFile := fmt.Sprintf("/tmp/test_data_%d", time.Now().UnixNano())
	if err := os.WriteFile(testFile, testData, 0644); err != nil {
		return fmt.Errorf("failed to create test file: %w", err)
	}
	defer os.Remove(testFile)
	// start file server in target namespace
	serverCmd, err := env.StartHTTPFileServerInNamespace(targetNS, targetIP, 8090, "/tmp")
	if err != nil {
		return fmt.Errorf("failed to start file server: %w", err)
	}
	defer func() {
		if serverCmd.Process != nil {
			serverCmd.Process.Kill()
		}
	}()
	// wait for server to start
	time.Sleep(2 * time.Second)
	// download file from source namespace
	downloadFile := fmt.Sprintf("/tmp/downloaded_data_%d", time.Now().UnixNano())
	defer os.Remove(downloadFile)
	data, err := env.TestHTTPRequest(sourceNS, fmt.Sprintf("http://%s:8090/%s", targetIP, filepath.Base(testFile)), 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	if len(data) != len(testData) {
		return fmt.Errorf("data size mismatch: expected %d, got %d", len(testData), len(data))
	}
	return nil
}

// TestConcurrentConnections test concurrent connections
func (env *TestEnvironment) TestConcurrentConnections(sourceNS, targetNS, targetIP string, ports []int, concurrency int) error {
	// start multiple servers
	var servers []*exec.Cmd
	for _, port := range ports {
		server, err := env.StartHTTPServerInNamespace(targetNS, targetIP, port)
		if err != nil {
			return fmt.Errorf("failed to start server for port %d: %w", port, err)
		}
		servers = append(servers, server)
	}
	// cleanup servers
	defer func() {
		for _, server := range servers {
			if server.Process != nil {
				server.Process.Kill()
			}
		}
	}()
	// wait for all servers to start
	time.Sleep(2 * time.Second)
	// concurrent test
	errChan := make(chan error, len(ports)*concurrency)
	for _, port := range ports {
		for i := 0; i < concurrency; i++ {
			go func(p int) {
				_, err := env.TestHTTPRequest(sourceNS, fmt.Sprintf("http://%s:%d", targetIP, p), 5*time.Second)
				errChan <- err
			}(port)
		}
	}
	// collect results
	errors := 0
	for i := 0; i < len(ports)*concurrency; i++ {
		if err := <-errChan; err != nil {
			errors++
			env.t.Logf("concurrent connection error: %v", err)
		}
	}
	if errors > 0 {
		return fmt.Errorf("concurrent connection test failed: %d/%d connections failed", errors, len(ports)*concurrency)
	}
	return nil
}

// GetInterfaceIP get interface IP address
func (env *TestEnvironment) GetInterfaceIP(interfaceName, namespace string) (string, error) {
	var cmd *exec.Cmd
	if namespace == "" {
		cmd = exec.Command("ip", "-4", "addr", "show", interfaceName)
	} else {
		cmd = exec.Command("ip", "netns", "exec", namespace, "ip", "-4", "addr", "show", interfaceName)
	}
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get interface IP: %w", err)
	}
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				return strings.Split(parts[1], "/")[0], nil
			}
		}
	}
	return "", fmt.Errorf("IP address not found for interface %s", interfaceName)
}

// VerifyVethPairConnectivity verify veth pair connectivity
func (env *TestEnvironment) VerifyVethPairConnectivity(name1, name2, namespace1, namespace2 string) error {
	ctx := context.Background()
	// get interface IPs
	ip1, err := env.GetInterfaceIP(name1, namespace1)
	if err != nil {
		return fmt.Errorf("failed to get IP for interface %s: %w", name1, err)
	}
	ip2, err := env.GetInterfaceIP(name2, namespace2)
	if err != nil {
		return fmt.Errorf("failed to get IP for interface %s: %w", name2, err)
	}
	// test bidirectional connectivity
	if err := env.TestNetworkConnectivity(namespace1, ip2, 5*time.Second); err != nil {
		return fmt.Errorf("connectivity test from %s to %s failed: %w", name1, name2, err)
	}
	if err := env.TestNetworkConnectivity(namespace2, ip1, 5*time.Second); err != nil {
		return fmt.Errorf("connectivity test from %s to %s failed: %w", name2, name1, err)
	}
	// verify connection status using manager API
	connected, err := env.Manager.IsVethPairConnectedAcrossNamespaces(ctx, name1, namespace1, name2, namespace2)
	if err != nil {
		return fmt.Errorf("failed to check veth pair connection status: %w", err)
	}
	if !connected {
		return fmt.Errorf("veth pair %s-%s is not connected", name1, name2)
	}
	return nil
}

// GenerateTestConfig generate test config
func (env *TestEnvironment) GenerateTestConfig(prefix string) *VethPairConfig {
	suffix := stableTestSuffix(prefix)
	short := shortenPrefix(prefix, 6)
	name1 := fmt.Sprintf("%s-v0-%s", short, suffix)
	name2 := fmt.Sprintf("%s-v1-%s", short, suffix)
	return &VethPairConfig{
		Name1: name1,
		Name2: name2,
		MTU:   1500,
	}
}

// GenerateTestNamespaceConfig generate test namespace config
func (env *TestEnvironment) GenerateTestNamespaceConfig(prefix string) *NamespaceVethConfig {
	timestamp := strconv.FormatInt(time.Now().UnixNano(), 10)
	suffix := stableTestSuffix(prefix)
	numericSuffix := timestamp[len(timestamp)-2:]
	short := shortenPrefix(prefix, 6)
	pairName := fmt.Sprintf("%s-ns-pair-%s", prefix, suffix)
	namespace := fmt.Sprintf("%s-test-ns-%s", short, timestamp[len(timestamp)-6:])
	iface1 := fmt.Sprintf("%s-h-%s", short, suffix)
	iface2 := fmt.Sprintf("%s-n-%s", short, suffix)
	return &NamespaceVethConfig{
		PairName:       pairName,
		Namespace1:     "",
		Namespace2:     namespace,
		InterfaceName1: iface1,
		InterfaceName2: iface2,
		MTU:            1500,
		Network1: &NamespaceNetworkConfig{
			IPAddress: fmt.Sprintf("10.200.%s.1/30", numericSuffix),
		},
		Network2: &NamespaceNetworkConfig{
			IPAddress: fmt.Sprintf("10.200.%s.2/30", numericSuffix),
			Gateway:   fmt.Sprintf("10.200.%s.1", numericSuffix),
		},
	}
}

func stableTestSuffix(prefix string) string {
	seed := fmt.Sprintf("%s:%d", prefix, time.Now().UnixNano())
	h := sha1.Sum([]byte(seed))
	return fmt.Sprintf("%x", h[:2])
}

func shortenPrefix(prefix string, max int) string {
	if max <= 0 {
		return "t"
	}
	if len(prefix) <= max {
		return prefix
	}
	return prefix[:max]
}

// ListActiveVethInterfaces list active veth interfaces
func (env *TestEnvironment) ListActiveVethInterfaces() ([]string, error) {
	cmd := exec.Command("ip", "link", "show", "type", "veth")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list veth interfaces: %w", err)
	}
	var interfaces []string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, ": ") {
			parts := strings.Split(line, ": ")
			if len(parts) >= 2 {
				name := parts[1]
				if idx := strings.Index(name, "@"); idx > 0 {
					name = name[:idx]
				}
				if idx := strings.Index(name, ":"); idx > 0 {
					name = name[:idx]
				}
				interfaces = append(interfaces, name)
			}
		}
	}
	return interfaces, nil
}

// CheckForLeakedResources check for leaked resources
func (env *TestEnvironment) CheckForLeakedResources() error {
	// check for leaked veth interfaces
	interfaces, err := env.ListActiveVethInterfaces()
	if err != nil {
		return fmt.Errorf("failed to check veth interfaces: %w", err)
	}
	var leakedInterfaces []string
	for _, iface := range interfaces {
		if strings.Contains(iface, "test-") {
			leakedInterfaces = append(leakedInterfaces, iface)
		}
	}
	if len(leakedInterfaces) > 0 {
		env.t.Logf("found leaked test veth interfaces: %v", leakedInterfaces)
	}
	// check for leaked namespaces
	cmd := exec.Command("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to check namespaces: %w", err)
	}
	var leakedNamespaces []string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && strings.Contains(line, "test-") {
			leakedNamespaces = append(leakedNamespaces, line)
		}
	}
	if len(leakedNamespaces) > 0 {
		env.t.Logf("found leaked test namespaces: %v", leakedNamespaces)
	}
	return nil
}

// isRootUser check if root user
func isRootUser() bool {
	return os.Geteuid() == 0
}

// interfaceExists check if interface exists
func interfaceExists(name string) bool {
	cmd := exec.Command("ip", "link", "show", name)
	return cmd.Run() == nil
}

// interfaceExistsInNamespace check if interface exists in specified namespace
func interfaceExistsInNamespace(name, namespace string) bool {
	cmd := exec.Command("ip", "netns", "exec", namespace, "ip", "link", "show", name)
	return cmd.Run() == nil
}
