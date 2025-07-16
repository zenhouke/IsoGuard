package routing

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// IntegrationTestSuite 集成测试套件
type IntegrationTestSuite struct {
	suite.Suite
	manager          RouteManager
	forwardManager   ForwardManager
	namespaceManager NamespaceRouteManager
	ctx              context.Context
	cancel           context.CancelFunc
	isRoot           bool
}

// SetupSuite 在所有测试前运行
func (suite *IntegrationTestSuite) SetupSuite() {
	// 检查是否为root用户
	suite.isRoot = isRunningAsRoot()

	// 创建带超时的上下文
	suite.ctx, suite.cancel = context.WithTimeout(context.Background(), 30*time.Second)

	// 创建测试用的管理器选项
	options := &ManagerOptions{
		DefaultTable:      DefaultTable,
		MetricsInterval:   time.Second,
		EventBufferSize:   100,
		EnableIPv4Forward: false,
		EnableIPv6Forward: false,
		LogLevel:          "info",
	}

	// 创建路由管理器
	var err error
	suite.manager, err = NewRouteManager(options)
	suite.Require().NoError(err, "Failed to create route manager")

	// 获取子管理器
	suite.forwardManager = suite.manager.GetForwardManager()
	suite.Require().NotNil(suite.forwardManager, "Forward manager should not be nil")

	suite.namespaceManager = suite.manager.GetNamespaceManager()
	suite.Require().NotNil(suite.namespaceManager, "Namespace manager should not be nil")
}

// TearDownSuite 在所有测试后运行
func (suite *IntegrationTestSuite) TearDownSuite() {
	if suite.manager != nil {
		// 停止管理器（忽略"未运行"错误）
		if err := suite.manager.Shutdown(suite.ctx); err != nil {
			// 只记录非"未运行"的错误
			if !strings.Contains(err.Error(), "not running") {
				suite.T().Logf("Warning: failed to shutdown manager: %v", err)
			}
		}
	}

	if suite.cancel != nil {
		suite.cancel()
	}
}

// SetupTest 在每个测试前运行
func (suite *IntegrationTestSuite) SetupTest() {
	if !suite.isRoot {
		suite.T().Skip("Skipping integration test: requires root privileges")
	}
}

// TestCompleteWorkflow 测试完整的工作流程
func (suite *IntegrationTestSuite) TestCompleteWorkflow() {
	t := suite.T()

	// 1. 启动管理器
	err := suite.manager.Start(suite.ctx)
	require.NoError(t, err, "Failed to start route manager")

	// 2. 设置基本的系统转发
	err = suite.forwardManager.EnableIPv4Forward()
	require.NoError(t, err, "Failed to enable IPv4 forwarding")

	enabled, err := suite.forwardManager.IsIPv4ForwardEnabled()
	require.NoError(t, err, "Failed to check IPv4 forwarding status")
	assert.True(t, enabled, "IPv4 forwarding should be enabled")

	// 3. 添加测试路由
	testRoute := &RouteConfig{
		Destination: mustParseCIDR("192.168.100.0/24"),
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "lo", // 使用回环接口进行测试
		Table:       DefaultTable,
		Metric:      100,
	}

	err = suite.manager.AddRoute(suite.ctx, testRoute)
	require.NoError(t, err, "Failed to add test route")

	// 4. 验证路由是否添加成功
	routes, err := suite.manager.ListRoutes(suite.ctx, DefaultTable)
	require.NoError(t, err, "Failed to list routes")

	found := false
	for _, route := range routes {
		if route.Destination.String() == testRoute.Destination.String() {
			found = true
			assert.Equal(t, testRoute.Gateway.String(), route.Gateway.String())
			assert.Equal(t, testRoute.Interface, route.Interface)
			assert.Equal(t, testRoute.Table, route.Table)
			break
		}
	}
	assert.True(t, found, "Test route should be found in route list")

	// 5. 添加路由规则
	testRule := &RuleConfig{
		Priority:    1000,
		Source:      mustParseCIDR("192.168.1.0/24"),
		Destination: mustParseCIDR("192.168.100.0/24"),
		Table:       DefaultTable,
		Action:      RuleActionToTable,
		TOS:         0,
		FwMark:      0,
		FwMask:      0,
	}

	err = suite.manager.AddRule(suite.ctx, testRule)
	require.NoError(t, err, "Failed to add test rule")

	// 6. 验证规则是否添加成功
	rules, err := suite.manager.ListRules(suite.ctx)
	require.NoError(t, err, "Failed to list rules")

	ruleFound := false
	for _, rule := range rules {
		if rule.Priority == testRule.Priority &&
			rule.Source != nil && rule.Source.String() == testRule.Source.String() {
			ruleFound = true
			assert.Equal(t, testRule.Table, rule.Table)
			assert.Equal(t, testRule.Action, rule.Action)
			break
		}
	}
	assert.True(t, ruleFound, "Test rule should be found in rule list")

	// 7. 测试默认路由操作
	err = suite.manager.SetDefaultRoute(suite.ctx, "192.168.1.1", DefaultTable)
	require.NoError(t, err, "Failed to set default route")

	defaultRoute, err := suite.manager.GetDefaultRoute(suite.ctx, DefaultTable)
	if err == nil {
		assert.Equal(t, "192.168.1.1", defaultRoute.Gateway.String())
	}

	// 8. 清理测试路由和规则
	err = suite.manager.DeleteRoute(suite.ctx, testRoute)
	require.NoError(t, err, "Failed to delete test route")

	err = suite.manager.DeleteRule(suite.ctx, testRule)
	require.NoError(t, err, "Failed to delete test rule")

	err = suite.manager.DeleteDefaultRoute(suite.ctx, DefaultTable)
	require.NoError(t, err, "Failed to delete default route")

	// 9. 恢复转发设置
	err = suite.forwardManager.DisableIPv4Forward()
	require.NoError(t, err, "Failed to disable IPv4 forwarding")
}

