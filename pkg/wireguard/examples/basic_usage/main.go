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
	// 创建临时目录用于配置和密钥存储
	tempDir := "/tmp/wireguard-example"
	configDir := filepath.Join(tempDir, "configs")
	keyDir := filepath.Join(tempDir, "keys")

	// 确保目录存在
	os.MkdirAll(configDir, 0755)
	os.MkdirAll(keyDir, 0700)
	defer os.RemoveAll(tempDir) // 清理临时文件

	fmt.Println("🚀 WireGuard 管理库使用示例")
	fmt.Println("===============================")

	// 1. 创建管理器
	fmt.Println("\n1. 创建 WireGuard 管理器...")
	options := &wireguard.ManagerOptions{
		DefaultMTU:     1420,
		MetricsEnabled: true,
		EventsEnabled:  true,
		ConfigDir:      configDir,
		KeyDir:         keyDir,
		LogLevel:       "info",

		// 添加合理的默认值来修复panic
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

	// 2. 创建配置管理器和密钥管理器
	fmt.Println("\n2. 创建配置和密钥管理器...")
	configManager, err := wireguard.NewConfigManager(configDir)
	if err != nil {
		log.Fatalf("创建配置管理器失败: %v", err)
	}

	keyManager, err := wireguard.NewKeyManager(keyDir)
	if err != nil {
		log.Fatalf("创建密钥管理器失败: %v", err)
	}

	fmt.Println("✅ 管理器创建完成")

	// 3. 生成密钥对
	fmt.Println("\n3. 生成密钥对...")
	keyPair, err := keyManager.GenerateKeyPair()
	if err != nil {
		log.Fatalf("生成密钥对失败: %v", err)
	}

	fmt.Printf("✅ 密钥对生成完成\n")
	fmt.Printf("   私钥: %s\n", keyPair.PrivateKey.KeyString)
	fmt.Printf("   公钥: %s\n", keyPair.PublicKey.KeyString)

	// 4. 创建服务器配置
	fmt.Println("\n4. 创建 WireGuard 服务器配置...")
	serverConfig, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
	if err != nil {
		log.Fatalf("创建服务器配置失败: %v", err)
	}

	// 设置服务器地址和路由规则
	serverConfig.Address = []string{"10.0.0.1/24"}
	serverConfig.PostUp = "echo 'Server started'"
	serverConfig.PostDown = "echo 'Server stopped'"

	fmt.Printf("✅ 服务器配置创建完成\n")
	fmt.Printf("   服务器公钥: %s\n", serverConfig.PublicKey)
	fmt.Printf("   监听端口: %d\n", serverConfig.ListenPort)
	fmt.Printf("   网络地址: %s\n", serverConfig.Address[0])

	// 5. 创建客户端配置
	fmt.Println("\n5. 创建客户端配置...")
	clients := []struct {
		name string
		ip   string
	}{
		{"client-001", "10.0.0.2"},
		{"client-002", "10.0.0.3"},
		{"client-003", "10.0.0.4"},
	}

	for _, client := range clients {
		// 创建客户端配置
		clientConfig, err := configManager.CreateClientConfigForTesting(
			"server.example.com:51820",
			[]string{"0.0.0.0/0"},
		)
		if err != nil {
			log.Printf("创建客户端配置失败 %s: %v", client.name, err)
			continue
		}

		// 设置服务器公钥
		err = configManager.SetServerPublicKey(clientConfig, serverConfig.PublicKey)
		if err != nil {
			log.Printf("设置服务器公钥失败 %s: %v", client.name, err)
			continue
		}

		// 设置客户端地址
		clientConfig.Address = []string{client.ip + "/32"}
		clientConfig.DNS = []string{"8.8.8.8", "8.8.4.4"}

		// 创建服务器端的Peer配置
		serverPeer := &wireguard.PeerConfig{
			PublicKey:           clientConfig.PublicKey,
			AllowedIPs:          []string{client.ip + "/32"},
			PersistentKeepalive: 25,
		}

		// 添加Peer到服务器配置
		err = configManager.AddPeerToConfig(serverConfig, serverPeer)
		if err != nil {
			log.Printf("添加Peer到服务器失败 %s: %v", client.name, err)
			continue
		}

		// 保存客户端配置
		err = configManager.SaveConfig(client.name, clientConfig)
		if err != nil {
			log.Printf("保存客户端配置失败 %s: %v", client.name, err)
			continue
		}

		fmt.Printf("✅ 客户端 %s 配置完成，IP: %s\n", client.name, client.ip)
	}

	// 6. 生成配置文件
	fmt.Println("\n6. 生成配置文件...")

	// 保存服务器配置
	err = configManager.SaveConfig("server", serverConfig)
	if err != nil {
		log.Printf("保存服务器配置失败: %v", err)
	}

	// 生成所有配置文件
	configs, err := configManager.ListConfigs()
	if err != nil {
		log.Fatalf("获取配置列表失败: %v", err)
	}

	fmt.Printf("✅ 发现 %d 个配置文件\n", len(configs))

	for _, configName := range configs {
		config, err := configManager.LoadConfig(configName)
		if err != nil {
			log.Printf("加载配置失败 %s: %v", configName, err)
			continue
		}

		// 生成配置文件内容
		configText, err := configManager.GenerateConfig(config)
		if err != nil {
			log.Printf("生成配置失败 %s: %v", configName, err)
			continue
		}

		// 写入配置文件
		filename := filepath.Join(tempDir, configName+".conf")
		err = os.WriteFile(filename, []byte(configText), 0600)
		if err != nil {
			log.Printf("写入配置文件失败 %s: %v", filename, err)
			continue
		}

		fmt.Printf("   📄 %s.conf (%d 字节)\n", configName, len(configText))
	}

	// 7. 验证配置
	fmt.Println("\n7. 验证配置...")
	for _, configName := range configs {
		config, err := configManager.LoadConfig(configName)
		if err != nil {
			continue
		}

		// 使用生成专用的验证方法（允许空公钥）
		if configName == "server" {
			err = configManager.ValidateConfig(config)
		} else {
			// 客户端配置在测试模式下已有完整公钥
			err = configManager.ValidateConfig(config)
		}

		if err != nil {
			fmt.Printf("❌ 配置验证失败 %s: %v\n", configName, err)
		} else {
			fmt.Printf("✅ 配置验证通过 %s\n", configName)
		}
	}

	// 8. 密钥管理演示
	fmt.Println("\n8. 密钥管理演示...")

	// 存储密钥对
	err = keyManager.StoreKeyPair("example-server", keyPair)
	if err != nil {
		log.Printf("存储密钥对失败: %v", err)
	} else {
		fmt.Println("✅ 密钥对存储成功")
	}

	// 加载密钥对
	loadedKeyPair, err := keyManager.LoadKeyPair("example-server")
	if err != nil {
		log.Printf("加载密钥对失败: %v", err)
	} else {
		fmt.Println("✅ 密钥对加载成功")
		fmt.Printf("   验证: %t\n", loadedKeyPair.PrivateKey.KeyString == keyPair.PrivateKey.KeyString)
	}

	// 验证密钥
	err = keyManager.ValidatePrivateKey(keyPair.PrivateKey.KeyString)
	if err != nil {
		log.Printf("私钥验证失败: %v", err)
	} else {
		fmt.Println("✅ 私钥验证通过")
	}

	err = keyManager.ValidatePublicKey(keyPair.PublicKey.KeyString)
	if err != nil {
		log.Printf("公钥验证失败: %v", err)
	} else {
		fmt.Println("✅ 公钥验证通过")
	}

	// 9. 显示生成的文件
	fmt.Println("\n9. 生成的文件:")
	files, err := os.ReadDir(tempDir)
	if err != nil {
		log.Printf("读取目录失败: %v", err)
	} else {
		for _, file := range files {
			if file.IsDir() {
				fmt.Printf("   📁 %s/\n", file.Name())
				subFiles, _ := os.ReadDir(filepath.Join(tempDir, file.Name()))
				for _, subFile := range subFiles {
					info, _ := subFile.Info()
					fmt.Printf("      📄 %s (%d 字节)\n", subFile.Name(), info.Size())
				}
			} else {
				info, _ := file.Info()
				fmt.Printf("   📄 %s (%d 字节)\n", file.Name(), info.Size())
			}
		}
	}

	// 10. 性能测试
	fmt.Println("\n10. 性能测试...")
	start := time.Now()

	// 生成100个密钥对
	for i := 0; i < 100; i++ {
		_, err := keyManager.GenerateKeyPair()
		if err != nil {
			log.Printf("生成密钥对失败 #%d: %v", i, err)
			break
		}
	}

	duration := time.Since(start)
	fmt.Printf("✅ 生成100个密钥对耗时: %v (平均 %.2fms/个)\n",
		duration, float64(duration.Nanoseconds())/100/1000000)

	fmt.Println("\n🎉 示例演示完成!")
	fmt.Println("\n💡 提示:")
	fmt.Println("   - 配置文件已生成在:", tempDir)
	fmt.Println("   - 密钥文件存储在:", keyDir)
	fmt.Println("   - 配置缓存在:", configDir)
	fmt.Println("   - 程序退出时将自动清理临时文件")

	// 等待一下让用户看到输出
	time.Sleep(2 * time.Second)
}
