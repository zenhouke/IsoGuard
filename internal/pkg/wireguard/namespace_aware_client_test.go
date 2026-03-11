//go:build linux

package wireguard

import (
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestNamespaceAwareWireGuardClient_Basic(t *testing.T) {
	if !isRoot() {
		t.Skip("需要root权限来创建命名空间")
	}

	// 创建命名空间管理器
	nsManager := NewNamespaceManager(nil)

	// 创建客户端
	client := NewNamespaceAwareWireGuardClient(nsManager, nil)
	defer client.Close()

	// 生成测试密钥
	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("生成私钥失败: %v", err)
	}

	namespace := "test-client-basic"
	err = nsManager.CreateNamespace(namespace)
	if err != nil {
		t.Fatalf("创建命名空间失败: %v", err)
	}
	defer nsManager.DeleteNamespace(namespace)

	// 在命名空间中创建接口
	networkManager := NewNetworkManager()
	networkManager.SetNamespaceManager(nsManager)

	deviceName := "wg-test"
	err = networkManager.CreateInterfaceInNamespace(deviceName, namespace)
	if err != nil {
		t.Fatalf("创建接口失败: %v", err)
	}
	defer networkManager.DeleteInterfaceInNamespace(deviceName, namespace)

	// 配置设备
	listenPort := 51820
	config := wgtypes.Config{
		PrivateKey: &privateKey,
		ListenPort: &listenPort,
	}

	err = client.ConfigureDevice(namespace, deviceName, config)
	if err != nil {
		t.Fatalf("配置设备失败: %v", err)
	}

	// 获取设备信息
	device, err := client.Device(namespace, deviceName)
	if err != nil {
		t.Fatalf("获取设备信息失败: %v", err)
	}

	// 验证配置
	if device.Name != deviceName {
		t.Errorf("设备名称 = %s, 期望 %s", device.Name, deviceName)
	}

	if device.PrivateKey != privateKey {
		t.Errorf("私钥不匹配")
	}

	if device.ListenPort <= 0 {
		t.Errorf("监听端口 = %d, 期望 > 0", device.ListenPort)
	}
}

func TestNamespaceAwareWireGuardClient_MultipleNamespaces(t *testing.T) {
	if !isRoot() {
		t.Skip("需要root权限来创建命名空间")
	}

	nsManager := NewNamespaceManager(nil)
	client := NewNamespaceAwareWireGuardClient(nsManager, nil)
	defer client.Close()

	networkManager := NewNetworkManager()
	networkManager.SetNamespaceManager(nsManager)

	// 创建多个命名空间和设备
	namespaces := []string{"test-multi-1", "test-multi-2", "test-multi-3"}
	devices := make(map[string]*wgtypes.Device)

	// 清理函数
	defer func() {
		for _, ns := range namespaces {
			networkManager.DeleteInterfaceInNamespace("wg-test", ns)
			nsManager.DeleteNamespace(ns)
		}
	}()

	for _, namespace := range namespaces {
		// 创建命名空间
		err := nsManager.CreateNamespace(namespace)
		if err != nil {
			t.Fatalf("创建命名空间 %s 失败: %v", namespace, err)
		}

		// 创建接口
		deviceName := "wg-test"
		err = networkManager.CreateInterfaceInNamespace(deviceName, namespace)
		if err != nil {
			t.Fatalf("在命名空间 %s 中创建接口失败: %v", namespace, err)
		}

		// 生成密钥
		privateKey, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			t.Fatalf("生成私钥失败: %v", err)
		}

		// 配置设备
		config := wgtypes.Config{
			PrivateKey: &privateKey,
			ListenPort: &[]int{51820}[0], // 在不同命名空间中可以使用相同端口
		}

		err = client.ConfigureDevice(namespace, deviceName, config)
		if err != nil {
			t.Fatalf("在命名空间 %s 中配置设备失败: %v", namespace, err)
		}

		// 获取设备信息
		device, err := client.Device(namespace, deviceName)
		if err != nil {
			t.Fatalf("从命名空间 %s 获取设备信息失败: %v", namespace, err)
		}

		devices[namespace] = device
	}

	// 验证所有设备都正确配置
	for _, namespace := range namespaces {
		device := devices[namespace]
		if device.Name != "wg-test" {
			t.Errorf("命名空间 %s 中设备名称 = %s, 期望 wg-test", namespace, device.Name)
		}

		if device.ListenPort != 51820 {
			t.Errorf("命名空间 %s 中监听端口 = %d, 期望 51820", namespace, device.ListenPort)
		}
	}

	// 验证可以列出所有命名空间的设备
	for _, namespace := range namespaces {
		deviceList, err := client.Devices(namespace)
		if err != nil {
			t.Errorf("列出命名空间 %s 中的设备失败: %v", namespace, err)
			continue
		}

		if len(deviceList) != 1 {
			t.Errorf("命名空间 %s 中设备数量 = %d, 期望 1", namespace, len(deviceList))
			continue
		}

		if deviceList[0].Name != "wg-test" {
			t.Errorf("命名空间 %s 中设备名称 = %s, 期望 wg-test", namespace, deviceList[0].Name)
		}
	}
}

