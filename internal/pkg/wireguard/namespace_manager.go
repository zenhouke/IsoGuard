//go:build linux

package wireguard

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/vishvananda/netns"
	"go.uber.org/zap"
)

// NamespaceManager 网络命名空间管理器
type NamespaceManager interface {
	// 命名空间管理
	CreateNamespace(name string) error
	DeleteNamespace(name string) error
	NamespaceExists(name string) (bool, error)
	ListNamespaces() ([]string, error)

	// 在指定命名空间中执行操作
	ExecuteInNamespace(namespace string, fn func() error) error

	// 获取当前命名空间
	GetCurrentNamespace() (netns.NsHandle, error)

	// 设置默认命名空间
	SetDefaultNamespace(namespace string) error
}

// namespaceManager 命名空间管理器实现
type namespaceManager struct {
	// 命名空间缓存
	namespaces map[string]netns.NsHandle
	mu         sync.RWMutex

	// 默认命名空间
	defaultNamespace string

	// 日志记录
	logger *zap.Logger
}

// NewNamespaceManager 创建新的命名空间管理器
func NewNamespaceManager(logger *zap.Logger) NamespaceManager {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &namespaceManager{
		namespaces: make(map[string]netns.NsHandle),
		logger:     logger,
	}
}

// CreateNamespace 创建网络命名空间（不切换当前进程的命名空间）
func (nm *namespaceManager) CreateNamespace(name string) error {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	// 检查是否已存在
	if _, exists := nm.namespaces[name]; exists {
		return fmt.Errorf("namespace %s already exists", name)
	}

	nm.logger.Info("Creating network namespace (safe mode - no process ns switching)", zap.String("name", name))

	// 使用子进程创建命名空间，避免切换当前进程的命名空间
	if err := nm.createNamespaceViaSubprocess(name); err != nil {
		return fmt.Errorf("failed to create namespace %s via subprocess: %w", name, err)
	}

	// 等待命名空间文件创建完成
	time.Sleep(100 * time.Millisecond)

	// 使用第三方库获取命名空间句柄（不会切换命名空间）
	newNs, err := netns.GetFromName(name)
	if err != nil {
		// 如果获取失败，尝试清理
		nm.cleanupFailedNamespace(name)
		return fmt.Errorf("failed to get namespace handle for %s: %w", name, err)
	}

	// 缓存命名空间句柄
	nm.namespaces[name] = newNs

	nm.logger.Info("Network namespace created successfully", zap.String("name", name))
	return nil
}

// createNamespaceViaSubprocess 通过子进程创建命名空间
func (nm *namespaceManager) createNamespaceViaSubprocess(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 使用ip命令创建命名空间
	cmd := exec.CommandContext(ctx, "ip", "netns", "add", name)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to create namespace %s: %w, output: %s", name, err, string(output))
	}

	nm.logger.Debug("Namespace created successfully via subprocess",
		zap.String("name", name))

	return nil
}

// cleanupFailedNamespace 清理创建失败的命名空间
func (nm *namespaceManager) cleanupFailedNamespace(name string) {
	nm.logger.Debug("Cleaning up failed namespace", zap.String("name", name))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ip", "netns", "del", name)
	cmd.Run() // 忽略错误，因为这是清理操作
}

// DeleteNamespace 删除网络命名空间
func (nm *namespaceManager) DeleteNamespace(name string) error {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	// 检查是否存在
	nsHandle, exists := nm.namespaces[name]
	if !exists {
		// 尝试通过名称获取
		handle, err := netns.GetFromName(name)
		if err != nil {
			// 命名空间不存在，认为删除成功
			return nil
		}
		nsHandle = handle
	}

	nm.logger.Info("Deleting network namespace", zap.String("name", name))

	// 关闭句柄
	if err := nsHandle.Close(); err != nil {
		nm.logger.Error("Failed to close namespace handle", zap.String("name", name), zap.Error(err))
	}

	// 删除命名空间
	if err := netns.DeleteNamed(name); err != nil {
		return fmt.Errorf("failed to delete namespace %s: %w", name, err)
	}

	// 从缓存中删除
	delete(nm.namespaces, name)

	nm.logger.Info("Network namespace deleted successfully", zap.String("name", name))
	return nil
}

