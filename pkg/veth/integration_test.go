package veth

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestIntegrationNamespaceVethPair(t *testing.T) {
	if !isRootUser() {
		t.Skip("集成测试需要root权限")
	}

	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		t.Fatalf("创建管理器失败: %v", err)
	}

	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		t.Fatalf("启动管理器失败: %v", err)
	}
	defer manager.Stop(ctx)
	defer manager.Cleanup(ctx)

	testNamespace := "test-veth-ns"

	t.Run("创建和测试跨命名空间网络通信", func(t *testing.T) {
		// 创建测试命名空间
		if err := createTestNamespace(testNamespace); err != nil {
			t.Fatalf("创建测试命名空间失败: %v", err)
		}
		defer deleteTestNamespace(testNamespace)

		config := &NamespaceVethConfig{
			PairName:       "test-ns-veth",
			Namespace1:     "", // 主机命名空间
			Namespace2:     testNamespace,
			InterfaceName1: "veth-test-host",
			InterfaceName2: "veth-test-ns",
			MTU:            1500,
			Network1: &NamespaceNetworkConfig{
				IPAddress: "192.168.100.1/24",
			},
			Network2: &NamespaceNetworkConfig{
				IPAddress: "192.168.100.2/24",
				Gateway:   "192.168.100.1",
			},
		}

		// 创建命名空间veth对
		namespacePair, err := manager.CreateVethPairInNamespaces(ctx, config)
		if err != nil {
			t.Fatalf("创建命名空间veth对失败: %v", err)
		}
		defer manager.DeleteNamespaceVethPair(ctx, namespacePair.ID)

		// 等待接口配置完成
		time.Sleep(2 * time.Second)

		// 验证主机侧接口存在并配置正确
		if !interfaceExists(config.InterfaceName1) {
			t.Errorf("主机侧接口 %s 不存在", config.InterfaceName1)
		}

		// 验证命名空间侧接口存在并配置正确
		if !interfaceExistsInNamespace(config.InterfaceName2, testNamespace) {
			t.Errorf("命名空间侧接口 %s 在命名空间 %s 中不存在", config.InterfaceName2, testNamespace)
		}

		// 测试1: 从主机ping命名空间内的IP
		t.Run("主机到命名空间ping测试", func(t *testing.T) {
			cmd := exec.Command("ping", "-c", "3", "-W", "2", "192.168.100.2")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("从主机ping命名空间失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("主机到命名空间ping成功:\n%s", string(output))
			}
		})

		// 测试2: 从命名空间ping主机侧IP
		t.Run("命名空间到主机ping测试", func(t *testing.T) {
			cmd := exec.Command("ip", "netns", "exec", testNamespace, "ping", "-c", "3", "-W", "2", "192.168.100.1")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("从命名空间ping主机失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("命名空间到主机ping成功:\n%s", string(output))
			}
		})

		// 测试3: TCP连接测试 - 在命名空间中启动服务器，从主机连接
		t.Run("跨命名空间TCP连接测试", func(t *testing.T) {
			// 在命名空间中启动一个简单的HTTP服务器
			serverCmd := exec.Command("ip", "netns", "exec", testNamespace,
				"python3", "-c", "import http.server; import socketserver; socketserver.TCPServer(('192.168.100.2', 8080), http.server.SimpleHTTPRequestHandler).serve_forever()")

			if err := serverCmd.Start(); err != nil {
				t.Errorf("启动命名空间HTTP服务器失败: %v", err)
				return
			}
			defer func() {
				if serverCmd.Process != nil {
					serverCmd.Process.Kill()
				}
			}()

			// 等待服务器启动
			time.Sleep(1 * time.Second)

			// 从主机连接到命名空间的服务器
			clientCmd := exec.Command("curl", "-m", "5", "http://192.168.100.2:8080")
			output, err := clientCmd.CombinedOutput()
			if err != nil {
				t.Errorf("从主机连接命名空间HTTP服务器失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("TCP连接测试成功，获得响应: %d bytes", len(output))
			}
		})

		// 测试5: 大数据传输测试
		t.Run("跨命名空间大数据传输测试", func(t *testing.T) {
			// 创建测试文件
			testData := make([]byte, 1024*1024) // 1MB测试数据
			for i := range testData {
				testData[i] = byte(i % 256)
			}

			testFile := "/tmp/test_data"
			if err := os.WriteFile(testFile, testData, 0644); err != nil {
				t.Errorf("创建测试文件失败: %v", err)
				return
			}
			defer os.Remove(testFile)

			// 在命名空间中启动文件服务器
			serverCmd := exec.Command("ip", "netns", "exec", testNamespace,
				"python3", "-c", fmt.Sprintf(`
import http.server
import socketserver
import os
os.chdir('/tmp')
server = socketserver.TCPServer(('192.168.100.2', 8081), http.server.SimpleHTTPRequestHandler)
server.timeout = 10
server.handle_request()
`))

			if err := serverCmd.Start(); err != nil {
				t.Errorf("启动文件服务器失败: %v", err)
				return
			}
			defer func() {
				if serverCmd.Process != nil {
					serverCmd.Process.Kill()
				}
			}()

			// 等待服务器启动
			time.Sleep(1 * time.Second)

			// 从主机下载文件
			clientCmd := exec.Command("curl", "-m", "10", "-o", "/tmp/downloaded_data", "http://192.168.100.2:8081/test_data")
			if err := clientCmd.Run(); err != nil {
				t.Errorf("大数据传输测试失败: %v", err)
				return
			}

			// 验证下载的文件
			downloadedData, err := os.ReadFile("/tmp/downloaded_data")
			if err != nil {
				t.Errorf("读取下载文件失败: %v", err)
				return
			}
			defer os.Remove("/tmp/downloaded_data")

			if len(downloadedData) != len(testData) {
				t.Errorf("下载文件大小不匹配: 期望 %d, 实际 %d", len(testData), len(downloadedData))
				return
			}

			t.Logf("大数据传输测试成功: 传输了 %d bytes", len(downloadedData))
		})

		// 测试7: 验证网络隔离
		t.Run("验证命名空间网络隔离", func(t *testing.T) {
			// 尝试从命名空间访问不存在的IP，应该失败
			cmd := exec.Command("ip", "netns", "exec", testNamespace, "ping", "-c", "1", "-W", "1", "192.168.100.254")
			if err := cmd.Run(); err == nil {
				t.Error("命名空间不应该能够访问不存在的IP")
			}

			// 验证命名空间无法访问主机的其他接口
			cmd = exec.Command("ip", "netns", "exec", testNamespace, "ping", "-c", "1", "-W", "1", "127.0.0.1")
			if err := cmd.Run(); err == nil {
				t.Error("命名空间不应该能够访问主机localhost")
			}
		})
	})
}

