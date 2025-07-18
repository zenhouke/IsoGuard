# Veth 接口管理库

这是一个基于 `netlink` 的 Go 语言 veth 接口管理库，提供了完整的 veth 对创建、配置、管理和命名空间操作功能。

## 特性

- 🔧 **完整的 veth 对管理** - 创建、删除、配置 veth 接口对
- 🏠 **命名空间支持** - 在不同网络命名空间中管理 veth 接口
- 📊 **状态监控** - 实时获取接口状态、统计信息和连通性
- 🧹 **自动清理** - 自动检测和清理孤儿 veth 接口
- 📝 **事件系统** - 完整的事件通知机制
- 🔍 **调试友好** - 详细的日志记录和错误信息

## 安装

```bash
go get wg-manager/pkg/veth
```

## 快速开始

### 基本用法

```go
package main

import (
    "context"
    "log"
    "wg-manager/pkg/veth"
)

func main() {
    // 创建 veth 管理器
    manager, err := veth.NewVethManager(veth.DefaultManagerOptions())
    if err != nil {
        log.Fatal(err)
    }
    
    ctx := context.Background()
    
    // 启动管理器
    if err := manager.Start(ctx); err != nil {
        log.Fatal(err)
    }
    defer manager.Stop(ctx)
    
    // 创建简单的 veth 对
    config := &veth.VethPairConfig{
        Name1: "veth0",
        Name2: "veth1",
        MTU:   1500,
        Interface1: &veth.VethInterfaceConfig{
            IPAddresses: []string{"10.1.1.1/30"},
            Up:          true,
        },
        Interface2: &veth.VethInterfaceConfig{
            IPAddresses: []string{"10.1.1.2/30"},
            Up:          true,
        },
    }
    
    vethPair, err := manager.CreateVethPair(ctx, config)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("创建 veth 对成功: %s", vethPair.ID)
}
```

### 命名空间 veth 对

```go
// 创建跨命名空间的 veth 对
nsConfig := &veth.NamespaceVethConfig{
    PairName:       "host-to-ns",
    Namespace1:     "",           // 主机命名空间
    Namespace2:     "test-ns",    // 目标命名空间
    InterfaceName1: "veth-host",
    InterfaceName2: "veth-ns",
    Network1: &veth.NamespaceNetworkConfig{
        IPAddress: "10.2.1.1/30",
    },
    Network2: &veth.NamespaceNetworkConfig{
        IPAddress: "10.2.1.2/30",
        Gateway:   "10.2.1.1",
    },
}

namespacePair, err := manager.CreateVethPairInNamespaces(ctx, nsConfig)
if err != nil {
    log.Fatal(err)
}
```

## API 参考

### VethManager 接口

#### 基础 veth 对操作
- `CreateVethPair(ctx, config)` - 创建 veth 对
- `DeleteVethPair(ctx, name)` - 删除 veth 对
- `GetVethPair(ctx, name)` - 获取 veth 对信息
- `ListVethPairs(ctx)` - 列出所有 veth 对

#### 命名空间操作
- `MoveVethToNamespace(ctx, vethName, namespace)` - 移动 veth 到命名空间
- `CreateVethPairInNamespaces(ctx, config)` - 在命名空间中创建 veth 对
- `DeleteNamespaceVethPair(ctx, pairID)` - 删除命名空间 veth 对

#### 接口配置
- `ConfigureVethInterface(ctx, config)` - 配置 veth 接口
- `SetVethUp(ctx, vethName, namespace...)` - 启动 veth 接口
- `SetVethDown(ctx, vethName, namespace...)` - 关闭 veth 接口

#### 状态查询
- `IsVethPairConnected(ctx, veth1, veth2)` - 检查 veth 对连通性
- `GetVethStatus(ctx, vethName, namespace...)` - 获取 veth 状态

### 配置结构

#### VethPairConfig
```go
type VethPairConfig struct {
    Name1       string                 // 第一个 veth 接口名
    Name2       string                 // 第二个 veth 接口名
    MTU         int                    // MTU 大小
    Interface1  *VethInterfaceConfig   // 第一个接口配置
    Interface2  *VethInterfaceConfig   // 第二个接口配置
    Description string                 // 描述
    Labels      map[string]string      // 标签
}
```

#### VethInterfaceConfig
```go
type VethInterfaceConfig struct {
    IPAddresses []string // IP 地址列表
    Gateway     string   // 网关地址
    Up          bool     // 是否启动接口
    Namespace   string   // 目标命名空间
    MAC         string   // MAC 地址
    Master      string   // 主接口（用于 bridge）
}
```

