# 基于网络命名空间隔离的 WireGuard 多租户架构设计

## 1. 架构概述

### 1.1 设计目标

本架构采用 **Linux 网络命名空间（Network Namespace）** 作为核心隔离机制，实现 WireGuard VPN 服务的多租户隔离和出口IP管理。

#### 核心目标
- **物理级隔离**：每个个人用户运行在独立的网络命名空间中，完全隔离网络栈
- **企业互通**：企业用户共享命名空间，实现自然互通
- **独立出口**：每个个人用户分配独立的公网出口IP
- **K8s友好**：支持在Kubernetes集群中部署，使用hostNetwork模式
- **灵活扩展**：支持大规模用户和企业，可横向扩展到多节点

### 1.2 核心特性

| 特性 | 说明 |
|------|------|
| **内核级隔离** | 利用 Linux netns 提供的完整网络栈隔离 |
| **独立WG接口** | 每个用户/企业拥有独立的 WireGuard 接口 |
| **独立端口** | 每个用户/企业分配唯一的 UDP 端口 |
| **独立出口IP** | 个人用户每人一个公网IP，企业用户共享企业IP |
| **零信任隔离** | 无需依赖 iptables 规则防止用户间访问 |
| **故障隔离** | 单个用户的网络问题不影响其他用户 |

### 1.3 架构优势

相比传统的单 WireGuard 接口 + iptables 隔离方案：

✅ **更强的安全性**：物理隔离，无法通过网络栈层面互相访问  
✅ **更好的故障隔离**：单个用户故障不会影响全局  
✅ **更灵活的配置**：每个命名空间可独立配置防火墙、路由、QoS  
✅ **更易于调试**：可独立进入每个命名空间查看网络状态  
✅ **更清晰的流量统计**：每个命名空间的流量独立统计  

## 2. 整体架构

### 2.1 架构拓扑图

```
┌──────────────────────────────────────────────────────────────────────┐
│                    K8s Node / 物理服务器                              │
│                   (WireGuard Gateway Pod with hostNetwork)           │
│                                                                       │
│  ┌────────────────────────────────────────────────────────────────┐  │
│  │              主机网络命名空间 (default)                         │  │
│  │                                                                 │  │
│  │  eth0: 10.200.1.100/24 (主IP)                                  │  │
│  │        203.0.113.10/32 (用户A出口IP) ← 动态添加                │  │
│  │        203.0.113.11/32 (用户B出口IP) ← 动态添加                │  │
│  │        198.51.100.20/32 (企业A出口IP) ← 动态添加               │  │
│  │                                                                 │  │
│  │  ┌─────────────────────────────────────────────────────────┐   │  │
│  │  │  端口路由层 (iptables DNAT + SNAT)                      │   │  │
│  │  │                                                          │   │  │
│  │  │  外部端口 → 命名空间映射:                               │   │  │
│  │  │  :51821 → 172.16.1.2:51821 (netns-user-1)              │   │  │
│  │  │  :51822 → 172.16.2.2:51822 (netns-user-2)              │   │  │
│  │  │  :60001 → 172.16.100.2:60001 (netns-enterprise-1)      │   │  │
│  │  │                                                          │   │  │
│  │  │  命名空间 → 出口IP映射:                                 │   │  │
│  │  │  172.16.1.0/30 → SNAT to 203.0.113.10                  │   │  │
│  │  │  172.16.2.0/30 → SNAT to 203.0.113.11                  │   │  │
│  │  │  172.16.100.0/30 → SNAT to 198.51.100.20               │   │  │
│  │  └─────────────────────────────────────────────────────────┘   │  │
│  │                                                                 │  │
│  │  ┌──────────┐    ┌──────────┐    ┌────────────────┐           │  │
│  │  │veth-u1-h │    │veth-u2-h │    │veth-ea-h       │           │  │
│  │  │172.16.1.1│    │172.16.2.1│    │172.16.100.1    │           │  │
│  │  └────┬─────┘    └────┬─────┘    └────┬───────────┘           │  │
│  └───────┼──────────────┼──────────────┼───────────────────────────┘  │
│          │              │              │                              │
│          │ veth pair    │ veth pair    │ veth pair                   │
│          │              │              │                              │
├──────────┼──────────────┼──────────────┼──────────────────────────────┤
│          │              │              │                              │
│  ┌───────▼────────┐ ┌──▼──────────┐ ┌─▼─────────────────────────┐   │
│  │ netns-user-1   │ │netns-user-2 │ │netns-enterprise-1         │   │
│  │ (个人用户A)     │ │(个人用户B)   │ │(企业A - 所有员工)         │   │
│  │                │ │             │ │                           │   │
│  │ veth-u1-ns     │ │veth-u2-ns   │ │veth-ea-ns                 │   │
│  │ 172.16.1.2/30  │ │172.16.2.2/30│ │172.16.100.2/30            │   │
│  │ gw:172.16.1.1  │ │gw:172.16.2.1│ │gw:172.16.100.1            │   │
│  │                │ │             │ │                           │   │
│  │ wg-user-1      │ │wg-user-2    │ │wg-ent-1                   │   │
│  │ 10.1.0.1/24    │ │10.2.0.1/24  │ │10.10.0.1/16               │   │
│  │ Port: 51821    │ │Port: 51822  │ │Port: 60001                │   │
│  │                │ │             │ │                           │   │
│  │ ┌────────────┐ │ │┌──────────┐ │ │┌─────────────────────────┐│   │
│  │ │Peer: 用户A  │ │ ││Peer:用户B│ │ ││Peer1: 企业A-员工1       ││   │
│  │ │10.1.0.2/32 │ │ ││10.2.0.2/32│ │ ││  AllowedIPs: 10.10.0.2/32││   │
│  │ │            │ │ ││          │ │ ││Peer2: 企业A-员工2       ││   │
│  │ │独立出口:    │ │ ││独立出口: │ │ ││  AllowedIPs: 10.10.0.3/32││   │
│  │ │203.0.113.10│ │ ││203.0.113 │ │ ││Peer3: 企业A-员工3       ││   │
│  │ │            │ │ ││.11       │ │ ││  AllowedIPs: 10.10.0.4/32││   │
│  │ └────────────┘ │ │└──────────┘ │ ││                         ││   │
│  │                │ │             │ ││企业共享出口:              ││   │
│  │                │ │             │ ││198.51.100.20             ││   │
│  │                │ │             │ │└─────────────────────────┘│   │
│  └────────────────┘ └─────────────┘ └───────────────────────────┘   │
│                                                                       │
└───────────────────────────────┬───────────────────────────────────────┘
                                │
                    ┌───────────▼───────────┐
                    │     互联网/客户端      │
                    │                       │
                    │ 用户A连接: server:51821│
                    │ 用户B连接: server:51822│
                    │ 企业A连接: server:60001│
                    └───────────────────────┘
```