func TestIntegrationVethPairList(t *testing.T) {
	if !isRootUser() {
		t.Skip("集成测试需要root权限")
	}

	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		t.Fatalf("创建管理器失败: %v", err)
	}

	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		t.Fatalf("启动管理器失败: %v", err)
	}
	defer manager.Stop(ctx)
	defer manager.Cleanup(ctx)

	t.Run("列出veth对", func(t *testing.T) {
		// 创建多个veth对
		configs := []*VethPairConfig{
			{
				Name1: "list-test-veth0",
				Name2: "list-test-veth1",
				MTU:   1500,
			},
			{
				Name1: "list-test-veth2",
				Name2: "list-test-veth3",
				MTU:   1500,
			},
		}

		var createdPairs []*VethPair
		for _, config := range configs {
			pair, err := manager.CreateVethPair(ctx, config)
			if err != nil {
				t.Fatalf("创建veth对失败: %v", err)
			}
			createdPairs = append(createdPairs, pair)
		}

		// 列出所有veth对
		pairs, err := manager.ListVethPairs(ctx)
		if err != nil {
			t.Fatalf("列出veth对失败: %v", err)
		}

		// 验证数量
		if len(pairs) < len(configs) {
			t.Errorf("期望至少 %d 个veth对，得到 %d 个", len(configs), len(pairs))
		}

		// 验证创建的veth对在列表中
		for _, createdPair := range createdPairs {
			found := false
			for _, pair := range pairs {
				if pair.ID == createdPair.ID {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("创建的veth对 %s 不在列表中", createdPair.ID)
			}
		}

		// 清理
		for _, pair := range createdPairs {
			if err := manager.DeleteVethPair(ctx, pair.Name1); err != nil {
				t.Errorf("删除veth对失败: %v", err)
			}
		}
	})
}

