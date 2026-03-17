# WireGuard Multi-Tenant Architecture based on Network Namespace Isolation

## 1. Overview

### 1.1 Design Goals

This architecture uses **Linux Network Namespaces (netns)** as the core isolation mechanism, combined with **WireGuard** to achieve high-performance multi-tenant isolation for VPN services.

#### Core Objectives
- **Kernel-Level Physical Isolation**: Each Network Group runs in an independent network namespace, completely isolating the network stack, routing tables, and firewall rules.
- **High-Performance Data Plane**: Leverages the native WireGuard kernel module to avoid context-switching overhead associated with user-space forwarding.
- **Automated Orchestration**: The server automatically manages namespace creation, veth bridging, port forwarding, and NAT configuration.
- **Restart Self-Healing**: On startup, the server automatically reconstructs the kernel-side network infrastructure based on persisted data, ensuring high availability.

### 1.2 Key Features

| Feature | Description |
|------|------|
| **Namespace Isolation** | Each isolation group has its own `netns`, providing security far superior to simple iptables rules. |
| **Independent Subnet Support** | Different groups can have completely overlapping private subnets (Overlapping IPs) without interference. |
| **Automated Bridging** | Uses `veth` pairs for point-to-point communication between the host and the namespace, with automatic NAT configuration. |
| **Flexible Port Allocation** | Automatically assigns UDP listening ports to ingress external WireGuard traffic. |
| **Idempotent Registration** | Node reconnection or duplicate registration yields consistent configuration, ensuring state synchronization. |

---

## 2. Global Architecture

### 2.1 Topology Diagram

```text
                     ┌───────────────────────────────────┐
                     │           Host (Host OS)          │
                     │                                   │
  ┌─────────┐        │  ┌─────────┐   ┌──────────────┐   │
  │ Internet│ <──────┼──┤  eth0   │◄──┤ isoh-default │   │
  │ (Data)  │        │  │(Host IP)│   │ 10.200.1.1/24│   │
  └─────────┘        │  └─────────┘   └──────┬───────┘   │
      ▲              │                       │           │
      │              └───────────────────────┼───────────┘
      │                                      │ (veth pair)
      │              ┌───────────────────────┼───────────┘
      │              │    Group Network Namespace (netns)   │
      │              │   (isoguard-default)              │
      └──────────────┼──┐ ┌──────────────┐  ┌─┴────────┐   │
                     │  │ │ wg-default   │◄─┤ ison-default│   │
  ┌─────────┐        │  │ │ 10.10.1.1/24 │  │10.200.1.2/24│   │
  │VPN Client│ <──────┼──┘ └──────┬───────┘  └──────────┘   │
  │(Node)   │        │            │                         │
  └─────────┘        │      ┌─────┴──────┐                  │
                     │      │ Node Peer  │                  │
                     │      │ 10.10.1.x  │                  │
                     │      └────────────┘                  │
                     └──────────────────────────────────────┘
```

### 2.2 Component Layers

1.  **Orchestrator (Application Layer)**: The core controller responsible for handling TLS registration requests, managing resource state, and calling low-level orchestration interfaces.
2.  **Resource Registry (Resource Layer)**: Tracks slots, ports, interface names, and IPAM leases assigned to each group.
3.  **Encapsulation Layer (Driver Layer)**:
    *   **NetnsManager**: Operates `ip netns` commands.
    *   **WireGuardManager**: Manages `wgctrl` library and `ip link` configuration interfaces.
    *   **VethManager**: Manages creation and cross-namespace migration of `veth` pairs.
    *   **ForwardManager**: Responsible for injecting host iptables rules (DNAT, NAT Masquerade).

---

## 3. Core Design Deep Dive

### 3.1 Infrastructure Orchestration (ensureGroupInfra)

When the first node registers to a group, the Orchestrator performs these idempotent operations:
1.  **Create Namespace**: Uses `nsMgr.CreateNamespace` to create an isolated network sandbox.
2.  **Allocate Slot**: Assigns a unique slot (1-253) to each group, which determines its bridging subnet and port on the host.
3.  **Construct veth Bridge**:
    *   Creates `isoh-(id)` and `ison-(id)` pair.
    *   Moves `ison` into the `netns`.
    *   Configures IPs (10.200.slot.1 and 10.200.slot.2).
4.  **Configure WireGuard**: Creates the `wg-` interface inside the `netns` and sets the listening port.
5.  **Traffic Steer & Forward**:
    *   **DNAT**: On the host, injects iptables rules to forward UDP traffic from the listening port to the `ison` interface IP.
    *   **NAT**: Enables Masquerade for the group subnet on the host, allowing nodes to access the internet via the namespace.

### 3.2 Node Registration

1.  **TLS Fingerprint Verification**: Client ensures server identity via certificate fingerprint.
2.  **IPAM Allocation**: Allocates a unique private IP for the node's public key based on the group subnet.
3.  **Peer Registration**: Adds the node's public key and AllowedIPs to the corresponding WireGuard interface.
4.  **Config Delivery**: Returns a complete JSON response containing ServerPublicKey, Endpoint, VirtualIP, and DNS info.

---

## 4. Fault Handling & Recovery

A core design principle of IsoGuard is **"State in Storage, Infrastructure in Kernel"**.

-   **Process Crash**: Since the network structure is built in the kernel, a process crash does not interrupt communication for already connected nodes.
-   **System Reboot Recovery**:
    -   On server startup, it scans `data.json`.
    -   Calls `ensureKernelSide` to detect if the corresponding `netns` and `veth` exist in the kernel.
    -   If infrastructure is missing (e.g., host reboot), it automatically replenishes all missing interfaces and routing rules, achieving zero-touch service recovery.

---

## 5. Performance & Limitations

-   **Resource Consumption**: Each namespace occupies approximately 1-2MB of kernel memory. A high-spec server can easily support thousands of isolated groups.
-   **Port Quota**: Limited by the host's UDP port range, it is generally recommended to host under 10,000 isolated groups per server.
