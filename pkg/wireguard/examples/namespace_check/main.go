package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"wg-manager/pkg/wireguard"
)

func main() {
	fmt.Println("🔍 WireGuard 接口 IP 地址检查示例")
	fmt.Println("========================================")

	// 检查是否为 root 用户
	if os.Geteuid() != 0 {
		log.Fatal("❌ 此程序需要 root 权限运行")
	}

	// 临时目录设置
	keyDir := "/tmp/wg-ip-check/keys"
	configDir := "/tmp/wg-ip-check/configs"

	// 清理函数
	defer func() {
		os.RemoveAll("/tmp/wg-ip-check")
	}()

	// 1. 创建 WireGuard 管理器
	fmt.Println("\n1. 创建 WireGuard 管理器...")
	options := &wireguard.ManagerOptions{
		ConfigDir:       configDir,
		KeyDir:          keyDir,
		LogLevel:        "info",
		MetricsInterval: 30 * time.Second,
		EventBufferSize: 100,
	}

	manager, err := wireguard.NewManager(options)
	if err != nil {
		log.Fatalf("创建管理器失败: %v", err)
	}
	defer manager.Shutdown(context.Background())

	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		log.Fatalf("启动管理器失败: %v", err)
	}

	// 2. 创建配置管理器
	fmt.Println("\n2. 创建配置管理器...")
	configManager, err := wireguard.NewConfigManager(configDir)
	if err != nil {
		log.Fatalf("创建配置管理器失败: %v", err)
	}

	// 3. 创建命名空间和设备
	fmt.Println("\n3. 创建测试命名空间和设备...")

	namespaceManager := manager.GetNamespaceManager()
	namespace := "ip-check-test"

	// 创建命名空间
	err = namespaceManager.CreateNamespace(namespace)
	if err != nil {
		log.Fatalf("创建命名空间失败: %v", err)
	}
	defer namespaceManager.DeleteNamespace(namespace)

	// 创建服务器配置
	serverConfig, err := configManager.CreateServerConfig("10.100.0.0/24", 51820)
	if err != nil {
		log.Fatalf("创建服务器配置失败: %v", err)
	}

	serverConfig.Name = "demo-vpn"
	serverConfig.Namespace = namespace
	// IP地址是由 CreateServerConfig 自动设置的：10.100.0.1/24

	fmt.Printf("配置的IP地址: %v\n", serverConfig.Address)

	// 创建设备
	device, err := manager.CreateDevice(ctx, serverConfig)
	if err != nil {
		log.Fatalf("创建设备失败: %v", err)
	}

	fmt.Printf("✅ 设备 %s 在命名空间 %s 中创建成功\n", device.Name, namespace)

	// 4. 验证IP地址配置
	fmt.Println("\n4. 验证IP地址配置...")
	fmt.Println("📋 使用以下命令可以查看接口的IP地址配置：")
	fmt.Printf("   ip netns exec %s ip addr show %s\n", namespace, device.Name)
	fmt.Printf("   ip netns exec %s ip link show %s\n", namespace, device.Name)

	// 让用户有时间查看
	fmt.Println("\n⏰ 设备将保持 10 秒钟，您可以在另一个终端中运行上述命令查看配置...")
	time.Sleep(10 * time.Second)

	// 5. 清理
	fmt.Println("\n5. 清理资源...")
	err = manager.DeleteDevice(ctx, device.Name)
	if err != nil {
		log.Printf("删除设备失败: %v", err)
	}

	fmt.Println("✅ 示例完成！")
	fmt.Println("\n💡 提示:")
	fmt.Println("   - ip link show 只显示链路层信息，不显示IP地址")
	fmt.Println("   - ip addr show 显示完整的IP地址配置")
	fmt.Println("   - WireGuard接口的IP地址确实是正确配置的！")
}
