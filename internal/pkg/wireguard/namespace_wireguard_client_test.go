//go:build linux

package wireguard

import (
	"fmt"
	nsutil "isoguard/internal/pkg/netns"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestNamespaceAwareWireGuardClient_Basic(t *testing.T) {
	if !isRoot() {
		t.Skip("requires root privileges to create namespace")
	}
	nsManager := nsutil.NewManager(nil)
	client := NewNamespaceWireGuardClient(nsManager, nil)
	defer client.Close()
	privateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("failed to generate private key: %v", err)
	}
	namespace := "test-client-basic"
	err = nsManager.CreateNamespace(namespace)
	if err != nil {
		t.Fatalf("failed to create namespace: %v", err)
	}
	defer nsManager.DeleteNamespace(namespace)
	networkManager := NewNetworkManager()
	networkManager.SetNamespaceManager(nsManager)
	deviceName := "wg-test"
	err = networkManager.CreateInterfaceInNamespace(deviceName, namespace)
	if err != nil {
		t.Fatalf("failed to create interface: %v", err)
	}
	defer networkManager.DeleteInterfaceInNamespace(deviceName, namespace)
	listenPort := 51820
	config := wgtypes.Config{
		PrivateKey: &privateKey,
		ListenPort: &listenPort,
	}
	err = client.ConfigureDevice(namespace, deviceName, config)
	if err != nil {
		t.Fatalf("failed to configure device: %v", err)
	}
	device, err := client.Device(namespace, deviceName)
	if err != nil {
		t.Fatalf("failed to get device info: %v", err)
	}
	if device.Name != deviceName {
		t.Errorf("device name = %s, expected %s", device.Name, deviceName)
	}
	if device.PrivateKey != privateKey {
		t.Errorf("private key mismatch")
	}
	if device.ListenPort <= 0 {
		t.Errorf("listen port = %d, expected > 0", device.ListenPort)
	}
}
func TestNamespaceAwareWireGuardClient_MultipleNamespaces(t *testing.T) {
	if !isRoot() {
		t.Skip("requires root privileges to create namespace")
	}
	nsManager := nsutil.NewManager(nil)
	client := NewNamespaceWireGuardClient(nsManager, nil)
	defer client.Close()
	networkManager := NewNetworkManager()
	networkManager.SetNamespaceManager(nsManager)
	namespaces := []string{"test-multi-1", "test-multi-2", "test-multi-3"}
	devices := make(map[string]*wgtypes.Device)
	defer func() {
		for _, ns := range namespaces {
			networkManager.DeleteInterfaceInNamespace("wg-test", ns)
			nsManager.DeleteNamespace(ns)
		}
	}()
	for _, namespace := range namespaces {
		err := nsManager.CreateNamespace(namespace)
		if err != nil {
			t.Fatalf("failed to create namespace %s: %v", namespace, err)
		}
		deviceName := "wg-test"
		err = networkManager.CreateInterfaceInNamespace(deviceName, namespace)
		if err != nil {
			t.Fatalf("failed to create interface in namespace %s: %v", namespace, err)
		}
		privateKey, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			t.Fatalf("failed to generate private key: %v", err)
		}
		config := wgtypes.Config{
			PrivateKey: &privateKey,
			ListenPort: &[]int{51820}[0],
		}
		err = client.ConfigureDevice(namespace, deviceName, config)
		if err != nil {
			t.Fatalf("failed to configure device in namespace %s: %v", namespace, err)
		}
		device, err := client.Device(namespace, deviceName)
		if err != nil {
			t.Fatalf("failed to get device info from namespace %s: %v", namespace, err)
		}
		devices[namespace] = device
	}
	for _, namespace := range namespaces {
		device := devices[namespace]
		if device.Name != "wg-test" {
			t.Errorf("device name in namespace %s = %s, expected wg-test", namespace, device.Name)
		}
		if device.ListenPort != 51820 {
			t.Errorf("listen port in namespace %s = %d, expected 51820", namespace, device.ListenPort)
		}
	}
	for _, namespace := range namespaces {
		deviceList, err := client.Devices(namespace)
		if err != nil {
			t.Errorf("failed to list devices in namespace %s: %v", namespace, err)
			continue
		}
		if len(deviceList) != 1 {
			t.Errorf("device count in namespace %s = %d, expected 1", namespace, len(deviceList))
			continue
		}
		if deviceList[0].Name != "wg-test" {
			t.Errorf("device name in namespace %s = %s, expected wg-test", namespace, deviceList[0].Name)
		}
	}
}
func TestNamespaceAwareWireGuardClient_ConcurrentAccess(t *testing.T) {
	if !isRoot() {
		t.Skip("requires root privileges to create namespace")
	}
	nsManager := nsutil.NewManager(nil)
	client := NewNamespaceWireGuardClient(nsManager, nil)
	defer client.Close()
	networkManager := NewNetworkManager()
	networkManager.SetNamespaceManager(nsManager)
	numNamespaces := 5
	var wg sync.WaitGroup
	errors := make(chan error, numNamespaces)
	for i := 0; i < numNamespaces; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			namespace := fmt.Sprintf("test-concurrent-%d", idx)
			deviceName := "wg-test"
			err := nsManager.CreateNamespace(namespace)
			if err != nil {
				errors <- fmt.Errorf("failed to create namespace %s: %w", namespace, err)
				return
			}
			defer nsManager.DeleteNamespace(namespace)
			err = networkManager.CreateInterfaceInNamespace(deviceName, namespace)
			if err != nil {
				errors <- fmt.Errorf("failed to create interface in namespace %s: %w", namespace, err)
				return
			}
			defer networkManager.DeleteInterfaceInNamespace(deviceName, namespace)
			privateKey, err := wgtypes.GeneratePrivateKey()
			if err != nil {
				errors <- fmt.Errorf("failed to generate private key: %w", err)
				return
			}
			config := wgtypes.Config{
				PrivateKey: &privateKey,
				ListenPort: &[]int{51820 + idx}[0],
			}
			err = client.ConfigureDevice(namespace, deviceName, config)
			if err != nil {
				errors <- fmt.Errorf("failed to configure device in namespace %s: %w", namespace, err)
				return
			}
			for j := 0; j < 10; j++ {
				device, err := client.Device(namespace, deviceName)
				if err != nil {
					errors <- fmt.Errorf("failed to get device info from namespace %s (attempt %d): %w", namespace, j+1, err)
					return
				}
				if device.Name != deviceName {
					errors <- fmt.Errorf("device name mismatch in namespace %s: got %s, expected %s", namespace, device.Name, deviceName)
					return
				}
				time.Sleep(10 * time.Millisecond)
			}
		}(i)
	}
	wg.Wait()
	close(errors)
	var allErrors []error
	for err := range errors {
		allErrors = append(allErrors, err)
	}
	if len(allErrors) > 0 {
		t.Errorf("concurrent test had %d errors:", len(allErrors))
		for i, err := range allErrors {
			t.Errorf("error %d: %v", i+1, err)
		}
	}
}
func TestNamespaceAwareWireGuardClient_PeerManagement(t *testing.T) {
	if !isRoot() {
		t.Skip("requires root privileges to create namespace")
	}
	nsManager := nsutil.NewManager(nil)
	client := NewNamespaceWireGuardClient(nsManager, nil)
	defer client.Close()
	networkManager := NewNetworkManager()
	networkManager.SetNamespaceManager(nsManager)
	namespace := "test-peer-mgmt"
	deviceName := "wg-test"
	err := nsManager.CreateNamespace(namespace)
	if err != nil {
		t.Fatalf("failed to create namespace: %v", err)
	}
	defer nsManager.DeleteNamespace(namespace)
	err = networkManager.CreateInterfaceInNamespace(deviceName, namespace)
	if err != nil {
		t.Fatalf("failed to create interface: %v", err)
	}
	defer networkManager.DeleteInterfaceInNamespace(deviceName, namespace)
	serverPrivateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("failed to generate server private key: %v", err)
	}
	clientPrivateKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatalf("failed to generate client private key: %v", err)
	}
	clientPublicKey := clientPrivateKey.PublicKey()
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
		t.Fatalf("failed to configure device: %v", err)
	}
	device, err := client.Device(namespace, deviceName)
	if err != nil {
		t.Fatalf("failed to get device info: %v", err)
	}
	if len(device.Peers) != 1 {
		t.Fatalf("peer count = %d, expected 1", len(device.Peers))
	}
	peer := device.Peers[0]
	if peer.PublicKey != clientPublicKey {
		t.Errorf("peer public key mismatch")
	}
	if len(peer.AllowedIPs) != 1 || peer.AllowedIPs[0].String() != "10.0.0.2/32" {
		t.Errorf("peer allowed IPs = %v, expected [10.0.0.2/32]", peer.AllowedIPs)
	}
}
func TestNamespaceAwareWireGuardClient_ClientCaching(t *testing.T) {
	if !isRoot() {
		t.Skip("requires root privileges to create namespace")
	}
	nsManager := nsutil.NewManager(nil)
	client := NewNamespaceWireGuardClient(nsManager, nil)
	defer client.Close()
	namespace := "test-caching"
	err := nsManager.CreateNamespace(namespace)
	if err != nil {
		t.Fatalf("failed to create namespace: %v", err)
	}
	defer nsManager.DeleteNamespace(namespace)
	_, err = client.Device(namespace, "nonexistent-device")
	cachedCount := client.CachedClientCount()
	if cachedCount != 1 {
		t.Errorf("cached client count = %d, expected 1", cachedCount)
	}
	_, err = client.Device(namespace, "nonexistent-device")
	cachedCount = client.CachedClientCount()
	if cachedCount != 1 {
		t.Errorf("cached client count = %d, expected 1", cachedCount)
	}
}
func TestNamespaceAwareWireGuardClient_ErrorHandling(t *testing.T) {
	nsManager := nsutil.NewManager(nil)
	client := NewNamespaceWireGuardClient(nsManager, nil)
	defer client.Close()
	_, err := client.Device("nonexistent", "wg-test")
	if err == nil {
		t.Error("expected error when getting device in non-existent namespace")
	}
	if isRoot() {
		namespace := "test-error"
		err := nsManager.CreateNamespace(namespace)
		if err != nil {
			t.Fatalf("failed to create namespace: %v", err)
		}
		defer nsManager.DeleteNamespace(namespace)
		_, err = client.Device(namespace, "nonexistent-device")
		if err == nil {
			t.Error("expected error when getting non-existent device")
		}
	}
}
func isRoot() bool {
	return os.Geteuid() == 0
}
