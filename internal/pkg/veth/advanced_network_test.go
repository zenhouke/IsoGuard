//go:build linux

package veth

import (
	"testing"
	"time"
)

// TestAdvancedNetworkingWithHelpers 演示如何使用测试辅助函数进行高级网络测试
func TestAdvancedNetworkingWithHelpers(t *testing.T) {
	// 创建测试环境
	env, err := NewTestEnvironment(t)
	if err != nil {
		return // root权限检查会跳过测试
	}
	defer env.Cleanup()

	t.Run("使用辅助函数的跨命名空间网络测试", func(t *testing.T) {
		// 创建测试命名空间
		if err := env.CreateTestNamespace("client-ns"); err != nil {
			t.Fatalf("创建客户端命名空间失败: %v", err)
		}
		if err := env.CreateTestNamespace("server-ns"); err != nil {
			t.Fatalf("创建服务器命名空间失败: %v", err)
		}

		// 生成唯一的测试配置
		config := env.GenerateTestNamespaceConfig("helper-test")
		config.Namespace1 = "client-ns"
		config.Namespace2 = "server-ns"
		config.Network1.IPAddress = "172.16.1.10/24"
		config.Network2.IPAddress = "172.16.1.20/24"
		config.Network2.Gateway = "172.16.1.10"

		// 创建命名空间veth对
		pair, err := env.CreateTestNamespaceVethPair(config)
		if err != nil {
			t.Fatalf("创建测试veth对失败: %v", err)
		}

		// 等待网络就绪
		time.Sleep(2 * time.Second)

		// 测试双向连通性
		t.Run("双向连通性测试", func(t *testing.T) {
			err := env.TestBidirectionalConnectivity(
				"client-ns", "172.16.1.10",
				"server-ns", "172.16.1.20",
				5*time.Second,
			)
			if err != nil {
				t.Errorf("双向连通性测试失败: %v", err)
			}
		})

		// 测试HTTP通信
		t.Run("HTTP通信测试", func(t *testing.T) {
			// 在服务器命名空间启动HTTP服务
			_, err := env.StartHTTPServerInNamespace("server-ns", "172.16.1.20", 8080)
			if err != nil {
				t.Fatalf("启动HTTP服务器失败: %v", err)
			}

			// 等待服务器启动
			time.Sleep(1 * time.Second)

			// 从客户端发起HTTP请求
			response, err := env.TestHTTPRequest("client-ns", "http://172.16.1.20:8080", 5*time.Second)
			if err != nil {
				t.Errorf("HTTP请求失败: %v", err)
			} else {
				t.Logf("HTTP响应成功，大小: %d bytes", len(response))
			}
		})

		// 测试大数据传输
		t.Run("大数据传输测试", func(t *testing.T) {
			err := env.TestDataTransfer("client-ns", "server-ns", "172.16.1.10", "172.16.1.20", 512*1024) // 512KB
			if err != nil {
				t.Errorf("大数据传输失败: %v", err)
			} else {
				t.Log("大数据传输测试成功")
			}
		})

		// 测试并发连接
		t.Run("并发连接测试", func(t *testing.T) {
			ports := []int{8081, 8082, 8083}
			err := env.TestConcurrentConnections("client-ns", "server-ns", "172.16.1.20", ports, 3)
			if err != nil {
				t.Errorf("并发连接测试失败: %v", err)
			} else {
				t.Log("并发连接测试成功")
			}
		})

		// 验证veth对连通性
		t.Run("veth对连通性验证", func(t *testing.T) {
			err := env.VerifyVethPairConnectivity(
				config.InterfaceName1, config.InterfaceName2,
				config.Namespace1, config.Namespace2,
			)
			if err != nil {
				t.Errorf("veth对连通性验证失败: %v", err)
			}
		})

		t.Logf("高级网络测试完成，veth对ID: %s", pair.ID)
	})
}