// TestForwardingWorkflow 测试转发功能的完整工作流程
func (suite *IntegrationTestSuite) TestForwardingWorkflow() {
	t := suite.T()

	// 1. 测试IPv4转发控制
	err := suite.forwardManager.EnableIPv4Forward()
	require.NoError(t, err, "Failed to enable IPv4 forwarding")

	enabled, err := suite.forwardManager.IsIPv4ForwardEnabled()
	require.NoError(t, err, "Failed to check IPv4 forwarding status")
	assert.True(t, enabled, "IPv4 forwarding should be enabled")

	// 2. 测试IPv6转发控制
	err = suite.forwardManager.EnableIPv6Forward()
	require.NoError(t, err, "Failed to enable IPv6 forwarding")

	ipv6Enabled, err := suite.forwardManager.IsIPv6ForwardEnabled()
	require.NoError(t, err, "Failed to check IPv6 forwarding status")
	assert.True(t, ipv6Enabled, "IPv6 forwarding should be enabled")

	// 3. 测试端口转发配置
	portForwardConfig := &PortForwardConfig{
		Protocol:      "tcp",
		SourcePort:    8080,
		TargetAddress: "192.168.1.100",
		TargetPort:    80,
		Interface:     "lo",
		Comment:       "Test port forward",
	}

	err = suite.forwardManager.AddPortForward(portForwardConfig)
	require.NoError(t, err, "Failed to add port forward")

	// 4. 验证端口转发配置
	portForwards, err := suite.forwardManager.ListPortForwards()
	require.NoError(t, err, "Failed to list port forwards")

	portForwardFound := false
	for _, pf := range portForwards {
		if pf.SourcePort == portForwardConfig.SourcePort &&
			pf.TargetPort == portForwardConfig.TargetPort &&
			pf.Protocol == portForwardConfig.Protocol {
			portForwardFound = true
			assert.Equal(t, portForwardConfig.TargetAddress, pf.TargetAddress)
			break
		}
	}
	assert.True(t, portForwardFound, "Port forward should be found")

	// 5. 清理端口转发配置
	err = suite.forwardManager.DeletePortForward(portForwardConfig)
	require.NoError(t, err, "Failed to delete port forward")

	// 6. 恢复转发设置
	err = suite.forwardManager.DisableIPv4Forward()
	require.NoError(t, err, "Failed to disable IPv4 forwarding")

	err = suite.forwardManager.DisableIPv6Forward()
	require.NoError(t, err, "Failed to disable IPv6 forwarding")
}

