package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"wg-manager/pkg/routing"
	"wg-manager/pkg/veth"
	"wg-manager/pkg/wireguard"
)

// VPNServerWithVethLib 使用veth库的VPN服务器
type VPNServerWithVethLib struct {
	config        *VPNServerConfig
	wgManager     wireguard.Manager
	routeManager  routing.RouteManager
	vethManager   veth.VethManager
	ctx           context.Context
	cancel        context.CancelFunc
	serverKeyPair *wireguard.KeyPair
	deviceName    string
	vethPairID    string
	tempDir       string
}

// VPNServerConfig VPN服务器配置（复用之前的配置）
type VPNServerConfig struct {
	VPNNamespace     string   `json:"vpn_namespace"`
	VPNNetwork       string   `json:"vpn_network"`
	VPNServerIP      string   `json:"vpn_server_ip"`
	VPNListenPort    int      `json:"vpn_listen_port"`
	VPNInterfaceMTU  int      `json:"vpn_interface_mtu"`
	VethPairName1    string   `json:"veth_pair_name1"`
	VethPairName2    string   `json:"veth_pair_name2"`
	VethIP1          string   `json:"veth_ip1"`
	VethIP2          string   `json:"veth_ip2"`
	InternalNetworks []string `json:"internal_networks"`
	HostInterface    string   `json:"host_interface"`
	ConfigDir        string   `json:"config_dir"`
	KeyDir           string   `json:"key_dir"`
}

func main() {
	fmt.Println("🚀 使用 Veth 库的命名空间 WireGuard VPN 服务器")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("此示例演示如何使用 veth 管理库构建 VPN 服务器:")
	fmt.Println("• 使用专用的 veth 管理库")
	fmt.Println("• 自动化的 veth 对创建和配置")
	fmt.Println("• 完整的错误处理和资源清理")
	fmt.Println("• 实时的状态监控和连通性检查")
	fmt.Println("")

	runtime.LockOSThread()

	defer runtime.UnlockOSThread()
	// 检查权限
	if os.Geteuid() != 0 {
		log.Fatal("❌ 此示例需要root权限才能运行 (sudo)")
	}

	// 创建VPN服务器配置
	config := &VPNServerConfig{
		VPNNamespace:    "wg-vpn-server-v2",
		VPNNetwork:      "10.0.0.0/24",
		VPNServerIP:     "10.0.0.1/24",
		VPNListenPort:   51821,
		VPNInterfaceMTU: 1420,
		VethPairName1:   "veth-vpn-host",
		VethPairName2:   "veth-vpn-ns",
		VethIP1:         "10.200.2.1/30",
		VethIP2:         "10.200.2.2/30",
		// InternalNetworks: []string{"192.168.1.0/24", "192.168.10.0/24"},
		HostInterface: "eth0",
		ConfigDir:     "/tmp/wg-vpn-v2/configs",
		KeyDir:        "/tmp/wg-vpn-v2/keys",
	}

	// 创建VPN服务器
	server, err := NewVPNServerWithVethLib(config)
	if err != nil {
		log.Fatalf("❌ 创建VPN服务器失败: %v", err)
	}
	defer server.Cleanup()

	// 启动VPN服务器
	if err := server.Start(); err != nil {
		log.Fatalf("❌ 启动VPN服务器失败: %v", err)
	}

	// 显示服务器状态
	server.ShowStatus()

	// 等待中断信号
	fmt.Println("\n🔄 VPN服务器运行中...")
	fmt.Println("按 Ctrl+C 停止服务器")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n🛑 正在停止VPN服务器...")
	server.Stop()
	fmt.Println("✅ VPN服务器已停止")
}

