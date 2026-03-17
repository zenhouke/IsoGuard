# IsoGuard

[简体中文](./README_zh.md)

> **Lightweight, High-Performance VPN Orchestration Tool based on Linux Network Namespaces**

IsoGuard is a powerful VPN orchestration tool designed to help you build secure, isolated private networks in the cloud. By leveraging Linux kernel-level **Network Namespace (`netns`)** technology and **WireGuard**, IsoGuard provides true multi-tenant isolation and zero-config interconnectivity.

## 🌟 Key Features

-   **Kernel-Level Multi-Tenant Isolation**: Each network group runs in an independent `netns`, ensuring strong traffic isolation and environment sandboxing.
-   **Zero-Config Interconnectivity**: Clients automatically receive their configuration (IP, DNS, routes) from the server upon registration.
-   **High Performance**: Uses kernel-level WireGuard for extremely low-overhead encrypted data forwarding.
-   **Built-in DNS Proxy**: Supports split-DNS for seamless internal service discovery within the VPN.
-   **Security First**: Uses TLS with certificate fingerprint verification for client-server registration and WireGuard for data plane encryption.

## 🏗️ Architecture Overview

IsoGuard manages the lifecycle of network namespaces and WireGuard interfaces on the server.

```text
                     ┌───────────────────────────────────┐
                     │       Host Network Namespace      │
                     │                                   │
  ┌─────────┐        │  ┌─────────┐   ┌──────────────┐   │
  │ Internet│ ◄───────┼─ │  eth0   │   │  veth-host   │   │
  │ (Data)  │        │  │ (Public)│   │  10.200.1.1  │   │
  └─────────┘        │  └─────────┘   └──────┬───────┘   │
                     │                       │           │
                     └───────────────────────┼───────────┘
                                             │ (veth pair)
                     ┌───────────────────────┼───────────┐
                     │      Group Network Namespace      │
  ┌─────────┐        │  ┌──────────────┐  ┌─┴────────┐   │
  │VPN Client│ ◄─────┼──┤     wg0      │◄─┤  veth-ns   │   │
  │10.10.1.x│        │  │  10.10.1.1   │  │10.200.1.2 │   │
  └─────────┘        │  │ (WireGuard)  │  └───────────┘   │
                     └───────────────────────────────────┘
```

1.  **Registration**: Client connects to the Server via TLS (Port 8443) to register.
2.  **Orchestration**: Server creates a dedicated `netns` for the group, sets up a `veth` pair for bridge connectivity, enables NAT, and configures the WireGuard interface.
3.  **Connection**: Client receives the WireGuard configuration and establishes a tunnel to the server.

## 🚀 Quick Start

### Prerequisites
-   **Server**: Linux Kernel 5.6+ with WireGuard module, Go 1.23+
-   **Client**: Linux, macOS, or Windows

### 1. Build
```bash
git clone https://github.com/zenhouke/IsoGuard.git
cd IsoGuard

# Build server and client
make build-server
make build-client
```
Binaries will be generated in the `bin/` directory.

### 2. Run Server (Linux)
```bash
# Create config from example
cp configs/server.yaml.example configs/server.yaml

# Run the server (requires root for network operations)
sudo ./bin/isoguard-server
```
Check the logs for the **TLS certificate fingerprint**. You'll need it for the client.

### 3. Run Client
```bash
# Create config from example
cp configs/client.conf.example configs/client.conf

# Update endpoint and cert_fingerprint in client.conf
# Run the client
sudo ./bin/isoguard-client --config configs/client.conf
```

### 4. Containerized Deployment (Docker Compose)
To run the server in a container, use [docker-compose.yml](./docker-compose.yml):
```bash
# Prepare config file
cp configs/server.yaml.example configs/server.yaml

# Start the container
sudo docker-compose up -d
```

## ⚠️ Important Considerations

- **Root Privileges**: Since IsoGuard manipulates the kernel network stack (namespaces, veth, iptables), both the server and the client must be run with **root/sudo** privileges.
- **Kernel Version**: The server requires **Linux Kernel 5.6+** for native WireGuard and network namespace support.
- **Container Security**: When deploying with Docker, the container requires `privileged: true` and `network_mode: host`.
- **Configuration Security**: The registration process uses TLS. In production, ensure your `api_key` is strong and keep your server's private key secure.

## 📖 Documentation

-   [Architecture Deep Dive (ZH)](./docs/zh/netns-isolation-architecture.md)
-   [Testing Guide (ZH)](./docs/zh/isoguard_test_guide.md)

## 📄 License
This project is licensed under the [Apache License 2.0](LICENSE).
