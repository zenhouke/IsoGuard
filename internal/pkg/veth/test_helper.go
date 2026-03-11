//go:build linux

package veth

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestEnvironment 测试环境
type TestEnvironment struct {
	Manager           VethManager
	CreatedNamespaces []string
	CreatedVethPairs  []string
	CleanupFunctions  []func() error
	t                 *testing.T
}

// NewTestEnvironment 创建新的测试环境
func NewTestEnvironment(t *testing.T) (*TestEnvironment, error) {
	if !isRootUser() {
		t.Skip("测试需要root权限")
		return nil, nil
	}

	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		return nil, fmt.Errorf("创建veth管理器失败: %w", err)
	}

	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		return nil, fmt.Errorf("启动veth管理器失败: %w", err)
	}

	env := &TestEnvironment{
		Manager:           manager,
		CreatedNamespaces: []string{},
		CreatedVethPairs:  []string{},
		CleanupFunctions:  []func() error{},
		t:                 t,
	}

	// 添加管理器清理函数
	env.AddCleanupFunction(func() error {
		ctx := context.Background()
		if err := manager.Stop(ctx); err != nil {
			return fmt.Errorf("停止管理器失败: %w", err)
		}
		if err := manager.Cleanup(ctx); err != nil {
			return fmt.Errorf("清理管理器失败: %w", err)
		}
		return nil
	})

	return env, nil
}

// AddCleanupFunction 添加清理函数
func (env *TestEnvironment) AddCleanupFunction(fn func() error) {
	env.CleanupFunctions = append(env.CleanupFunctions, fn)
}

// CreateTestNamespace 创建测试命名空间
func (env *TestEnvironment) CreateTestNamespace(name string) error {
	cmd := exec.Command("ip", "netns", "add", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("创建命名空间 %s 失败: %w", name, err)
	}

	env.CreatedNamespaces = append(env.CreatedNamespaces, name)
	env.AddCleanupFunction(func() error {
		return env.deleteNamespace(name)
	})

	return nil
}

// CreateTestVethPair 创建测试veth对
func (env *TestEnvironment) CreateTestVethPair(config *VethPairConfig) (*VethPair, error) {
	ctx := context.Background()
	pair, err := env.Manager.CreateVethPair(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("创建veth对失败: %w", err)
	}

	env.CreatedVethPairs = append(env.CreatedVethPairs, pair.ID)
	env.AddCleanupFunction(func() error {
		ctx := context.Background()
		return env.Manager.DeleteVethPair(ctx, config.Name1)
	})

	return pair, nil
}

// CreateTestNamespaceVethPair 创建测试命名空间veth对
func (env *TestEnvironment) CreateTestNamespaceVethPair(config *NamespaceVethConfig) (*NamespaceVethPair, error) {
	ctx := context.Background()
	pair, err := env.Manager.CreateVethPairInNamespaces(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("创建命名空间veth对失败: %w", err)
	}

	env.AddCleanupFunction(func() error {
		ctx := context.Background()
		return env.Manager.DeleteNamespaceVethPair(ctx, pair.ID)
	})

	return pair, nil
}

// Cleanup 清理测试环境
func (env *TestEnvironment) Cleanup() {
	// 按逆序执行清理函数
	for i := len(env.CleanupFunctions) - 1; i >= 0; i-- {
		if err := env.CleanupFunctions[i](); err != nil {
			env.t.Logf("清理函数执行失败: %v", err)
		}
	}
}

// deleteNamespace 删除命名空间
func (env *TestEnvironment) deleteNamespace(name string) error {
	cmd := exec.Command("ip", "netns", "delete", name)
	return cmd.Run()
}

// WaitForInterface 等待接口出现
func (env *TestEnvironment) WaitForInterface(name string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if interfaceExists(name) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("接口 %s 在 %v 时间内未出现", name, timeout)
}

// WaitForInterfaceInNamespace 等待命名空间中的接口出现
func (env *TestEnvironment) WaitForInterfaceInNamespace(name, namespace string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if interfaceExistsInNamespace(name, namespace) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("接口 %s 在命名空间 %s 中的 %v 时间内未出现", name, namespace, timeout)
}

