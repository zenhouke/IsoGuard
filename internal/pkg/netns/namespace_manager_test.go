//go:build linux

package netns

import (
	"fmt"

	"os"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestNamespaceManager_Basic(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root privileges to run network namespace tests")
	}
	logger := zap.NewNop()
	nm := NewManager(logger)
	testNamespace := "test-wg-ns"
	err := nm.CreateNamespace(testNamespace)
	if err != nil {
		t.Fatalf("failed to create namespace: %v", err)
	}
	exists, err := nm.NamespaceExists(testNamespace)
	if err != nil {
		t.Fatalf("failed to check namespace existence: %v", err)
	}
	if !exists {
		t.Errorf("namespace should exist")
	}
	namespaces, err := nm.ListNamespaces()
	if err != nil {
		t.Fatalf("failed to list namespaces: %v", err)
	}
	found := false
	for _, ns := range namespaces {
		if ns == testNamespace {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("newly created namespace should be in the list")
	}
	executed := false
	err = nm.ExecuteInNamespace(testNamespace, func() error {
		executed = true
		return nil
	})
	if err != nil {
		t.Fatalf("failed to execute in namespace: %v", err)
	}
	if !executed {
		t.Errorf("function should be executed")
	}
	err = nm.DeleteNamespace(testNamespace)
	if err != nil {
		t.Fatalf("failed to delete namespace: %v", err)
	}
	exists, err = nm.NamespaceExists(testNamespace)
	if err != nil {
		t.Fatalf("failed to check namespace existence: %v", err)
	}
	if exists {
		t.Errorf("namespace should have been deleted")
	}
}
func TestNamespaceManager_ConcurrentAccess(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root privileges to run network namespace tests")
	}
	logger := zap.NewNop()
	nm := NewManager(logger)
	testNamespace := "test-concurrent-ns"
	err := nm.CreateNamespace(testNamespace)
	if err != nil {
		t.Fatalf("failed to create namespace: %v", err)
	}
	defer nm.DeleteNamespace(testNamespace)
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			exists, err := nm.NamespaceExists(testNamespace)
			if err != nil {
				t.Errorf("concurrent check namespace existence failed: %v", err)
			}
			if !exists {
				t.Errorf("namespace should exist")
			}
			done <- true
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}
}
func TestNamespaceManager_DefaultNamespace(t *testing.T) {
	logger := zap.NewNop()
	nm := NewManager(logger)
	err := nm.SetDefaultNamespace("")
	if err != nil {
		t.Fatalf("failed to set default namespace: %v", err)
	}
	executed := false
	err = nm.ExecuteInNamespace("", func() error {
		executed = true
		return nil
	})
	if err != nil {
		t.Fatalf("failed to execute in default namespace: %v", err)
	}
	if !executed {
		t.Errorf("function should be executed")
	}
}
func TestNamespaceManager_ErrorHandling(t *testing.T) {
	logger := zap.NewNop()
	nm := NewManager(logger)
	err := nm.ExecuteInNamespace("non-existent-namespace", func() error {
		return nil
	})
	if err == nil {
		t.Errorf("operating in non-existent namespace should fail")
	}
	err = nm.DeleteNamespace("non-existent-namespace")
	if err != nil {
		t.Errorf("deleting non-existent namespace should succeed: %v", err)
	}
	if os.Geteuid() == 0 {
		testNamespace := "test-duplicate-ns"
		err := nm.CreateNamespace(testNamespace)
		if err != nil {
			t.Fatalf("failed to create namespace: %v", err)
		}
		defer nm.DeleteNamespace(testNamespace)
		err = nm.CreateNamespace(testNamespace)
		if err == nil {
			t.Errorf("creating duplicate namespace with same name should fail")
		}
	}
}

func TestNamespaceManager_SetDefaultNamespace_NoDeadlock(t *testing.T) {
	nm := NewManager(zap.NewNop())

	done := make(chan error, 1)
	go func() {
		done <- nm.SetDefaultNamespace("")
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("SetDefaultNamespace timed out, possible deadlock")
	}
}

func TestNamespaceManager_NamespaceExists_ConcurrentCacheFill(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root privileges to run network namespace tests")
	}

	nm := NewManager(zap.NewNop())
	nsName := "test-ns-exists-race"

	if err := nm.CreateNamespace(nsName); err != nil {
		t.Fatalf("failed to create namespace: %v", err)
	}
	defer nm.DeleteNamespace(nsName)

	const workers = 20
	errCh := make(chan error, workers)
	var wg sync.WaitGroup
	done := make(chan struct{})

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			exists, err := nm.NamespaceExists(nsName)
			if err != nil {
				errCh <- err
				return
			}
			if !exists {
				errCh <- fmt.Errorf("namespace should exist")
				return
			}
			errCh <- nil
		}()
	}

	go func() {
		wg.Wait()
		close(errCh)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("concurrent NamespaceExists timed out")
	}

	for err := range errCh {
		if err != nil {
			t.Fatalf("concurrent NamespaceExists failed: %v", err)
		}
	}
}