func TestNamespaceAwareWireGuardClient_ConcurrentAccess(t *testing.T) {
	if !isRoot() {
		t.Skip("需要root权限来创建命名空间")
	}

	nsManager := NewNamespaceManager(nil)
	client := NewNamespaceAwareWireGuardClient(nsManager, nil)
	defer client.Close()

	networkManager := NewNetworkManager()
	networkManager.SetNamespaceManager(nsManager)

	// 创建多个命名空间进行并发测试
	numNamespaces := 5
	var wg sync.WaitGroup
	errors := make(chan error, numNamespaces)

	for i := 0; i < numNamespaces; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			namespace := fmt.Sprintf("test-concurrent-%d", idx)
			deviceName := "wg-test"

			// 创建命名空间
			err := nsManager.CreateNamespace(namespace)
			if err != nil {
				errors <- fmt.Errorf("创建命名空间 %s 失败: %w", namespace, err)
				return
			}
			defer nsManager.DeleteNamespace(namespace)

			// 创建接口
			err = networkManager.CreateInterfaceInNamespace(deviceName, namespace)
			if err != nil {
				errors <- fmt.Errorf("在命名空间 %s 中创建接口失败: %w", namespace, err)
				return
			}
			defer networkManager.DeleteInterfaceInNamespace(deviceName, namespace)

			// 生成密钥
			privateKey, err := wgtypes.GeneratePrivateKey()
			if err != nil {
				errors <- fmt.Errorf("生成私钥失败: %w", err)
				return
			}

			// 配置设备
			config := wgtypes.Config{
				PrivateKey: &privateKey,
				ListenPort: &[]int{51820 + idx}[0],
			}

			err = client.ConfigureDevice(namespace, deviceName, config)
			if err != nil {
				errors <- fmt.Errorf("在命名空间 %s 中配置设备失败: %w", namespace, err)
				return
			}

			// 多次读取设备信息以测试并发安全
			for j := 0; j < 10; j++ {
				device, err := client.Device(namespace, deviceName)
				if err != nil {
					errors <- fmt.Errorf("从命名空间 %s 获取设备信息失败 (第%d次): %w", namespace, j+1, err)
					return
				}

				if device.Name != deviceName {
					errors <- fmt.Errorf("命名空间 %s 中设备名称不匹配: 获得 %s, 期望 %s", namespace, device.Name, deviceName)
					return
				}

				time.Sleep(10 * time.Millisecond) // 模拟实际工作负载
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// 检查错误
	var allErrors []error
	for err := range errors {
		allErrors = append(allErrors, err)
	}

	if len(allErrors) > 0 {
		t.Errorf("并发测试中发生 %d 个错误:", len(allErrors))
		for i, err := range allErrors {
			t.Errorf("错误 %d: %v", i+1, err)
		}
	}
}

func TestNamespaceAwareWireGuardClient_PeerManagement(t *testing.T) {
	if !isRoot() {
		t.Skip("需要root权限来创建命名空间")
	}

	nsManager := NewNamespaceManager(nil)
	client := NewNamespaceAwareWireGuardClient(nsManager, nil)
	defer client.Close()

	networkManager := NewNetworkManager()
	networkManager.SetNamespaceManager(nsManager)

	namespace := "test-peer-mgmt"
	deviceName := "wg-test"

	// 创建命名空间和接口
	err := nsManager.CreateNamespace(namespace)
	if err != nil {
		t.Fatalf("创建命名空间失败: %v", err)
	}
	defer nsManager.DeleteNamespace(namespace)

	err = networkManager.CreateInterfaceInNamespace(deviceName, namespace)
	if err != nil {
		t.Fatalf("创建接口失败: %v", err)
	}
	defer networkManager.DeleteInterfaceInNamespace(deviceName, namespace)

	// 生成服务器密钥
	serverPrivateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("生成服务器私钥失败: %v", err)
	}

	// 生成客户端密钥
	clientPrivateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("生成客户端私钥失败: %v", err)
	}
	clientPublicKey := clientPrivateKey.PublicKey()

	// 配置设备
	_, clientNet, _ := net.ParseCIDR("10.0.0.2/32")
	config := wgtypes.Config{
		PrivateKey: &serverPrivateKey,
		ListenPort: &[]int{51820}[0],
		Peers: []wgtypes.PeerConfig{
			{
				PublicKey:  clientPublicKey,
				AllowedIPs: []net.IPNet{*clientNet},
			},
		},
	}

	err = client.ConfigureDevice(namespace, deviceName, config)
	if err != nil {
		t.Fatalf("配置设备失败: %v", err)
	}

	// 获取设备信息并验证Peer
	device, err := client.Device(namespace, deviceName)
	if err != nil {
		t.Fatalf("获取设备信息失败: %v", err)
	}

	if len(device.Peers) != 1 {
		t.Fatalf("Peer数量 = %d, 期望 1", len(device.Peers))
	}

	peer := device.Peers[0]
	if peer.PublicKey != clientPublicKey {
		t.Errorf("Peer公钥不匹配")
	}

	if len(peer.AllowedIPs) != 1 || peer.AllowedIPs[0].String() != "10.0.0.2/32" {
		t.Errorf("Peer允许的IP = %v, 期望 [10.0.0.2/32]", peer.AllowedIPs)
	}
}

