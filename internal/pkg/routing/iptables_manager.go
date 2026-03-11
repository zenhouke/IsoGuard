//go:build linux

package routing

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/coreos/go-iptables/iptables"
	"go.uber.org/zap"
)

// forwardManager 转发管理器实现
type forwardManager struct {
	// 端口转发配置存储
	portForwards   map[string]*PortForwardConfig
	portForwardsMu sync.RWMutex

	// iptables 客户端
	iptablesClient  *iptables.IPTables
	ip6tablesClient *iptables.IPTables

	// 日志记录
	logger *zap.Logger

	// 状态缓存
	ipv4ForwardEnabled bool
	ipv6ForwardEnabled bool
	cacheMu            sync.RWMutex
}

// NewForwardManager 创建新的转发管理器
func NewForwardManager(logger *zap.Logger) (ForwardManager, error) {
	if logger == nil {
		// 创建默认日志记录器
		var err error
		logger, err = initLogger("info", "")
		if err != nil {
			return nil, fmt.Errorf("failed to create default logger: %w", err)
		}
	}

	// 创建iptables客户端
	iptablesClient, err := iptables.New()
	if err != nil {
		return nil, fmt.Errorf("failed to create iptables client: %w", err)
	}

	// 创建ip6tables客户端
	ip6tablesClient, err := iptables.NewWithProtocol(iptables.ProtocolIPv6)
	if err != nil {
		logger.Warn("Failed to create ip6tables client, IPv6 support disabled", zap.Error(err))
		// IPv6 支持是可选的，不阻止创建管理器
	}

	fm := &forwardManager{
		portForwards:    make(map[string]*PortForwardConfig),
		iptablesClient:  iptablesClient,
		ip6tablesClient: ip6tablesClient,
		logger:          logger,
	}

	// 初始化时检查当前转发状态
	if enabled, err := fm.IsIPv4ForwardEnabled(); err == nil {
		fm.cacheMu.Lock()
		fm.ipv4ForwardEnabled = enabled
		fm.cacheMu.Unlock()
	}

	if enabled, err := fm.IsIPv6ForwardEnabled(); err == nil {
		fm.cacheMu.Lock()
		fm.ipv6ForwardEnabled = enabled
		fm.cacheMu.Unlock()
	}

	return fm, nil
}

// EnableIPv4Forward 启用IPv4转发
func (fm *forwardManager) EnableIPv4Forward() error {
	fm.logger.Info("Enabling IPv4 forwarding")

	if err := fm.writeToSysctl("net.ipv4.ip_forward", "1"); err != nil {
		return fmt.Errorf("failed to enable IPv4 forwarding: %w", err)
	}

	fm.cacheMu.Lock()
	fm.ipv4ForwardEnabled = true
	fm.cacheMu.Unlock()

	fm.logger.Info("IPv4 forwarding enabled successfully")
	return nil
}

// IsIPv4ForwardEnabled 检查IPv4转发是否启用
func (fm *forwardManager) IsIPv4ForwardEnabled() (bool, error) {
	value, err := fm.readFromSysctl("net.ipv4.ip_forward")
	if err != nil {
		return false, fmt.Errorf("failed to read IPv4 forwarding status: %w", err)
	}

	enabled := strings.TrimSpace(value) == "1"

	fm.cacheMu.Lock()
	fm.ipv4ForwardEnabled = enabled
	fm.cacheMu.Unlock()

	return enabled, nil
}

// EnableIPv6Forward 启用IPv6转发
func (fm *forwardManager) EnableIPv6Forward() error {
	fm.logger.Info("Enabling IPv6 forwarding")

	if err := fm.writeToSysctl("net.ipv6.conf.all.forwarding", "1"); err != nil {
		return fmt.Errorf("failed to enable IPv6 forwarding: %w", err)
	}

	fm.cacheMu.Lock()
	fm.ipv6ForwardEnabled = true
	fm.cacheMu.Unlock()

	fm.logger.Info("IPv6 forwarding enabled successfully")
	return nil
}