### 2.2 架构分层

```
┌─────────────────────────────────────────────────────────────┐
│              应用层 (Go Application)                         │
│  • 用户管理 API                                              │
│  • 命名空间生命周期管理                                      │
│  • WireGuard 配置管理                                        │
│  • 出口IP池管理                                              │
└─────────────────────┬───────────────────────────────────────┘
                      ↓
┌─────────────────────────────────────────────────────────────┐
│            网络编排层 (Network Orchestration)                │
│  • 命名空间创建/删除                                         │
│  • veth对管理                                                │
│  • WireGuard接口配置                                         │
│  • 路由规则配置                                              │
└─────────────────────┬───────────────────────────────────────┘
                      ↓
┌─────────────────────────────────────────────────────────────┐
│            iptables/路由层 (Traffic Control)                 │
│  • DNAT: 外部端口 → 命名空间                                 │
│  • SNAT: 命名空间流量 → 出口IP                              │
│  • FORWARD规则: veth流量转发                                │
└─────────────────────┬───────────────────────────────────────┘
                      ↓
┌─────────────────────────────────────────────────────────────┐
│             Linux内核 (Kernel Network Stack)                 │
│  • Network Namespace 隔离                                    │
│  • WireGuard 内核模块                                        │
│  • Netfilter/iptables                                        │
│  • 路由子系统                                                │
└─────────────────────────────────────────────────────────────┘
```

## 3. 核心设计

### 3.1 用户隔离机制

#### 3.1.1 个人用户隔离

**隔离方式：独立网络命名空间**

每个个人用户创建时：
1. 创建独立的网络命名空间（如 `netns-user-1`）
2. 在命名空间内创建独立的 WireGuard 接口
3. 分配独立的 UDP 监听端口
4. 通过 veth 对连接到主机命名空间
5. 配置独立的 SNAT 规则映射到独立出口IP

**物理隔离保证**：
- 用户A的命名空间完全无法访问用户B的网络栈
- 即使没有防火墙规则，用户间也无法互相通信
- 每个用户的路由表、iptables、网络接口完全独立

#### 3.1.2 企业用户隔离与互通

**隔离方式：企业级共享命名空间**

每个企业创建时：
1. 创建企业级网络命名空间（如 `netns-enterprise-1`）
2. 在命名空间内创建一个 WireGuard 接口
3. 企业的所有员工作为 Peer 连接到同一个 WG 接口
4. 企业内员工自然互通（同一网络栈）
5. 企业间完全隔离（不同命名空间）

**互通机制**：
```
企业A的员工1 (10.10.0.2) ping 企业A的员工2 (10.10.0.3)

流程：
1. 员工1发送ping → wg-ent-1接口解密
2. 目标10.10.0.3在同一命名空间的路由表中
3. 直接通过wg-ent-1转发给员工2
4. 无需跨命名空间，内核直接转发

优势：零配置互通，无需额外路由或防火墙规则
```

### 3.2 端口分配策略

#### 3.2.1 端口池设计

```
端口范围分配：
├─ 51821 - 59999: 个人用户池 (8,179个端口)
│  └─ 支持约8,000个并发个人用户
│
└─ 60001 - 65000: 企业用户池 (5,000个端口)
   └─ 支持5,000个企业组织
```

#### 3.2.2 端口分配算法

```
个人用户端口分配：
1. 从数据库查询可用端口
2. 优先分配最小的可用端口号
3. 标记端口为已使用
4. 绑定到用户记录

企业用户端口分配：
1. 检查企业是否已有命名空间
2. 如果已存在，复用现有端口和命名空间
3. 如果不存在，分配新端口并创建命名空间
```

