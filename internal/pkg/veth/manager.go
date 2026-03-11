//go:build linux

package veth

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/vishvananda/netlink"
	"go.uber.org/zap"
)

// VethManager veth接口管理器接口
type VethManager interface {
	// 基础veth对操作
	CreateVethPair(ctx context.Context, config *VethPairConfig) (*VethPair, error)
	DeleteVethPair(ctx context.Context, name string) error
	GetVethPair(ctx context.Context, name string) (*VethPair, error)
	ListVethPairs(ctx context.Context) ([]*VethPair, error)

	// 命名空间操作
	MoveVethToNamespace(ctx context.Context, vethName, namespace string) error
	CreateVethPairInNamespaces(ctx context.Context, config *NamespaceVethConfig) (*NamespaceVethPair, error)
	DeleteNamespaceVethPair(ctx context.Context, pairID string) error

	// 接口配置
	ConfigureVethInterface(ctx context.Context, config *VethInterfaceConfig) error
	SetVethUp(ctx context.Context, vethName string, namespace ...string) error
	SetVethDown(ctx context.Context, vethName string, namespace ...string) error

	// 状态查询
	IsVethPairConnected(ctx context.Context, veth1, veth2 string) (bool, error)

	// IsVethPairConnectedAcrossNamespaces 检查跨命名空间veth对是否连通
	IsVethPairConnectedAcrossNamespaces(ctx context.Context, veth1, namespace1, veth2, namespace2 string) (bool, error)
	GetVethStatus(ctx context.Context, vethName string, namespace ...string) (*VethStatusInfo, error)

	// 生命周期
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Cleanup(ctx context.Context) error
}

// vethManager veth管理器实现
type vethManager struct {
	// 配置选项
	options *ManagerOptions

	// veth对缓存
	vethPairs   map[string]*VethPair
	vethPairsMu sync.RWMutex

	// 命名空间veth对缓存
	namespaceVethPairs   map[string]*NamespaceVethPair
	namespaceVethPairsMu sync.RWMutex

	// 日志记录
	logger *zap.Logger

	// 运行状态
	running bool
	mu      sync.RWMutex

	// 取消函数
	cancel context.CancelFunc
}

// ManagerOptions 管理器配置选项
type ManagerOptions struct {
	// 日志配置
	LogLevel string `json:"log_level"`

	// 监控配置
	MetricsEnabled  bool          `json:"metrics_enabled"`
	MetricsInterval time.Duration `json:"metrics_interval"`

	// 事件配置
	EventsEnabled   bool `json:"events_enabled"`
	EventBufferSize int  `json:"event_buffer_size"`

	// 清理配置
	AutoCleanup         bool          `json:"auto_cleanup"`
	CleanupInterval     time.Duration `json:"cleanup_interval"`
	OrphanDetectionTime time.Duration `json:"orphan_detection_time"`

	// 命名空间配置
	DefaultNamespace string `json:"default_namespace"`
}

// DefaultManagerOptions 默认管理器选项
func DefaultManagerOptions() *ManagerOptions {
	return &ManagerOptions{
		LogLevel:            "info",
		MetricsEnabled:      true,
		MetricsInterval:     30 * time.Second,
		EventsEnabled:       true,
		EventBufferSize:     100,
		AutoCleanup:         true,
		CleanupInterval:     5 * time.Minute,
		OrphanDetectionTime: 10 * time.Minute,
		DefaultNamespace:    "",
	}
}

// NewVethManager 创建新的veth管理器
func NewVethManager(options *ManagerOptions) (VethManager, error) {
	if options == nil {
		options = DefaultManagerOptions()
	}

	// 创建日志记录器
	logger, err := createLogger(options.LogLevel)
	if err != nil {
		return nil, fmt.Errorf("failed to create logger: %w", err)
	}

	manager := &vethManager{
		options:            options,
		vethPairs:          make(map[string]*VethPair),
		namespaceVethPairs: make(map[string]*NamespaceVethPair),
		logger:             logger,
		running:            false,
	}

	return manager, nil
}

