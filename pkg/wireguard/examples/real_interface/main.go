package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"wg-manager/pkg/wireguard"
)

func main() {
	// 检查是否以root权限运行
	if os.Geteuid() != 0 {
		log.Fatal("此程序需要以root权限运行才能创建WireGuard接口")
	}

	fmt.Println("🚀 WireGuard 真实接口创建演示")
	fmt.Println("================================")

	// 创建临时目录
	tempDir := "/tmp/wireguard-real-demo"
	configDir := filepath.Join(tempDir, "configs")
	keyDir := filepath.Join(tempDir, "keys")

	os.MkdirAll(configDir, 0755)
	os.MkdirAll(keyDir, 0700)
	defer os.RemoveAll(tempDir)

	// 1. 创建管理器
	fmt.Println("\n1. 创建 WireGuard 管理器...")
	options := &wireguard.ManagerOptions{
		DefaultMTU:      1420,
		MetricsEnabled:  true,
		EventsEnabled:   true,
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

	// 启动管理器
	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		log.Fatalf("启动管理器失败: %v", err)
	}

	fmt.Println("✅ WireGuard 管理器启动成功")

	// 2. 创建配置管理器
	fmt.Println("\n2. 创建配置管理器...")
	configManager, err := wireguard.NewConfigManager(configDir)
	if err != nil {
		log.Fatalf("创建配置管理器失败: %v", err)
	}

	// 3. 创建服务器配置
	fmt.Println("\n3. 创建服务器配置...")
	serverConfig, err := configManager.CreateServerConfig("10.0.0.0/24", 51821)
	if err != nil {
		log.Fatalf("创建服务器配置失败: %v", err)
	}

	// 设置服务器接口名称和地址（使用唯一名称避免冲突）
	serverConfig.Name = "wg-demo"
	serverConfig.Address = []string{"10.0.0.1/24"}

	fmt.Printf("✅ 服务器配置创建完成\n")
	fmt.Printf("   接口名称: %s\n", serverConfig.Name)
	fmt.Printf("   服务器公钥: %s\n", serverConfig.PublicKey)
	fmt.Printf("   监听端口: %d\n", serverConfig.ListenPort)
	fmt.Printf("   网络地址: %s\n", serverConfig.Address[0])

	// 4. 创建真实的 WireGuard 接口
	fmt.Println("\n4. 创建真实的 WireGuard 接口...")
	device, err := manager.CreateDevice(ctx, serverConfig)
	if err != nil {
		log.Fatalf("创建WireGuard设备失败: %v", err)
	}

	fmt.Printf("✅ WireGuard 接口创建成功: %s\n", device.Name)

	// 5. 验证接口状态
	fmt.Println("\n5. 验证接口状态...")
	status, err := manager.GetDeviceStatus(ctx, serverConfig.Name)
	if err != nil {
		log.Printf("获取设备状态失败: %v", err)
	} else {
		fmt.Printf("✅ 设备状态获取成功\n")
		fmt.Printf("   设备名称: %s\n", status.Name)
		fmt.Printf("   设备状态: %s\n", status.State)
		fmt.Printf("   监听端口: %d\n", status.ListenPort)
		fmt.Printf("   公钥: %s\n", status.PublicKey)
		fmt.Printf("   Peer数量: %d\n", status.PeerCount)
	}

	// 6. 显示系统中的接口
	fmt.Println("\n6. 验证系统接口...")
	// 使用ip命令查看接口是否真的创建了
	fmt.Println("执行 'ip link show' 查看接口:")

	// 等待一会儿让用户看到结果
	fmt.Println("\n⏳ 接口将保持5秒钟，然后自动清理...")
	time.Sleep(10 * time.Second)

	// 7. 清理接口
	fmt.Println("\n7. 清理 WireGuard 接口...")
	err = manager.DeleteDevice(ctx, serverConfig.Name)
	if err != nil {
		log.Printf("删除设备失败: %v", err)
	} else {
		fmt.Printf("✅ WireGuard 接口 %s 已成功删除\n", serverConfig.Name)
	}

	fmt.Println("\n🎉 演示完成!")
	fmt.Println("\n💡 提示:")
	fmt.Println("   - 本演示实际在系统中创建了 WireGuard 接口")
	fmt.Println("   - 你可以在演示过程中使用 'ip link show' 命令查看接口")
	fmt.Println("   - 接口会在程序结束时自动清理")
}
