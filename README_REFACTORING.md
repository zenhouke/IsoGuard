# WireGuard企业级网络管理系统 - 架构重构总结

## 重构概述

本次重构将WireGuard管理系统从单体架构升级为企业级的模块化架构，实现了以下主要目标：

- **模块化设计**：将功能拆分为独立的公共包
- **企业级特性**：添加配置版本控制、审批流程、监控等功能
- **高可用性**：支持分布式部署和故障恢复
- **可扩展性**：提供完整的API接口和插件机制

## 新架构组件

### 1. WireGuard核心包 (`pkg/wireguard`)

**核心特性：**
- 统一的设备和Peer管理接口
- 密钥生成、验证和轮换机制
- 配置文件生成和解析
- 实时状态监控和统计
- 事件驱动的架构

**主要接口：**
```go
type Manager interface {
    // 设备管理
    CreateDevice(ctx context.Context, config *DeviceConfig) (*Device, error)
    DeleteDevice(ctx context.Context, name string) error
    GetDevice(ctx context.Context, name string) (*Device, error)
    ListDevices(ctx context.Context) ([]*Device, error)
    
    // Peer管理
    AddPeer(ctx context.Context, deviceName string, peer *PeerConfig) error
    RemovePeer(ctx context.Context, deviceName string, publicKey string) error
    UpdatePeer(ctx context.Context, deviceName string, peer *PeerConfig) error
    
    // 状态监控
    GetDeviceStatus(ctx context.Context, name string) (*DeviceStatus, error)
    GetPeerStatus(ctx context.Context, deviceName, publicKey string) (*PeerStatus, error)
}

type KeyManager interface {
    GenerateKeyPair() (*KeyPair, error)
    ValidatePrivateKey(key string) error
    StoreKeyPair(name string, keyPair *KeyPair) error
    LoadKeyPair(name string) (*KeyPair, error)
}

type ConfigManager interface {
    GenerateConfig(config *DeviceConfig) (string, error)
    ParseConfig(configData string) (*DeviceConfig, error)
    ValidateConfig(config *DeviceConfig) error
    CreateServerConfig(network string, port int) (*DeviceConfig, error)
    CreateClientConfig(serverEndpoint string, allowedIPs []string) (*DeviceConfig, error)
}
```

### 2. 网络管理包 (`pkg/network`)

**核心特性：**
- Linux网络命名空间管理
- 网络接口的创建和配置（TUN/TAP/VETH/Bridge）
- iptables防火墙规则管理
- 高级路由和策略路由配置
- 网络流量监控和统计

**主要接口：**
```go
type Manager interface {
    // 网络接口管理
    CreateInterface(ctx context.Context, config *InterfaceConfig) (*Interface, error)
    DeleteInterface(ctx context.Context, name string) error
    ConfigureInterface(ctx context.Context, name string, config *InterfaceConfig) error
    
    // 网络命名空间管理
    CreateNamespace(ctx context.Context, name string) (*Namespace, error)
    DeleteNamespace(ctx context.Context, name string) error
    MoveInterfaceToNamespace(ctx context.Context, interfaceName, namespaceName string) error
    
    // 防火墙管理
    AddFirewallRule(ctx context.Context, namespace string, rule *FirewallRule) error
    RemoveFirewallRule(ctx context.Context, namespace string, rule *FirewallRule) error
    
    // 路由管理
    AddRoute(ctx context.Context, namespace string, route *Route) error
    AddPolicyRoute(ctx context.Context, namespace string, rule *PolicyRule) error
}
```

### 3. IP地址池管理包 (`pkg/ippool`)

**核心特性：**
- 多种IP池类型支持（个人、企业、互联网络等）
- 动态IP分配算法（顺序、随机、轮询、最少使用）
- IP地址冲突检测和网络重叠验证
- 使用率统计和监控
- 自动IP回收和过期管理

**主要接口：**
```go
type Manager interface {
    // 地址池管理
    CreatePool(ctx context.Context, config *PoolConfig) (*Pool, error)
    DeletePool(ctx context.Context, poolID string) error
    UpdatePool(ctx context.Context, poolID string, config *PoolConfig) error
    
    // IP地址分配
    AllocateIP(ctx context.Context, poolID string, request *AllocationRequest) (*Allocation, error)
    ReleaseIP(ctx context.Context, allocationID string) error
    ReserveIP(ctx context.Context, poolID string, ip net.IP, comment string) (*Allocation, error)
    
    // 冲突检测和验证
    CheckConflicts(ctx context.Context, poolID string, network *net.IPNet) ([]*Conflict, error)
    DetectOverlaps(ctx context.Context, poolType PoolType) ([]*Overlap, error)
    
    // 统计和监控
    GetPoolStats(ctx context.Context, poolID string) (*PoolStats, error)
    GetGlobalStats(ctx context.Context) (*GlobalStats, error)
}
```

