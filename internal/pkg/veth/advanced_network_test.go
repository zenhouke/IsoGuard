//go:build linux

package veth

import (
	"testing"
	"time"
)

func TestAdvancedNetworkingWithHelpers(t *testing.T) {

	env, err := NewTestEnvironment(t)
	if err != nil {
		return
	}
	defer env.Cleanup()
	t.Run("cross-namespace network test with helper functions", func(t *testing.T) {

		if err := env.CreateTestNamespace("client-ns"); err != nil {
			t.Fatalf("failed to create client namespace: %v", err)
		}
		if err := env.CreateTestNamespace("server-ns"); err != nil {
			t.Fatalf("failed to create server namespace: %v", err)
		}

		config := env.GenerateTestNamespaceConfig("helper-test")
		config.Namespace1 = "client-ns"
		config.Namespace2 = "server-ns"
		config.Network1.IPAddress = "172.16.1.10/24"
		config.Network2.IPAddress = "172.16.1.20/24"
		config.Network2.Gateway = "172.16.1.10"

		pair, err := env.CreateTestNamespaceVethPair(config)
		if err != nil {
			t.Fatalf("failed to create test veth pair: %v", err)
		}

		time.Sleep(2 * time.Second)

		t.Run("bidirectional connectivity test", func(t *testing.T) {
			err := env.TestBidirectionalConnectivity(
				"client-ns", "172.16.1.10",
				"server-ns", "172.16.1.20",
				5*time.Second,
			)
			if err != nil {
				t.Errorf("bidirectional connectivity test failed: %v", err)
			}
		})

		t.Run("HTTP communication test", func(t *testing.T) {

			_, err := env.StartHTTPServerInNamespace("server-ns", "172.16.1.20", 8080)
			if err != nil {
				t.Fatalf("failed to start HTTP server: %v", err)
			}

			time.Sleep(1 * time.Second)

			response, err := env.TestHTTPRequest("client-ns", "http://172.16.1.20:8080", 5*time.Second)
			if err != nil {
				t.Errorf("HTTP request failed: %v", err)
			} else {
				t.Logf("HTTP response successful, size: %d bytes", len(response))
			}
		})

		t.Run("large data transfer test", func(t *testing.T) {
			err := env.TestDataTransfer("client-ns", "server-ns", "172.16.1.10", "172.16.1.20", 512*1024)
			if err != nil {
				t.Errorf("large data transfer failed: %v", err)
			} else {
				t.Log("large data transfer test successful")
			}
		})

		t.Run("concurrent connection test", func(t *testing.T) {
			ports := []int{8081, 8082, 8083}
			err := env.TestConcurrentConnections("client-ns", "server-ns", "172.16.1.20", ports, 3)
			if err != nil {
				t.Errorf("concurrent connection test failed: %v", err)
			} else {
				t.Log("concurrent connection test successful")
			}
		})

		t.Run("veth pair connectivity verification", func(t *testing.T) {
			err := env.VerifyVethPairConnectivity(
				config.InterfaceName1, config.InterfaceName2,
				config.Namespace1, config.Namespace2,
			)
			if err != nil {
				t.Errorf("veth pair connectivity verification failed: %v", err)
			}
		})
		t.Logf("advanced network test completed, veth pair ID: %s", pair.ID)
	})
}