// TestNetworkConnectivity 测试网络连通性
func (env *TestEnvironment) TestNetworkConnectivity(sourceNS, targetIP string, timeout time.Duration) error {
	var cmd *exec.Cmd
	if sourceNS == "" {
		cmd = exec.Command("ping", "-c", "1", "-W", "1", targetIP)
	} else {
		cmd = exec.Command("ip", "netns", "exec", sourceNS, "ping", "-c", "1", "-W", "1", targetIP)
	}

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if err := cmd.Run(); err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("从 %s 到 %s 的连通性测试失败", sourceNS, targetIP)
}

// TestTCPConnectivity 测试TCP连通性
func (env *TestEnvironment) TestTCPConnectivity(sourceNS, targetHost string, targetPort int, timeout time.Duration) error {
	var cmd *exec.Cmd
	target := fmt.Sprintf("%s:%d", targetHost, targetPort)

	if sourceNS == "" {
		cmd = exec.Command("timeout", fmt.Sprintf("%.0f", timeout.Seconds()), "nc", "-z", targetHost, strconv.Itoa(targetPort))
	} else {
		cmd = exec.Command("ip", "netns", "exec", sourceNS, "timeout", fmt.Sprintf("%.0f", timeout.Seconds()), "nc", "-z", targetHost, strconv.Itoa(targetPort))
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("从 %s 到 %s 的TCP连接失败: %w", sourceNS, target, err)
	}

	return nil
}

// StartHTTPServerInNamespace 在命名空间中启动HTTP服务器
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
		return nil, fmt.Errorf("启动HTTP服务器失败: %w", err)
	}

	env.AddCleanupFunction(func() error {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		return nil
	})

	// 等待服务器启动
	time.Sleep(1 * time.Second)
	return cmd, nil
}

// TestHTTPRequest 测试HTTP请求
func (env *TestEnvironment) TestHTTPRequest(sourceNS, targetURL string, timeout time.Duration) ([]byte, error) {
	var cmd *exec.Cmd

	if sourceNS == "" {
		cmd = exec.Command("curl", "-m", fmt.Sprintf("%.0f", timeout.Seconds()), targetURL)
	} else {
		cmd = exec.Command("ip", "netns", "exec", sourceNS, "curl", "-m", fmt.Sprintf("%.0f", timeout.Seconds()), targetURL)
	}

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("HTTP请求失败: %w", err)
	}

	return output, nil
}

// SetupRouting 设置路由规则
func (env *TestEnvironment) SetupRouting(namespace, destNetwork, gateway string) error {
	var cmd *exec.Cmd

	if namespace == "" {
		cmd = exec.Command("ip", "route", "add", destNetwork, "via", gateway)
	} else {
		cmd = exec.Command("ip", "netns", "exec", namespace, "ip", "route", "add", destNetwork, "via", gateway)
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置路由失败: %w", err)
	}

	env.AddCleanupFunction(func() error {
		var cleanupCmd *exec.Cmd
		if namespace == "" {
			cleanupCmd = exec.Command("ip", "route", "del", destNetwork, "via", gateway)
		} else {
			cleanupCmd = exec.Command("ip", "netns", "exec", namespace, "ip", "route", "del", destNetwork, "via", gateway)
		}
		cleanupCmd.Run() // 忽略清理错误
		return nil
	})

	return nil
}

// EnableIPForwarding 启用IP转发
func (env *TestEnvironment) EnableIPForwarding(namespace string) error {
	var cmd *exec.Cmd

	if namespace == "" {
		cmd = exec.Command("sysctl", "-w", "net.ipv4.ip_forward=1")
	} else {
		cmd = exec.Command("ip", "netns", "exec", namespace, "sysctl", "-w", "net.ipv4.ip_forward=1")
	}

	return cmd.Run()
}

// TestBidirectionalConnectivity 测试双向连通性
func (env *TestEnvironment) TestBidirectionalConnectivity(ns1, ip1, ns2, ip2 string, timeout time.Duration) error {
	// 测试从ns1到ns2
	if err := env.TestNetworkConnectivity(ns1, ip2, timeout); err != nil {
		return fmt.Errorf("从 %s 到 %s 连通性测试失败: %w", ns1, ip2, err)
	}

	// 测试从ns2到ns1
	if err := env.TestNetworkConnectivity(ns2, ip1, timeout); err != nil {
		return fmt.Errorf("从 %s 到 %s 连通性测试失败: %w", ns2, ip1, err)
	}

	return nil
}

// RunCommandInNamespace 在命名空间中运行命令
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