// TestNamespaceWorkflow 测试命名空间路由的完整工作流程
func (suite *IntegrationTestSuite) TestNamespaceWorkflow() {
	t := suite.T()

	testNamespace := "test-ns-integration"

	// 注意：在实际环境中创建命名空间需要特殊权限
	// 这里主要测试API调用，实际的命名空间操作可能会失败

	// 1. 测试在命名空间中添加路由
	testRoute := &RouteConfig{
		Destination: mustParseCIDR("10.100.0.0/24"),
		Gateway:     net.ParseIP("10.0.0.1"),
		Interface:   "lo",
		Table:       DefaultTable,
		Metric:      200,
	}

	err := suite.namespaceManager.AddRouteInNamespace(suite.ctx, testNamespace, testRoute)
	// 命名空间可能不存在，所以这里允许失败
	if err != nil {
		t.Logf("Expected failure adding route to namespace (namespace may not exist): %v", err)
		assert.Contains(t, err.Error(), "namespace", "Error should mention namespace")
	}

	// 2. 测试在命名空间中添加规则
	testRule := &RuleConfig{
		Priority:    2000,
		Source:      mustParseCIDR("10.0.0.0/24"),
		Destination: mustParseCIDR("10.100.0.0/24"),
		Table:       DefaultTable,
		Action:      RuleActionToTable,
	}

	err = suite.namespaceManager.AddRuleInNamespace(suite.ctx, testNamespace, testRule)
	if err != nil {
		t.Logf("Expected failure adding rule to namespace: %v", err)
		assert.Contains(t, err.Error(), "namespace", "Error should mention namespace")
	}

	// 3. 测试命名空间间路由配置
	namespaceRouteConfig := &NamespaceRouteConfig{
		SourceNetwork: mustParseCIDR("10.200.1.0/30"),
		TargetNetwork: mustParseCIDR("10.200.0.0/24"),
		VethPair: VethPairConfig{
			Name1: "veth-test-0",
			Name2: "veth-test-1",
			IP1:   "10.200.1.1/30",
			IP2:   "10.200.1.2/30",
		},
		Routes: []RouteConfig{
			{
				Destination: mustParseCIDR("10.200.0.0/24"),
				Gateway:     net.ParseIP("10.200.1.2"),
				Interface:   "veth-test-0",
				Table:       DefaultTable,
			},
		},
	}

	err = suite.namespaceManager.CreateNamespaceRoute(suite.ctx, "default", testNamespace, namespaceRouteConfig)
	if err != nil {
		t.Logf("Expected failure creating namespace route: %v", err)
		assert.NotEmpty(t, err.Error(), "Error message should not be empty")
	}

	// 4. 测试列出命名空间路由
	namespaceRoutes, err := suite.namespaceManager.ListNamespaceRoutes(suite.ctx)
	require.NoError(t, err, "Failed to list namespace routes")
	assert.NotNil(t, namespaceRoutes, "Namespace routes list should not be nil")
}

// TestErrorHandlingAndRecovery 测试错误处理和恢复机制
func (suite *IntegrationTestSuite) TestErrorHandlingAndRecovery() {
	t := suite.T()

	// 1. 测试无效路由配置的错误处理
	invalidRoute := &RouteConfig{
		Destination: nil, // 无效的目标网络
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "invalid-interface",
		Table:       -1, // 无效的表号
	}

	err := suite.manager.AddRoute(suite.ctx, invalidRoute)
	assert.Error(t, err, "Should fail with invalid route config")
	assert.Contains(t, strings.ToLower(err.Error()), "destination", "Error should mention destination")

	// 2. 测试无效规则配置的错误处理
	invalidRule := &RuleConfig{
		Priority: -1, // 无效的优先级
		Source:   mustParseCIDR("192.168.1.0/24"),
		Table:    -1,              // 无效的表号
		Action:   RuleAction(999), // 无效的动作
	}

	err = suite.manager.AddRule(suite.ctx, invalidRule)
	assert.Error(t, err, "Should fail with invalid rule config")

	// 3. 测试重复添加相同路由的处理
	validRoute := &RouteConfig{
		Destination: mustParseCIDR("192.168.200.0/24"),
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "lo",
		Table:       DefaultTable,
		Metric:      300,
	}

	// 第一次添加应该成功
	err = suite.manager.AddRoute(suite.ctx, validRoute)
	require.NoError(t, err, "First add should succeed")

	// 第二次添加相同路由应该处理得当（可能成功也可能失败，取决于实现）
	err = suite.manager.AddRoute(suite.ctx, validRoute)
	if err != nil {
		t.Logf("Duplicate route add failed as expected: %v", err)
	}

	// 清理
	_ = suite.manager.DeleteRoute(suite.ctx, validRoute)

	// 4. 测试删除不存在的路由
	nonExistentRoute := &RouteConfig{
		Destination: mustParseCIDR("192.168.250.0/24"),
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "lo",
		Table:       DefaultTable,
	}

	err = suite.manager.DeleteRoute(suite.ctx, nonExistentRoute)
	if err != nil {
		t.Logf("Delete non-existent route failed as expected: %v", err)
	}
}