// IsIPv6ForwardEnabled 检查IPv6转发是否启用
func (fm *forwardManager) IsIPv6ForwardEnabled() (bool, error) {
	value, err := fm.readFromSysctl("net.ipv6.conf.all.forwarding")
	if err != nil {
		return false, fmt.Errorf("failed to read IPv6 forwarding status: %w", err)
	}

	enabled := strings.TrimSpace(value) == "1"

	fm.cacheMu.Lock()
	fm.ipv6ForwardEnabled = enabled
	fm.cacheMu.Unlock()

	return enabled, nil
}

// EnableForwardBetweenInterfaces 启用接口间转发
func (fm *forwardManager) EnableForwardBetweenInterfaces(from, to string) error {
	if from == "" || to == "" {
		return fmt.Errorf("interface names cannot be empty")
	}

	fm.logger.Info("Enabling forwarding between interfaces",
		zap.String("from", from),
		zap.String("to", to))

	// 使用iptables库添加规则
	rules := []struct {
		chain string
		args  []string
	}{
		{
			chain: "FORWARD",
			args:  []string{"-i", from, "-o", to, "-j", "ACCEPT"},
		},
		{
			chain: "FORWARD",
			args:  []string{"-i", to, "-o", from, "-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT"},
		},
	}

	for _, rule := range rules {
		if err := fm.iptablesClient.Append("filter", rule.chain, rule.args...); err != nil {
			fm.logger.Error("Failed to add iptables rule",
				zap.String("chain", rule.chain),
				zap.Strings("args", rule.args),
				zap.Error(err))
			return fmt.Errorf("failed to add iptables rule: %w", err)
		}
	}

	fm.logger.Info("Interface forwarding enabled successfully",
		zap.String("from", from),
		zap.String("to", to))
	return nil
}

// DisableForwardBetweenInterfaces 禁用接口间转发
func (fm *forwardManager) DisableForwardBetweenInterfaces(from, to string) error {
	if from == "" || to == "" {
		return fmt.Errorf("interface names cannot be empty")
	}

	fm.logger.Info("Disabling forwarding between interfaces",
		zap.String("from", from),
		zap.String("to", to))

	// 使用iptables库删除规则
	rules := []struct {
		chain string
		args  []string
	}{
		{
			chain: "FORWARD",
			args:  []string{"-i", from, "-o", to, "-j", "ACCEPT"},
		},
		{
			chain: "FORWARD",
			args:  []string{"-i", to, "-o", from, "-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT"},
		},
	}

	for _, rule := range rules {
		if err := fm.iptablesClient.Delete("filter", rule.chain, rule.args...); err != nil {
			fm.logger.Warn("Failed to remove iptables rule (may not exist)",
				zap.String("chain", rule.chain),
				zap.Strings("args", rule.args),
				zap.Error(err))
			// 继续执行，因为规则可能不存在
		}
	}

	fm.logger.Info("Interface forwarding disabled successfully",
		zap.String("from", from),
		zap.String("to", to))
	return nil
}

// EnableMasquerade 启用指定接口的masquerade
func (fm *forwardManager) EnableMasquerade(outInterface string) error {
	if outInterface == "" {
		return fmt.Errorf("output interface cannot be empty")
	}

	fm.logger.Info("Enabling masquerade", zap.String("interface", outInterface))

	// 使用iptables库添加MASQUERADE规则
	args := []string{"-o", outInterface, "-j", "MASQUERADE"}

	if err := fm.iptablesClient.Append("nat", "POSTROUTING", args...); err != nil {
		return fmt.Errorf("failed to enable masquerade: %w", err)
	}

	fm.logger.Info("Masquerade enabled successfully", zap.String("interface", outInterface))
	return nil
}

