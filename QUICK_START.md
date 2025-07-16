# WireGuard 管理库快速入门指南

这是一个快速上手指南，帮助你在5分钟内开始使用WireGuard管理库。

## 🚀 快速开始

### 1. 克隆项目并安装依赖

```bash
# 克隆项目
git clone <your-repo-url>
cd wg-manager

# 安装依赖
make deps
```

### 2. 运行功能演示

```bash
# 运行完整的功能演示
make demo
```

这会展示库的所有主要功能，包括：
- 密钥生成和管理
- 服务器和客户端配置创建
- 配置文件生成
- 配置验证
- 性能测试

### 3. 运行测试

```bash
# 运行所有测试
make test

# 运行竞态检测测试
make test-race

# 生成测试覆盖率报告
make test-coverage
```

## 💡 基本用法示例

### 创建密钥管理器

```go
import "your-project/pkg/wireguard"

// 创建密钥管理器
keyManager, err := wireguard.NewKeyManager("/path/to/keys")
if err != nil {
    log.Fatal(err)
}

// 生成密钥对
keyPair, err := keyManager.GenerateKeyPair()
if err != nil {
    log.Fatal(err)
}

fmt.Printf("私钥: %s\n", keyPair.PrivateKey.KeyString)
fmt.Printf("公钥: %s\n", keyPair.PublicKey.KeyString)
```

### 创建配置管理器

```go
// 创建配置管理器
configManager, err := wireguard.NewConfigManager("/path/to/configs")
if err != nil {
    log.Fatal(err)
}

// 创建服务器配置
serverConfig, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
if err != nil {
    log.Fatal(err)
}

// 创建客户端配置
clientConfig, err := configManager.CreateClientConfig(
    "server.example.com:51820", 
    []string{"0.0.0.0/0"},
)
if err != nil {
    log.Fatal(err)
}
```

### 生成配置文件

```go
// 生成WireGuard配置文件内容
configText, err := configManager.GenerateConfig(serverConfig)
if err != nil {
    log.Fatal(err)
}

// 保存到文件
err = os.WriteFile("server.conf", []byte(configText), 0600)
if err != nil {
    log.Fatal(err)
}
```

## 🔧 常用命令

```bash
# 查看所有可用命令
make help

# 格式化代码
make fmt

# 代码检查
make vet

# 完整的检查流程
make check

# 清理构建文件
make clean
```

## 📖 API 核心接口

### Manager - 主管理器
```go
type Manager interface {
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    CreateDevice(ctx context.Context, config *DeviceConfig) (*Device, error)
    AddPeer(ctx context.Context, deviceName string, peer *PeerConfig) error
    // ... 更多方法
}
```

### KeyManager - 密钥管理器
```go
type KeyManager interface {
    GenerateKeyPair() (*KeyPair, error)
    ValidatePrivateKey(key string) error
    StoreKeyPair(name string, keyPair *KeyPair) error
    // ... 更多方法
}
```

### ConfigManager - 配置管理器
```go
type ConfigManager interface {
    GenerateConfig(config *DeviceConfig) (string, error)
    ValidateConfig(config *DeviceConfig) error
    CreateServerConfig(network string, port int) (*DeviceConfig, error)
    // ... 更多方法
}
```

## 🎯 典型使用场景

### 1. 创建WireGuard服务器

```go
func setupWireGuardServer() error {
    // 创建管理器
    configManager, _ := wireguard.NewConfigManager("/etc/wireguard/configs")
    
    // 创建服务器配置
    config, err := configManager.CreateServerConfig("10.0.0.0/24", 51820)
    if err != nil {
        return err
    }
    
    // 设置服务器参数
    config.Address = []string{"10.0.0.1/24"}
    config.PostUp = "iptables -A FORWARD -i %i -j ACCEPT"
    config.PostDown = "iptables -D FORWARD -i %i -j ACCEPT"
    
    // 生成配置文件
    configText, _ := configManager.GenerateConfig(config)
    os.WriteFile("/etc/wireguard/wg0.conf", []byte(configText), 0600)
    
    return nil
}
```

### 2. 添加客户端

```go
func addClient(serverConfig *wireguard.DeviceConfig, clientIP string) error {
    configManager, _ := wireguard.NewConfigManager("/etc/wireguard/configs")
    
    // 创建客户端配置
    clientConfig, err := configManager.CreateClientConfig(
        "server.example.com:51820",
        []string{"0.0.0.0/0"},
    )
    if err != nil {
        return err
    }
    
    // 设置客户端IP
    clientConfig.Address = []string{clientIP + "/32"}
    
    // 创建服务器端的Peer
    peer := &wireguard.PeerConfig{
        PublicKey:  clientConfig.PublicKey,
        AllowedIPs: []string{clientIP + "/32"},
    }
    
    // 添加到服务器配置
    return configManager.AddPeerToConfig(serverConfig, peer)
}
```

## 🔒 安全最佳实践

1. **密钥安全**
   - 私钥文件权限设为 600
   - 不要在日志中输出私钥
   - 定期轮换密钥

2. **配置验证**
   - 使用前总是验证配置
   - 限制允许的IP范围
   - 验证端点地址

3. **权限控制**
   - 确保程序有足够权限操作网络接口
   - 使用最小权限原则

## 🐛 故障排除

### 常见错误

1. **权限不足**
   ```bash
   sudo setcap cap_net_admin+ep your-binary
   ```

2. **端口冲突**
   ```go
   config.ListenPort = 0  // 让系统自动分配
   ```

3. **配置验证失败**
   ```go
   err := configManager.ValidateConfig(config)
   if err != nil {
       log.Printf("配置验证失败: %v", err)
   }
   ```

## 📚 更多资源

- [完整API文档](pkg/wireguard/README.md)
- [示例代码](examples/)
- [测试文件](pkg/wireguard/*_test.go) - 展示了所有功能的使用方法

## 🤝 贡献

欢迎提交Issue和Pull Request！

---

*需要更多帮助？查看 [完整文档](pkg/wireguard/README.md) 或运行 `make demo` 看功能演示。* 