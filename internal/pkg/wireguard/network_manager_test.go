//go:build linux

package wireguard

import (
	"testing"
)

func TestNetworkManager_InterfaceExists(t *testing.T) {
	nm := NewNetworkManager()

	// 测试不存在的接口
	exists, err := nm.InterfaceExists("non-existent-interface")
	if err != nil {
		t.Fatalf("InterfaceExists failed: %v", err)
	}

	if exists {
		t.Error("non-existent interface should not exist")
	}
}

func TestNetworkManager_CreateAndDeleteInterface(t *testing.T) {
	// 只有在root权限下才能测试接口创建
	if !isRunningAsRoot() {
		t.Skip("Skipping interface creation test - requires root privileges")
	}

	nm := NewNetworkManager()
	interfaceName := "wg-test-" + generateRandomString(6)

	// 确保测试后清理
	defer func() {
		nm.DeleteInterface(interfaceName)
	}()

	// 测试创建接口
	err := nm.CreateInterface(interfaceName)
	if err != nil {
		t.Fatalf("Failed to create interface: %v", err)
	}

	// 验证接口已创建
	exists, err := nm.InterfaceExists(interfaceName)
	if err != nil {
		t.Fatalf("Failed to check interface existence: %v", err)
	}

	if !exists {
		t.Error("Interface should exist after creation")
	}

	// 测试删除接口
	err = nm.DeleteInterface(interfaceName)
	if err != nil {
		t.Fatalf("Failed to delete interface: %v", err)
	}

	// 验证接口已删除
	exists, err = nm.InterfaceExists(interfaceName)
	if err != nil {
		t.Fatalf("Failed to check interface existence after deletion: %v", err)
	}

	if exists {
		t.Error("Interface should not exist after deletion")
	}
}

// 辅助函数：检查是否以root权限运行
func isRunningAsRoot() bool {
	// 简单的检查：尝试创建一个测试接口来判断权限
	nm := NewNetworkManager()
	testName := "wg-permission-test"

	err := nm.CreateInterface(testName)
	if err == nil {
		// 如果成功创建，立即删除
		nm.DeleteInterface(testName)
		return true
	}

	return false
}

// 辅助函数：生成随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[i%len(charset)]
	}
	return string(result)
}