// Start 启动veth管理器
func (vm *vethManager) Start(ctx context.Context) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.running {
		return fmt.Errorf("veth manager is already running")
	}

	vm.logger.Info("Starting veth manager")

	// 创建取消上下文
	ctx, cancel := context.WithCancel(ctx)
	vm.cancel = cancel

	// 启动后台任务
	if vm.options.AutoCleanup {
		go vm.cleanupLoop(ctx)
	}

	if vm.options.MetricsEnabled {
		go vm.metricsLoop(ctx)
	}

	vm.running = true
	vm.logger.Info("Veth manager started successfully")
	return nil
}

// Stop 停止veth管理器
func (vm *vethManager) Stop(ctx context.Context) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if !vm.running {
		return nil
	}

	vm.logger.Info("Stopping veth manager")

	// 取消后台任务
	if vm.cancel != nil {
		vm.cancel()
	}

	vm.running = false
	vm.logger.Info("Veth manager stopped")
	return nil
}

// Cleanup 清理所有veth资源
func (vm *vethManager) Cleanup(ctx context.Context) error {
	vm.logger.Info("Cleaning up all veth resources")

	// 清理命名空间veth对
	vm.namespaceVethPairsMu.Lock()
	for pairID := range vm.namespaceVethPairs {
		if err := vm.deleteNamespaceVethPairInternal(pairID); err != nil {
			vm.logger.Warn("Failed to cleanup namespace veth pair",
				zap.String("pair_id", pairID), zap.Error(err))
		}
	}
	vm.namespaceVethPairs = make(map[string]*NamespaceVethPair)
	vm.namespaceVethPairsMu.Unlock()

	// 清理普通veth对
	vm.vethPairsMu.Lock()
	for name := range vm.vethPairs {
		if err := vm.deleteVethPairInternal(name); err != nil {
			vm.logger.Warn("Failed to cleanup veth pair",
				zap.String("name", name), zap.Error(err))
		}
	}
	vm.vethPairs = make(map[string]*VethPair)
	vm.vethPairsMu.Unlock()

	vm.logger.Info("Veth cleanup completed")
	return nil
}