func TestComplexNetworkTopology(t *testing.T) {
	env, err := NewTestEnvironment(t)
	if err != nil {
		return
	}
	defer env.Cleanup()
	t.Run("complex network topology test", func(t *testing.T) {

		namespaces := []string{"web-ns", "gateway-ns", "db-ns"}
		for _, ns := range namespaces {
			if err := env.CreateTestNamespace(ns); err != nil {
				t.Fatalf("failed to create namespace %s: %v", ns, err)
			}
		}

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
			t.Fatalf("failed to create web-gateway connection: %v", err)
		}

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
			t.Fatalf("failed to create gateway-db connection: %v", err)
		}

		time.Sleep(3 * time.Second)

		if err := env.EnableIPForwarding("gateway-ns"); err != nil {
			t.Errorf("failed to enable gateway IP forwarding: %v", err)
		}

		if err := env.SetupRouting("web-ns", "10.2.2.0/24", "10.1.1.1"); err != nil {
			t.Errorf("failed to setup web to db routing: %v", err)
		}

		if err := env.SetupRouting("db-ns", "10.1.1.0/24", "10.2.2.1"); err != nil {
			t.Errorf("failed to setup db to web routing: %v", err)
		}

		t.Run("test direct connection", func(t *testing.T) {

			err := env.TestNetworkConnectivity("web-ns", "10.1.1.1", 3*time.Second)
			if err != nil {
				t.Errorf("web to gateway connectivity failed: %v", err)
			}

			err = env.TestNetworkConnectivity("gateway-ns", "10.2.2.10", 3*time.Second)
			if err != nil {
				t.Errorf("gateway to database connectivity failed: %v", err)
			}
		})

		t.Run("test three-tier connectivity", func(t *testing.T) {

			err := env.TestNetworkConnectivity("web-ns", "10.2.2.10", 5*time.Second)
			if err != nil {
				t.Errorf("web to database routing connectivity failed: %v", err)
			}

			err = env.TestNetworkConnectivity("db-ns", "10.1.1.10", 5*time.Second)
			if err != nil {
				t.Errorf("database to web routing connectivity failed: %v", err)
			}
		})

		t.Run("test three-tier application communication", func(t *testing.T) {

			_, err := env.StartHTTPServerInNamespace("db-ns", "10.2.2.10", 3306)
			if err != nil {
				t.Fatalf("failed to start database service: %v", err)
			}

			time.Sleep(1 * time.Second)

			response, err := env.TestHTTPRequest("web-ns", "http://10.2.2.10:3306", 10*time.Second)
			if err != nil {
				t.Errorf("web access to database failed: %v", err)
			} else {
				t.Logf("three-tier communication successful, response size: %d bytes", len(response))
			}
		})
		t.Log("complex network topology test completed")
	})
}

func TestNetworkIsolation(t *testing.T) {
	env, err := NewTestEnvironment(t)
	if err != nil {
		return
	}
	defer env.Cleanup()
	t.Run("network isolation test", func(t *testing.T) {

		namespaces := []string{"isolated1", "isolated2", "bridge"}
		for _, ns := range namespaces {
			if err := env.CreateTestNamespace(ns); err != nil {
				t.Fatalf("failed to create namespace: %v", err)
			}
		}

		config1 := env.GenerateTestNamespaceConfig("isolation-test1")
		config1.Namespace1 = "isolated1"
		config1.Namespace2 = "bridge"
		config1.Network1.IPAddress = "192.168.10.10/24"
		config1.Network1.Gateway = ""
		config1.Network2.IPAddress = "192.168.10.1/24"
		config1.Network2.Gateway = ""
		_, err := env.CreateTestNamespaceVethPair(config1)
		if err != nil {
			t.Fatalf("failed to create network 1: %v", err)
		}

		config2 := env.GenerateTestNamespaceConfig("isolation-test2")
		config2.Namespace1 = "isolated2"
		config2.Namespace2 = "bridge"
		config2.Network1.IPAddress = "192.168.20.10/24"
		config2.Network1.Gateway = ""
		config2.Network2.IPAddress = "192.168.20.1/24"
		config2.Network2.Gateway = ""
		_, err = env.CreateTestNamespaceVethPair(config2)
		if err != nil {
			t.Fatalf("failed to create network 2: %v", err)
		}

		time.Sleep(2 * time.Second)

		t.Run("verify network isolation", func(t *testing.T) {

			err := env.TestNetworkConnectivity("isolated1", "192.168.20.10", 2*time.Second)
			if err == nil {
				t.Error("network isolation failed: isolated1 should not be able to directly access isolated2")
			} else {
				t.Log("network isolation correct: isolated1 cannot directly access isolated2")
			}
		})

		t.Run("verify bridge connectivity", func(t *testing.T) {

			err := env.TestNetworkConnectivity("isolated1", "192.168.10.1", 3*time.Second)
			if err != nil {
				t.Errorf("bridge connectivity failed: %v", err)
			}

			err = env.TestNetworkConnectivity("isolated2", "192.168.20.1", 3*time.Second)
			if err != nil {
				t.Errorf("bridge connectivity failed: %v", err)
			}
		})
		t.Log("network isolation test completed")
	})
}