#### 3.2.3 端口回收机制

```
用户删除/下线时：
1. 从 WireGuard 移除 Peer
2. 如果是个人用户：
   - 删除命名空间
   - 释放端口回端口池
3. 如果是企业用户：
   - 仅移除该 Peer
   - 如果企业无任何活跃用户，删除命名空间并释放端口
```

### 3.3 网络连接路径

#### 3.3.1 Veth对架构

每个用户/企业的命名空间通过 veth 对连接到主机：

```
主机命名空间          用户命名空间
┌──────────┐         ┌──────────┐
│veth-u1-h │◄────────►│veth-u1-ns│
│172.16.1.1│  veth   │172.16.1.2│
└──────────┘  pair   └──────────┘
```

**IP地址分配规则**：
- 使用 /30 网段（4个IP，2个可用）
- 主机侧：网段的第一个可用IP（如 172.16.1.1）
- 命名空间侧：网段的第二个可用IP（如 172.16.1.2）
- 范围：172.16.0.0/16 （支持16,384个 /30 网段）

#### 3.3.2 路由配置

**主机命名空间路由**：
```bash
# 到各个用户命名空间的路由（自动通过veth接口）
172.16.1.0/30 dev veth-u1-h proto kernel scope link
172.16.2.0/30 dev veth-u2-h proto kernel scope link
172.16.100.0/30 dev veth-ea-h proto kernel scope link

# 默认路由
default via 10.200.1.1 dev eth0
```

**用户命名空间路由**：
```bash
# netns-user-1 内部
default via 172.16.1.1 dev veth-u1-ns  # 所有流量走主机
10.1.0.0/24 dev wg-user-1 scope link   # WireGuard网段本地路由
```

#### 3.3.3 NAT配置

**DNAT（入站流量）**：
```bash
# 主机命名空间 - 将外部端口映射到命名空间内部
iptables -t nat -A PREROUTING -p udp --dport 51821 \
  -j DNAT --to-destination 172.16.1.2:51821

iptables -t nat -A PREROUTING -p udp --dport 51822 \
  -j DNAT --to-destination 172.16.2.2:51822

iptables -t nat -A PREROUTING -p udp --dport 60001 \
  -j DNAT --to-destination 172.16.100.2:60001
```

**SNAT（出站流量）**：
```bash
# 主机命名空间 - 将命名空间流量映射到出口IP
iptables -t nat -A POSTROUTING -s 172.16.1.0/30 -o eth0 \
  -j SNAT --to-source 203.0.113.10

iptables -t nat -A POSTROUTING -s 172.16.2.0/30 -o eth0 \
  -j SNAT --to-source 203.0.113.11

iptables -t nat -A POSTROUTING -s 172.16.100.0/30 -o eth0 \
  -j SNAT --to-source 198.51.100.20
```

**FORWARD规则**：
```bash
# 允许veth流量转发
iptables -A FORWARD -i veth+ -o eth0 -j ACCEPT
iptables -A FORWARD -i eth0 -o veth+ -m state --state RELATED,ESTABLISHED -j ACCEPT
```

## 4. 数据流向分析

### 4.1 个人用户访问互联网

**场景：用户A (10.1.0.2) 访问 google.com**

```
┌─────────────────────────────────────────────────────────────────┐
│ Step 1: 客户端发起请求                                           │
│ 用户A家里的电脑 (192.168.1.100)                                  │
│ curl google.com → DNS: 8.8.8.8                                  │
└────────────────┬────────────────────────────────────────────────┘
                 │ WireGuard加密隧道
                 │ 目标: server:51821
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 2: 到达主机eth0                                             │
│ 主机 eth0 收到 UDP 包: dst=主机IP:51821                          │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 3: iptables DNAT                                           │
│ iptables PREROUTING链:                                          │
│ -p udp --dport 51821 -j DNAT --to-destination 172.16.1.2:51821│
│                                                                  │
│ 转换后: dst=172.16.1.2:51821                                    │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 4: 通过veth对进入命名空间                                   │
│ veth-u1-h → veth-u1-ns                                          │
│ 到达 netns-user-1 的 veth-u1-ns 接口                            │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 5: netns内部路由                                            │
│ 目标: 172.16.1.2:51821 (本机)                                   │
│ 交给 wg-user-1 接口处理 (监听0.0.0.0:51821)                     │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 6: WireGuard解密                                            │
│ wg-user-1 解密数据包                                             │
│ 解密后: src=10.1.0.2, dst=8.8.8.8                               │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 7: netns内路由查询                                          │
│ 查询路由表: dst=8.8.8.8                                          │
│ 匹配: default via 172.16.1.1 dev veth-u1-ns                     │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 8: 通过veth返回主机                                         │
│ veth-u1-ns → veth-u1-h                                          │
│ src=10.1.0.2, dst=8.8.8.8 到达主机命名空间                      │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 9: iptables FORWARD检查                                     │
│ -i veth-u1-h -o eth0 -j ACCEPT ✓                               │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 10: iptables SNAT                                          │
│ POSTROUTING链:                                                   │
│ -s 172.16.1.0/30 -o eth0 -j SNAT --to-source 203.0.113.10     │
│                                                                  │
│ 转换: src=10.1.0.2 → 203.0.113.10                               │
│ (注意：之前是172.16.1.2通过veth出来，这里统一SNAT)              │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 11: 从eth0发出                                              │
│ src=203.0.113.10, dst=8.8.8.8                                   │
│ 到达互联网                                                       │
└─────────────────────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ Step 12: Google收到请求                                          │
│ 看到源IP: 203.0.113.10 (用户A的独立出口IP)                      │
└─────────────────────────────────────────────────────────────────┘
```