// CreateVethPair 创建veth对
func (vm *vethManager) CreateVethPair(ctx context.Context, config *VethPairConfig) (*VethPair, error) {
	if config == nil {
		return nil, fmt.Errorf("veth pair config cannot be nil")
	}

	if err := vm.validateVethPairConfig(config); err != nil {
		return nil, fmt.Errorf("invalid veth pair config: %w", err)
	}

	vm.vethPairsMu.Lock()
	defer vm.vethPairsMu.Unlock()

	// 检查是否已存在
	if _, exists := vm.vethPairs[config.Name1]; exists {
		return nil, fmt.Errorf("veth pair %s already exists", config.Name1)
	}

	vm.logger.Info("Creating veth pair",
		zap.String("name1", config.Name1),
		zap.String("name2", config.Name2))

	// 创建netlink veth对象
	veth := &netlink.Veth{
		LinkAttrs: netlink.LinkAttrs{
			Name: config.Name1,
			MTU:  config.MTU,
		},
		PeerName: config.Name2,
	}

	// 创建veth对
	if err := netlink.LinkAdd(veth); err != nil {
		return nil, fmt.Errorf("failed to create veth pair: %w", err)
	}

	// 创建veth对象
	vethPair := &VethPair{
		ID:        generateVethPairID(config.Name1, config.Name2),
		Name1:     config.Name1,
		Name2:     config.Name2,
		MTU:       config.MTU,
		Config:    config,
		Status:    VethStatusDown,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 配置第一个接口
	if config.Interface1 != nil {
		if config.Interface1.Namespace != "" {
			if err := vm.MoveVethToNamespace(ctx, config.Name1, config.Interface1.Namespace); err != nil {
				vm.deleteVethPairInternal(config.Name1)
				return nil, fmt.Errorf("failed to move interface1 to namespace: %w", err)
			}
		}
		if err := vm.configureVethInterfaceInternal(config.Name1, config.Interface1, ""); err != nil {
			vm.deleteVethPairInternal(config.Name1)
			return nil, fmt.Errorf("failed to configure interface1: %w", err)
		}
	}

	// 配置第二个接口
	if config.Interface2 != nil {
		if config.Interface2.Namespace != "" {
			if err := vm.MoveVethToNamespace(ctx, config.Name2, config.Interface2.Namespace); err != nil {
				vm.deleteVethPairInternal(config.Name1)
				return nil, fmt.Errorf("failed to move interface2 to namespace: %w", err)
			}
		}
		if err := vm.configureVethInterfaceInternal(config.Name2, config.Interface2, config.Interface2.Namespace); err != nil {
			vm.deleteVethPairInternal(config.Name1)
			return nil, fmt.Errorf("failed to configure interface2: %w", err)
		}
	}

	// 缓存veth对
	vm.vethPairs[config.Name1] = vethPair
	vm.vethPairs[config.Name2] = vethPair

	vm.logger.Info("Veth pair created successfully",
		zap.String("id", vethPair.ID),
		zap.String("name1", config.Name1),
		zap.String("name2", config.Name2))

	return vethPair, nil
}

// DeleteVethPair 删除veth对
func (vm *vethManager) DeleteVethPair(ctx context.Context, name string) error {
	vm.vethPairsMu.Lock()
	defer vm.vethPairsMu.Unlock()

	return vm.deleteVethPairInternal(name)
}

// deleteVethPairInternal 内部删除veth对方法（需要持锁调用）
func (vm *vethManager) deleteVethPairInternal(name string) error {
	vethPair, exists := vm.vethPairs[name]
	if !exists {
		return fmt.Errorf("veth pair %s not found", name)
	}

	vm.logger.Info("Deleting veth pair",
		zap.String("id", vethPair.ID),
		zap.String("name", name))

	// 获取第一个接口（删除一个，另一个会自动删除）
	link, err := netlink.LinkByName(vethPair.Name1)
	if err != nil {
		// 接口可能已经不存在，尝试第二个
		link, err = netlink.LinkByName(vethPair.Name2)
		if err != nil {
			vm.logger.Warn("Veth interfaces not found, assuming already deleted",
				zap.String("name1", vethPair.Name1),
				zap.String("name2", vethPair.Name2))
			// 直接从缓存中删除
			delete(vm.vethPairs, vethPair.Name1)
			delete(vm.vethPairs, vethPair.Name2)
			return nil
		}
	}

	// 删除veth接口
	if err := netlink.LinkDel(link); err != nil {
		return fmt.Errorf("failed to delete veth interface: %w", err)
	}

	// 从缓存中删除
	delete(vm.vethPairs, vethPair.Name1)
	delete(vm.vethPairs, vethPair.Name2)

	vm.logger.Info("Veth pair deleted successfully", zap.String("id", vethPair.ID))
	return nil
}

// cleanupLoop 清理循环
func (vm *vethManager) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(vm.options.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			vm.performCleanup()
		}
	}
}

// metricsLoop 指标循环
func (vm *vethManager) metricsLoop(ctx context.Context) {
	ticker := time.NewTicker(vm.options.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			vm.collectMetrics()
		}
	}
}

// performCleanup 执行清理
func (vm *vethManager) performCleanup() {
	vm.logger.Debug("Performing veth cleanup")

	// 检查孤儿veth接口
	vm.cleanupOrphanVethInterfaces()
}

// collectMetrics 收集指标
func (vm *vethManager) collectMetrics() {
	vm.vethPairsMu.RLock()
	vethPairCount := len(vm.vethPairs) / 2 // 每个veth对被计算两次
	vm.vethPairsMu.RUnlock()

	vm.namespaceVethPairsMu.RLock()
	namespaceVethPairCount := len(vm.namespaceVethPairs)
	vm.namespaceVethPairsMu.RUnlock()

	vm.logger.Debug("Veth metrics",
		zap.Int("veth_pairs", vethPairCount),
		zap.Int("namespace_veth_pairs", namespaceVethPairCount))
}

// 辅助函数
func generateVethPairID(name1, name2 string) string {
	return fmt.Sprintf("%s-%s-%d", name1, name2, time.Now().Unix())
}

func createLogger(level string) (*zap.Logger, error) {
	config := zap.NewProductionConfig()
	config.Level = parseLogLevel(level)
	return config.Build()
}

func parseLogLevel(level string) zap.AtomicLevel {
	switch level {
	case "debug":
		return zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		return zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		return zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		return zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		return zap.NewAtomicLevelAt(zap.InfoLevel)
	}
}