func TestIntegrationErrorCases(t *testing.T) {
	if !isRootUser() {
		t.Skip("集成测试需要root权限")
	}

	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		t.Fatalf("创建管理器失败: %v", err)
	}

	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		t.Fatalf("启动管理器失败: %v", err)
	}
	defer manager.Stop(ctx)
	defer manager.Cleanup(ctx)

	t.Run("重复创建veth对", func(t *testing.T) {
		config := &VethPairConfig{
			Name1: "dup-test-veth0",
			Name2: "dup-test-veth1",
			MTU:   1500,
		}

		// 第一次创建应该成功
		pair1, err := manager.CreateVethPair(ctx, config)
		if err != nil {
			t.Fatalf("第一次创建veth对失败: %v", err)
		}

		// 第二次创建应该失败
		_, err = manager.CreateVethPair(ctx, config)
		if err == nil {
			t.Error("期望重复创建veth对失败，但成功了")
		}

		// 清理
		if err := manager.DeleteVethPair(ctx, pair1.Name1); err != nil {
			t.Errorf("删除veth对失败: %v", err)
		}
	})

	t.Run("删除不存在的veth对", func(t *testing.T) {
		err := manager.DeleteVethPair(ctx, "non-existent-veth")
		if err == nil {
			t.Error("期望删除不存在的veth对失败，但成功了")
		}
	})

	t.Run("获取不存在的veth状态", func(t *testing.T) {
		_, err := manager.GetVethStatus(ctx, "non-existent-veth")
		if err == nil {
			t.Error("期望获取不存在的veth状态失败，但成功了")
		}
	})
}