// DisableMasquerade 禁用指定接口的masquerade
func (fm *forwardManager) DisableMasquerade(outInterface string) error {
	if outInterface == "" {
		return fmt.Errorf("output interface cannot be empty")
	}

	fm.logger.Info("Disabling masquerade", zap.String("interface", outInterface))

	args := []string{"-o", outInterface, "-j", "MASQUERADE"}
	if err := fm.iptablesClient.Delete("nat", "POSTROUTING", args...); err != nil {
		return fmt.Errorf("failed to disable masquerade: %w", err)
	}

	fm.logger.Info("Masquerade disabled successfully", zap.String("interface", outInterface))
	return nil
}

// EnableNAT 启用源NAT
func (fm *forwardManager) EnableNAT(sourceNet, outInterface string) error {
	if sourceNet == "" || outInterface == "" {
		return fmt.Errorf("source network and output interface cannot be empty")
	}

	// 验证源网络格式
	_, _, err := net.ParseCIDR(sourceNet)
	if err != nil {
		return fmt.Errorf("invalid source network: %w", err)
	}

	fm.logger.Info("Enabling NAT",
		zap.String("source_net", sourceNet),
		zap.String("interface", outInterface))

	// 使用iptables库添加SNAT规则
	args := []string{"-s", sourceNet, "-o", outInterface, "-j", "MASQUERADE"}

	if err := fm.iptablesClient.Append("nat", "POSTROUTING", args...); err != nil {
		return fmt.Errorf("failed to enable NAT: %w", err)
	}

	fm.logger.Info("NAT enabled successfully",
		zap.String("source_net", sourceNet),
		zap.String("interface", outInterface))
	return nil
}

// DisableNAT 禁用源NAT
func (fm *forwardManager) DisableNAT(sourceNet, outInterface string) error {
	if sourceNet == "" || outInterface == "" {
		return fmt.Errorf("source network and output interface cannot be empty")
	}

	fm.logger.Info("Disabling NAT",
		zap.String("source_net", sourceNet),
		zap.String("interface", outInterface))

	// 使用iptables库删除SNAT规则
	args := []string{"-s", sourceNet, "-o", outInterface, "-j", "MASQUERADE"}

	if err := fm.iptablesClient.Delete("nat", "POSTROUTING", args...); err != nil {
		fm.logger.Warn("Failed to remove NAT rule (may not exist)",
			zap.String("source_net", sourceNet),
			zap.String("interface", outInterface),
			zap.Error(err))
		// 不返回错误，因为规则可能不存在
	}

	fm.logger.Info("NAT disabled successfully",
		zap.String("source_net", sourceNet),
		zap.String("interface", outInterface))
	return nil
}

// AddPortForward 添加端口转发
func (fm *forwardManager) AddPortForward(config *PortForwardConfig) error {
	if config == nil {
		return fmt.Errorf("port forward config cannot be nil")
	}

	if err := fm.validatePortForwardConfig(config); err != nil {
		return fmt.Errorf("invalid port forward config: %w", err)
	}

	fm.portForwardsMu.Lock()
	defer fm.portForwardsMu.Unlock()

	// 构建端口转发键
	key := fm.buildPortForwardKey(config)

	// 检查是否已存在
	if _, exists := fm.portForwards[key]; exists {
		return fmt.Errorf("port forward already exists: %s", key)
	}

	fm.logger.Info("Adding port forward",
		zap.String("protocol", config.Protocol),
		zap.Int("source_port", config.SourcePort),
		zap.String("target", fmt.Sprintf("%s:%d", config.TargetAddress, config.TargetPort)))

	// 使用iptables库添加规则
	if err := fm.addPortForwardRules(config); err != nil {
		return fmt.Errorf("failed to add port forward rules: %w", err)
	}

	// 存储配置
	fm.portForwards[key] = config

	fm.logger.Info("Port forward added successfully", zap.String("key", key))
	return nil
}

