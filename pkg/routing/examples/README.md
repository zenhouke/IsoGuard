# Routing 包使用示例

本目录包含了 routing 包的各种使用示例，展示如何在实际项目中使用路由管理功能。

## 🚀 快速开始

### 环境要求

- Go 1.21+
- Linux 系统（推荐 Ubuntu 20.04+）
- Root 权限（用于网络操作）

### 目录结构

```
pkg/routing/examples/
├── README.md                    # 说明文档
├── run_example.sh              # 交互式运行器
├── basic_route/                # 基本路由管理示例
│   └── basic_route_management.go
├── forward/                    # 转发管理示例
│   └── forward_management.go
├── wireguard/                  # WireGuard完整应用示例
│   └── wireguard_complete.go
└── namespace_route/            # 命名空间路由示例
    └── namespace_routing.go
```

### 编译和运行

**方式1: 使用交互式运行器（推荐）**
```bash
cd pkg/routing/examples
sudo ./run_example.sh
```

**方式2: 直接运行特定示例**
```bash
# 进入示例目录
cd pkg/routing/examples

# 运行基本路由管理示例
cd basic_route && sudo go run basic_route_management.go

# 运行转发管理示例  
cd forward && sudo go run forward_management.go

# 运行WireGuard示例
cd wireguard && sudo go run wireguard_complete.go
```

## 📚 示例说明

### 1. 基本路由管理 (`basic_route/basic_route_management.go`)

**功能展示:**
- 创建和配置路由管理器
- 添加、删除、查询路由
- 管理路由规则
- 设置默认路由
- 资源清理

**适用场景:**
- 学习基础路由管理 API
- 简单的静态路由配置
- 开发和测试环境

**运行示例:**
```bash
cd basic_route && sudo go run basic_route_management.go
```

**输出示例:**
```
=== 基本路由管理示例 ===
启动路由管理器...

=== 添加路由 ===
添加路由 1: 192.168.10.0/24 -> 192.168.1.1
  ✓ 路由添加成功
...
```

### 2. 转发管理 (`forward/forward_management.go`)

**功能展示:**
- IPv4/IPv6 转发控制
- 端口转发配置
- NAT 和 Masquerade 设置
- 接口间转发控制
- VPN 网关场景演示

**适用场景:**
- 网关服务器配置
- 防火墙规则管理
- 端口映射服务
- VPN 服务器设置

**运行示例:**
```bash
cd forward && sudo go run forward_management.go
```

**输出示例:**
```
=== 转发管理示例 ===
注意: 此示例需要root权限才能正常运行

=== IP转发控制 ===
当前IPv4转发状态: false
启用IPv4转发...
  ✓ IPv4转发已启用
...
```

### 3. WireGuard 完整应用 (`wireguard/wireguard_complete.go`)

**功能展示:**
- 完整的 VPN 服务器路由配置
- VPN 客户端网络路由
- 策略路由规则
- 内网访问控制
- 客户端专用路由

**适用场景:**
- WireGuard VPN 服务器部署
- 企业内网访问控制
- 多客户端路由管理
- 生产环境 VPN 配置

**运行示例:**
```bash
cd wireguard && sudo go run wireguard_complete.go
```

### 4. 命名空间路由 (`namespace_route/namespace_routing.go`)

**功能展示:**
- 网络命名空间路由管理
- 命名空间间路由配置
- 多租户网络隔离
- 复杂网络拓扑配置
- 策略路由规则

**适用场景:**
- 容器网络管理
- 多租户环境隔离
- 复杂网络拓扑
- 微服务网络配置

**运行示例:**
```bash
cd namespace_route && sudo go run namespace_routing.go
```

**输出示例:**
```
=== WireGuard VPN 服务器路由配置示例 ===
此示例演示如何为WireGuard VPN服务器配置完整的路由和转发规则

=== 配置VPN服务器路由 ===
配置VPN服务器路由...
  ✓ VPN网络路由已添加: 10.0.0.0/24 -> wg0
...
```

## 🔧 配置说明

### ManagerOptions 配置

所有示例都使用类似的管理器配置：

```go
options := &routing.ManagerOptions{
    DefaultTable:      routing.DefaultTable,  // 默认路由表
    MetricsInterval:   60 * time.Second,     // 指标收集间隔
    EventBufferSize:   1000,                 // 事件缓冲区大小
    EnableIPv4Forward: false,                // 是否自动启用IPv4转发
    EnableIPv6Forward: false,                // 是否自动启用IPv6转发
    LogLevel:          "info",               // 日志级别
    LogFile:           "",                   // 日志文件（空=标准输出）
}
```