**返回路径（响应）**：
```
Google响应 → eth0 (dst=203.0.113.10) 
→ iptables SNAT反向转换 (conntrack) 
→ dst=172.16.1.2 
→ 路由到veth-u1-h 
→ veth-u1-ns 
→ netns内路由到10.1.0.2 
→ wg-user-1加密 
→ 原路返回客户端
```

### 4.2 企业用户互通场景

**场景：企业A的员工1 (10.10.0.2) 访问 企业A的员工2 (10.10.0.3)**

```
┌─────────────────────────────────────────────────────────────────┐
│ 员工1客户端发起 ping 10.10.0.3                                   │
└────────────────┬────────────────────────────────────────────────┘
                 │ WireGuard隧道加密
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ 到达主机 → DNAT → netns-enterprise-1                             │
│ wg-ent-1 解密: src=10.10.0.2, dst=10.10.0.3                     │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ netns-enterprise-1 内部路由查询                                  │
│ dst=10.10.0.3 匹配: 10.10.0.0/16 dev wg-ent-1                   │
│                                                                  │
│ 关键：同一命名空间内，内核直接转发                               │
│ 无需离开命名空间                                                 │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ wg-ent-1 查找 Peer: AllowedIPs=10.10.0.3/32                     │
│ 找到员工2的 Peer，加密后发送                                     │
└────────────────┬────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────────┐
│ 员工2收到 ping 请求并响应                                        │
└─────────────────────────────────────────────────────────────────┘

优势：企业内流量不离开命名空间，无需通过主机路由，性能最优
```

## 5. 数据库设计

### 5.1 命名空间管理表

```sql
CREATE TABLE network_namespaces (
    id SERIAL PRIMARY KEY,
    namespace_id VARCHAR(100) UNIQUE NOT NULL,  -- 如 "netns-user-1"
    namespace_type VARCHAR(20) NOT NULL,         -- "individual" | "enterprise"
    
    -- WireGuard配置
    wg_interface_name VARCHAR(50) NOT NULL,      -- 如 "wg-user-1"
    wg_listen_port INT NOT NULL,                 -- 如 51821
    wg_private_key TEXT NOT NULL,
    wg_public_key TEXT NOT NULL,
    
    -- 网络配置
    veth_host_name VARCHAR(50) NOT NULL,         -- 如 "veth-u1-h"
    veth_ns_name VARCHAR(50) NOT NULL,           -- 如 "veth-u1-ns"
    veth_host_ip VARCHAR(50) NOT NULL,           -- 如 "172.16.1.1/30"
    veth_ns_ip VARCHAR(50) NOT NULL,             -- 如 "172.16.1.2/30"
    wg_network_cidr VARCHAR(50) NOT NULL,        -- 如 "10.1.0.0/24"
    
    -- 出口配置
    egress_ip_id INT,                            -- 关联 egress_ip_pool 表
    
    -- 关联信息
    user_id INT,                                 -- 如果是个人用户
    enterprise_id INT,                           -- 如果是企业用户
    
    -- 状态
    status VARCHAR(20) DEFAULT 'active',         -- active | inactive | error
    peer_count INT DEFAULT 0,                    -- 当前Peer数量
    
    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_activity TIMESTAMP,
    
    -- 索引
    CONSTRAINT unique_port UNIQUE(wg_listen_port)
);

CREATE INDEX idx_namespace_type ON network_namespaces(namespace_type);
CREATE INDEX idx_namespace_status ON network_namespaces(status);
CREATE INDEX idx_namespace_user ON network_namespaces(user_id);
CREATE INDEX idx_namespace_enterprise ON network_namespaces(enterprise_id);
```

### 5.2 端口池管理表

```sql
CREATE TABLE port_pool (
    id SERIAL PRIMARY KEY,
    port_number INT UNIQUE NOT NULL,
    port_type VARCHAR(20) NOT NULL,              -- "individual" | "enterprise"
    status VARCHAR(20) DEFAULT 'available',      -- available | assigned | reserved
    assigned_to_namespace_id VARCHAR(100),       -- 关联到命名空间
    assigned_at TIMESTAMP,
    released_at TIMESTAMP,
    
    CONSTRAINT valid_port CHECK (port_number BETWEEN 51821 AND 65000)
);

-- 初始化端口池
INSERT INTO port_pool (port_number, port_type)
SELECT generate_series(51821, 59999), 'individual'
UNION ALL
SELECT generate_series(60001, 65000), 'enterprise';

CREATE INDEX idx_port_status ON port_pool(status, port_type);
```