## 数据库增强

### 新增表结构

1. **WireGuard设备表** (`wg_devices`)
   - 完整的设备配置信息
   - 状态管理和命名空间支持
   - 用户和IP池关联

2. **WireGuard Peer表** (`wg_peers`)
   - Peer配置和状态信息
   - 连接统计和监控数据
   - 用户关联和权限控制

3. **设备配置版本表** (`wg_device_configs`)
   - 配置变更历史和版本控制
   - 审批流程支持
   - 配置哈希和完整性验证

4. **Peer配置版本表** (`wg_peer_configs`)
   - Peer配置的版本管理
   - 变更追踪和回滚支持

5. **密钥对管理表** (`wg_key_pairs`)
   - 统一的密钥生命周期管理
   - 密钥轮换和过期策略

6. **配置模板表** (`wg_templates`)
   - 可重用的配置模板
   - 变量化配置支持

7. **IP池统计表** (`pool_stats`)
   - 每日使用统计
   - 峰值使用率记录

8. **系统事件日志表** (`system_events`)
   - 完整的操作审计日志
   - 事件分级和元数据支持

### 数据库视图

- `wg_device_details`：设备详情聚合视图
- `wg_peer_details`：Peer详情聚合视图
- `pool_usage_summary`：IP池使用率摘要视图

## 企业级特性

### 1. 配置版本控制

- **版本管理**：每次配置变更都创建新版本
- **变更追踪**：记录具体的变更字段和原因
- **配置回滚**：支持一键回滚到历史版本
- **哈希验证**：确保配置完整性

### 2. 审批流程

- **多级审批**：支持草稿→待审→已批准→已应用的流程
- **权限控制**：不同角色的用户有不同的操作权限
- **审批历史**：完整的审批过程记录

### 3. 监控和告警

- **实时监控**：设备状态、连接数、流量统计
- **性能指标**：延迟、吞吐量、错误率
- **阈值告警**：IP池使用率、连接异常等

### 4. 高可用性

- **故障恢复**：自动检测和恢复故障设备
- **负载均衡**：多服务器部署支持
- **数据备份**：自动化的配置和数据备份

## 使用示例

### 基本使用

```go
// 1. 初始化WireGuard管理器
wgManager, err := wireguard.NewManager(&wireguard.ManagerOptions{
    DefaultMTU:        1420,
    MaxDevices:        100,
    MetricsEnabled:    true,
    EventsEnabled:     true,
    ConfigDir:         "/etc/wireguard/configs",
    KeyDir:            "/etc/wireguard/keys",
})

// 2. 启动管理器
err = wgManager.Start(ctx)

// 3. 创建服务器设备
configManager, _ := wireguard.NewConfigManager("/etc/wireguard/configs")
serverConfig, _ := configManager.CreateServerConfig("10.0.1.0/24", 51820)
device, err := wgManager.CreateDevice(ctx, serverConfig)

// 4. 添加客户端Peer
peerConfig := &wireguard.PeerConfig{
    PublicKey:           "CLIENT_PUBLIC_KEY",
    AllowedIPs:          []string{"10.0.1.2/32"},
    PersistentKeepalive: 25,
}
err = wgManager.AddPeer(ctx, "wg-server", peerConfig)
```

### IP池管理

```go
// 1. 创建IP池
poolConfig := &ippool.PoolConfig{
    Name:               "enterprise-users",
    Type:               ippool.PoolTypeEnterprise,
    Network:            "10.0.0.0/16",
    AllocationStrategy: ippool.AllocationStrategySequential,
    MaxAllocations:     1000,
}

// 2. 分配IP地址
allocation, err := ipManager.AllocateIP(ctx, poolID, &ippool.AllocationRequest{
    UserID:   &userID,
    DeviceID: "laptop-001",
    Type:     ippool.AllocationTypeDynamic,
})
```

### 网络命名空间管理