// NewVPNServerWithVethLib 创建使用veth库的VPN服务器
func NewVPNServerWithVethLib(config *VPNServerConfig) (*VPNServerWithVethLib, error) {
	// 创建临时目录
	tempDir := "/tmp/wg-vpn-v2"
	if err := os.MkdirAll(config.ConfigDir, 0755); err != nil {
		return nil, fmt.Errorf("创建配置目录失败: %w", err)
	}
	if err := os.MkdirAll(config.KeyDir, 0700); err != nil {
		return nil, fmt.Errorf("创建密钥目录失败: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	// 创建WireGuard管理器
	wgOptions := &wireguard.ManagerOptions{
		DefaultMTU:      config.VPNInterfaceMTU,
		MetricsEnabled:  true,
		EventsEnabled:   true,
		ConfigDir:       config.ConfigDir,
		KeyDir:          config.KeyDir,
		LogLevel:        "info",
		MetricsInterval: 30 * time.Second,
		EventBufferSize: 100,
	}

	wgManager, err := wireguard.NewManager(wgOptions)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("创建WireGuard管理器失败: %w", err)
	}

	// 创建路由管理器
	routeOptions := &routing.ManagerOptions{
		DefaultTable:      254,
		EnableIPv4Forward: true,
		EnableIPv6Forward: false,
		MetricsEnabled:    true,
		EventsEnabled:     true,
		LogLevel:          "info",
		MetricsInterval:   30 * time.Second,
		EventBufferSize:   100,
	}

	routeManager, err := routing.NewRouteManager(routeOptions)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("创建路由管理器失败: %w", err)
	}

	// 创建veth管理器
	vethOptions := &veth.ManagerOptions{
		LogLevel:            "debug", // 临时改为debug
		MetricsEnabled:      false,
		MetricsInterval:     30 * time.Second,
		EventsEnabled:       false,
		AutoCleanup:         true,
		CleanupInterval:     5 * time.Minute,
		OrphanDetectionTime: 10 * time.Minute,
	}

	vethManager, err := veth.NewVethManager(vethOptions)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("创建veth管理器失败: %w", err)
	}

	server := &VPNServerWithVethLib{
		config:       config,
		wgManager:    wgManager,
		routeManager: routeManager,
		vethManager:  vethManager,
		ctx:          ctx,
		cancel:       cancel,
		deviceName:   "wg0",
		tempDir:      tempDir,
	}

	return server, nil
}

// Start 启动VPN服务器
func (s *VPNServerWithVethLib) Start() error {
	fmt.Println("\n📋 启动使用veth库的VPN服务器...")

	// 1. 启动所有管理器
	fmt.Println("1. 启动管理器...")
	if err := s.wgManager.Start(s.ctx); err != nil {
		return fmt.Errorf("启动WireGuard管理器失败: %w", err)
	}
	if err := s.routeManager.Start(s.ctx); err != nil {
		return fmt.Errorf("启动路由管理器失败: %w", err)
	}
	if err := s.vethManager.Start(s.ctx); err != nil {
		return fmt.Errorf("启动veth管理器失败: %w", err)
	}
	fmt.Println("   ✅ 所有管理器启动成功")

	nsManager := s.wgManager.GetNamespaceManager()
	currentNS1, err := nsManager.GetCurrentNamespace()
	if err != nil {
		return fmt.Errorf("获取当前命名空间失败: %w", err)
	}
	fmt.Printf("currentNS: %+v\n", currentNS1)

	// 2. 创建VPN命名空间
	fmt.Printf("2. 创建VPN命名空间: %s\n", s.config.VPNNamespace)

	exists, err := nsManager.NamespaceExists(s.config.VPNNamespace)
	if err != nil {
		return fmt.Errorf("检查VPN命名空间是否存在失败: %w", err)
	}
	if !exists {
		if err := nsManager.CreateNamespace(s.config.VPNNamespace); err != nil {
			return fmt.Errorf("创建VPN命名空间失败: %w", err)
		}
		fmt.Printf("   ✅ VPN命名空间创建成功: %s\n", s.config.VPNNamespace)
	} else {
		fmt.Printf("   ℹ️ VPN命名空间已存在: %s\n", s.config.VPNNamespace)
	}

	currentNS2, err := nsManager.GetCurrentNamespace()
	if err != nil {
		return fmt.Errorf("获取当前命名空间失败: %w", err)
	}
	fmt.Printf("currentNS: %+v\n", currentNS2)

	if err := s.createVethPairWithLib(); err != nil {
		fmt.Printf("创建veth对失败: %v\n", err)

	}

	// 4. 配置路由
	fmt.Println("4. 配置网络路由...")
	if err := s.setupRoutingWithDirectCommands(); err != nil {
		return fmt.Errorf("配置路由失败: %w", err)
	}
	fmt.Println("   ✅ 路由配置成功")

	// 5. 生成服务器密钥
	fmt.Println("5. 生成服务器密钥...")
	keyManager, err := wireguard.NewKeyManager(s.config.KeyDir)
	if err != nil {
		return fmt.Errorf("创建密钥管理器失败: %w", err)
	}

	s.serverKeyPair, err = keyManager.GenerateKeyPair()
	if err != nil {
		return fmt.Errorf("生成服务器密钥失败: %w", err)
	}
	fmt.Printf("   ✅ 服务器密钥生成成功\n")

	// 6. 在命名空间中创建WireGuard设备
	fmt.Println("6. 在VPN命名空间中创建WireGuard设备...")
	if err := s.createWireGuardDevice(); err != nil {
		return fmt.Errorf("创建WireGuard设备失败: %w", err)
	}
	fmt.Println("   ✅ WireGuard设备创建成功")

	// 7. 配置转发规则
	fmt.Println("7. 配置网络转发...")
	if err := s.setupForwarding(); err != nil {
		return fmt.Errorf("配置转发失败: %w", err)
	}
	fmt.Println("   ✅ 网络转发配置成功")

	fmt.Println("\n🎉 使用veth库的VPN服务器启动完成!")
	return nil
}

