# IsoGuard 测试步骤文档

> **环境**: Linux（内核 5.6+，需 root 权限），本文档基于实际测试通过的步骤记录

---

## 一、环境检查

在开始测试前，确认系统满足以下条件：

```bash
# 1. 确认以 root 运行
id
# 期望输出: uid=0(root) ...

# 2. 确认 WireGuard 内核模块可用
ip link add wg-test type wireguard && ip link del wg-test && echo "WireGuard: OK"
# 期望输出: WireGuard: OK

# 3. 确认 Go 环境
go version
# 期望: go version go1.23+ ...
```

---

## 二、编译构建

```bash
cd /root/IsoGuard

# 构建服务端和客户端
make build-server
make build-client

# 验证产物
ls -lh bin/
# 期望:
#   bin/isoguard-server
#   bin/isoguard-client
```

---

## 三、准备服务端配置

```bash
# 创建必要目录
mkdir -p /var/lib/isoguard/tls
mkdir -p /etc/isoguard
```

在项目 [configs/config.yaml](file:///root/IsoGuard/configs/config.yaml) 中写入以下内容（测试用配置）：

```yaml
server:
  registration_port: 8443          # TLS 注册端口
  api_key: "test-api-key-12345"    # 预共享密钥（生产请换强密码）
  public_ip: "127.0.0.1"          # 公网 IP，测试时用 localhost
  tls_cert: ""                     # 留空则自动生成自签名证书
  tls_key:  ""
  tls_auto_dir: "/var/lib/isoguard/tls"

network:
  wireguard_port: 51820
  default_subnet: "10.10.1.0/24"
  wireguard_config_dir: "/etc/wireguard"
  dns_servers: ["8.8.8.8", "1.1.1.1"]
  search_domains: []
  mtu: 1420
  keepalive: 25

storage:
  path: "/var/lib/isoguard/data.json"

log:
  level: "debug"
  format: "text"
```

---

## 四、启动服务端

```bash
cd /root/IsoGuard

# 后台启动，日志写入文件
./bin/isoguard-server > /tmp/isoguard-server.log 2>&1 &

# 等待初始化完成
sleep 3

# 查看启动日志
cat /tmp/isoguard-server.log
```

**期望日志输出（关键行）**:

```
level=INFO msg="Detected public IP" ip=127.0.0.1
level=INFO msg="TLS: generating self-signed certificate" dir=/var/lib/isoguard/tls
level=INFO msg="TLS certificate fingerprint (paste into client cert_fingerprint)"
         fingerprint=0f:ed:32:fb:05:7d:...
level=INFO msg="IsoGuard registration service ready" addr=:8443 wireguard_base_port=51820
```

> **重要**: 记录 `fingerprint=` 后面的值，客户端配置需要使用。

---

## 五、手动 curl 测试注册接口

### 5.1 生成测试公钥

```bash
# 使用项目自带的 WireGuard 库生成测试公钥
cat > /tmp/genkey.go << 'EOF'
package main
import (
    "fmt"
    "golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)
func main() {
    k, _ := wgtypes.GeneratePrivateKey()
    fmt.Println(k.PublicKey().String())
}
EOF

cd /root/IsoGuard
WG_PUBKEY=$(go run /tmp/genkey.go)
echo "Public key: $WG_PUBKEY"
```

### 5.2 发送注册请求

```bash
curl -sk -X POST "https://127.0.0.1:8443/register" \
  -H "Content-Type: application/json" \
  -d "{
    \"group_id\": \"default\",
    \"public_key\": \"${WG_PUBKEY}\",
    \"name\": \"test-node-1\",
    \"api_key\": \"test-api-key-12345\",
    \"version\": \"1.0.0\"
  }" | python3 -m json.tool
```

**期望响应**:

```json
{
    "server_public_key": "UtONbHTYCvnFJz7vu8djLyojY8wSPYYAB/4deQEyWzU=",
    "server_endpoint": "127.0.0.1:51820",
    "virtual_ip": "10.10.1.2/24",
    "allowed_ips": [
        "10.10.1.0/24"
    ],
    "dns_servers": [
        "8.8.8.8",
        "1.1.1.1"
    ],
    "search_domains": [],
    "mtu": 1420,
    "keepalive": 25
}
```

### 5.3 测试 API Key 鉴权

```bash
# 使用错误的 api_key，期望返回 401
curl -sk -X POST "https://127.0.0.1:8443/register" \
  -H "Content-Type: application/json" \
  -d "{\"group_id\":\"default\",\"public_key\":\"${WG_PUBKEY}\",\"api_key\":\"WRONG_KEY\"}" \
  | python3 -m json.tool

# 期望响应:
# {
#     "code": "UNAUTHORIZED",
#     "message": "invalid API key"
# }
```

### 5.4 测试幂等性（同公钥重复注册）

```bash
# 使用相同的 WG_PUBKEY 再注册一次，应返回相同的 virtual_ip
curl -sk -X POST "https://127.0.0.1:8443/register" \
  -H "Content-Type: application/json" \
  -d "{\"group_id\":\"default\",\"public_key\":\"${WG_PUBKEY}\",\"name\":\"test-node-1\",\"api_key\":\"test-api-key-12345\",\"version\":\"1.0.0\"}" \
  | python3 -m json.tool

# 期望: virtual_ip 仍为 "10.10.1.2/24"（与首次注册相同）
```

### 5.5 注册第二个节点（验证 IP 自动递增）

```bash
WG_PUBKEY2=$(go run /tmp/genkey.go)

curl -sk -X POST "https://127.0.0.1:8443/register" \
  -H "Content-Type: application/json" \
  -d "{\"group_id\":\"default\",\"public_key\":\"${WG_PUBKEY2}\",\"name\":\"test-node-2\",\"api_key\":\"test-api-key-12345\",\"version\":\"1.0.0\"}" \
  | python3 -m json.tool

# 期望: virtual_ip 为 "10.10.1.3/24"（自动递增）
```

---

## 六、验证底层网络基础设施

```bash
# 查看 Linux 网络命名空间
ip netns list
# 期望: isoguard-default (id: 0)

# 查看 namespace 内的网络接口
ip netns exec isoguard-default ip link show
# 期望:
#   lo: <LOOPBACK> ...
#   wg-default: <POINTOPOINT,NOARP,UP,LOWER_UP> mtu 1420 ... state UNKNOWN
#   ison-default@...: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 ... state UP

# 查看主机侧 veth 接口
ip link show isoh-default
# 期望: isoh-default@...: <BROADCAST,MULTICAST,UP,LOWER_UP> ...

# 查看持久化数据
cat /var/lib/isoguard/data.json | python3 -m json.tool
# 期望: groups 包含 "default" 组，nodes 包含已注册节点
```

---

## 七、使用客户端连接（完整流程）

### 7.1 创建客户端配置文件

```bash
# 从服务端日志中提取证书指纹
FINGERPRINT=$(grep "TLS certificate fingerprint" /tmp/isoguard-server.log \
  | grep -oP 'fingerprint=\K[^\s]+' | head -1)
echo "Fingerprint: $FINGERPRINT"

# 创建客户端配置
mkdir -p ~/.config/isoguard
cat > ~/.config/isoguard/client.conf << EOF
[server]
endpoint         = "127.0.0.1:8443"
api_key          = "test-api-key-12345"
group            = "default"
cert_fingerprint = "${FINGERPRINT}"

[client]
name           = "my-test-node"
state_dir      = "~/.config/isoguard"
interface_name = "wg-isoguard"
EOF

cat ~/.config/isoguard/client.conf
```

### 7.2 启动客户端

```bash
cd /root/IsoGuard

# 客户端需要 root 权限（操作网络接口）
sudo ./bin/isoguard-client --config ~/.config/isoguard/client.conf
```

**期望输出**:
```
[isoguard] Starting client (pubkey: a1b2c3d4...)
[isoguard] Connecting to 127.0.0.1:8443 (group: default)
[isoguard] Registering with server...
[isoguard] Registered: VirtualIP=10.10.1.2/24 Endpoint=127.0.0.1:51820
[isoguard] Tunnel established on interface wg-isoguard
[isoguard] DNS proxy started (split-DNS: [])
[isoguard] Waiting for WireGuard handshake...
```

### 7.3 验证隧道接口（另开一个终端）

```bash
# 查看 WireGuard 接口是否创建
ip link show wg-isoguard
# 期望: wg-isoguard: <POINTOPOINT,NOARP,UP,LOWER_UP> mtu 1420 ...

# 查看虚拟 IP 是否分配
ip addr show wg-isoguard
# 期望: inet 10.10.1.2/24 ...

# 尝试 ping 服务端网关
ping -c 3 10.10.1.1
# 期望: 3 packets transmitted, 3 received
```

---

## 八、停止服务 & 清理

```bash
# 停止客户端（Ctrl+C 或 kill）

# 停止服务端
pkill -f isoguard-server

# 清理网络接口和命名空间
ip link del isoh-default 2>/dev/null || true
ip netns del isoguard-default 2>/dev/null || true
ip link del wg-isoguard 2>/dev/null || true

# 清理状态数据（可选）
rm -f /var/lib/isoguard/data.json
rm -f ~/.config/isoguard/privkey
```

---

## 九、测试结果汇总

| 测试项 | 命令 | 期望结果 | 实测状态 |
|---|---|---|---|
| 环境检查 | `ip link add wg-test type wireguard` | `WireGuard: OK` | ✅ |
| 服务端启动 | [./bin/isoguard-server](file:///root/IsoGuard/bin/isoguard-server) | 日志显示 `ready` 和证书指纹 | ✅ |
| 自签名证书生成 | 查看日志 | 输出 SHA-256 指纹 | ✅ |
| 公网 IP 检测 | 查看日志 | 检测并打印 public IP | ✅ |
| 节点注册 | `curl /register` | 返回完整 JSON 配置 | ✅ |
| 虚拟 IP 分配 | 注册响应 | `10.10.1.2/24` | ✅ |
| API Key 鉴权 | 错误 key | 返回 401 UNAUTHORIZED | ✅ |
| 幂等注册 | 相同公钥再注册 | 返回相同 IP | ✅ |
| IP 自动递增 | 第二个节点注册 | 返回 `10.10.1.3/24` | ✅ |
| netns 创建 | `ip netns list` | 显示 `isoguard-default` | ✅ |
| veth 桥接 | `ip link show isoh-default` | veth 接口 UP 状态 | ✅ |
| WG 接口（netns 内） | 进入 netns 查看 | `wg-default` UNKNOWN/UP 状态 | ✅ |
| 持久化存储 | 查看 data.json | 正确记录组和节点 | ✅ |
| DNS 下发 | 注册响应 | `dns_servers` 字段返回 | ✅ |

---

## 十、常见问题排查

### 注册返回 `ORCHESTRATION_FAILED`

```bash
# 查看服务端日志
cat /tmp/isoguard-server.log | grep -i error

# 常见原因和解决方式：
# 1. MTU 验证失败 → 检查 configs/config.yaml 中 mtu: 1420
# 2. 无法创建 netns → 确认以 root 运行，且内核支持 netns
# 3. WireGuard 接口创建失败 → 确认 WireGuard 内核模块已加载
```

### 端口 8443 被占用

```bash
ss -tlnp | grep 8443
# 修改 configs/config.yaml 中的 registration_port
```

### 服务重启后节点无法重新连接

```bash
# IsoGuard 支持重启恢复，节点重新注册即可获得相同 IP
# 如果 WireGuard 接口丢失，服务端会在注册时自动重建
```

### 客户端 wg-isoguard 接口无 IP

```bash
# 检查客户端日志
# 确认以 root/sudo 运行（配置 WireGuard 接口和路由需要特权）
```