// TestComplexNetworkTopology 测试复杂网络拓扑
func TestComplexNetworkTopology(t *testing.T) {
	env, err := NewTestEnvironment(t)
	if err != nil {
		return
	}
	defer env.Cleanup()

	t.Run("复杂网络拓扑测试", func(t *testing.T) {
		// 创建网络拓扑: web -> gateway -> database
		namespaces := []string{"web-ns", "gateway-ns", "db-ns"}
		for _, ns := range namespaces {
			if err := env.CreateTestNamespace(ns); err != nil {
				t.Fatalf("创建命名空间 %s 失败: %v", ns, err)
			}
		}

		// 创建网络连接: web <-> gateway
		webGatewayConfig := &NamespaceVethConfig{
			PairName:       "web-gateway",
			Namespace1:     "web-ns",
			Namespace2:     "gateway-ns",
			InterfaceName1: "veth-web",
			InterfaceName2: "veth-gw1",
			MTU:            1500,
			Network1: &NamespaceNetworkConfig{
				IPAddress: "10.1.1.10/24",
				Gateway:   "10.1.1.1",
			},
			Network2: &NamespaceNetworkConfig{
				IPAddress: "10.1.1.1/24",
			},
		}

		_, err := env.CreateTestNamespaceVethPair(webGatewayConfig)
		if err != nil {
			t.Fatalf("创建web-gateway连接失败: %v", err)
		}

		// 创建网络连接: gateway <-> database
		gatewayDbConfig := &NamespaceVethConfig{
			PairName:       "gateway-db",
			Namespace1:     "gateway-ns",
			Namespace2:     "db-ns",
			InterfaceName1: "veth-gw2",
			InterfaceName2: "veth-db",
			MTU:            1500,
			Network1: &NamespaceNetworkConfig{
				IPAddress: "10.2.2.1/24",
			},
			Network2: &NamespaceNetworkConfig{
				IPAddress: "10.2.2.10/24",
				Gateway:   "10.2.2.1",
			},
		}

		_, err = env.CreateTestNamespaceVethPair(gatewayDbConfig)
		if err != nil {
			t.Fatalf("创建gateway-db连接失败: %v", err)
		}

		// 等待网络配置完成
		time.Sleep(3 * time.Second)

		// 在gateway中启用IP转发
		if err := env.EnableIPForwarding("gateway-ns"); err != nil {
			t.Errorf("启用gateway IP转发失败: %v", err)
		}

		// 设置路由：web -> database
		if err := env.SetupRouting("web-ns", "10.2.2.0/24", "10.1.1.1"); err != nil {
			t.Errorf("设置web到db路由失败: %v", err)
		}

		// 设置路由：database -> web
		if err := env.SetupRouting("db-ns", "10.1.1.0/24", "10.2.2.1"); err != nil {
			t.Errorf("设置db到web路由失败: %v", err)
		}

		// 测试直接连接
		t.Run("测试直接连接", func(t *testing.T) {
			// web -> gateway
			err := env.TestNetworkConnectivity("web-ns", "10.1.1.1", 3*time.Second)
			if err != nil {
				t.Errorf("web到gateway连通性失败: %v", err)
			}

			// gateway -> database
			err = env.TestNetworkConnectivity("gateway-ns", "10.2.2.10", 3*time.Second)
			if err != nil {
				t.Errorf("gateway到database连通性失败: %v", err)
			}
		})

		// 测试跨三层的连通性
		t.Run("测试跨三层连通性", func(t *testing.T) {
			// web -> database (通过gateway路由)
			err := env.TestNetworkConnectivity("web-ns", "10.2.2.10", 5*time.Second)
			if err != nil {
				t.Errorf("web到database路由连通性失败: %v", err)
			}

			// database -> web (通过gateway路由)
			err = env.TestNetworkConnectivity("db-ns", "10.1.1.10", 5*time.Second)
			if err != nil {
				t.Errorf("database到web路由连通性失败: %v", err)
			}
		})

		// 测试应用层通信
		t.Run("测试三层应用通信", func(t *testing.T) {
			// 在database中启动"数据库"服务
			_, err := env.StartHTTPServerInNamespace("db-ns", "10.2.2.10", 3306)
			if err != nil {
				t.Fatalf("启动数据库服务失败: %v", err)
			}

			// 等待服务启动
			time.Sleep(1 * time.Second)

			// 从web层访问数据库
			response, err := env.TestHTTPRequest("web-ns", "http://10.2.2.10:3306", 10*time.Second)
			if err != nil {
				t.Errorf("web访问数据库失败: %v", err)
			} else {
				t.Logf("三层通信成功，响应大小: %d bytes", len(response))
			}
		})

		t.Log("复杂网络拓扑测试完成")
	})
}

// TestNetworkIsolation 测试网络隔离
func TestNetworkIsolation(t *testing.T) {
	env, err := NewTestEnvironment(t)
	if err != nil {
		return
	}
	defer env.Cleanup()

	t.Run("网络隔离测试", func(t *testing.T) {
		// 创建两个独立的网络段
		namespaces := []string{"isolated1", "isolated2", "bridge"}
		for _, ns := range namespaces {
			if err := env.CreateTestNamespace(ns); err != nil {
				t.Fatalf("创建命名空间失败: %v", err)
			}
		}

		// 网络1: isolated1 <-> bridge
		config1 := env.GenerateTestNamespaceConfig("isolation-test1")
		config1.Namespace1 = "isolated1"
		config1.Namespace2 = "bridge"
		config1.Network1.IPAddress = "192.168.10.10/24"
		config1.Network1.Gateway = "192.168.10.1"
		config1.Network2.IPAddress = "192.168.10.1/24"

		_, err := env.CreateTestNamespaceVethPair(config1)
		if err != nil {
			t.Fatalf("创建网络1失败: %v", err)
		}

		// 网络2: isolated2 <-> bridge (不同网段)
		config2 := env.GenerateTestNamespaceConfig("isolation-test2")
		config2.Namespace1 = "isolated2"
		config2.Namespace2 = "bridge"
		config2.Network1.IPAddress = "192.168.20.10/24"
		config2.Network1.Gateway = "192.168.20.1"
		config2.Network2.IPAddress = "192.168.20.1/24"

		_, err = env.CreateTestNamespaceVethPair(config2)
		if err != nil {
			t.Fatalf("创建网络2失败: %v", err)
		}

		// 等待网络就绪
		time.Sleep(2 * time.Second)

		// 测试隔离性：isolated1不应该能直接访问isolated2
		t.Run("验证网络隔离", func(t *testing.T) {
			// isolated1 应该无法直接ping isolated2
			err := env.TestNetworkConnectivity("isolated1", "192.168.20.10", 2*time.Second)
			if err == nil {
				t.Error("网络隔离失败：isolated1不应该能够直接访问isolated2")
			} else {
				t.Log("网络隔离正确：isolated1无法直接访问isolated2")
			}
		})

		// 测试桥接连通性
		t.Run("验证桥接连通性", func(t *testing.T) {
			// isolated1 应该能访问bridge上的相应IP
			err := env.TestNetworkConnectivity("isolated1", "192.168.10.1", 3*time.Second)
			if err != nil {
				t.Errorf("桥接连通性失败: %v", err)
			}

			// isolated2 应该能访问bridge上的相应IP
			err = env.TestNetworkConnectivity("isolated2", "192.168.20.1", 3*time.Second)
			if err != nil {
				t.Errorf("桥接连通性失败: %v", err)
			}
		})

		t.Log("网络隔离测试完成")
	})
}
