# 命名空间隔离的 WireGuard VPN 服务器示例

这是一个展示**正确网络架构**的 WireGuard VPN 服务器完整实现示例。WireGuard在**网络命名空间中隔离运行**，并通过 **veth 对**与主机网络桥接。

## 🏗️ 网络架构

### 正确的命名空间架构
```
                    ┌─────────────────────────────────────┐
                    │            主机网络命名空间               │
                    │                                     │
┌─────────┐        │  ┌─────────┐    ┌──────────────┐    │    ┌─────────┐
│ 互联网   │ ◄─────── │  │  eth0   │    │ veth-vpn-host│    │    │ 内网资源 │
│         │        │  │ (外网)   │    │ 10.200.1.1   │    │    │192.168.x │
└─────────┘        │  └─────────┘    └──────┬───────┘    │    └─────────┘
                    │                        │            │
                    └────────────────────────┼────────────┘
                                            │
                            veth 对连接      │
                                            │
                    ┌────────────────────────┼────────────┐
                    │       VPN 网络命名空间    │            │
                    │                        │            │
┌─────────┐        │  ┌──────────────┐    ┌─┴────────┐    │
│VPN客户端 │ ◄─────── │  │     wg0      │◄───┤veth-vpn-ns│    │
│10.0.0.x │        │  │  10.0.0.1     │    │10.200.1.2 │    │
└─────────┘        │  │ (WireGuard)   │    │           │    │
                    │  └──────────────┘    └───────────┘    │
                    │                                     │
                    └─────────────────────────────────────┘
```

## 🚀 快速开始

### 环境要求

- **操作系统**: Linux (Ubuntu 20.04+ 推荐)
- **权限**: Root 权限 (sudo)
- **Go版本**: 1.21+
- **依赖**: WireGuard 工具

### 安装依赖

```bash
# 安装WireGuard工具
sudo apt update
sudo apt install wireguard-tools

# 确保有Go环境
go version
```

### 运行示例

```bash
# 进入项目根目录
cd /path/to/wg-manager

# 运行命名空间VPN服务器示例
sudo go run pkg/example/namespace_vpn_server.go
```

### 预期输出

```
🚀 命名空间隔离的 WireGuard VPN 服务器示例
============================================================
此示例演示如何正确部署WireGuard VPN服务器:
• WireGuard运行在独立的网络命名空间中
• 通过veth对与主机网络桥接
• VPN客户端可以安全访问内网资源
• 完全的网络隔离和流量控制

📋 启动命名空间VPN服务器...
1. 启动管理器...
   ✅ 管理器启动成功
2. 创建VPN命名空间: wg-vpn-server
   ✅ VPN命名空间创建成功
3. 创建veth对连接...
   ✅ veth对创建成功
4. 配置网络路由...
   ✅ 路由配置成功
5. 生成服务器密钥...
   ✅ 服务器密钥生成成功
6. 在VPN命名空间中创建WireGuard设备...
   ✅ WireGuard设备创建成功
7. 配置网络转发...
   ✅ 网络转发配置成功

🎉 VPN服务器启动完成!
```

## 🛡️ 安全优势

1. **完全隔离**: WireGuard 进程在独立命名空间中运行
2. **受控访问**: 所有流量必须通过 veth 对的受控路径
3. **故障隔离**: VPN 故障不会影响主机网络
4. **细粒度控制**: 可以在每个命名空间中配置独立的防火墙规则
5. **审计性**: 所有流量都经过可监控的 veth 接口

## 📋 网络配置详解

### IP 地址分配

| 组件 | IP地址 | 用途 |
|------|--------|------|
| VPN服务器 | 10.0.0.1/24 | WireGuard接口IP |
| VPN客户端 | 10.0.0.2-254 | 分配给客户端 |
| 主机侧veth | 10.200.1.1/30 | 主机命名空间网关 |
| VPN侧veth | 10.200.1.2/30 | VPN命名空间网关 |
| 内网 | 192.168.1.0/24<br/>192.168.10.0/24 | 允许访问的内网 |

### 数据流向

**VPN客户端访问内网：**
```
VPN客户端(10.0.0.2) → WireGuard隧道 → VPN命名空间wg0接口
→ VPN命名空间路由查询 → via 10.200.1.1 → veth-vpn-ns
→ veth对传输 → veth-vpn-host → 主机命名空间路由
→ 转发到内网接口 → 内网服务器(192.168.1.100)
```

## 🔧 客户端配置

### 1. 获取配置文件

示例会自动生成客户端配置文件到：
```
/tmp/wg-vpn-example/configs/
├── client-1.conf
├── client-2.conf
└── client-3.conf
```

### 2. 修改服务器IP

编辑配置文件，将 `YOUR_SERVER_IP` 替换为实际的服务器公网IP：
```ini
[Peer]
PublicKey = <服务器公钥>
Endpoint = 1.2.3.4:51820  # 替换为实际IP
AllowedIPs = 192.168.1.0/24, 192.168.10.0/24, 0.0.0.0/0
PersistentKeepalive = 25
```

### 3. 启动VPN连接

```bash
# 复制配置文件到客户端
scp /tmp/wg-vpn-example/configs/client-1.conf user@client:/etc/wireguard/

# 在客户端启动连接
sudo wg-quick up /etc/wireguard/client-1.conf

# 检查状态
sudo wg show

# 停止连接
sudo wg-quick down /etc/wireguard/client-1.conf
```

## 🛠️ 故障排除

### 检查命名空间

```bash
# 列出所有命名空间
ip netns list

# 在VPN命名空间中执行命令
sudo ip netns exec wg-vpn-server wg show
sudo ip netns exec wg-vpn-server ip route show
```

### 检查veth对

```bash
# 检查主机侧veth
ip link show veth-vpn-host
ip addr show veth-vpn-host

# 检查VPN命名空间侧veth
sudo ip netns exec wg-vpn-server ip link show veth-vpn-ns
sudo ip netns exec wg-vpn-server ip addr show veth-vpn-ns
```

### 检查路由和转发

```bash
# 检查IP转发
cat /proc/sys/net/ipv4/ip_forward

# 检查iptables NAT规则
sudo iptables -t nat -L -n -v

# 检查路由表
ip route show table all
```

### 清理残留资源

如果示例异常退出，可以手动清理：

```bash
# 删除命名空间
sudo ip netns delete wg-vpn-server

# 清理veth接口
sudo ip link delete veth-vpn-host 2>/dev/null || true

# 清理临时文件
sudo rm -rf /tmp/wg-vpn-example
```

## 💡 关键修复

本示例修复了常见的命名空间访问错误：

1. **避免"default"命名空间错误**: 不再尝试通过名称访问主机的默认命名空间
2. **直接使用ip命令**: 使用底层命令创建和配置veth对，避免API层问题
3. **正确的流程**: 先创建veth对，再移动到命名空间，最后配置IP和路由

## 🎯 生产环境部署

这个示例为生产环境部署提供了正确的架构基础，生产部署时还需要考虑：

1. **持久化配置**: 将配置保存到文件系统
2. **系统服务**: 创建systemd服务文件
3. **监控告警**: 集成Prometheus等监控系统
4. **日志管理**: 结构化日志和日志轮转
5. **证书管理**: 定期轮换密钥
6. **备份恢复**: 配置和密钥的备份策略
7. **防火墙规则**: 更细粒度的访问控制
8. **性能优化**: 根据实际负载调优

## 🤝 贡献

如果你发现问题或有改进建议，欢迎提交 Issue 或 Pull Request！ 