// TestDataTransfer 测试大数据传输
func (env *TestEnvironment) TestDataTransfer(sourceNS, targetNS, sourceIP, targetIP string, dataSize int) error {
	// 创建测试数据
	testData := make([]byte, dataSize)
	for i := range testData {
		testData[i] = byte(i % 256)
	}

	testFile := fmt.Sprintf("/tmp/test_data_%d", time.Now().UnixNano())
	if err := os.WriteFile(testFile, testData, 0644); err != nil {
		return fmt.Errorf("创建测试文件失败: %w", err)
	}
	defer os.Remove(testFile)

	// 在目标命名空间中启动文件服务器
	serverCmd, err := env.StartHTTPServerInNamespace(targetNS, targetIP, 8090)
	if err != nil {
		return fmt.Errorf("启动文件服务器失败: %w", err)
	}
	defer func() {
		if serverCmd.Process != nil {
			serverCmd.Process.Kill()
		}
	}()

	// 等待服务器启动
	time.Sleep(2 * time.Second)

	// 从源命名空间下载文件
	downloadFile := fmt.Sprintf("/tmp/downloaded_data_%d", time.Now().UnixNano())
	defer os.Remove(downloadFile)

	data, err := env.TestHTTPRequest(sourceNS, fmt.Sprintf("http://%s:8090%s", targetIP, testFile), 10*time.Second)
	if err != nil {
		return fmt.Errorf("下载文件失败: %w", err)
	}

	if len(data) != len(testData) {
		return fmt.Errorf("传输数据大小不匹配: 期望 %d, 实际 %d", len(testData), len(data))
	}

	return nil
}

// TestConcurrentConnections 测试并发连接
func (env *TestEnvironment) TestConcurrentConnections(sourceNS, targetNS, targetIP string, ports []int, concurrency int) error {
	// 启动多个服务器
	var servers []*exec.Cmd
	for _, port := range ports {
		server, err := env.StartHTTPServerInNamespace(targetNS, targetIP, port)
		if err != nil {
			return fmt.Errorf("启动端口 %d 的服务器失败: %w", port, err)
		}
		servers = append(servers, server)
	}

	// 清理服务器
	defer func() {
		for _, server := range servers {
			if server.Process != nil {
				server.Process.Kill()
			}
		}
	}()

	// 等待所有服务器启动
	time.Sleep(2 * time.Second)

	// 并发测试
	errChan := make(chan error, len(ports)*concurrency)

	for _, port := range ports {
		for i := 0; i < concurrency; i++ {
			go func(p int) {
				_, err := env.TestHTTPRequest(sourceNS, fmt.Sprintf("http://%s:%d", targetIP, p), 5*time.Second)
				errChan <- err
			}(port)
		}
	}

	// 收集结果
	errors := 0
	for i := 0; i < len(ports)*concurrency; i++ {
		if err := <-errChan; err != nil {
			errors++
			env.t.Logf("并发连接错误: %v", err)
		}
	}

	if errors > 0 {
		return fmt.Errorf("并发连接测试失败: %d/%d 连接失败", errors, len(ports)*concurrency)
	}

	return nil
}

// GetInterfaceIP 获取接口IP地址
func (env *TestEnvironment) GetInterfaceIP(interfaceName, namespace string) (string, error) {
	var cmd *exec.Cmd
	if namespace == "" {
		cmd = exec.Command("ip", "-4", "addr", "show", interfaceName)
	} else {
		cmd = exec.Command("ip", "netns", "exec", namespace, "ip", "-4", "addr", "show", interfaceName)
	}

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("获取接口IP失败: %w", err)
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

	return "", fmt.Errorf("未找到接口 %s 的IP地址", interfaceName)
}