### 5.3 用户表（扩展）

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    user_type VARCHAR(20) NOT NULL,              -- "individual" | "enterprise"
    enterprise_id INT,
    
    -- WireGuard客户端配置
    client_public_key TEXT NOT NULL UNIQUE,
    client_private_key TEXT,                     -- 可选，仅用户自己持有
    
    -- 分配的网络资源
    vpn_ip VARCHAR(50),                          -- VPN隧道IP: 10.1.0.2
    namespace_id VARCHAR(100),                   -- 关联的命名空间
    
    -- 出口配置
    egress_ip_id INT,                            -- 个人用户的出口IP
    egress_region VARCHAR(20),                   -- 偏好区域: HK/TY/SG
    
    -- 状态
    status VARCHAR(20) DEFAULT 'active',
    connection_status VARCHAR(20),               -- online | offline
    last_handshake TIMESTAMP,
    
    -- 流量统计
    total_rx_bytes BIGINT DEFAULT 0,
    total_tx_bytes BIGINT DEFAULT 0,
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (enterprise_id) REFERENCES enterprises(id),
    FOREIGN KEY (namespace_id) REFERENCES network_namespaces(namespace_id)
);

CREATE INDEX idx_user_type ON users(user_type);
CREATE INDEX idx_user_enterprise ON users(enterprise_id);
CREATE INDEX idx_user_namespace ON users(namespace_id);
```

### 5.4 企业表

```sql
CREATE TABLE enterprises (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    network_cidr VARCHAR(50) NOT NULL,           -- 如 "10.10.0.0/16"
    
    -- 命名空间
    namespace_id VARCHAR(100) UNIQUE,            -- 企业共享的命名空间
    
    -- 出口配置
    egress_ip_ids INT[],                         -- 企业出口IP列表
    
    -- 状态
    status VARCHAR(20) DEFAULT 'active',
    active_user_count INT DEFAULT 0,
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### 5.5 出口IP池表

```sql
CREATE TABLE egress_ip_pool (
    id SERIAL PRIMARY KEY,
    ip_address VARCHAR(50) UNIQUE NOT NULL,
    region VARCHAR(20),                          -- HK/TY/SG
    ip_type VARCHAR(20) NOT NULL,                -- "individual" | "enterprise"
    status VARCHAR(20) DEFAULT 'available',      -- available | assigned | reserved
    
    -- 分配信息
    assigned_to_user_id INT,                     -- 个人用户
    assigned_to_enterprise_id INT,               -- 企业
    assigned_at TIMESTAMP,
    
    -- 云厂商信息
    provider VARCHAR(50),                        -- aws | gcp | aliyun
    provider_resource_id VARCHAR(100),           -- EIP分配ID
    
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_egress_ip_status ON egress_ip_pool(status, region);
CREATE INDEX idx_egress_ip_type ON egress_ip_pool(ip_type);
```

## 6. 关键流程设计

### 6.1 个人用户创建流程

```
用户注册 → 分配资源 → 创建命名空间 → 配置网络 → 生成配置文件

详细步骤：

1. 用户认证和验证
   ├─ 验证用户信息
   ├─ 生成客户端密钥对
   └─ 确定出口区域偏好

2. 资源分配
   ├─ 从端口池分配端口 (51821-59999)
   ├─ 分配VPN内网IP (10.X.0.2)
   ├─ 分配veth网段 (172.16.X.0/30)
   └─ 从IP池分配出口IP

3. 创建网络命名空间
   ├─ ip netns add netns-user-{id}
   └─ 记录到数据库

4. 创建veth对
   ├─ ip link add veth-u{id}-h type veth peer name veth-u{id}-ns
   ├─ ip link set veth-u{id}-ns netns netns-user-{id}
   ├─ 配置IP地址（主机侧和netns侧）
   └─ 启动接口

5. 在命名空间内配置WireGuard
   ├─ ip netns exec netns-user-{id} ip link add wg-user-{id} type wireguard
   ├─ ip netns exec netns-user-{id} ip addr add 10.X.0.1/24 dev wg-user-{id}
   ├─ ip netns exec netns-user-{id} wg set wg-user-{id} \
   │    private-key /path/to/key listen-port {port}
   └─ ip netns exec netns-user-{id} ip link set wg-user-{id} up

6. 配置路由
   ├─ netns内: ip netns exec netns-user-{id} \
   │    ip route add default via 172.16.X.1 dev veth-u{id}-ns
   └─ 主机自动学习到veth路由

7. 配置iptables规则
   ├─ DNAT: iptables -t nat -A PREROUTING -p udp --dport {port} \
   │    -j DNAT --to-destination 172.16.X.2:{port}
   ├─ SNAT: iptables -t nat -A POSTROUTING -s 172.16.X.0/30 -o eth0 \
   │    -j SNAT --to-source {egress_ip}
   └─ FORWARD: 已有通用规则

8. 添加用户Peer
   ├─ ip netns exec netns-user-{id} wg set wg-user-{id} \
   │    peer {client_public_key} allowed-ips 10.X.0.2/32
   └─ 记录到数据库

9. 将出口IP添加到eth0
   ├─ ip addr add {egress_ip}/32 dev eth0
   └─ 验证IP已添加

10. 生成客户端配置文件
    └─ 返回 .conf 文件给用户
```

### 6.2 企业用户创建流程

```
企业注册 → 创建/复用命名空间 → 添加员工Peer

详细步骤：

1. 检查企业是否存在
   ├─ 查询数据库: SELECT * FROM enterprises WHERE id = {enterprise_id}
   └─ 如果不存在，执行企业初始化

2. 企业初始化（仅首次）
   ├─ 从端口池分配企业端口 (60001-65000)
   ├─ 分配企业网段 (10.10-99.0.0/16)
   ├─ 分配veth网段 (172.16.100+X.0/30)
   ├─ 分配企业出口IP
   ├─ 创建企业命名空间: ip netns add netns-enterprise-{id}
   ├─ 创建veth对和WireGuard接口（同个人用户流程）
   ├─ 配置路由和iptables
   └─ 记录到数据库

3. 添加员工Peer
   ├─ 从企业网段分配IP (10.10.0.X)
   ├─ ip netns exec netns-enterprise-{id} wg set wg-ent-{id} \
   │    peer {employee_public_key} allowed-ips 10.10.0.X/32
   ├─ 更新企业peer_count
   └─ 记录到users表

4. 生成员工配置文件
   ├─ AllowedIPs包含企业网段和0.0.0.0/0
   └─ 返回配置文件
```

### 6.3 用户删除和资源回收流程

```
用户删除请求 → 清理网络资源 → 回收IP和端口 → 清理命名空间

个人用户删除：

1. 从WireGuard移除Peer
   └─ ip netns exec netns-user-{id} wg set wg-user-{id} \
        peer {public_key} remove

2. 清理iptables规则
   ├─ iptables -t nat -D PREROUTING ... (DNAT规则)
   └─ iptables -t nat -D POSTROUTING ... (SNAT规则)

3. 释放出口IP
   ├─ ip addr del {egress_ip}/32 dev eth0
   └─ UPDATE egress_ip_pool SET status='available' WHERE id={id}

4. 删除网络命名空间
   ├─ ip netns delete netns-user-{id}
   └─ veth对自动删除

5. 回收端口
   └─ UPDATE port_pool SET status='available' WHERE port_number={port}

6. 清理数据库记录
   ├─ DELETE FROM users WHERE id={id}
   └─ DELETE FROM network_namespaces WHERE namespace_id=...

企业用户删除：

1. 从企业WireGuard移除该员工Peer
   └─ ip netns exec netns-enterprise-{id} wg set wg-ent-{id} \
        peer {public_key} remove

2. 检查企业是否还有其他活跃用户
   ├─ 如果有：仅删除用户记录，保留命名空间
   └─ 如果没有：执行企业命名空间清理

3. 企业命名空间清理（无活跃用户时）
   ├─ 清理iptables规则
   ├─ 释放企业出口IP
   ├─ 删除命名空间
   ├─ 回收端口
   └─ 更新企业状态或删除企业记录
```

## 7. 技术选型与部署

### 7.1 Kubernetes部署模式

```yaml
部署策略：DaemonSet + hostNetwork

apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: wireguard-gateway
  namespace: vpn-system
spec:
  selector:
    matchLabels:
      app: wireguard-gateway
  template:
    metadata:
      labels:
        app: wireguard-gateway
    spec:
      hostNetwork: true              # 关键：使用宿主机网络
      hostPID: true
      nodeSelector:
        node-role: wireguard-gateway # 只部署在特定节点
      containers:
      - name: wireguard
        image: wg-manager:latest
        securityContext:
          privileged: true           # 需要特权模式操作netns
          capabilities:
            add:
            - NET_ADMIN
            - SYS_MODULE
        env:
        - name: NODE_NAME
          valueFrom:
            fieldRef:
              fieldPath: spec.nodeName
        - name: DB_HOST
          value: "postgres.default.svc"
        volumeMounts:
        - name: netns
          mountPath: /var/run/netns
        - name: lib-modules
          mountPath: /lib/modules
          readOnly: true
      volumes:
      - name: netns
        hostPath:
          path: /var/run/netns
      - name: lib-modules
        hostPath:
          path: /lib/modules
```

### 7.2 节点要求

```
节点配置要求：

1. 系统要求
   ├─ Linux Kernel >= 5.6 (WireGuard内核原生支持)
   ├─ 支持Network Namespace
   └─ 加载wireguard内核模块

2. 网络要求
   ├─ 至少一个公网IP接口
   ├─ 支持添加多个辅助IP (/32)
   └─ 足够的带宽（根据用户数）

3. 资源预估
   ├─ CPU: 每1000用户约 2-4 核
   ├─ 内存: 每1000用户约 4-8 GB
   └─ 网络命名空间开销: 每个约 1-2 MB

4. 节点标签
   └─ kubectl label node <node-name> node-role=wireguard-gateway
```

### 7.3 云厂商集成

#### 7.3.1 AWS集成

```
EIP管理：
├─ 使用AWS SDK动态申请/释放EIP
├─ IAM角色：允许AllocateAddress, AssociateAddress, ReleaseAddress
└─ 自动关联EIP到EC2实例的网络接口

部署建议：
├─ 使用EKS集群
├─ 节点组配置多个EIP配额
└─ 使用Application Load Balancer进行健康检查
```

#### 7.3.2 GCP集成

```
External IP管理：
├─ 使用Compute Engine API管理外部IP
├─ 服务账号权限：compute.addresses.*
└─ 关联到实例的网络接口

部署建议：
├─ 使用GKE集群
├─ 节点池配置IP转发
└─ 使用Cloud Load Balancing
```

#### 7.3.3 阿里云集成

```
EIP管理：
├─ 使用阿里云SDK管理EIP
├─ RAM角色：AllocateEipAddress, AssociateEipAddress
└─ 绑定到ECS实例

部署建议：
├─ 使用ACK集群
├─ 节点配置EIP绑定
└─ 使用SLB负载均衡
```

### 7.4 监控和可观测性

```
监控指标：

1. 命名空间级别
   ├─ 命名空间数量: 总数/个人/企业
   ├─ 命名空间状态: active/error/creating
   └─ 每个命名空间的资源使用

2. 用户级别
   ├─ 在线用户数
   ├─ 连接状态: online/offline
   ├─ 最后握手时间
   └─ 流量统计: rx/tx bytes

3. 资源池
   ├─ 端口池使用率
   ├─ 出口IP池使用率
   └─ veth网段使用率

4. 性能指标
   ├─ 命名空间创建耗时
   ├─ Peer添加耗时
   └─ 数据包延迟

工具集成：
├─ Prometheus: 指标采集
├─ Grafana: 可视化
├─ Loki: 日志聚合
└─ Jaeger: 分布式追踪
```

## 8. 资源管理策略

### 8.1 命名空间生命周期管理

```
状态机：

Creating → Active → Inactive → Deleting → Deleted

状态转换：
├─ Creating: 资源创建中
│  └─ 成功 → Active, 失败 → Deleted
│
├─ Active: 正常运行
│  └─ 用户下线/删除 → Inactive
│
├─ Inactive: 暂时停用
│  ├─ 用户重新上线 → Active
│  └─ 超时无活动 → Deleting
│
├─ Deleting: 清理资源中
│  └─ 完成 → Deleted
│
└─ Deleted: 已删除（记录保留）
```

### 8.2 资源回收策略

```
自动回收机制：

1. 长期离线用户
   ├─ 检测：last_handshake > 30天
   ├─ 动作：将命名空间标记为Inactive
   └─ 通知：发送邮件提醒用户

2. 僵尸命名空间清理
   ├─ 检测：status=Inactive 且 > 7天无活动
   ├─ 动作：删除命名空间，回收资源
   └─ 记录：保留用户数据，允许重新激活

3. 端口和IP回收
   ├─ 命名空间删除时立即回收
   ├─ 回收前验证资源已释放
   └─ 更新资源池状态

4. 定时清理任务
   ├─ 每小时检查一次
   ├─ 清理孤儿veth接口
   ├─ 清理残留的iptables规则
   └─ 清理未使用的命名空间
```

### 8.3 扩展性设计

```
水平扩展：

1. 多节点部署
   ├─ 每个节点运行独立的WireGuard Gateway
   ├─ 用户分配到不同节点
   └─ 通过DNS轮询或负载均衡分发

2. 节点间协调
   ├─ 共享数据库（PostgreSQL集群）
   ├─ 端口池在数据库层面全局管理
   └─ 避免端口和IP冲突

3. 容量规划
   ├─ 单节点推荐: 2000-5000个命名空间
   ├─ 根据CPU/内存动态扩展节点
   └─ 预留20%资源用于突发流量

4. 故障转移
   ├─ 节点故障时，用户需要重新连接到其他节点
   ├─ DNS TTL设置较短（60s）
   └─ 健康检查机制
```

## 9. 方案对比分析

### 9.1 与单WG接口方案对比

| 特性 | 单WG接口+iptables隔离 | 多命名空间+独立WG接口（本方案） |
|------|---------------------|------------------------------|
| **隔离强度** | ⭐⭐⭐ 依赖iptables规则 | ⭐⭐⭐⭐⭐ 内核级物理隔离 |
| **安全性** | 配置错误可能导致泄漏 | 命名空间完全隔离，配置错误影响有限 |
| **端口需求** | 1个端口（51820） | 每用户一个端口（51821-65000） |
| **资源消耗** | 低（单网络栈） | 中（每命名空间约1-2MB） |
| **故障影响** | 全局性影响 | 隔离，仅影响单个用户 |
| **调试难度** | 简单（单一环境） | 较复杂（多个隔离环境） |
| **扩展性** | 单点扩展困难 | 可分散到多节点 |
| **配置复杂度** | 简单 | 中等 |
| **企业互通** | 需复杂iptables规则 | 同命名空间自然互通 |
| **适用场景** | <1000用户的小规模部署 | >1000用户的企业级部署 |

### 9.2 优劣势总结

**优势：**

1. 最高级别的安全隔离
2. 完整的故障隔离能力
3. 灵活的per-user配置
4. 清晰的流量统计和审计
5. 支持大规模部署
6. 企业内部自然互通

**劣势：**

1. 端口资源有限（约13,000个端口）
2. 资源消耗相对较高
3. 初始配置较复杂
4. 需要更强的运维能力
5. 调试需要进入多个命名空间

**适用场景：**

- ✅ 对安全性要求极高的场景
- ✅ 需要严格审计和合规的企业
- ✅ 用户数在1000-10000范围
- ✅ 有专业运维团队
- ✅ 需要支持企业SD-WAN组网
- ❌ 超过10000用户的超大规模场景（建议分布式部署）
- ❌ 资源受限的环境

## 10. 实施建议

### 10.1 分阶段实施

```
Phase 1: 核心功能（2-3周）
├─ 命名空间管理模块
├─ veth对管理
├─ WireGuard接口管理
└─ 基础CRUD API

Phase 2: 网络配置（2周）
├─ iptables规则管理
├─ 路由配置
├─ 端口池管理
└─ 出口IP池管理

Phase 3: 云厂商集成（2周）
├─ AWS EIP管理
├─ GCP External IP管理
└─ 阿里云EIP管理

Phase 4: 企业功能（1-2周）
├─ 企业命名空间管理
├─ 企业用户互通
└─ 企业出口配置

Phase 5: 监控运维（1-2周）
├─ Prometheus集成
├─ 日志聚合
├─ 告警配置
└─ 自动化运维脚本

Phase 6: 测试优化（2周）
├─ 性能测试
├─ 压力测试
├─ 故障演练
└─ 优化调优
```

### 10.2 风险和挑战

```
技术风险：
├─ 端口耗尽：需要端口回收机制和多节点部署
├─ 命名空间泄漏：需要完善的清理机制
├─ 性能问题：需要优化veth和iptables规则数量
└─ 内核兼容性：需要测试不同内核版本

运维风险：
├─ 复杂度：需要培训运维人员
├─ 故障排查：需要完善的监控和日志
├─ 资源管理：需要自动化工具
└─ 扩容复杂：需要良好的容量规划

缓解措施：
├─ 完善的文档和培训
├─ 自动化运维工具
├─ 充分的测试和演练
└─ 灰度发布策略
```

---

## 附录

### A. 参考命令

```bash
# 创建命名空间
ip netns add netns-user-1

# 创建veth对
ip link add veth-u1-h type veth peer name veth-u1-ns
ip link set veth-u1-ns netns netns-user-1

# 配置IP
ip addr add 172.16.1.1/30 dev veth-u1-h
ip netns exec netns-user-1 ip addr add 172.16.1.2/30 dev veth-u1-ns

# 启动接口
ip link set veth-u1-h up
ip netns exec netns-user-1 ip link set veth-u1-ns up
ip netns exec netns-user-1 ip link set lo up

# 创建WireGuard接口
ip netns exec netns-user-1 ip link add wg-user-1 type wireguard
ip netns exec netns-user-1 ip addr add 10.1.0.1/24 dev wg-user-1
ip netns exec netns-user-1 wg set wg-user-1 \
  private-key /etc/wireguard/user-1.key \
  listen-port 51821

# 配置路由
ip netns exec netns-user-1 ip route add default via 172.16.1.1 dev veth-u1-ns

# 配置iptables
iptables -t nat -A PREROUTING -p udp --dport 51821 \
  -j DNAT --to-destination 172.16.1.2:51821
iptables -t nat -A POSTROUTING -s 172.16.1.0/30 -o eth0 \
  -j SNAT --to-source 203.0.113.10

# 添加出口IP
ip addr add 203.0.113.10/32 dev eth0

# 查看状态
ip netns exec netns-user-1 ip addr
ip netns exec netns-user-1 wg show
iptables -t nat -L -n -v

# 删除命名空间
ip netns delete netns-user-1
```

### B. 故障排查指南

```
问题：用户无法连接

排查步骤：
1. 检查端口是否监听
   ss -ulnp | grep {port}
   ip netns exec {namespace} ss -ulnp

2. 检查DNAT规则
   iptables -t nat -L PREROUTING -n -v | grep {port}

3. 检查veth连通性
   ping -c1 172.16.X.2
   ip netns exec {namespace} ping -c1 172.16.X.1

4. 检查WireGuard状态
   ip netns exec {namespace} wg show

5. 检查命名空间路由
   ip netns exec {namespace} ip route

问题：用户可以连接但无法访问互联网

排查步骤：
1. 检查命名空间默认路由
   ip netns exec {namespace} ip route show default

2. 检查SNAT规则
   iptables -t nat -L POSTROUTING -n -v | grep 172.16.X

3. 检查出口IP是否添加
   ip addr show eth0 | grep {egress_ip}

4. 测试从命名空间ping外网
   ip netns exec {namespace} ping -c1 8.8.8.8

问题：企业用户间无法互通

排查步骤：
1. 确认在同一命名空间
   SELECT namespace_id FROM users WHERE enterprise_id={id}

2. 检查Peer配置
   ip netns exec {namespace} wg show

3. 检查路由
   ip netns exec {namespace} ip route show 10.10.0.0/16

4. 测试ping
   ip netns exec {namespace} ping -c1 10.10.0.X
```

---

**文档版本**: v1.0  
**创建日期**: 2025-01-01  
**最后更新**: 2025-01-01  
**作者**: WG-Manager Team

