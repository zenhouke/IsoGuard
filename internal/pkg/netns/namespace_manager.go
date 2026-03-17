//go:build linux

package netns

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	vishnetns "github.com/vishvananda/netns"
	"go.uber.org/zap"
)

type Manager interface {
	CreateNamespace(name string) error
	DeleteNamespace(name string) error
	NamespaceExists(name string) (bool, error)
	ListNamespaces() ([]string, error)
	ExecuteInNamespace(namespace string, fn func() error) error
	GetCurrentNamespace() (vishnetns.NsHandle, error)
	SetDefaultNamespace(namespace string) error
}

type manager struct {
	namespaces       map[string]vishnetns.NsHandle
	mu               sync.RWMutex
	defaultNamespace string
	logger           *zap.Logger
}

func NewManager(logger *zap.Logger) Manager {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &manager{
		namespaces: make(map[string]vishnetns.NsHandle),
		logger:     logger,
	}
}

func (nm *manager) CreateNamespace(name string) error {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	if _, exists := nm.namespaces[name]; exists {
		return fmt.Errorf("namespace %s already exists", name)
	}
	nm.logger.Info("Creating network namespace (safe mode - no process ns switching)", zap.String("name", name))
	if err := nm.createNamespaceViaSubprocess(name); err != nil {
		return fmt.Errorf("failed to create namespace %s via subprocess: %w", name, err)
	}
	time.Sleep(100 * time.Millisecond)
	newNs, err := vishnetns.GetFromName(name)
	if err != nil {
		nm.cleanupFailedNamespace(name)
		return fmt.Errorf("failed to get namespace handle for %s: %w", name, err)
	}
	nm.namespaces[name] = newNs
	nm.logger.Info("Network namespace created successfully", zap.String("name", name))
	return nil
}

func (nm *manager) createNamespaceViaSubprocess(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ip", "netns", "add", name)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to create namespace %s: %w, output: %s", name, err, string(output))
	}
	nm.logger.Debug("Namespace created successfully via subprocess", zap.String("name", name))
	return nil
}

func (nm *manager) cleanupFailedNamespace(name string) {
	nm.logger.Debug("Cleaning up failed namespace", zap.String("name", name))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ip", "netns", "del", name)
	_ = cmd.Run()
}

func (nm *manager) DeleteNamespace(name string) error {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nsHandle, exists := nm.namespaces[name]
	if !exists {
		handle, err := vishnetns.GetFromName(name)
		if err != nil {
			return nil
		}
		nsHandle = handle
	}
	nm.logger.Info("Deleting network namespace", zap.String("name", name))
	if err := nsHandle.Close(); err != nil {
		nm.logger.Error("Failed to close namespace handle", zap.String("name", name), zap.Error(err))
	}
	if err := vishnetns.DeleteNamed(name); err != nil {
		return fmt.Errorf("failed to delete namespace %s: %w", name, err)
	}
	delete(nm.namespaces, name)
	nm.logger.Info("Network namespace deleted successfully", zap.String("name", name))
	return nil
}

func (nm *manager) NamespaceExists(name string) (bool, error) {
	nm.mu.RLock()
	if _, exists := nm.namespaces[name]; exists {
		nm.mu.RUnlock()
		return true, nil
	}
	nm.mu.RUnlock()

	handle, err := vishnetns.GetFromName(name)
	if err != nil {
		return false, nil
	}

	nm.mu.Lock()
	if _, exists := nm.namespaces[name]; exists {
		nm.mu.Unlock()
		if err := handle.Close(); err != nil {
			nm.logger.Warn("Failed to close duplicate namespace handle", zap.String("name", name), zap.Error(err))
		}
		return true, nil
	}
	nm.namespaces[name] = handle
	nm.mu.Unlock()

	return true, nil
}

func (nm *manager) ListNamespaces() ([]string, error) {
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

func (nm *manager) ExecuteInNamespace(namespace string, fn func() error) error {
	nm.logger.Debug("Executing function in namespace", zap.String("namespace", namespace))
	return Execute(namespace, fn)
}

func (nm *manager) GetCurrentNamespace() (vishnetns.NsHandle, error) {
	return vishnetns.Get()
}

func (nm *manager) SetDefaultNamespace(namespace string) error {
	if namespace != "" {
		exists, err := nm.NamespaceExists(namespace)
		if err != nil {
			return fmt.Errorf("failed to check namespace existence: %w", err)
		}
		if !exists {
			return fmt.Errorf("namespace %s does not exist", namespace)
		}
	}
	nm.mu.Lock()
	defer nm.mu.Unlock()
	nm.defaultNamespace = namespace
	nm.logger.Info("Default namespace set", zap.String("namespace", namespace))
	return nil
}

func (nm *manager) Cleanup() {
	nm.mu.Lock()
	defer nm.mu.Unlock()
	for name, handle := range nm.namespaces {
		if err := handle.Close(); err != nil {
			nm.logger.Error("Failed to close namespace handle during cleanup", zap.String("name", name), zap.Error(err))
		}
	}
	nm.namespaces = make(map[string]vishnetns.NsHandle)
}
