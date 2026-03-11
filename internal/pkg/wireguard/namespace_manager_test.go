//go:build linux

package wireguard

import (
	"os"
	"testing"

	"go.uber.org/zap"
)

func TestNamespaceManager_Basic(t *testing.T) {
	// 检查是否以root权限运行测试
	if os.Geteuid() != 0 {
		t.Skip("需要root权限才能运行网络命名空间测试")
	}

	logger := zap.NewNop()
	nm := NewNamespaceManager(logger)

	testNamespace := "test-wg-ns"

	// 测试创建命名空间
	err := nm.CreateNamespace(testNamespace)
	if err != nil {
		t.Fatalf("创建命名空间失败: %v", err)
	}

	// 测试检查命名空间存在
	exists, err := nm.NamespaceExists(testNamespace)
	if err != nil {
		t.Fatalf("检查命名空间存在失败: %v", err)
	}
	if !exists {
		t.Errorf("命名空间应该存在")
	}

	// 测试列出命名空间
	namespaces, err := nm.ListNamespaces()
	if err != nil {
		t.Fatalf("列出命名空间失败: %v", err)
	}

	found := false
	for _, ns := range namespaces {
		if ns == testNamespace {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("新创建的命名空间应该在列表中")
	}

	// 测试在命名空间中执行操作
	executed := false
	err = nm.ExecuteInNamespace(testNamespace, func() error {
		executed = true
		return nil
	})
	if err != nil {
		t.Fatalf("在命名空间中执行操作失败: %v", err)
	}
	if !executed {
		t.Errorf("函数应该被执行")
	}

	// 清理：删除命名空间
	err = nm.DeleteNamespace(testNamespace)
	if err != nil {
		t.Fatalf("删除命名空间失败: %v", err)
	}

	// 验证命名空间已被删除
	exists, err = nm.NamespaceExists(testNamespace)
	if err != nil {
		t.Fatalf("检查命名空间存在失败: %v", err)
	}
	if exists {
		t.Errorf("命名空间应该已被删除")
	}
}

func TestNamespaceManager_ConcurrentAccess(t *testing.T) {
	// 检查是否以root权限运行测试
	if os.Geteuid() != 0 {
		t.Skip("需要root权限才能运行网络命名空间测试")
	}

	logger := zap.NewNop()
	nm := NewNamespaceManager(logger)

	// 这个测试验证并发访问的安全性
	// 由于网络命名空间操作本身需要谨慎，这里主要测试读操作的并发性

	// 创建一个测试命名空间
	testNamespace := "test-concurrent-ns"
	err := nm.CreateNamespace(testNamespace)
	if err != nil {
		t.Fatalf("创建命名空间失败: %v", err)
	}
	defer nm.DeleteNamespace(testNamespace)

	// 并发检查命名空间存在性
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			exists, err := nm.NamespaceExists(testNamespace)
			if err != nil {
				t.Errorf("并发检查命名空间存在失败: %v", err)
			}
			if !exists {
				t.Errorf("命名空间应该存在")
			}
			done <- true
		}()
	}

	// 等待所有goroutine完成
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestNamespaceManager_DefaultNamespace(t *testing.T) {
	logger := zap.NewNop()
	nm := NewNamespaceManager(logger)

	// 测试设置默认命名空间为空字符串（默认命名空间）
	err := nm.SetDefaultNamespace("")
	if err != nil {
		t.Fatalf("设置默认命名空间失败: %v", err)
	}

	// 测试在默认命名空间中执行操作
	executed := false
	err = nm.ExecuteInNamespace("", func() error {
		executed = true
		return nil
	})
	if err != nil {
		t.Fatalf("在默认命名空间中执行操作失败: %v", err)
	}
	if !executed {
		t.Errorf("函数应该被执行")
	}
}

func TestNamespaceManager_ErrorHandling(t *testing.T) {
	logger := zap.NewNop()
	nm := NewNamespaceManager(logger)

	// 测试在不存在的命名空间中执行操作
	err := nm.ExecuteInNamespace("non-existent-namespace", func() error {
		return nil
	})
	if err == nil {
		t.Errorf("在不存在的命名空间中执行操作应该失败")
	}

	// 测试删除不存在的命名空间（应该成功）
	err = nm.DeleteNamespace("non-existent-namespace")
	if err != nil {
		t.Errorf("删除不存在的命名空间应该成功: %v", err)
	}

	// 测试重复创建同名命名空间
	if os.Geteuid() == 0 {
		testNamespace := "test-duplicate-ns"

		err := nm.CreateNamespace(testNamespace)
		if err != nil {
			t.Fatalf("创建命名空间失败: %v", err)
		}
		defer nm.DeleteNamespace(testNamespace)

		err = nm.CreateNamespace(testNamespace)
		if err == nil {
			t.Errorf("重复创建同名命名空间应该失败")
		}
	}
}