// VerifyVethPairConnectivity 验证veth对连通性
func (env *TestEnvironment) VerifyVethPairConnectivity(name1, name2, namespace1, namespace2 string) error {
	ctx := context.Background()

	// 获取接口IP
	ip1, err := env.GetInterfaceIP(name1, namespace1)
	if err != nil {
		return fmt.Errorf("获取接口 %s IP失败: %w", name1, err)
	}

	ip2, err := env.GetInterfaceIP(name2, namespace2)
	if err != nil {
		return fmt.Errorf("获取接口 %s IP失败: %w", name2, err)
	}

	// 测试双向连通性
	if err := env.TestNetworkConnectivity(namespace1, ip2, 5*time.Second); err != nil {
		return fmt.Errorf("从 %s 到 %s 连通性测试失败: %w", name1, name2, err)
	}

	if err := env.TestNetworkConnectivity(namespace2, ip1, 5*time.Second); err != nil {
		return fmt.Errorf("从 %s 到 %s 连通性测试失败: %w", name2, name1, err)
	}

	// 使用管理器API验证连接状态
	connected, err := env.Manager.IsVethPairConnected(ctx, name1, name2)
	if err != nil {
		return fmt.Errorf("检查veth对连接状态失败: %w", err)
	}

	if !connected {
		return fmt.Errorf("veth对 %s-%s 未连接", name1, name2)
	}

	return nil
}

// GenerateTestConfig 生成测试配置
func (env *TestEnvironment) GenerateTestConfig(prefix string) *VethPairConfig {
	timestamp := strconv.FormatInt(time.Now().UnixNano(), 10)
	name1 := fmt.Sprintf("%s-veth0-%s", prefix, timestamp[len(timestamp)-6:])
	name2 := fmt.Sprintf("%s-veth1-%s", prefix, timestamp[len(timestamp)-6:])

	return &VethPairConfig{
		Name1: name1,
		Name2: name2,
		MTU:   1500,
	}
}

// GenerateTestNamespaceConfig 生成测试命名空间配置
func (env *TestEnvironment) GenerateTestNamespaceConfig(prefix string) *NamespaceVethConfig {
	timestamp := strconv.FormatInt(time.Now().UnixNano(), 10)
	suffix := timestamp[len(timestamp)-6:]
	pairName := fmt.Sprintf("%s-ns-pair-%s", prefix, suffix)
	namespace := fmt.Sprintf("%s-test-ns-%s", prefix, suffix)
	iface1 := fmt.Sprintf("%s-host-%s", prefix, suffix)
	iface2 := fmt.Sprintf("%s-ns-%s", prefix, suffix)

	return &NamespaceVethConfig{
		PairName:       pairName,
		Namespace1:     "", // 主机命名空间
		Namespace2:     namespace,
		InterfaceName1: iface1,
		InterfaceName2: iface2,
		MTU:            1500,
		Network1: &NamespaceNetworkConfig{
			IPAddress: fmt.Sprintf("10.200.%s.1/30", suffix[len(suffix)-2:]),
		},
		Network2: &NamespaceNetworkConfig{
			IPAddress: fmt.Sprintf("10.200.%s.2/30", suffix[len(suffix)-2:]),
			Gateway:   fmt.Sprintf("10.200.%s.1", suffix[len(suffix)-2:]),
		},
	}
}

// ListActiveVethInterfaces 列出活跃的veth接口
func (env *TestEnvironment) ListActiveVethInterfaces() ([]string, error) {
	cmd := exec.Command("ip", "link", "show", "type", "veth")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("列出veth接口失败: %w", err)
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

// CheckForLeakedResources 检查泄漏的资源
func (env *TestEnvironment) CheckForLeakedResources() error {
	// 检查泄漏的veth接口
	interfaces, err := env.ListActiveVethInterfaces()
	if err != nil {
		return fmt.Errorf("检查veth接口失败: %w", err)
	}

	var leakedInterfaces []string
	for _, iface := range interfaces {
		if strings.Contains(iface, "test-") {
			leakedInterfaces = append(leakedInterfaces, iface)
		}
	}

	if len(leakedInterfaces) > 0 {
		env.t.Logf("发现泄漏的测试veth接口: %v", leakedInterfaces)
	}

	// 检查泄漏的命名空间
	cmd := exec.Command("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("检查命名空间失败: %w", err)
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
		env.t.Logf("发现泄漏的测试命名空间: %v", leakedNamespaces)
	}

	return nil
}

// isRootUser 检查是否为root用户
func isRootUser() bool {
	return os.Geteuid() == 0
}

// interfaceExists 检查接口是否存在
func interfaceExists(name string) bool {
	cmd := exec.Command("ip", "link", "show", name)
	return cmd.Run() == nil
}

// interfaceExistsInNamespace 检查接口是否在指定命名空间中存在
func interfaceExistsInNamespace(name, namespace string) bool {
	cmd := exec.Command("ip", "netns", "exec", namespace, "ip", "link", "show", name)
	return cmd.Run() == nil
}
