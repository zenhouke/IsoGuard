package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"wg-manager/pkg/veth"
)

func main() {
	fmt.Println("🚀 简单的 Veth 接口管理示例")
	fmt.Println(strings.Repeat("=", 50))

	// 检查权限
	if os.Geteuid() != 0 {
		log.Fatal("❌ 此示例需要root权限才能运行")
	}

	// 创建veth管理器
	manager, err := veth.NewVethManager(veth.DefaultManagerOptions())
	if err != nil {
		log.Fatalf("❌ 创建veth管理器失败: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动管理器
	if err := manager.Start(ctx); err != nil {
		log.Fatalf("❌ 启动veth管理器失败: %v", err)
	}
	defer manager.Stop(ctx)

	fmt.Println("✅ Veth管理器启动成功")

	// 示例1: 创建简单的veth对
	if err := demonstrateSimpleVethPair(ctx, manager); err != nil {
		log.Printf("⚠️  简单veth对示例失败: %v", err)
	}

	// 示例2: 创建命名空间veth对
	if err := demonstrateNamespaceVethPair(ctx, manager); err != nil {
		log.Printf("⚠️  命名空间veth对示例失败: %v", err)
	}

	// 等待中断信号
	fmt.Println("\n🔄 示例运行中，按 Ctrl+C 退出...")
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n🧹 正在清理资源...")
	// manager.Cleanup(ctx)
	fmt.Println("✅ 示例程序结束")
}

// demonstrateSimpleVethPair 演示简单的veth对操作
func demonstrateSimpleVethPair(ctx context.Context, manager veth.VethManager) error {
	fmt.Println("\n📋 示例1: 简单的veth对操作")
	fmt.Println(strings.Repeat("-", 30))

	// 创建veth对配置
	config := &veth.VethPairConfig{
		Name1:       "veth-demo1",
		Name2:       "veth-demo2",
		MTU:         1500,
		Description: "演示用的veth对",
		Interface1: &veth.VethInterfaceConfig{
			IPAddresses: []string{"10.1.1.1/30"},
			Up:          true,
		},
		Interface2: &veth.VethInterfaceConfig{
			IPAddresses: []string{"10.1.1.2/30"},
			Up:          true,
		},
	}

	fmt.Printf("1. 创建veth对: %s <-> %s\n", config.Name1, config.Name2)

	// 创建veth对
	vethPair, err := manager.CreateVethPair(ctx, config)
	if err != nil {
		return fmt.Errorf("创建veth对失败: %w", err)
	}

	fmt.Printf("   ✅ veth对创建成功 (ID: %s)\n", vethPair.ID)

	// 检查veth对状态
	fmt.Println("2. 检查veth对状态:")

	status1, err := manager.GetVethStatus(ctx, config.Name1)
	if err == nil {
		fmt.Printf("   %s: %s (%s)\n", status1.Name, status1.Interface.State, strings.Join(status1.Interface.IPAddresses, ","))
	}

	status2, err := manager.GetVethStatus(ctx, config.Name2)
	if err == nil {
		fmt.Printf("   %s: %s (%s)\n", status2.Name, status2.Interface.State, strings.Join(status2.Interface.IPAddresses, ","))
	}

	// 检查连通性
	fmt.Println("3. 检查veth对连通性:")
	connected, err := manager.IsVethPairConnected(ctx, config.Name1, config.Name2)
	if err != nil {
		fmt.Printf("   ⚠️  连通性检查失败: %v\n", err)
	} else {
		if connected {
			fmt.Println("   ✅ veth对已正确连接")
		} else {
			fmt.Println("   ❌ veth对未连接")
		}
	}

	// 等待一下，让用户观察
	time.Sleep(2 * time.Second)

	// 删除veth对
	fmt.Println("4. 删除veth对:")
	if err := manager.DeleteVethPair(ctx, config.Name1); err != nil {
		return fmt.Errorf("删除veth对失败: %w", err)
	}
	fmt.Println("   ✅ veth对删除成功")

	return nil
}

// demonstrateNamespaceVethPair 演示命名空间veth对操作
func demonstrateNamespaceVethPair(ctx context.Context, manager veth.VethManager) error {
	fmt.Println("\n📋 示例2: 命名空间veth对操作")
	fmt.Println(strings.Repeat("-", 30))

	// 创建命名空间veth配置
	config := &veth.NamespaceVethConfig{
		PairName:       "demo-ns-veth",
		Namespace1:     "",             // 主机命名空间
		Namespace2:     "demo-test-ns", // 测试命名空间
		InterfaceName1: "veth-host",
		InterfaceName2: "veth-ns",
		MTU:            1500,
		Network1: &veth.NamespaceNetworkConfig{
			IPAddress: "10.2.1.1/30",
		},
		Network2: &veth.NamespaceNetworkConfig{
			IPAddress: "10.2.1.2/30",
			Gateway:   "10.2.1.1",
		},
		Description: "主机与命名空间间的veth连接",
	}

	fmt.Printf("1. 创建命名空间: %s\n", config.Namespace2)

	// 先创建命名空间（这里简化，实际应该有专门的命名空间管理）
	if err := createNamespace(config.Namespace2); err != nil {
		return fmt.Errorf("创建命名空间失败: %w", err)
	}
	// defer deleteNamespace(config.Namespace2) // 清理命名空间

	fmt.Printf("   ✅ 命名空间 %s 创建成功\n", config.Namespace2)

	fmt.Printf("2. 创建命名空间veth对: %s (%s) <-> %s (%s)\n",
		config.InterfaceName1, config.Namespace1,
		config.InterfaceName2, config.Namespace2)

	// 创建命名空间veth对
	namespacePair, err := manager.CreateVethPairInNamespaces(ctx, config)
	if err != nil {
		return fmt.Errorf("创建命名空间veth对失败: %w", err)
	}

	fmt.Printf("   ✅ 命名空间veth对创建成功 (ID: %s)\n", namespacePair.ID)

	// 显示接口状态
	fmt.Println("3. 检查接口状态:")
	if namespacePair.Interface1 != nil {
		fmt.Printf("   主机侧: %s (%s) - %s\n",
			namespacePair.Interface1.Name,
			namespacePair.Interface1.State,
			strings.Join(namespacePair.Interface1.IPAddresses, ","))
	}
	if namespacePair.Interface2 != nil {
		fmt.Printf("   命名空间侧: %s (%s) - %s\n",
			namespacePair.Interface2.Name,
			namespacePair.Interface2.State,
			strings.Join(namespacePair.Interface2.IPAddresses, ","))
	}

	// 测试连通性（通过ping）
	fmt.Println("4. 测试连通性:")
	if err := testNamespaceConnectivity(config.Namespace2, "10.2.1.1"); err != nil {
		fmt.Printf("   ⚠️  连通性测试失败: %v\n", err)
	} else {
		fmt.Println("   ✅ 命名空间连通性正常")
	}

	// 等待一下
	// time.Sleep(2 * time.Second)

	// 删除命名空间veth对
	// fmt.Println("5. 删除命名空间veth对:")
	// if err := manager.DeleteNamespaceVethPair(ctx, namespacePair.ID); err != nil {
	// 	return fmt.Errorf("删除命名空间veth对失败: %w", err)
	// }
	// fmt.Println("   ✅ 命名空间veth对删除成功")

	return nil
}

// 辅助函数

// createNamespace 创建命名空间
func createNamespace(name string) error {
	cmd := fmt.Sprintf("ip netns add %s", name)
	return runCommand(cmd)
}

// deleteNamespace 删除命名空间
func deleteNamespace(name string) error {
	cmd := fmt.Sprintf("ip netns delete %s", name)
	return runCommand(cmd)
}

// testNamespaceConnectivity 测试命名空间连通性
func testNamespaceConnectivity(namespace, targetIP string) error {
	cmd := fmt.Sprintf("ip netns exec %s ping -c 1 -W 1 %s", namespace, targetIP)
	return runCommand(cmd)
}

// runCommand 执行命令
func runCommand(cmd string) error {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return fmt.Errorf("空命令")
	}

	var command *exec.Cmd
	if len(parts) == 1 {
		command = exec.Command(parts[0])
	} else {
		command = exec.Command(parts[0], parts[1:]...)
	}

	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("命令执行失败: %s, 输出: %s", err, string(output))
	}

	return nil
}