// createVethPairWithLib 使用veth库创建veth对
func (s *VPNServerWithVethLib) createVethPairWithLib() error {
	// 创建命名空间veth对
	namespacePair, err := s.vethManager.CreateVethPair(s.ctx, &veth.VethPairConfig{
		Name1: s.config.VethPairName1,
		Name2: s.config.VethPairName2,
		MTU:   1500,
		Interface1: &veth.VethInterfaceConfig{
			IPAddresses: []string{s.config.VethIP1},
			Up:          true,
		},
		Interface2: &veth.VethInterfaceConfig{
			IPAddresses: []string{s.config.VethIP2},
			Gateway:     "10.200.2.1",
			Namespace:   s.config.VPNNamespace,
			Up:          true,
		},
		Description: "VPN服务器的veth连接",
		Labels: map[string]string{
			"purpose": "vpn",
			"project": "wg-manager",
		},

		CreatedBy: "wg-manager",
	})
	if err != nil {
		return err
	}

	s.vethPairID = namespacePair.ID
	fmt.Printf("   📝 veth对ID: %s\n", s.vethPairID)

	return s.verifyVethPairStatus()
}

// verifyVethPairStatus 验证veth对状态
func (s *VPNServerWithVethLib) verifyVethPairStatus() error {
	// 检查主机侧veth状态
	hostStatus, err := s.vethManager.GetVethStatus(s.ctx, s.config.VethPairName1)
	if err != nil {
		return fmt.Errorf("获取主机veth状态失败: %w", err)
	}

	// 检查命名空间侧veth状态
	nsStatus, err := s.vethManager.GetVethStatus(s.ctx, s.config.VethPairName2, s.config.VPNNamespace)
	if err != nil {
		return fmt.Errorf("获取命名空间veth状态失败: %w", err)
	}

	// 检查连通性
	connected, err := s.vethManager.IsVethPairConnectedAcrossNamespaces(s.ctx,
		s.config.VethPairName1, "", // 主机命名空间
		s.config.VethPairName2, s.config.VPNNamespace) // VPN命名空间
	if err != nil {
		fmt.Printf("   ⚠️  连通性检查失败: %v\n", err)
	} else if connected {
		fmt.Printf("   ✅ veth对连通性验证成功\n")
	}

	fmt.Printf("   📊 主机侧: %s (%s) - %s\n",
		hostStatus.Name, hostStatus.Interface.State,
		strings.Join(hostStatus.Interface.IPAddresses, ","))
	fmt.Printf("   📊 命名空间侧: %s (%s) - %s\n",
		nsStatus.Name, nsStatus.Interface.State,
		strings.Join(nsStatus.Interface.IPAddresses, ","))

	return nil
}

