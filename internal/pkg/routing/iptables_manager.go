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

type forwardManager struct {
	portForwards       map[string]*PortForwardConfig
	portForwardsMu     sync.RWMutex
	iptablesClient     *iptables.IPTables
	ip6tablesClient    *iptables.IPTables
	logger             *zap.Logger
	ipv4ForwardEnabled bool
	ipv6ForwardEnabled bool
	cacheMu            sync.RWMutex
}

func NewForwardManager(logger *zap.Logger) (ForwardManager, error) {
	if logger == nil {
		var err error
		logger, err = initLogger("info", "")
		if err != nil {
			return nil, fmt.Errorf("failed to create default logger: %w", err)
		}
	}
	iptablesClient, err := iptables.New()
	if err != nil {
		return nil, fmt.Errorf("failed to create iptables client: %w", err)
	}
	ip6tablesClient, err := iptables.NewWithProtocol(iptables.ProtocolIPv6)
	if err != nil {
		logger.Warn("Failed to create ip6tables client, IPv6 support disabled", zap.Error(err))
	}
	fm := &forwardManager{
		portForwards:    make(map[string]*PortForwardConfig),
		iptablesClient:  iptablesClient,
		ip6tablesClient: ip6tablesClient,
		logger:          logger,
	}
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
func (fm *forwardManager) EnableForwardBetweenInterfaces(from, to string) error {
	if from == "" || to == "" {
		return fmt.Errorf("interface names cannot be empty")
	}
	fm.logger.Info("Enabling forwarding between interfaces",
		zap.String("from", from),
		zap.String("to", to))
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
		if err := fm.appendRuleIfMissing("filter", rule.chain, rule.args); err != nil {
			fm.logger.Error("Failed to add iptables rule",
				zap.String("chain", rule.chain),
				zap.Strings("args", rule.args),
				zap.Error(err))
			return fmt.Errorf("failed to add iptables rule: %w", err)
		}
		if fm.ip6tablesClient != nil {
			if err := fm.appendIPv6RuleIfMissing("filter", rule.chain, rule.args); err != nil {
				fm.logger.Warn("Failed to add ip6tables rule",
					zap.String("chain", rule.chain),
					zap.Strings("args", rule.args),
					zap.Error(err))
			}
		}
	}
	fm.logger.Info("Interface forwarding enabled successfully",
		zap.String("from", from),
		zap.String("to", to))
	return nil
}
func (fm *forwardManager) DisableForwardBetweenInterfaces(from, to string) error {
	if from == "" || to == "" {
		return fmt.Errorf("interface names cannot be empty")
	}
	fm.logger.Info("Disabling forwarding between interfaces",
		zap.String("from", from),
		zap.String("to", to))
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
		}
	}
	fm.logger.Info("Interface forwarding disabled successfully",
		zap.String("from", from),
		zap.String("to", to))
	return nil
}
func (fm *forwardManager) EnableMasquerade(outInterface string) error {
	if outInterface == "" {
		return fmt.Errorf("output interface cannot be empty")
	}
	fm.logger.Info("Enabling masquerade", zap.String("interface", outInterface))
	args := []string{"-o", outInterface, "-j", "MASQUERADE"}
	if err := fm.appendRuleIfMissing("nat", "POSTROUTING", args); err != nil {
		return fmt.Errorf("failed to enable masquerade: %w", err)
	}
	if fm.ip6tablesClient != nil {
		if err := fm.appendIPv6RuleIfMissing("nat", "POSTROUTING", args); err != nil {
			fm.logger.Warn("Failed to enable IPv6 masquerade", zap.String("interface", outInterface), zap.Error(err))
		}
	}
	fm.logger.Info("Masquerade enabled successfully", zap.String("interface", outInterface))
	return nil
}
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
func (fm *forwardManager) EnableNAT(sourceNet, outInterface string) error {
	if sourceNet == "" || outInterface == "" {
		return fmt.Errorf("source network and output interface cannot be empty")
	}
	_, _, err := net.ParseCIDR(sourceNet)
	if err != nil {
		return fmt.Errorf("invalid source network: %w", err)
	}
	fm.logger.Info("Enabling NAT",
		zap.String("source_net", sourceNet),
		zap.String("interface", outInterface))
	args := []string{"-s", sourceNet, "-o", outInterface, "-j", "MASQUERADE"}
	if err := fm.appendRuleIfMissing("nat", "POSTROUTING", args); err != nil {
		return fmt.Errorf("failed to enable NAT: %w", err)
	}
	if fm.ip6tablesClient != nil {
		if _, _, cidrErr := net.ParseCIDR(sourceNet); cidrErr == nil && strings.Contains(sourceNet, ":") {
			if err := fm.appendIPv6RuleIfMissing("nat", "POSTROUTING", args); err != nil {
				fm.logger.Warn("Failed to enable IPv6 NAT", zap.String("source_net", sourceNet), zap.String("interface", outInterface), zap.Error(err))
			}
		}
	}
	fm.logger.Info("NAT enabled successfully",
		zap.String("source_net", sourceNet),
		zap.String("interface", outInterface))
	return nil
}
func (fm *forwardManager) DisableNAT(sourceNet, outInterface string) error {
	if sourceNet == "" || outInterface == "" {
		return fmt.Errorf("source network and output interface cannot be empty")
	}
	fm.logger.Info("Disabling NAT",
		zap.String("source_net", sourceNet),
		zap.String("interface", outInterface))
	args := []string{"-s", sourceNet, "-o", outInterface, "-j", "MASQUERADE"}
	if err := fm.iptablesClient.Delete("nat", "POSTROUTING", args...); err != nil {
		fm.logger.Warn("Failed to remove NAT rule (may not exist)",
			zap.String("source_net", sourceNet),
			zap.String("interface", outInterface),
			zap.Error(err))
	}
	fm.logger.Info("NAT disabled successfully",
		zap.String("source_net", sourceNet),
		zap.String("interface", outInterface))
	return nil
}
func (fm *forwardManager) AddPortForward(config *PortForwardConfig) error {
	if config == nil {
		return fmt.Errorf("port forward config cannot be nil")
	}
	if err := fm.validatePortForwardConfig(config); err != nil {
		return fmt.Errorf("invalid port forward config: %w", err)
	}
	fm.portForwardsMu.Lock()
	defer fm.portForwardsMu.Unlock()
	key := fm.buildPortForwardKey(config)
	if _, exists := fm.portForwards[key]; exists {
		fm.logger.Debug("Port forward already tracked; skipping add", zap.String("key", key))
		return nil
	}
	fm.logger.Info("Adding port forward",
		zap.String("protocol", config.Protocol),
		zap.Int("source_port", config.SourcePort),
		zap.String("target", fmt.Sprintf("%s:%d", config.TargetAddress, config.TargetPort)))
	if err := fm.addPortForwardRules(config); err != nil {
		return fmt.Errorf("failed to add port forward rules: %w", err)
	}
	fm.portForwards[key] = config
	fm.logger.Info("Port forward added successfully", zap.String("key", key))
	return nil
}
func (fm *forwardManager) DeletePortForward(config *PortForwardConfig) error {
	if config == nil {
		return fmt.Errorf("port forward config cannot be nil")
	}
	fm.portForwardsMu.Lock()
	defer fm.portForwardsMu.Unlock()
	key := fm.buildPortForwardKey(config)
	if _, exists := fm.portForwards[key]; !exists {
		return fmt.Errorf("port forward not found: %s", key)
	}
	fm.logger.Info("Deleting port forward", zap.String("key", key))
	fm.cleanupPortForwardRules(config)
	delete(fm.portForwards, key)
	fm.logger.Info("Port forward deleted successfully", zap.String("key", key))
	return nil
}
func (fm *forwardManager) ListPortForwards() ([]*PortForwardConfig, error) {
	fm.portForwardsMu.RLock()
	defer fm.portForwardsMu.RUnlock()
	configs := make([]*PortForwardConfig, 0, len(fm.portForwards))
	for _, config := range fm.portForwards {
		configs = append(configs, config)
	}
	return configs, nil
}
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
func (fm *forwardManager) CheckRuleExists(table, chain string, args []string) (bool, error) {
	exists, err := fm.iptablesClient.Exists(table, chain, args...)
	if err != nil {
		return false, fmt.Errorf("failed to check rule existence: %w", err)
	}
	return exists, nil
}

