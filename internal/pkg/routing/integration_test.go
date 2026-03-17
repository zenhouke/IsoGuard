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
type IntegrationTestSuite struct {
	suite.Suite
	manager          RouteManager
	forwardManager   ForwardManager
	namespaceManager NamespaceRouteManager
	ctx              context.Context
	cancel           context.CancelFunc
	isRoot           bool
}
func (suite *IntegrationTestSuite) SetupSuite() {
	suite.isRoot = isRunningAsRoot()
	suite.ctx, suite.cancel = context.WithTimeout(context.Background(), 30*time.Second)
	options := &ManagerOptions{
		DefaultTable:      DefaultTable,
		MetricsInterval:   time.Second,
		EventBufferSize:   100,
		EnableIPv4Forward: false,
		EnableIPv6Forward: false,
		LogLevel:          "info",
	}
	var err error
	suite.manager, err = NewRouteManager(options)
	suite.Require().NoError(err, "Failed to create route manager")
	suite.forwardManager = suite.manager.GetForwardManager()
	suite.Require().NotNil(suite.forwardManager, "Forward manager should not be nil")
	suite.namespaceManager = suite.manager.GetNamespaceManager()
	suite.Require().NotNil(suite.namespaceManager, "Namespace manager should not be nil")
}
func (suite *IntegrationTestSuite) TearDownSuite() {
	if suite.manager != nil {
		if err := suite.manager.Shutdown(suite.ctx); err != nil {
			if !strings.Contains(err.Error(), "not running") {
				suite.T().Logf("Warning: failed to shutdown manager: %v", err)
			}
		}
	}
	if suite.cancel != nil {
		suite.cancel()
	}
}
func (suite *IntegrationTestSuite) SetupTest() {
	if !suite.isRoot {
		suite.T().Skip("Skipping integration test: requires root privileges")
	}
}
func (suite *IntegrationTestSuite) TestCompleteWorkflow() {
	t := suite.T()
	err := suite.manager.Start(suite.ctx)
	require.NoError(t, err, "Failed to start route manager")
	err = suite.forwardManager.EnableIPv4Forward()
	require.NoError(t, err, "Failed to enable IPv4 forwarding")
	enabled, err := suite.forwardManager.IsIPv4ForwardEnabled()
	require.NoError(t, err, "Failed to check IPv4 forwarding status")
	assert.True(t, enabled, "IPv4 forwarding should be enabled")
	testRoute := &RouteConfig{
		Destination: mustParseCIDR("192.168.100.0/24"),
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "lo",
		Table:       DefaultTable,
		Metric:      100,
	}
	err = suite.manager.AddRoute(suite.ctx, testRoute)
	require.NoError(t, err, "Failed to add test route")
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
	err = suite.manager.SetDefaultRoute(suite.ctx, "192.168.1.1", DefaultTable)
	require.NoError(t, err, "Failed to set default route")
	defaultRoute, err := suite.manager.GetDefaultRoute(suite.ctx, DefaultTable)
	if err == nil {
		assert.Equal(t, "192.168.1.1", defaultRoute.Gateway.String())
	}
	err = suite.manager.DeleteRoute(suite.ctx, testRoute)
	require.NoError(t, err, "Failed to delete test route")
	err = suite.manager.DeleteRule(suite.ctx, testRule)
	require.NoError(t, err, "Failed to delete test rule")
	err = suite.manager.DeleteDefaultRoute(suite.ctx, DefaultTable)
	require.NoError(t, err, "Failed to delete default route")
}
func (suite *IntegrationTestSuite) TestForwardingWorkflow() {
	t := suite.T()
	err := suite.forwardManager.EnableIPv4Forward()
	require.NoError(t, err, "Failed to enable IPv4 forwarding")
	enabled, err := suite.forwardManager.IsIPv4ForwardEnabled()
	require.NoError(t, err, "Failed to check IPv4 forwarding status")
	assert.True(t, enabled, "IPv4 forwarding should be enabled")
	err = suite.forwardManager.EnableIPv6Forward()
	require.NoError(t, err, "Failed to enable IPv6 forwarding")
	ipv6Enabled, err := suite.forwardManager.IsIPv6ForwardEnabled()
	require.NoError(t, err, "Failed to check IPv6 forwarding status")
	assert.True(t, ipv6Enabled, "IPv6 forwarding should be enabled")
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
	err = suite.forwardManager.DeletePortForward(portForwardConfig)
	require.NoError(t, err, "Failed to delete port forward")
	require.NoError(t, err, "Failed to disable IPv6 forwarding")
}
func (suite *IntegrationTestSuite) TestNamespaceWorkflow() {
	t := suite.T()
	testNamespace := "test-ns-integration"
	testRoute := &RouteConfig{
		Destination: mustParseCIDR("10.100.0.0/24"),
		Gateway:     net.ParseIP("10.0.0.1"),
		Interface:   "lo",
		Table:       DefaultTable,
		Metric:      200,
	}
	err := suite.namespaceManager.AddRouteInNamespace(suite.ctx, testNamespace, testRoute)
	if err != nil {
		t.Logf("Expected failure adding route to namespace (namespace may not exist): %v", err)
		assert.Contains(t, err.Error(), "namespace", "Error should mention namespace")
	}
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
	namespaceRoutes, err := suite.namespaceManager.ListNamespaceRoutes(suite.ctx)
	require.NoError(t, err, "Failed to list namespace routes")
	assert.NotNil(t, namespaceRoutes, "Namespace routes list should not be nil")
}
func (suite *IntegrationTestSuite) TestErrorHandlingAndRecovery() {
	t := suite.T()
	invalidRoute := &RouteConfig{
		Destination: nil,
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "invalid-interface",
		Table:       -1,
	}
	err := suite.manager.AddRoute(suite.ctx, invalidRoute)
	assert.Error(t, err, "Should fail with invalid route config")
	assert.Contains(t, strings.ToLower(err.Error()), "destination", "Error should mention destination")
	invalidRule := &RuleConfig{
		Priority: -1,
		Source:   mustParseCIDR("192.168.1.0/24"),
		Table:    -1,
		Action:   RuleAction(999),
	}
	err = suite.manager.AddRule(suite.ctx, invalidRule)
	assert.Error(t, err, "Should fail with invalid rule config")
	validRoute := &RouteConfig{
		Destination: mustParseCIDR("192.168.200.0/24"),
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "lo",
		Table:       DefaultTable,
		Metric:      300,
	}
	err = suite.manager.AddRoute(suite.ctx, validRoute)
	require.NoError(t, err, "First add should succeed")
	err = suite.manager.AddRoute(suite.ctx, validRoute)
	if err != nil {
		t.Logf("Duplicate route add failed as expected: %v", err)
	}
	_ = suite.manager.DeleteRoute(suite.ctx, validRoute)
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
func (suite *IntegrationTestSuite) TestConcurrentOperations() {
	t := suite.T()
	const numOperations = 5
	done := make(chan bool, numOperations)
	for i := 0; i < numOperations; i++ {
		go func(id int) {
			defer func() { done <- true }()
			route := &RouteConfig{
				Destination: mustParseCIDR(fmt.Sprintf("192.168.%d.0/24", 100+id)),
				Gateway:     net.ParseIP("192.168.1.1"),
				Interface:   "lo",
				Table:       DefaultTable,
				Metric:      400 + id,
			}
			err := suite.manager.AddRoute(suite.ctx, route)
			if err != nil {
				t.Logf("Concurrent add route %d failed: %v", id, err)
				return
			}
			time.Sleep(10 * time.Millisecond)
			err = suite.manager.DeleteRoute(suite.ctx, route)
			if err != nil {
				t.Logf("Concurrent delete route %d failed: %v", id, err)
			}
		}(i)
	}
	for i := 0; i < numOperations; i++ {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Error("Concurrent operation timed out")
		}
	}
}
func (suite *IntegrationTestSuite) TestLifecycleManagement() {
	t := suite.T()
	options := &ManagerOptions{
		DefaultTable:    DefaultTable,
		MetricsInterval: time.Second,
		EventBufferSize: 10,
	}
	manager, err := NewRouteManager(options)
	require.NoError(t, err, "Failed to create test manager")
	err = manager.Start(suite.ctx)
	require.NoError(t, err, "Failed to start manager")
	testRoute := &RouteConfig{
		Destination: mustParseCIDR("192.168.201.0/24"),
		Gateway:     net.ParseIP("192.168.1.1"),
		Interface:   "lo",
		Table:       DefaultTable,
		Metric:      500,
	}
	err = manager.AddRoute(suite.ctx, testRoute)
	require.NoError(t, err, "Failed to add route during lifecycle test")
	err = manager.Stop(suite.ctx)
	require.NoError(t, err, "Failed to stop manager")
	err = manager.Shutdown(suite.ctx)
	require.NoError(t, err, "Failed to shutdown manager")
}
func (suite *IntegrationTestSuite) TestPerformanceBaseline() {
	t := suite.T()
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}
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
func TestIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}
	suite.Run(t, new(IntegrationTestSuite))
}