func TestIntegrationMultiNamespaceNetworking(t *testing.T) {
	if !isRootUser() {
		t.Skip("集成测试需要root权限")
	}

	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		t.Fatalf("创建管理器失败: %v", err)
	}

	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		t.Fatalf("启动管理器失败: %v", err)
	}
	defer manager.Stop(ctx)
	defer manager.Cleanup(ctx)

	t.Run("多命名空间网络通信测试", func(t *testing.T) {
		// 创建三个命名空间: ns1, ns2, router
		namespaces := []string{"test-ns1", "test-ns2", "test-router"}
		for _, ns := range namespaces {
			if err := createTestNamespace(ns); err != nil {
				t.Fatalf("创建命名空间 %s 失败: %v", ns, err)
			}
			defer deleteTestNamespace(ns)
		}

		// 创建网络拓扑:
		// ns1 (192.168.1.2) <-> router (192.168.1.1) <-> ns2 (192.168.2.2)
		//                                     |
		//                               host (router)

		// 配置1: ns1 到 router
		config1 := &NamespaceVethConfig{
			PairName:       "ns1-router",
			Namespace1:     "test-ns1",
			Namespace2:     "test-router",
			InterfaceName1: "veth-ns1",
			InterfaceName2: "veth-router1",
			MTU:            1500,
			Network1: &NamespaceNetworkConfig{
				IPAddress: "192.168.1.2/24",
				Gateway:   "192.168.1.1",
			},
			Network2: &NamespaceNetworkConfig{
				IPAddress: "192.168.1.1/24",
			},
		}

		pair1, err := manager.CreateVethPairInNamespaces(ctx, config1)
		if err != nil {
			t.Fatalf("创建ns1-router veth对失败: %v", err)
		}
		defer manager.DeleteNamespaceVethPair(ctx, pair1.ID)

		// 配置2: router 到 ns2
		config2 := &NamespaceVethConfig{
			PairName:       "router-ns2",
			Namespace1:     "test-router",
			Namespace2:     "test-ns2",
			InterfaceName1: "veth-router2",
			InterfaceName2: "veth-ns2",
			MTU:            1500,
			Network1: &NamespaceNetworkConfig{
				IPAddress: "192.168.2.1/24",
			},
			Network2: &NamespaceNetworkConfig{
				IPAddress: "192.168.2.2/24",
				Gateway:   "192.168.2.1",
			},
		}

		pair2, err := manager.CreateVethPairInNamespaces(ctx, config2)
		if err != nil {
			t.Fatalf("创建router-ns2 veth对失败: %v", err)
		}
		defer manager.DeleteNamespaceVethPair(ctx, pair2.ID)

		// 等待接口配置完成
		time.Sleep(3 * time.Second)

		// 在router命名空间中启用IP转发
		cmd := exec.Command("ip", "netns", "exec", "test-router", "sysctl", "-w", "net.ipv4.ip_forward=1")
		if err := cmd.Run(); err != nil {
			t.Errorf("启用router IP转发失败: %v", err)
		}

		// 在ns1中添加到ns2的路由
		cmd = exec.Command("ip", "netns", "exec", "test-ns1", "ip", "route", "add", "192.168.2.0/24", "via", "192.168.1.1")
		if err := cmd.Run(); err != nil {
			t.Errorf("在ns1中添加路由失败: %v", err)
		}

		// 在ns2中添加到ns1的路由
		cmd = exec.Command("ip", "netns", "exec", "test-ns2", "ip", "route", "add", "192.168.1.0/24", "via", "192.168.2.1")
		if err := cmd.Run(); err != nil {
			t.Errorf("在ns2中添加路由失败: %v", err)
		}

		// 测试直接连接的网络
		t.Run("测试ns1到router的连通性", func(t *testing.T) {
			cmd := exec.Command("ip", "netns", "exec", "test-ns1", "ping", "-c", "2", "-W", "2", "192.168.1.1")
			if err := cmd.Run(); err != nil {
				t.Errorf("ns1到router ping失败: %v", err)
			}
		})

		t.Run("测试router到ns2的连通性", func(t *testing.T) {
			cmd := exec.Command("ip", "netns", "exec", "test-router", "ping", "-c", "2", "-W", "2", "192.168.2.2")
			if err := cmd.Run(); err != nil {
				t.Errorf("router到ns2 ping失败: %v", err)
			}
		})

		// 测试跨三层的网络通信
		t.Run("测试ns1到ns2的路由通信", func(t *testing.T) {
			cmd := exec.Command("ip", "netns", "exec", "test-ns1", "ping", "-c", "3", "-W", "3", "192.168.2.2")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("ns1到ns2 ping失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("ns1到ns2 ping成功:\n%s", string(output))
			}
		})

		t.Run("测试ns2到ns1的路由通信", func(t *testing.T) {
			cmd := exec.Command("ip", "netns", "exec", "test-ns2", "ping", "-c", "3", "-W", "3", "192.168.1.2")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("ns2到ns1 ping失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("ns2到ns1 ping成功:\n%s", string(output))
			}
		})

		// 测试应用层通信
		t.Run("跨命名空间应用通信测试", func(t *testing.T) {
			// 在ns2中启动HTTP服务器
			serverCmd := exec.Command("ip", "netns", "exec", "test-ns2",
				"python3", "-c", "import http.server; import socketserver; socketserver.TCPServer(('192.168.2.2', 8080), http.server.SimpleHTTPRequestHandler).serve_forever()")

			if err := serverCmd.Start(); err != nil {
				t.Errorf("在ns2中启动HTTP服务器失败: %v", err)
				return
			}
			defer func() {
				if serverCmd.Process != nil {
					serverCmd.Process.Kill()
				}
			}()

			// 等待服务器启动
			time.Sleep(2 * time.Second)

			// 从ns1连接到ns2的服务器
			clientCmd := exec.Command("ip", "netns", "exec", "test-ns1",
				"curl", "-m", "10", "http://192.168.2.2:8080")
			output, err := clientCmd.CombinedOutput()
			if err != nil {
				t.Errorf("从ns1连接ns2的HTTP服务器失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("跨命名空间HTTP通信成功，响应大小: %d bytes", len(output))
			}
		})

		// 测试并发连接
		t.Run("并发连接测试", func(t *testing.T) {
			// 在ns2中启动多个服务
			services := []int{8081, 8082, 8083}
			var serverCmds []*exec.Cmd

			for _, port := range services {
				cmd := exec.Command("ip", "netns", "exec", "test-ns2",
					"python3", "-c", fmt.Sprintf(`
import http.server
import socketserver
import threading

class ThreadedTCPServer(socketserver.ThreadingMixIn, socketserver.TCPServer):
    pass

server = ThreadedTCPServer(('192.168.2.2', %d), http.server.SimpleHTTPRequestHandler)
server.serve_forever()
`, port))

				if err := cmd.Start(); err != nil {
					t.Errorf("启动服务端口 %d 失败: %v", port, err)
					continue
				}
				serverCmds = append(serverCmds, cmd)
			}

			defer func() {
				for _, cmd := range serverCmds {
					if cmd.Process != nil {
						cmd.Process.Kill()
					}
				}
			}()

			// 等待所有服务启动
			time.Sleep(2 * time.Second)

			// 并发连接测试
			for _, port := range services {
				go func(p int) {
					cmd := exec.Command("ip", "netns", "exec", "test-ns1",
						"curl", "-m", "5", fmt.Sprintf("http://192.168.2.2:%d", p))
					if err := cmd.Run(); err != nil {
						t.Errorf("并发连接端口 %d 失败: %v", p, err)
					}
				}(port)
			}

			// 等待所有并发请求完成
			time.Sleep(3 * time.Second)
			t.Log("并发连接测试完成")
		})
	})
}