```go
// 1. 创建命名空间
namespace, err := netManager.CreateNamespace(ctx, "user-1001")

// 2. 创建TUN接口
tunConfig := &network.InterfaceConfig{
    Name: "wg-user1001",
    Type: network.InterfaceTypeTUN,
    MTU:  1420,
}
iface, err := netManager.CreateInterface(ctx, tunConfig)

// 3. 移动接口到命名空间
err = netManager.MoveInterfaceToNamespace(ctx, "wg-user1001", "user-1001")
```

## 部署建议

### 系统要求

- **操作系统**：Linux (Ubuntu 20.04+ / CentOS 8+ / Debian 11+)
- **内核版本**：5.6+ (支持WireGuard内核模块)
- **内存**：8GB+ (推荐16GB+)
- **存储**：SSD 100GB+ (推荐200GB+)
- **数据库**：PostgreSQL 13+
- **权限**：root权限或足够的网络操作权限

### 配置建议

1. **生产环境**：
   - 启用所有监控和日志功能
   - 配置自动备份
   - 设置合适的资源限制
   - 启用审批流程

2. **开发/测试环境**：
   - 可以禁用部分监控以提高性能
   - 使用较小的资源限制
   - 简化审批流程

### 安全建议

1. **密钥管理**：
   - 定期轮换密钥
   - 使用硬件安全模块（HSM）存储关键密钥
   - 实施密钥访问控制

2. **网络安全**：
   - 限制管理接口的访问
   - 启用防火墙规则
   - 定期安全审计

3. **数据保护**：
   - 加密敏感数据存储
   - 实施数据备份和恢复策略
   - 遵循数据保护法规

## 迁移指南

### 从旧版本迁移

1. **数据备份**：先备份现有的配置和数据
2. **数据库迁移**：运行迁移脚本升级数据库结构
3. **配置迁移**：将现有配置转换为新的格式
4. **逐步切换**：建议先在测试环境验证，再逐步切换生产环境

### 迁移脚本

```sql
-- 运行数据库迁移
psql -d wg_manager -f migrations/20241231_wireguard_enhanced.sql
```

### 配置转换

```bash
# 使用转换工具迁移现有配置
go run tools/config_migrator.go --old-config /etc/wireguard --new-config /etc/wireguard/configs
```

## 性能优化

### 建议配置

1. **数据库优化**：
   - 适当的索引策略
   - 连接池配置
   - 定期维护和统计更新

2. **网络优化**：
   - 调整MTU大小
   - 优化路由表
   - 使用策略路由

3. **系统优化**：
   - 内核参数调优
   - 文件描述符限制
   - 内存和CPU资源分配

## 故障排除

### 常见问题

1. **设备创建失败**：
   - 检查权限
   - 验证配置参数
   - 查看系统日志

2. **IP分配失败**：
   - 检查IP池状态
   - 验证网络配置
   - 查看冲突检测结果

3. **连接问题**：
   - 检查防火墙规则
   - 验证路由配置
   - 查看Peer状态

### 日志查看

```bash
# 查看系统日志
journalctl -u wg-manager -f

# 查看应用日志
tail -f /var/log/wg-manager/app.log

# 查看数据库日志
tail -f /var/log/postgresql/postgresql-13-main.log
```

## 贡献指南

### 开发环境设置

1. 安装Go 1.21+
2. 安装PostgreSQL 13+
3. 克隆代码库
4. 运行测试：`make test`
5. 启动开发服务器：`make dev`

### 提交指南

1. 遵循代码规范
2. 添加适当的测试
3. 更新文档
4. 通过CI检查

## 路线图

### 短期目标（1-3个月）

- [ ] 完成网络管理器和IP池管理器的具体实现
- [ ] 添加完整的单元测试和集成测试
- [ ] 实现Web管理界面
- [ ] 添加API文档和用户手册

### 中期目标（3-6个月）

- [ ] 支持多种数据库后端
- [ ] 实现插件系统
- [ ] 添加更多监控和告警功能
- [ ] 支持容器化部署

### 长期目标（6-12个月）

- [ ] 支持多云部署
- [ ] 实现图形化网络拓扑
- [ ] 添加AI驱动的故障诊断
- [ ] 支持零停机升级

## 许可证

本项目采用 MIT 许可证，详细信息请查看 [LICENSE](LICENSE) 文件。

## 联系方式

- 问题反馈：GitHub Issues
- 技术讨论：GitHub Discussions
- 安全问题：请私下联系维护者

---

**注意**：本文档会随着项目的发展持续更新，建议定期查看最新版本。 