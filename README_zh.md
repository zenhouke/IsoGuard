# IsoGuard

[English](./README.md)

> **基于 Linux Network Namespace 的轻量级高性能 VPN 编排工具**

IsoGuard 是一款功能强大的 VPN 编排工具，旨在帮助您在云端快速构建安全、隔离的私有网络。通过利用 Linux 内核级 **Network Namespace (`netns`)** 技术和 **WireGuard**，IsoGuard 实现了真正的多租户隔离和零配置互联。

## 🌟 核心特性

-   **内核级多租户隔离**: 每个网络组运行在独立的 `netns` 中，确保极强的流量隔离和环境沙箱化。
-   **零配置互联**: 客户端在注册时自动从服务端获取完整的配置（IP、DNS、路由）。
-   **高性能**: 基于内核级 WireGuard 实现，加密数据转发开销极低。
-   **内置 DNS 代理**: 支持 Split-DNS，实现 VPN 内部服务的无缝发现。
-   **安全导向**: 使用带证书指纹验证的 TLS 进行注册，WireGuard 负责数据平面加密。

## 🏗️ 架构概览

IsoGuard 在服务端管理网络命名空间和 WireGuard 接口的生命周期。

```text
                     ┌───────────────────────────────────┐
                     │           宿主机网络命名空间           │
                     │                                   │
  ┌─────────┐        │  ┌─────────┐   ┌──────────────┐   │
  │ 互联网   │ ◄───────┼─ │  eth0   │   │  veth-host   │   │
  │ (数据)   │        │  │ (公网IP) │   │  10.200.1.1  │   │
  └─────────┘        │  └─────────┘   └──────┬───────┘   │
                     │                       │           │
                     └───────────────────────┼───────────┘
                                             │ (veth pair)
                     ┌───────────────────────┼───────────┘
                     │          网络组命名空间             │
  ┌─────────┐        │  ┌──────────────┐  ┌─┴────────┐   │
  │VPN 客户端 │ ◄─────┼──┤     wg0      │◄─┤  veth-ns   │   │
  │10.10.1.x│        │  │  10.10.1.1   │  │10.200.1.2 │   │
  └─────────┘        │  │ (WireGuard)  │  └───────────┘   │
                     └───────────────────────────────────┘
```

1.  **注册**: 客户端通过 TLS (端口 8443) 连接服务端进行注册。
2.  **编排**: 服务端为该组创建独立的 `netns`，设置 `veth` 对实现桥接通信，开启 NAT 并配置 WireGuard 接口。
3.  **连接**: 客户端收到 WireGuard 配置后，与服务端建立加密隧道。

## 🚀 快速开始

### 前置条件
-   **服务端**: Linux 内核 5.6+ (需支持 WireGuard 模块), Go 1.23+
-   **客户端**: Linux, macOS 或 Windows

### 1. 编译
```bash
git clone https://github.com/zenhouke/IsoGuard.git
cd IsoGuard

# 编译服务端和客户端
make build-server
make build-client
```
编译产物将生成在 `bin/` 目录下。

### 2. 启动服务端 (Linux)
```bash
# 从示例创建配置文件
cp configs/server.yaml.example configs/server.yaml

# 启动服务端 (需要 root 权限操作网络)
sudo ./bin/isoguard-server
```
在日志中找到 **TLS certificate fingerprint**，客户端配置时需要用到。

### 3. 启动客户端
```bash
# 从示例创建配置文件
cp configs/client.conf.example configs/client.conf

# 修改 client.conf 中的 endpoint 和 cert_fingerprint
# 启动客户端
sudo ./bin/isoguard-client --config configs/client.conf
```

### 4. 容器化部署 (Docker Compose)
如果您希望在容器中运行服务端，可以使用 [docker-compose.yml](./docker-compose.yml):
```bash
# 准备配置文件
cp configs/server.yaml.example configs/server.yaml

# 启动容器
sudo docker-compose up -d
```

## ⚠️ 注意事项

- **Root 权限**: 由于 IsoGuard 需要直接操作内核网络栈（命名空间、veth 对、iptables），**服务端和客户端均需要以 root/sudo 权限运行**。
- **内核要求**: 服务端宿主机需要 **Linux 内核 5.6+** 以前以支持原生的 WireGuard 模块和网络命名空间特性。
- **容器安全**: 使用 Docker 部署时，容器必须开启 `privileged: true` 和 `network_mode: host`。
- **配置安全**: 注册过程基于 TLS。在生产环境中，请确保 `api_key` 足够复杂并保护好服务端的私钥。

## 📖 相关文档

-   [架构深度解析](./docs/zh/netns-isolation-architecture.md)
-   [测试指南](./docs/zh/isoguard_test_guide.md)

## 📄 许可证
本项目采用 [Apache License 2.0](LICENSE) 开源。
