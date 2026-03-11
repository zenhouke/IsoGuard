# IsoGuard

[简体中文](./README_zh.md)

> **Zero-Config, High-Performance Cloud VPN Orchestration Tool based on Linux Network Namespaces**

IsoGuard is a lightweight yet powerful VPN orchestration tool designed to help individuals and enterprises quickly build private secure networks in the cloud. By leveraging Linux kernel-level Network Namespace (`netns`) technology, IsoGuard achieves true multi-tenant isolation and supports **one-click configuration distribution and client-to-client (C2C) interconnectivity**, allowing devices distributed globally to communicate as simply as if they were in the same office LAN.

## 🌟 Key Features

### 1. Kernel-Level Multi-Tenant Isolation (`netns`)
- **Strong Traffic Isolation**: Each user or network group runs in an independent `netns`, completely eliminating the risk of traffic leakage.
- **Environment Sandboxing**: WireGuard interfaces run entirely within isolated namespaces.

### 2. Zero-Config Interconnectivity (SD-WAN)
- **Client-to-Client (C2C)**: Simply add two devices to the same "Virtual Network Group" in the cloud, and they can communicate directly without configuring complex routes locally.
- **Cloud Configuration Distribution**: Centrally manage and dynamically generate WireGuard configuration files, which clients can download to start encrypted tunnels with one click.

### 3. Enterprise-Grade Network Orchestration
- **High-Performance Tunneling**: Directly operates kernel-level WireGuard APIs based on Go, achieving extremely low-overhead data forwarding.
- **Minimalist Deployment**: Supports full Docker containerization, quickly bridging IsoGuard to public IP addresses.

## 🎯 Use Case: Build Your Virtual Private Network

1.  **Cloud Deployment**: Deploy IsoGuard on servers with public IPs such as AWS, GCP, or Azure.
2.  **Create Network Group**: Create an enterprise-grade shared network segment (e.g., `10.10.0.0/16`) via the management API.
3.  **Connect Clients**:
    -   **Device A** (Home): Download Config A and connect to IsoGuard.
    -   **Device B** (Office): Download Config B and connect to IsoGuard.
4.  **Seamless Communication**: Device A accesses Device B directly via `ping 10.10.0.3`, just like being in the same office.

## 🏗️ Architecture Overview

```bash
                     ┌─────────────────────────────────────┐
                     │            Host Network Namespace           │
 ┌─────────┐        │  ┌─────────┐    ┌──────────────┐    │
 │ Internet  │ ◄─────── │  │  eth0   │    │ veth-host    │    │
 │         │        │  │ (Public)│    │ 10.200.1.1   │    │
 └─────────┘        │  └─────────┘    └──────┬───────┘    │
                     │                        │            │
                     └────────────────────────┼────────────┘
                                             │ (veth pair)
                     ┌────────────────────────┼────────────┐
                     │       IsoGuard VPN Namespace        │
 ┌─────────┐        │  ┌──────────────┐    ┌─┴────────┐    │
 │VPN Client│ ◄─────── │  │     wg0      │◄───┤ veth-ns   │    │
 │10.0.0.x │        │  │  10.0.0.1     │    │10.200.1.2 │    │
 └─────────┘        │  │ (WireGuard)   │    └───────────┘    │
                     └─────────────────────────────────────┘
```

## 🚀 Quick Start

### Prerequisites
- Linux Kernel 5.6+ (WireGuard support required)
- Docker & Docker Compose (for monitoring suite)
- Go 1.23+

### Run Technical Demo
A complete technical closure example is provided in the `pkg/example` directory:

```bash
# Clone the repository
git clone https://github.com/zenhouke/isoguard.git
cd isoguard

# Run the Namespace VPN example (Requires root privileges for network operations)
sudo go run pkg/example/namespace_vpn_server_with_veth_lib.go
```

## 📖 Key Documentation

- [Deep Dive into Network Namespace Isolation](./docs/zh/netns-isolation-architecture.md)
- [WireGuard Management Library Design](./pkg/wireguard/README.md)
- [Network Orchestration Examples](./pkg/example/README.md)

## 📄 License
This project is open-sourced under the [Apache License 2.0](LICENSE).