// setupRoutingWithDirectCommands
func (s *VPNServerWithVethLib) setupRoutingWithDirectCommands() error {
	nsManager := s.routeManager.GetNamespaceManager()

	// 创建命名空间间路由配置
	nsRouteConfig := &routing.NamespaceRouteConfig{
		SourceNetwork: mustParseCIDR(s.config.VPNNetwork),
		TargetNetwork: mustParseCIDR("192.168.0.0/16"), // 内网范围
		VethPair: routing.VethPairConfig{
			Name1: s.config.VethPairName1, // 主机侧
			Name2: s.config.VethPairName2, // VPN命名空间侧
			IP1:   s.config.VethIP1,
			IP2:   s.config.VethIP2,
		},
		Routes: []routing.RouteConfig{
			{
				Destination: mustParseCIDR("192.168.0.0/16"),
				Gateway:     net.ParseIP("10.200.2.1"), // 主机侧veth IP
				Interface:   s.config.VethPairName2,    // 在VPN命名空间中的veth接口
				Table:       254,                       // 默认路由表
				Metric:      50,
				Comment:     "VPN到内网的路由",
			},
			{
				Destination: mustParseCIDR("0.0.0.0/0"), // 默认路由
				Gateway:     net.ParseIP("10.200.2.1"),  // 主机侧veth IP
				Interface:   s.config.VethPairName2,     // 在VPN命名空间中的veth接口
				Table:       254,
				Metric:      100,
				Comment:     "VPN默认路由",
			},
		},
		Comment: "VPN命名空间到主机的路由配置",
	}

	// 创建命名空间间路由
	if err := nsManager.CreateNamespaceRoute(s.ctx, s.config.VPNNamespace, "", nsRouteConfig); err != nil {
		return fmt.Errorf("创建命名空间路由失败: %w", err)
	}

	// 在主机命名空间中添加到VPN网络的路由
	hostRouteConfig := &routing.RouteConfig{
		Destination: mustParseCIDR(s.config.VPNNetwork),
		Gateway:     net.ParseIP("10.200.2.2"), // VPN命名空间侧veth IP
		Interface:   s.config.VethPairName1,    // 主机侧veth接口
		Table:       254,
		Metric:      50,
		Comment:     "主机到VPN网络的路由",
	}

	if err := s.routeManager.AddRoute(s.ctx, hostRouteConfig); err != nil {
		return fmt.Errorf("添加主机路由失败: %w", err)
	}

	return nil
}

// createWireGuardDevice 在命名空间中创建WireGuard设备
func (s *VPNServerWithVethLib) createWireGuardDevice() error {
	deviceConfig := &wireguard.DeviceConfig{
		Name:       s.deviceName,
		PrivateKey: s.serverKeyPair.PrivateKey.KeyString,
		PublicKey:  s.serverKeyPair.PublicKey.KeyString,
		ListenPort: s.config.VPNListenPort,
		Address:    []string{s.config.VPNServerIP},
		MTU:        s.config.VPNInterfaceMTU,
		Table:      254,
		Namespace:  s.config.VPNNamespace,
		PostUp:     "echo 'WireGuard device up in namespace'",
		PostDown:   "echo 'WireGuard device down'",
	}

	_, err := s.wgManager.CreateDevice(s.ctx, deviceConfig)
	return err
}

// setupForwarding 配置转发规则
func (s *VPNServerWithVethLib) setupForwarding() error {
	forwardManager := s.routeManager.GetForwardManager()

	// 启用IP转发
	if err := forwardManager.EnableIPv4Forward(); err != nil {
		return fmt.Errorf("启用IPv4转发失败: %w", err)
	}

	// 为VPN网络启用NAT到外网
	if err := forwardManager.EnableNAT(s.config.VPNNetwork, s.config.HostInterface); err != nil {
		return fmt.Errorf("启用VPN NAT失败: %w", err)
	}

	// 启用veth接口间的转发
	if err := forwardManager.EnableForwardBetweenInterfaces(s.config.VethPairName1, s.config.HostInterface); err != nil {
		return fmt.Errorf("启用veth到外网转发失败: %w", err)
	}

	return forwardManager.EnableForwardBetweenInterfaces(s.config.HostInterface, s.config.VethPairName1)
}

// ShowStatus 显示服务器状态
func (s *VPNServerWithVethLib) ShowStatus() {
	fmt.Println("\n📊 使用veth库的VPN服务器状态")
	fmt.Println("===============================")

	// 显示设备状态
	device, err := s.wgManager.GetDevice(s.ctx, s.deviceName)
	if err != nil {
		fmt.Printf("❌ 获取设备状态失败: %v\n", err)
		return
	}

	fmt.Printf("🔧 WireGuard设备:\n")
	fmt.Printf("   名称: %s\n", device.Name)
	fmt.Printf("   命名空间: %s\n", device.Namespace)
	fmt.Printf("   监听端口: %d\n", device.Config.ListenPort)
	fmt.Printf("   服务器IP: %s\n", device.Config.Address[0])

	// 显示veth状态（通过veth库）
	fmt.Printf("\n🔗 Veth接口状态 (通过veth库):\n")
	s.showVethStatusWithLib()

	// 显示网络配置
	fmt.Printf("\n🌐 网络配置:\n")
	fmt.Printf("   VPN网络: %s\n", s.config.VPNNetwork)
	fmt.Printf("   内网访问: %s\n", strings.Join(s.config.InternalNetworks, ", "))
	fmt.Printf("   veth连接: %s (%s) <-> %s (%s)\n",
		s.config.VethPairName1, s.config.VethIP1,
		s.config.VethPairName2, s.config.VethIP2)

	// 显示veth对ID
	if s.vethPairID != "" {
		fmt.Printf("   veth对ID: %s\n", s.vethPairID)
	}
}