// TestConcurrentOperations 测试并发操作
func (suite *IntegrationTestSuite) TestConcurrentOperations() {
	t := suite.T()

	// 创建多个goroutine同时进行路由操作
	const numOperations = 5
	done := make(chan bool, numOperations)

	for i := 0; i < numOperations; i++ {
		go func(id int) {
			defer func() { done <- true }()

			// 创建唯一的路由配置
			route := &RouteConfig{
				Destination: mustParseCIDR(fmt.Sprintf("192.168.%d.0/24", 100+id)),
				Gateway:     net.ParseIP("192.168.1.1"),
				Interface:   "lo",
				Table:       DefaultTable,
				Metric:      400 + id,
			}

			// 添加路由
			err := suite.manager.AddRoute(suite.ctx, route)
			if err != nil {
				t.Logf("Concurrent add route %d failed: %v", id, err)
				return
			}

			// 短暂等待
			time.Sleep(10 * time.Millisecond)

			// 删除路由
			err = suite.manager.DeleteRoute(suite.ctx, route)
			if err != nil {
				t.Logf("Concurrent delete route %d failed: %v", id, err)
			}
		}(i)
	}

	// 等待所有操作完成
	for i := 0; i < numOperations; i++ {
		select {
		case <-done:
			// 操作完成
		case <-time.After(10 * time.Second):
			t.Error("Concurrent operation timed out")
		}
	}
}

// TestLifecycleManagement 测试生命周期管理
func (suite *IntegrationTestSuite) TestLifecycleManagement() {
	t := suite.T()

	// 创建新的管理器实例用于测试
	options := &ManagerOptions{
		DefaultTable:    DefaultTable,
		MetricsInterval: time.Second,
		EventBufferSize: 10,
	}

	manager, err := NewRouteManager(options)
	require.NoError(t, err, "Failed to create test manager")

	// 测试启动
	err = manager.Start(suite.ctx)
	require.NoError(t, err, "Failed to start manager")

	// 添加一些路由和规则
	testRoute := &RouteConfig{
		Destination: mustParseCIDR("192.168.201.0/24"),
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "lo",
		Table:       DefaultTable,
		Metric:      500,
	}

	err = manager.AddRoute(suite.ctx, testRoute)
	require.NoError(t, err, "Failed to add route during lifecycle test")

	// 测试停止
	err = manager.Stop(suite.ctx)
	require.NoError(t, err, "Failed to stop manager")

	// 测试关闭
	err = manager.Shutdown(suite.ctx)
	require.NoError(t, err, "Failed to shutdown manager")
}

// TestPerformanceBaseline 性能基准测试
func (suite *IntegrationTestSuite) TestPerformanceBaseline() {
	t := suite.T()

	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// 测试路由添加的性能
	start := time.Now()
	const numRoutes = 100

	for i := 0; i < numRoutes; i++ {
		route := &RouteConfig{
			Destination: mustParseCIDR(fmt.Sprintf("10.%d.0.0/24", i)),
			Gateway:     net.ParseIP("192.168.1.1"),
			Interface:   "lo",
			Table:       DefaultTable,
			Metric:      1000 + i,
		}

		err := suite.manager.AddRoute(suite.ctx, route)
		if err != nil {
			t.Logf("Performance test route add %d failed: %v", i, err)
		}
	}

	duration := time.Since(start)
	t.Logf("Added %d routes in %v (%.2f routes/sec)",
		numRoutes, duration, float64(numRoutes)/duration.Seconds())

	// 清理性能测试路由
	for i := 0; i < numRoutes; i++ {
		route := &RouteConfig{
			Destination: mustParseCIDR(fmt.Sprintf("10.%d.0.0/24", i)),
			Gateway:     net.ParseIP("192.168.1.1"),
			Interface:   "lo",
			Table:       DefaultTable,
			Metric:      1000 + i,
		}

		_ = suite.manager.DeleteRoute(suite.ctx, route)
	}
}

// TestIntegration 运行集成测试套件
func TestIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	suite.Run(t, new(IntegrationTestSuite))
}