func (fm *forwardManager) appendRuleIfMissing(table, chain string, args []string) error {
	exists, err := fm.CheckRuleExists(table, chain, args)
	if err != nil {
		return err
	}
	if exists {
		fm.logger.Debug("iptables rule already exists; skipping append",
			zap.String("table", table),
			zap.String("chain", chain),
			zap.Strings("args", args))
		return nil
	}
	if err := fm.iptablesClient.Append(table, chain, args...); err != nil {
		return fmt.Errorf("append rule: %w", err)
	}
	return nil
}

func (fm *forwardManager) appendIPv6RuleIfMissing(table, chain string, args []string) error {
	if fm.ip6tablesClient == nil {
		return nil
	}
	exists, err := fm.ip6tablesClient.Exists(table, chain, args...)
	if err != nil {
		return fmt.Errorf("failed to check IPv6 rule existence: %w", err)
	}
	if exists {
		return nil
	}
	if err := fm.ip6tablesClient.Append(table, chain, args...); err != nil {
		return fmt.Errorf("append IPv6 rule: %w", err)
	}
	return nil
}
func (fm *forwardManager) addPortForwardRules(config *PortForwardConfig) error {
	baseDnatArgs := []string{"-p", config.Protocol, "--dport", strconv.Itoa(config.SourcePort)}
	if config.Interface != "" {
		baseDnatArgs = append(baseDnatArgs, "-i", config.Interface)
	}
	target := fmt.Sprintf("%s:%d", config.TargetAddress, config.TargetPort)
	if len(config.SourceAddresses) > 0 {
		for _, sourceAddr := range config.SourceAddresses {
			dnatArgs := make([]string, len(baseDnatArgs))
			copy(dnatArgs, baseDnatArgs)
			dnatArgs = append(dnatArgs, "-s", sourceAddr, "-j", "DNAT", "--to-destination", target)
			if err := fm.iptablesClient.AppendUnique("nat", "PREROUTING", dnatArgs...); err != nil {
				fm.cleanupPortForwardRules(config)
				return fmt.Errorf("failed to add DNAT rule: %w", err)
			}
		}
	} else {
		dnatArgs := append(baseDnatArgs, "-j", "DNAT", "--to-destination", target)
		if err := fm.iptablesClient.AppendUnique("nat", "PREROUTING", dnatArgs...); err != nil {
			return fmt.Errorf("failed to add DNAT rule: %w", err)
		}
	}
	forwardArgs := []string{"-p", config.Protocol, "-d", config.TargetAddress,
		"--dport", strconv.Itoa(config.TargetPort), "-j", "ACCEPT"}
	if err := fm.iptablesClient.AppendUnique("filter", "FORWARD", forwardArgs...); err != nil {
		fm.cleanupPortForwardRules(config)
		return fmt.Errorf("failed to add FORWARD rule: %w", err)
	}

	// Allow reverse direction packets from forwarded target back to clients.
	reverseForwardArgs := []string{"-p", config.Protocol, "-s", config.TargetAddress,
		"--sport", strconv.Itoa(config.TargetPort), "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED", "-j", "ACCEPT"}
	if err := fm.iptablesClient.AppendUnique("filter", "FORWARD", reverseForwardArgs...); err != nil {
		fm.cleanupPortForwardRules(config)
		return fmt.Errorf("failed to add reverse FORWARD rule: %w", err)
	}
	return nil
}
func (fm *forwardManager) cleanupPortForwardRules(config *PortForwardConfig) {
	baseDnatArgs := []string{"-p", config.Protocol, "--dport", strconv.Itoa(config.SourcePort)}
	if config.Interface != "" {
		baseDnatArgs = append(baseDnatArgs, "-i", config.Interface)
	}
	target := fmt.Sprintf("%s:%d", config.TargetAddress, config.TargetPort)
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
	forwardArgs := []string{"-p", config.Protocol, "-d", config.TargetAddress,
		"--dport", strconv.Itoa(config.TargetPort), "-j", "ACCEPT"}
	if err := fm.iptablesClient.Delete("filter", "FORWARD", forwardArgs...); err != nil {
		fm.logger.Warn("Failed to remove FORWARD rule (may not exist)",
			zap.Strings("args", forwardArgs),
			zap.Error(err))
	}

	reverseForwardArgs := []string{"-p", config.Protocol, "-s", config.TargetAddress,
		"--sport", strconv.Itoa(config.TargetPort), "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED", "-j", "ACCEPT"}
	if err := fm.iptablesClient.Delete("filter", "FORWARD", reverseForwardArgs...); err != nil {
		fm.logger.Warn("Failed to remove reverse FORWARD rule (may not exist)",
			zap.Strings("args", reverseForwardArgs),
			zap.Error(err))
	}
}
func (fm *forwardManager) validatePortForwardConfig(config *PortForwardConfig) error {
	if config.Protocol != "tcp" && config.Protocol != "udp" {
		return fmt.Errorf("invalid protocol: %s (must be tcp or udp)", config.Protocol)
	}
	if config.SourcePort <= 0 || config.SourcePort > 65535 {
		return fmt.Errorf("invalid source port: %d", config.SourcePort)
	}
	if config.TargetPort <= 0 || config.TargetPort > 65535 {
		return fmt.Errorf("invalid target port: %d", config.TargetPort)
	}
	if net.ParseIP(config.TargetAddress) == nil {
		return fmt.Errorf("invalid target address: %s", config.TargetAddress)
	}
	for _, sourceAddr := range config.SourceAddresses {
		if _, _, err := net.ParseCIDR(sourceAddr); err != nil {
			if net.ParseIP(sourceAddr) == nil {
				return fmt.Errorf("invalid source address: %s", sourceAddr)
			}
		}
	}
	return nil
}
func (fm *forwardManager) buildPortForwardKey(config *PortForwardConfig) string {
	return fmt.Sprintf("%s-%d-%s-%d",
		config.Protocol, config.SourcePort,
		config.TargetAddress, config.TargetPort)
}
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
func (fm *forwardManager) readFromSysctl(param string) (string, error) {
	path := "/proc/sys/" + strings.ReplaceAll(param, ".", "/")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", path, err)
	}
	return string(data), nil
}