// DeletePortForward 删除端口转发
func (fm *forwardManager) DeletePortForward(config *PortForwardConfig) error {
	if config == nil {
		return fmt.Errorf("port forward config cannot be nil")
	}

	fm.portForwardsMu.Lock()
	defer fm.portForwardsMu.Unlock()

	// 构建端口转发键
	key := fm.buildPortForwardKey(config)

	// 检查是否存在
	if _, exists := fm.portForwards[key]; !exists {
		return fmt.Errorf("port forward not found: %s", key)
	}

	fm.logger.Info("Deleting port forward", zap.String("key", key))

	// 使用iptables库清理规则
	fm.cleanupPortForwardRules(config)

	// 从存储中删除
	delete(fm.portForwards, key)

	fm.logger.Info("Port forward deleted successfully", zap.String("key", key))
	return nil
}

// ListPortForwards 列出所有端口转发
func (fm *forwardManager) ListPortForwards() ([]*PortForwardConfig, error) {
	fm.portForwardsMu.RLock()
	defer fm.portForwardsMu.RUnlock()

	configs := make([]*PortForwardConfig, 0, len(fm.portForwards))
	for _, config := range fm.portForwards {
		configs = append(configs, config)
	}

	return configs, nil
}

// GetIptablesRules 获取当前的iptables规则（用于调试）
func (fm *forwardManager) GetIptablesRules(table, chain string) ([]string, error) {
	stats, err := fm.iptablesClient.Stats(table, chain)
	if err != nil {
		return nil, fmt.Errorf("failed to get iptables rules: %w", err)
	}

	rules := make([]string, len(stats))
	for i, stat := range stats {
		rules[i] = fmt.Sprintf("%s", stat)
	}

	return rules, nil
}

// CheckRuleExists 检查规则是否存在
func (fm *forwardManager) CheckRuleExists(table, chain string, args []string) (bool, error) {
	exists, err := fm.iptablesClient.Exists(table, chain, args...)
	if err != nil {
		return false, fmt.Errorf("failed to check rule existence: %w", err)
	}
	return exists, nil
}

// 内部方法

// addPortForwardRules 添加端口转发规则
func (fm *forwardManager) addPortForwardRules(config *PortForwardConfig) error {
	// 构建基础DNAT规则参数
	baseDnatArgs := []string{"-p", config.Protocol, "--dport", strconv.Itoa(config.SourcePort)}

	// 添加接口限制（如果有）
	if config.Interface != "" {
		baseDnatArgs = append(baseDnatArgs, "-i", config.Interface)
	}

	// 目标地址
	target := fmt.Sprintf("%s:%d", config.TargetAddress, config.TargetPort)

	// 添加源地址限制的规则
	if len(config.SourceAddresses) > 0 {
		for _, sourceAddr := range config.SourceAddresses {
			dnatArgs := make([]string, len(baseDnatArgs))
			copy(dnatArgs, baseDnatArgs)
			dnatArgs = append(dnatArgs, "-s", sourceAddr, "-j", "DNAT", "--to-destination", target)

			if err := fm.iptablesClient.Append("nat", "PREROUTING", dnatArgs...); err != nil {
				// 如果失败，清理已添加的规则
				fm.cleanupPortForwardRules(config)
				return fmt.Errorf("failed to add DNAT rule: %w", err)
			}
		}
	} else {
		// 没有源地址限制，添加通用规则
		dnatArgs := append(baseDnatArgs, "-j", "DNAT", "--to-destination", target)
		if err := fm.iptablesClient.Append("nat", "PREROUTING", dnatArgs...); err != nil {
			return fmt.Errorf("failed to add DNAT rule: %w", err)
		}
	}

	// 添加FORWARD链规则
	forwardArgs := []string{"-p", config.Protocol, "-d", config.TargetAddress,
		"--dport", strconv.Itoa(config.TargetPort), "-j", "ACCEPT"}

	if err := fm.iptablesClient.Append("filter", "FORWARD", forwardArgs...); err != nil {
		// 如果失败，清理已添加的规则
		fm.cleanupPortForwardRules(config)
		return fmt.Errorf("failed to add FORWARD rule: %w", err)
	}

	return nil
}

