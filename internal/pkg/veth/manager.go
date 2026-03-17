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

type VethManager interface {
	CreateVethPair(ctx context.Context, config *VethPairConfig) (*VethPair, error)
	DeleteVethPair(ctx context.Context, name string) error
	GetVethPair(ctx context.Context, name string) (*VethPair, error)
	ListVethPairs(ctx context.Context) ([]*VethPair, error)
	MoveVethToNamespace(ctx context.Context, vethName, namespace string) error
	CreateVethPairInNamespaces(ctx context.Context, config *NamespaceVethConfig) (*NamespaceVethPair, error)
	DeleteNamespaceVethPair(ctx context.Context, pairID string) error
	ConfigureVethInterface(ctx context.Context, config *VethInterfaceConfig) error
	SetVethUp(ctx context.Context, vethName string, namespace ...string) error
	SetVethDown(ctx context.Context, vethName string, namespace ...string) error
	IsVethPairConnected(ctx context.Context, veth1, veth2 string) (bool, error)
	IsVethPairConnectedAcrossNamespaces(ctx context.Context, veth1, namespace1, veth2, namespace2 string) (bool, error)
	GetVethStatus(ctx context.Context, vethName string, namespace ...string) (*VethStatusInfo, error)
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Cleanup(ctx context.Context) error
}
type vethManager struct {
	options              *ManagerOptions
	vethPairs            map[string]*VethPair
	vethPairsMu          sync.RWMutex
	namespaceVethPairs   map[string]*NamespaceVethPair
	namespaceVethPairsMu sync.RWMutex
	logger               *zap.Logger
	running              bool
	mu                   sync.RWMutex
	cancel               context.CancelFunc
}
type ManagerOptions struct {
	LogLevel            string        `json:"log_level"`
	MetricsEnabled      bool          `json:"metrics_enabled"`
	MetricsInterval     time.Duration `json:"metrics_interval"`
	EventsEnabled       bool          `json:"events_enabled"`
	EventBufferSize     int           `json:"event_buffer_size"`
	AutoCleanup         bool          `json:"auto_cleanup"`
	CleanupInterval     time.Duration `json:"cleanup_interval"`
	OrphanDetectionTime time.Duration `json:"orphan_detection_time"`
	DefaultNamespace    string        `json:"default_namespace"`
}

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
func NewVethManager(options *ManagerOptions) (VethManager, error) {
	if options == nil {
		options = DefaultManagerOptions()
	}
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
func (vm *vethManager) Start(ctx context.Context) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if vm.running {
		return fmt.Errorf("veth manager is already running")
	}
	vm.logger.Info("Starting veth manager")
	ctx, cancel := context.WithCancel(ctx)
	vm.cancel = cancel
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
func (vm *vethManager) Stop(ctx context.Context) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if !vm.running {
		return nil
	}
	vm.logger.Info("Stopping veth manager")
	if vm.cancel != nil {
		vm.cancel()
	}
	vm.running = false
	vm.logger.Info("Veth manager stopped")
	return nil
}
func (vm *vethManager) Cleanup(ctx context.Context) error {
	vm.logger.Info("Cleaning up all veth resources")
	vm.namespaceVethPairsMu.Lock()
	for pairID := range vm.namespaceVethPairs {
		if err := vm.deleteNamespaceVethPairInternal(pairID); err != nil {
			vm.logger.Warn("Failed to cleanup namespace veth pair",
				zap.String("pair_id", pairID), zap.Error(err))
		}
	}
	vm.namespaceVethPairs = make(map[string]*NamespaceVethPair)
	vm.namespaceVethPairsMu.Unlock()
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
func (vm *vethManager) CreateVethPair(ctx context.Context, config *VethPairConfig) (*VethPair, error) {
	if config == nil {
		return nil, fmt.Errorf("veth pair config cannot be nil")
	}
	if err := vm.validateVethPairConfig(config); err != nil {
		return nil, fmt.Errorf("invalid veth pair config: %w", err)
	}
	vm.vethPairsMu.Lock()
	defer vm.vethPairsMu.Unlock()
	if _, exists := vm.vethPairs[config.Name1]; exists {
		return nil, fmt.Errorf("veth pair %s already exists", config.Name1)
	}
	vm.logger.Info("Creating veth pair",
		zap.String("name1", config.Name1),
		zap.String("name2", config.Name2))
	veth := &netlink.Veth{
		LinkAttrs: netlink.LinkAttrs{
			Name: config.Name1,
			MTU:  config.MTU,
		},
		PeerName: config.Name2,
	}
	if err := netlink.LinkAdd(veth); err != nil {
		return nil, fmt.Errorf("failed to create veth pair: %w", err)
	}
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
	if config.Interface1 != nil {
		if config.Interface1.Namespace != "" {
			if err := vm.MoveVethToNamespace(ctx, config.Name1, config.Interface1.Namespace); err != nil {
				vm.deleteVethPairInternal(config.Name1)
				return nil, fmt.Errorf("failed to move interface1 to namespace: %w", err)
			}
		}
		if err := vm.configureVethInterfaceInternal(config.Name1, config.Interface1, config.Interface1.Namespace); err != nil {
			vm.deleteVethPairInternal(config.Name1)
			return nil, fmt.Errorf("failed to configure interface1: %w", err)
		}
	}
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
	vm.vethPairs[config.Name1] = vethPair
	vm.vethPairs[config.Name2] = vethPair
	vm.logger.Info("Veth pair created successfully",
		zap.String("id", vethPair.ID),
		zap.String("name1", config.Name1),
		zap.String("name2", config.Name2))
	return vethPair, nil
}
func (vm *vethManager) DeleteVethPair(ctx context.Context, name string) error {
	vm.vethPairsMu.Lock()
	defer vm.vethPairsMu.Unlock()
	return vm.deleteVethPairInternal(name)
}
func (vm *vethManager) deleteVethPairInternal(name string) error {
	vethPair, exists := vm.vethPairs[name]
	if !exists {
		// Fallback for restart scenarios: cache may be empty while kernel link still exists.
		link, err := netlink.LinkByName(name)
		if err != nil {
			return fmt.Errorf("veth pair %s not found", name)
		}
		if link.Type() != "veth" {
			return fmt.Errorf("link %s exists but is not veth", name)
		}
		if err := netlink.LinkDel(link); err != nil {
			return fmt.Errorf("failed to delete unmanaged veth interface %s: %w", name, err)
		}
		vm.logger.Info("Deleted unmanaged veth interface by name", zap.String("name", name))
		return nil
	}
	vm.logger.Info("Deleting veth pair",
		zap.String("id", vethPair.ID),
		zap.String("name", name))
	link, err := netlink.LinkByName(vethPair.Name1)
	if err != nil {
		link, err = netlink.LinkByName(vethPair.Name2)
		if err != nil {
			vm.logger.Warn("Veth interfaces not found, assuming already deleted",
				zap.String("name1", vethPair.Name1),
				zap.String("name2", vethPair.Name2))
			delete(vm.vethPairs, vethPair.Name1)
			delete(vm.vethPairs, vethPair.Name2)
			return nil
		}
	}
	if err := netlink.LinkDel(link); err != nil {
		return fmt.Errorf("failed to delete veth interface: %w", err)
	}
	delete(vm.vethPairs, vethPair.Name1)
	delete(vm.vethPairs, vethPair.Name2)
	vm.logger.Info("Veth pair deleted successfully", zap.String("id", vethPair.ID))
	return nil
}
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
func (vm *vethManager) performCleanup() {
	vm.logger.Debug("Performing veth cleanup")
	vm.cleanupOrphanVethInterfaces()
}
func (vm *vethManager) collectMetrics() {
	vm.vethPairsMu.RLock()
	vethPairCount := len(vm.vethPairs) / 2
	vm.vethPairsMu.RUnlock()
	vm.namespaceVethPairsMu.RLock()
	namespaceVethPairCount := len(vm.namespaceVethPairs)
	vm.namespaceVethPairsMu.RUnlock()
	vm.logger.Debug("Veth metrics",
		zap.Int("veth_pairs", vethPairCount),
		zap.Int("namespace_veth_pairs", namespaceVethPairCount))
}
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