#### NamespaceVethConfig
```go
type NamespaceVethConfig struct {
    PairName       string                     // veth 对名称前缀
    Namespace1     string                     // 第一个命名空间
    Namespace2     string                     // 第二个命名空间
    InterfaceName1 string                     // 第一个接口名
    InterfaceName2 string                     // 第二个接口名
    Network1       *NamespaceNetworkConfig    // 第一个命名空间网络配置
    Network2       *NamespaceNetworkConfig    // 第二个命名空间网络配置
    MTU            int                        // MTU 大小
}
```

## 高级功能

### 管理器选项

```go
options := &veth.ManagerOptions{
    LogLevel:            "info",
    MetricsEnabled:      true,
    MetricsInterval:     30 * time.Second,
    EventsEnabled:       true,
    EventBufferSize:     100,
    AutoCleanup:         true,
    CleanupInterval:     5 * time.Minute,
    OrphanDetectionTime: 10 * time.Minute,
}

manager, err := veth.NewVethManager(options)
```

### 事件监听

```go
// 获取事件通道（需要在实现中添加）
events := manager.GetEvents()

go func() {
    for event := range events {
        log.Printf("收到事件: %s - %s", event.Type, event.Message)
    }
}()
```

### 状态监控

```go
// 获取 veth 接口详细状态
status, err := manager.GetVethStatus(ctx, "veth0")
if err == nil {
    fmt.Printf("接口: %s, 状态: %s, IP: %v\n", 
        status.Name, 
        status.Interface.State, 
        status.Interface.IPAddresses)
}

// 检查连通性
connected, err := manager.IsVethPairConnected(ctx, "veth0", "veth1")
if err == nil && connected {
    fmt.Println("veth 对已正确连接")
}
```

## 示例程序

查看 `examples/` 目录中的完整示例：

```bash
# 运行简单示例（需要 root 权限）
sudo go run pkg/veth/examples/simple_veth_example.go
```

示例程序展示了：
- 基本 veth 对的创建和配置
- 命名空间 veth 对的管理
- 状态查询和连通性测试
- 资源清理

## 网络架构示例

### 基本 veth 对
```
主机命名空间:
┌─────────────────────────────────────┐
│  veth0 (10.1.1.1/30) ←→ veth1 (10.1.1.2/30)  │
└─────────────────────────────────────┘
```

### 命名空间隔离
```
主机命名空间:                    test-ns 命名空间:
┌──────────────────┐             ┌──────────────────┐
│ veth-host        │             │ veth-ns          │
│ (10.2.1.1/30)    │ ←─────────→ │ (10.2.1.2/30)    │
│                  │             │ gw: 10.2.1.1     │
└──────────────────┘             └──────────────────┘
```

## 权限要求

此库需要管理员权限才能操作网络接口和命名空间：

```bash
# 以 root 身份运行
sudo your-program

# 或者设置 capabilities
sudo setcap 'cap_net_admin=ep' your-program
```

## 错误处理

库提供了详细的错误信息和分类：

```go
if err != nil {
    switch {
    case strings.Contains(err.Error(), "permission denied"):
        log.Fatal("需要管理员权限")
    case strings.Contains(err.Error(), "already exists"):
        log.Println("veth 接口已存在")
    case strings.Contains(err.Error(), "not found"):
        log.Println("veth 接口不存在")
    default:
        log.Printf("未知错误: %v", err)
    }
}
```

## 最佳实践

1. **总是使用 defer 清理资源**
   ```go
   defer manager.Stop(ctx)
   defer manager.Cleanup(ctx)
   ```

2. **使用有意义的接口名称**
   ```go
   config.Name1 = "vpn-host-side"
   config.Name2 = "vpn-ns-side"
   ```

3. **为不同用途设置标签**
   ```go
   config.Labels = map[string]string{
       "purpose": "vpn",
       "project": "demo",
   }
   ```

4. **启用监控和事件**
   ```go
   options.MetricsEnabled = true
   options.EventsEnabled = true
   ```

## 故障排除

### 常见问题

1. **权限不足**
   - 确保以 root 身份运行或设置正确的 capabilities

2. **命名空间不存在**
   - 在创建 veth 对之前确保目标命名空间已存在

3. **接口名冲突**
   - 使用唯一的接口名称，避免与现有接口冲突

4. **IP 地址冲突**
   - 确保 IP 地址不与现有网络冲突

### 调试技巧

```bash
# 查看 veth 接口
ip link show type veth

# 查看命名空间
ip netns list

# 查看命名空间中的接口
ip netns exec <namespace> ip link show

# 测试连通性
ping -c 1 <target_ip>
ip netns exec <namespace> ping -c 1 <target_ip>
```

## 贡献

欢迎提交 issue 和 pull request！

## 许可证

MIT License 