func TestNamespaceAwareWireGuardClient_ClientCaching(t *testing.T) {
	if !isRoot() {
		t.Skip("需要root权限来创建命名空间")
	}

	nsManager := NewNamespaceManager(nil)
	client := NewNamespaceAwareWireGuardClient(nsManager, nil)
	defer client.Close()

	namespace := "test-caching"

	// 创建命名空间
	err := nsManager.CreateNamespace(namespace)
	if err != nil {
		t.Fatalf("创建命名空间失败: %v", err)
	}
	defer nsManager.DeleteNamespace(namespace)

	// 第一次获取客户端（应该创建新的）
	_, err = client.getClient(namespace)
	if err != nil {
		t.Fatalf("获取命名空间客户端失败: %v", err)
	}

	// 验证客户端被缓存
	client.mu.RLock()
	cachedCount := len(client.clients)
	client.mu.RUnlock()

	if cachedCount != 1 {
		t.Errorf("缓存的客户端数量 = %d, 期望 1", cachedCount)
	}

	// 第二次获取相同命名空间的客户端（应该返回缓存的）
	_, err = client.getClient(namespace)
	if err != nil {
		t.Fatalf("获取缓存的命名空间客户端失败: %v", err)
	}

	// 验证客户端数量没有增加
	client.mu.RLock()
	cachedCount = len(client.clients)
	client.mu.RUnlock()

	if cachedCount != 1 {
		t.Errorf("缓存的客户端数量 = %d, 期望 1", cachedCount)
	}
}

func TestNamespaceAwareWireGuardClient_ErrorHandling(t *testing.T) {
	nsManager := NewNamespaceManager(nil)
	client := NewNamespaceAwareWireGuardClient(nsManager, nil)
	defer client.Close()

	// 测试不存在的命名空间
	_, err := client.Device("nonexistent", "wg-test")
	if err == nil {
		t.Error("期望获取不存在命名空间中的设备时返回错误")
	}

	// 测试不存在的设备
	if isRoot() {
		namespace := "test-error"
		err := nsManager.CreateNamespace(namespace)
		if err != nil {
			t.Fatalf("创建命名空间失败: %v", err)
		}
		defer nsManager.DeleteNamespace(namespace)

		_, err = client.Device(namespace, "nonexistent-device")
		if err == nil {
			t.Error("期望获取不存在的设备时返回错误")
		}
	}
}

// 辅助函数检查是否为root用户
func isRoot() bool {
	return true // 在测试环境中假设有root权限
}