// NamespaceExists 检查命名空间是否存在
func (nm *namespaceManager) NamespaceExists(name string) (bool, error) {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	// 先检查缓存
	if _, exists := nm.namespaces[name]; exists {
		return true, nil
	}

	// 尝试通过名称获取
	handle, err := netns.GetFromName(name)
	if err != nil {
		return false, nil
	}

	// 缓存句柄
	nm.namespaces[name] = handle
	return true, nil
}

// ListNamespaces 列出所有命名空间
func (nm *namespaceManager) ListNamespaces() ([]string, error) {
	// 读取 /var/run/netns 目录
	entries, err := os.ReadDir("/var/run/netns")
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read netns directory: %w", err)
	}

	var namespaces []string
	for _, entry := range entries {
		if !entry.IsDir() {
			namespaces = append(namespaces, entry.Name())
		}
	}

	return namespaces, nil
}

// ExecuteInNamespace 在指定命名空间中执行操作
func (nm *namespaceManager) ExecuteInNamespace(namespace string, fn func() error) error {
	// 锁定当前 goroutine 到 OS 线程
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// 获取当前命名空间
	originalNs, err := netns.Get()
	if err != nil {
		return fmt.Errorf("failed to get current namespace: %w", err)
	}
	defer originalNs.Close()

	// 获取目标命名空间
	var targetNs netns.NsHandle
	if namespace == "" || namespace == "default" {
		// 使用默认命名空间
		targetNs = originalNs
	} else {
		nm.mu.RLock()
		nsHandle, exists := nm.namespaces[namespace]
		nm.mu.RUnlock()

		if !exists {
			// 尝试获取命名空间
			handle, err := netns.GetFromName(namespace)
			if err != nil {
				return fmt.Errorf("namespace %s not found: %w", namespace, err)
			}

			// 缓存句柄
			nm.mu.Lock()
			nm.namespaces[namespace] = handle
			nm.mu.Unlock()

			nsHandle = handle
		}
		targetNs = nsHandle
	}

	// 切换到目标命名空间
	if err := netns.Set(targetNs); err != nil {
		return fmt.Errorf("failed to switch to namespace %s: %w", namespace, err)
	}

	// 确保在函数结束时切换回原命名空间
	defer func() {
		if err := netns.Set(originalNs); err != nil {
			nm.logger.Error("Failed to restore original namespace", zap.Error(err))
		}
	}()

	nm.logger.Debug("Executing function in namespace", zap.String("namespace", namespace))

	// 执行函数
	return fn()
}

// GetCurrentNamespace 获取当前命名空间
func (nm *namespaceManager) GetCurrentNamespace() (netns.NsHandle, error) {
	return netns.Get()
}

// SetDefaultNamespace 设置默认命名空间
func (nm *namespaceManager) SetDefaultNamespace(namespace string) error {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if namespace != "" {
		// 验证命名空间存在
		exists, err := nm.NamespaceExists(namespace)
		if err != nil {
			return fmt.Errorf("failed to check namespace existence: %w", err)
		}
		if !exists {
			return fmt.Errorf("namespace %s does not exist", namespace)
		}
	}

	nm.defaultNamespace = namespace
	nm.logger.Info("Default namespace set", zap.String("namespace", namespace))
	return nil
}

// 辅助方法：清理所有缓存的命名空间句柄
func (nm *namespaceManager) Cleanup() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	for name, handle := range nm.namespaces {
		if err := handle.Close(); err != nil {
			nm.logger.Error("Failed to close namespace handle during cleanup",
				zap.String("name", name), zap.Error(err))
		}
	}

	nm.namespaces = make(map[string]netns.NsHandle)
}