### 网络配置示例

#### 基本路由配置
```go
route := &routing.RouteConfig{
    Destination: mustParseCIDR("192.168.10.0/24"),
    Gateway:     net.ParseIP("192.168.1.1"),
    Interface:   "eth0",
    Table:       routing.DefaultTable,
    Metric:      100,
    Type:        routing.RouteTypeUnicast,
    Protocol:    routing.RouteProtocolStatic,
    Comment:     "测试路由",
}
```

#### 路由规则配置
```go
rule := &routing.RuleConfig{
    Priority:    1000,
    Source:      mustParseCIDR("192.168.1.0/24"),
    Destination: mustParseCIDR("10.0.0.0/8"),
    Table:       routing.DefaultTable,
    Action:      routing.RuleActionToTable,
    Comment:     "策略路由规则",
}
```

#### 端口转发配置
```go
portForward := &routing.PortForwardConfig{
    Protocol:      "tcp",
    SourcePort:    8080,
    TargetAddress: "192.168.1.100",
    TargetPort:    80,
    Interface:     "eth0",
    Comment:       "HTTP服务端口转发",
}
```

## 🛠️ 常用操作

### 启动管理器
```go
manager, err := routing.NewRouteManager(options)
if err != nil {
    log.Fatal(err)
}

ctx := context.Background()
if err := manager.Start(ctx); err != nil {
    log.Fatal(err)
}
defer manager.Shutdown(ctx)
```

### 添加路由
```go
route := &routing.RouteConfig{
    Destination: mustParseCIDR("10.0.0.0/24"),
    Gateway:     net.ParseIP("192.168.1.1"),
    Interface:   "eth0",
    Table:       routing.DefaultTable,
}

if err := manager.AddRoute(ctx, route); err != nil {
    log.Printf("添加路由失败: %v", err)
}
```

### 启用转发
```go
forwardManager := manager.GetForwardManager()

// 启用IPv4转发
if err := forwardManager.EnableIPv4Forward(); err != nil {
    log.Printf("启用转发失败: %v", err)
}

// 配置NAT
if err := forwardManager.EnableNAT("10.0.0.0/24", "eth0"); err != nil {
    log.Printf("配置NAT失败: %v", err)
}
```

## ⚠️ 注意事项

### 权限要求
- 所有示例都需要 **root 权限** 才能正常运行
- 网络操作会修改系统路由表和 iptables 规则
- 建议在测试环境中运行，避免影响生产系统

### 系统影响
- 示例会修改系统网络配置
- 大部分示例会在结束时清理配置
- 如果程序异常退出，可能需要手动清理

### 手动清理
如果需要手动清理配置：

```bash
# 查看路由表
ip route show

# 删除特定路由
sudo ip route del 192.168.10.0/24 via 192.168.1.1

# 查看路由规则
ip rule show

# 删除特定规则
sudo ip rule del from 192.168.1.0/24 table main

# 查看iptables NAT规则
sudo iptables -t nat -L

# 清理NAT规则
sudo iptables -t nat -F
```

## 🐛 故障排除

### 常见错误

1. **权限不足**
   ```
   Error: operation not permitted
   ```
   解决方案：使用 `sudo` 运行

2. **网络接口不存在**
   ```
   Error: Link not found
   ```
   解决方案：检查网络接口名称，使用 `ip link show` 查看

3. **地址已存在**
   ```
   Error: File exists
   ```
   解决方案：路由或规则已存在，需要先删除或使用不同的配置

4. **依赖缺失**
   ```
   Error: package not found
   ```
   解决方案：运行 `go mod tidy` 更新依赖

### 调试技巧

1. **启用详细日志**
   ```go
   options.LogLevel = "debug"
   ```

2. **检查系统状态**
   ```bash
   # 查看路由表
   ip route show table all
   
   # 查看规则
   ip rule show
   
   # 查看接口状态
   ip link show
   
   # 查看iptables规则
   sudo iptables -L -v
   sudo iptables -t nat -L -v
   ```

3. **使用网络工具验证**
   ```bash
   # 测试连通性
   ping 192.168.10.1
   
   # 跟踪路由
   traceroute 192.168.10.1
   
   # 测试端口转发
   netstat -tlnp | grep :8080
   ```

## 📞 支持

如果在使用示例时遇到问题：

1. 检查系统日志：`journalctl -f`
2. 查看内核消息：`dmesg | tail`
3. 确认网络配置：`ip addr show`
4. 验证权限：`id` 确认为 root 用户

## 📝 许可证

这些示例代码遵循与主项目相同的许可证。 