// showVethStatusWithLib 使用veth库显示veth状态
func (s *VPNServerWithVethLib) showVethStatusWithLib() {
	// 显示主机侧veth状态
	if hostStatus, err := s.vethManager.GetVethStatus(s.ctx, s.config.VethPairName1); err == nil {
		fmt.Printf("   主机侧: %s (%s) - %s\n",
			hostStatus.Name,
			hostStatus.Interface.State,
			strings.Join(hostStatus.Interface.IPAddresses, ", "))
	} else {
		fmt.Printf("   主机侧: %s (❌ 获取状态失败: %v)\n", s.config.VethPairName1, err)
	}

	// 显示命名空间侧veth状态
	if nsStatus, err := s.vethManager.GetVethStatus(s.ctx, s.config.VethPairName2, s.config.VPNNamespace); err == nil {
		fmt.Printf("   命名空间侧: %s (%s) - %s\n",
			nsStatus.Name,
			nsStatus.Interface.State,
			strings.Join(nsStatus.Interface.IPAddresses, ", "))
	} else {
		fmt.Printf("   命名空间侧: %s (❌ 获取状态失败: %v)\n", s.config.VethPairName2, err)
	}

	// 检查连通性
	if connected, err := s.vethManager.IsVethPairConnectedAcrossNamespaces(s.ctx,
		s.config.VethPairName1, "", // 主机命名空间
		s.config.VethPairName2, s.config.VPNNamespace); err == nil {
		if connected {
			fmt.Printf("   连通性: ✅ veth对已正确连接\n")
		} else {
			fmt.Printf("   连通性: ❌ veth对未连接\n")
		}
	} else {
		fmt.Printf("   连通性: ⚠️  检查失败: %v\n", err)
	}
}

// Stop 停止VPN服务器
func (s *VPNServerWithVethLib) Stop() error {
	// 停止所有管理器
	if s.wgManager != nil {
		s.wgManager.Shutdown(s.ctx)
	}
	if s.routeManager != nil {
		s.routeManager.Shutdown(s.ctx)
	}
	if s.vethManager != nil {
		s.vethManager.Stop(s.ctx)
	}

	// 取消上下文
	if s.cancel != nil {
		s.cancel()
	}

	return nil
}

// Cleanup 清理资源
func (s *VPNServerWithVethLib) Cleanup() {
	fmt.Println("\n🧹 清理VPN服务器资源...")

	// 使用veth库清理veth对
	if s.vethManager != nil && s.vethPairID != "" {
		if err := s.vethManager.DeleteNamespaceVethPair(s.ctx, s.vethPairID); err != nil {
			fmt.Printf("   ⚠️  使用veth库删除veth对失败: %v\n", err)
		} else {
			fmt.Printf("   ✅ veth对已通过veth库删除\n")
		}
	}

	// 清理命名空间
	if s.wgManager != nil {
		nsManager := s.wgManager.GetNamespaceManager()
		if nsManager != nil {
			if err := nsManager.DeleteNamespace(s.config.VPNNamespace); err != nil {
				fmt.Printf("   ⚠️  删除命名空间失败: %v\n", err)
			} else {
				fmt.Printf("   ✅ 命名空间 %s 已删除\n", s.config.VPNNamespace)
			}
		}
	}

	// 全面清理veth管理器
	if s.vethManager != nil {
		if err := s.vethManager.Cleanup(s.ctx); err != nil {
			fmt.Printf("   ⚠️  veth管理器清理失败: %v\n", err)
		} else {
			fmt.Printf("   ✅ veth管理器已清理\n")
		}
	}

	// 清理临时文件
	if s.tempDir != "" {
		if err := os.RemoveAll(s.tempDir); err != nil {
			fmt.Printf("   ⚠️  清理临时文件失败: %v\n", err)
		} else {
			fmt.Printf("   ✅ 临时文件已清理\n")
		}
	}

	fmt.Printf("   ✅ 所有资源清理完成\n")
}

// mustParseCIDR 解析CIDR，失败时panic
func mustParseCIDR(cidr string) *net.IPNet {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		panic(fmt.Sprintf("无效的CIDR: %s, 错误: %v", cidr, err))
	}
	return ipNet
}