// cleanupPortForwardRules 清理端口转发相关的iptables规则
func (fm *forwardManager) cleanupPortForwardRules(config *PortForwardConfig) {
	// 构建基础DNAT规则参数
	baseDnatArgs := []string{"-p", config.Protocol, "--dport", strconv.Itoa(config.SourcePort)}

	if config.Interface != "" {
		baseDnatArgs = append(baseDnatArgs, "-i", config.Interface)
	}

	target := fmt.Sprintf("%s:%d", config.TargetAddress, config.TargetPort)

	// 删除DNAT规则
	if len(config.SourceAddresses) > 0 {
		for _, sourceAddr := range config.SourceAddresses {
			dnatArgs := make([]string, len(baseDnatArgs))
			copy(dnatArgs, baseDnatArgs)
			dnatArgs = append(dnatArgs, "-s", sourceAddr, "-j", "DNAT", "--to-destination", target)

			if err := fm.iptablesClient.Delete("nat", "PREROUTING", dnatArgs...); err != nil {
				fm.logger.Warn("Failed to remove DNAT rule (may not exist)",
					zap.Strings("args", dnatArgs),
					zap.Error(err))
			}
		}
	} else {
		dnatArgs := append(baseDnatArgs, "-j", "DNAT", "--to-destination", target)
		if err := fm.iptablesClient.Delete("nat", "PREROUTING", dnatArgs...); err != nil {
			fm.logger.Warn("Failed to remove DNAT rule (may not exist)",
				zap.Strings("args", dnatArgs),
				zap.Error(err))
		}
	}

	// 删除FORWARD规则
	forwardArgs := []string{"-p", config.Protocol, "-d", config.TargetAddress,
		"--dport", strconv.Itoa(config.TargetPort), "-j", "ACCEPT"}

	if err := fm.iptablesClient.Delete("filter", "FORWARD", forwardArgs...); err != nil {
		fm.logger.Warn("Failed to remove FORWARD rule (may not exist)",
			zap.Strings("args", forwardArgs),
			zap.Error(err))
	}
}

// validatePortForwardConfig 验证端口转发配置
func (fm *forwardManager) validatePortForwardConfig(config *PortForwardConfig) error {
	// 验证协议
	if config.Protocol != "tcp" && config.Protocol != "udp" {
		return fmt.Errorf("invalid protocol: %s (must be tcp or udp)", config.Protocol)
	}

	// 验证端口范围
	if config.SourcePort <= 0 || config.SourcePort > 65535 {
		return fmt.Errorf("invalid source port: %d", config.SourcePort)
	}

	if config.TargetPort <= 0 || config.TargetPort > 65535 {
		return fmt.Errorf("invalid target port: %d", config.TargetPort)
	}

	// 验证目标地址
	if net.ParseIP(config.TargetAddress) == nil {
		return fmt.Errorf("invalid target address: %s", config.TargetAddress)
	}

	// 验证源地址（如果有）
	for _, sourceAddr := range config.SourceAddresses {
		if _, _, err := net.ParseCIDR(sourceAddr); err != nil {
			// 尝试解析为单个IP
			if net.ParseIP(sourceAddr) == nil {
				return fmt.Errorf("invalid source address: %s", sourceAddr)
			}
		}
	}

	return nil
}

// buildPortForwardKey 构建端口转发键
func (fm *forwardManager) buildPortForwardKey(config *PortForwardConfig) string {
	return fmt.Sprintf("%s-%d-%s-%d",
		config.Protocol, config.SourcePort,
		config.TargetAddress, config.TargetPort)
}

// writeToSysctl 写入sysctl参数
func (fm *forwardManager) writeToSysctl(param, value string) error {
	path := "/proc/sys/" + strings.ReplaceAll(param, ".", "/")

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", path, err)
	}
	defer file.Close()

	if _, err := file.WriteString(value); err != nil {
		return fmt.Errorf("failed to write to %s: %w", path, err)
	}

	return nil
}

// readFromSysctl 读取sysctl参数
func (fm *forwardManager) readFromSysctl(param string) (string, error) {
	path := "/proc/sys/" + strings.ReplaceAll(param, ".", "/")

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", path, err)
	}

	return string(data), nil
}
