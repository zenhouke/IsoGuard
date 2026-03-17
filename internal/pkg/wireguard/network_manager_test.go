//go:build linux

package wireguard

import (
	"testing"
)

func TestNetworkManager_InterfaceExists(t *testing.T) {
	nm := NewNetworkManager()
	exists, err := nm.InterfaceExists("non-existent-interface")
	if err != nil {
		t.Fatalf("InterfaceExists failed: %v", err)
	}
	if exists {
		t.Error("non-existent interface should not exist")
	}
}
func TestNetworkManager_CreateAndDeleteInterface(t *testing.T) {
	if !isRunningAsRoot() {
		t.Skip("Skipping interface creation test - requires root privileges")
	}
	nm := NewNetworkManager()
	interfaceName := "wg-test-" + generateRandomString(6)
	defer func() {
		nm.DeleteInterface(interfaceName)
	}()
	err := nm.CreateInterface(interfaceName)
	if err != nil {
		t.Fatalf("Failed to create interface: %v", err)
	}
	exists, err := nm.InterfaceExists(interfaceName)
	if err != nil {
		t.Fatalf("Failed to check interface existence: %v", err)
	}
	if !exists {
		t.Error("Interface should exist after creation")
	}
	err = nm.DeleteInterface(interfaceName)
	if err != nil {
		t.Fatalf("Failed to delete interface: %v", err)
	}
	exists, err = nm.InterfaceExists(interfaceName)
	if err != nil {
		t.Fatalf("Failed to check interface existence after deletion: %v", err)
	}
	if exists {
		t.Error("Interface should not exist after deletion")
	}
}
func isRunningAsRoot() bool {
	nm := NewNetworkManager()
	testName := "wg-permission-test"
	err := nm.CreateInterface(testName)
	if err == nil {
		nm.DeleteInterface(testName)
		return true
	}
	return false
}
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[i%len(charset)]
	}
	return string(result)
}