func TestIntegrationNamespaceToHostNetworking(t *testing.T) {
	if !isRootUser() {
		t.Skip("集成测试需要root权限")
	}

	manager, err := NewVethManager(DefaultManagerOptions())
	if err != nil {
		t.Fatalf("创建管理器失败: %v", err)
	}

	ctx := context.Background()
	if err := manager.Start(ctx); err != nil {
		t.Fatalf("启动管理器失败: %v", err)
	}
	defer manager.Stop(ctx)
	defer manager.Cleanup(ctx)

	testNamespace := "test-to-host-ns"

	t.Run("命名空间到主机网络访问测试", func(t *testing.T) {
		// 创建测试命名空间
		if err := createTestNamespace(testNamespace); err != nil {
			t.Fatalf("创建测试命名空间失败: %v", err)
		}
		defer deleteTestNamespace(testNamespace)

		config := &NamespaceVethConfig{
			PairName:       "ns-to-host",
			Namespace1:     "", // 主机命名空间
			Namespace2:     testNamespace,
			InterfaceName1: "veth-host-gw",
			InterfaceName2: "veth-ns-client",
			MTU:            1500,
			Network1: &NamespaceNetworkConfig{
				IPAddress: "10.100.50.1/24",
			},
			Network2: &NamespaceNetworkConfig{
				IPAddress: "10.100.50.2/24",
				Gateway:   "10.100.50.1",
				DNS:       []string{"8.8.8.8", "1.1.1.1"},
			},
		}

		pair, err := manager.CreateVethPairInNamespaces(ctx, config)
		if err != nil {
			t.Fatalf("创建命名空间到主机veth对失败: %v", err)
		}
		defer manager.DeleteNamespaceVethPair(ctx, pair.ID)

		// 等待接口配置完成
		time.Sleep(2 * time.Second)

		// 在主机上设置NAT规则，允许命名空间访问外网
		cmd := exec.Command("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", "10.100.50.0/24", "-j", "MASQUERADE")
		if err := cmd.Run(); err != nil {
			t.Logf("设置NAT规则失败: %v (可能需要手动配置)", err)
		}
		defer func() {
			// 清理NAT规则
			exec.Command("iptables", "-t", "nat", "-D", "POSTROUTING", "-s", "10.100.50.0/24", "-j", "MASQUERADE").Run()
		}()

		// 启用主机IP转发
		cmd = exec.Command("sysctl", "-w", "net.ipv4.ip_forward=1")
		cmd.Run() // 忽略错误，可能已经启用

		// 测试命名空间到主机的连通性
		t.Run("命名空间到主机连通性", func(t *testing.T) {
			cmd := exec.Command("ip", "netns", "exec", testNamespace, "ping", "-c", "3", "-W", "2", "10.100.50.1")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("命名空间到主机ping失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("命名空间到主机ping成功:\n%s", string(output))
			}
		})

		// 测试命名空间内DNS解析
		t.Run("命名空间DNS解析测试", func(t *testing.T) {
			cmd := exec.Command("ip", "netns", "exec", testNamespace, "nslookup", "google.com", "8.8.8.8")
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Logf("DNS解析测试失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("DNS解析成功:\n%s", string(output))
			}
		})

		// 测试访问主机服务
		t.Run("访问主机服务测试", func(t *testing.T) {
			// 在主机上启动临时HTTP服务器
			serverCmd := exec.Command("python3", "-c", "import http.server; import socketserver; socketserver.TCPServer(('10.100.50.1', 9090), http.server.SimpleHTTPRequestHandler).serve_forever()")
			if err := serverCmd.Start(); err != nil {
				t.Errorf("启动主机HTTP服务器失败: %v", err)
				return
			}
			defer func() {
				if serverCmd.Process != nil {
					serverCmd.Process.Kill()
				}
			}()

			// 等待服务器启动
			time.Sleep(1 * time.Second)

			// 从命名空间访问主机服务
			clientCmd := exec.Command("ip", "netns", "exec", testNamespace, "curl", "-m", "5", "http://10.100.50.1:9090")
			output, err := clientCmd.CombinedOutput()
			if err != nil {
				t.Errorf("从命名空间访问主机服务失败: %v\n输出: %s", err, string(output))
			} else {
				t.Logf("访问主机服务成功，响应大小: %d bytes", len(output))
			}
		})
	})
}

// 辅助函数

// createTestNamespace 创建测试命名空间
func createTestNamespace(name string) error {
	cmd := exec.Command("ip", "netns", "add", name)
	return cmd.Run()
}

// deleteTestNamespace 删除测试命名空间
func deleteTestNamespace(name string) error {
	cmd := exec.Command("ip", "netns", "delete", name)
	return cmd.Run()
}

// testNamespaceConnectivity 测试命名空间连通性
// func testNamespaceConnectivity(namespace, targetIP string) error {
// 	cmd := exec.Command("ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "1", targetIP)
// 	output, err := cmd.CombinedOutput()
// 	if err != nil {
// 		return fmt.Errorf("ping failed: %v, output: %s", err, string(output))
// 	}
// 	return nil
// }

// runTestCommand 运行测试命令
func runTestCommand(cmd string) error {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return fmt.Errorf("空命令")
	}

	command := exec.Command(parts[0], parts[1:]...)
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("命令执行失败: %s, 输出: %s", err, string(output))
	}
	return nil
}
