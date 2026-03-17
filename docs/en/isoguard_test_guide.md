# IsoGuard Test Guide

> **Environment**: Linux (Kernel 5.6+, root privileges required). This document is based on steps verified in a live testing environment.

---

## 1. Environment Check

Before starting tests, confirm the system meets the following conditions:

```bash
# 1. Confirm running as root
id
# Expected output: uid=0(root) ...

# 2. Confirm WireGuard kernel module is available
ip link add wg-test type wireguard && ip link del wg-test && echo "WireGuard: OK"
# Expected output: WireGuard: OK

# 3. Confirm Go environment
go version
# Expected: go version go1.23+ ...
```

---

## 2. Compile & Build

```bash
cd /root/IsoGuard

# Build server and client
make build-server
make build-client

# Verify artifacts
ls -lh bin/
# Expected:
#   bin/isoguard-server
#   bin/isoguard-client
```

---

## 3. Prepare Server Configuration

```bash
# Create necessary directories
mkdir -p /var/lib/isoguard/tls
mkdir -p /etc/isoguard
```

Write the following content to [configs/config.yaml](file:///root/IsoGuard/configs/config.yaml) (Test Configuration):

```yaml
server:
  registration_port: 8443          # TLS registration port
  api_key: "test-api-key-12345"    # Pre-shared key (use a strong password in production)
  public_ip: "127.0.0.1"          # Public IP, use localhost for testing
  tls_cert: ""                     # Leave empty to auto-generate self-signed cert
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

## 4. Start Server

```bash
cd /root/IsoGuard

# Start in background, write logs to file
./bin/isoguard-server > /tmp/isoguard-server.log 2>&1 &

# Wait for initialization
sleep 3

# Check startup logs
cat /tmp/isoguard-server.log
```

**Expected log output (Key lines)**:

```
level=INFO msg="Detected public IP" ip=127.0.0.1
level=INFO msg="TLS: generating self-signed certificate" dir=/var/lib/isoguard/tls
level=INFO msg="TLS certificate fingerprint (paste into client cert_fingerprint)"
         fingerprint=0f:ed:32:fb:05:7d:...
level=INFO msg="IsoGuard registration service ready" addr=:8443 wireguard_base_port=51820
```

> **Important**: Record the value after `fingerprint=`. You will need it for client configuration.

---

## 5. Manual curl Test for Registration API

### 5.1 Generate Test Public Key

```bash
# Use the built-in WireGuard library to generate a test public key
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

### 5.2 Send Registration Request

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

**Expected Response**:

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

### 5.3 Test API Key Authentication

```bash
# Use wrong api_key, expect 401
curl -sk -X POST "https://127.0.0.1:8443/register" \
  -H "Content-Type: application/json" \
  -d "{\"group_id\":\"default\",\"public_key\":\"${WG_PUBKEY}\",\"api_key\":\"WRONG_KEY\"}" \
  | python3 -m json.tool

# Expected response:
# {
#     "code": "UNAUTHORIZED",
#     "message": "invalid API key"
# }
```

### 5.4 Test Idempotency (Repeat registration with same pubkey)

```bash
# Register again with the same WG_PUBKEY, should return the same virtual_ip
curl -sk -X POST "https://127.0.0.1:8443/register" \
  -H "Content-Type: application/json" \
  -d "{\"group_id\":\"default\",\"public_key\":\"${WG_PUBKEY}\",\"name\":\"test-node-1\",\"api_key\":\"test-api-key-12345\",\"version\":\"1.0.0\"}" \
  | python3 -m json.tool

# Expected: virtual_ip remains "10.10.1.2/24"
```

### 5.5 Register Second Node (Verify IP increment)

```bash
WG_PUBKEY2=$(go run /tmp/genkey.go)

curl -sk -X POST "https://127.0.0.1:8443/register" \
  -H "Content-Type: application/json" \
  -d "{\"group_id\":\"default\",\"public_key\":\"${WG_PUBKEY2}\",\"name\":\"test-node-2\",\"api_key\":\"test-api-key-12345\",\"version\":\"1.0.0\"}" \
  | python3 -m json.tool

# Expected: virtual_ip is "10.10.1.3/24"
```

---

## 6. Verify Low-Level Network Infrastructure

```bash
# List Linux network namespaces
ip netns list
# Expected: isoguard-default (id: 0)

# Check network interfaces inside the namespace
ip netns exec isoguard-default ip link show
# Expected:
#   lo: <LOOPBACK> ...
#   wg-default: <POINTOPOINT,NOARP,UP,LOWER_UP> mtu 1420 ... state UNKNOWN
#   ison-default@...: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 ... state UP

# Check host-side veth interface
ip link show isoh-default
# Expected: isoh-default@...: <BROADCAST,MULTICAST,UP,LOWER_UP> ...

# Check persisted data
cat /var/lib/isoguard/data.json | python3 -m json.tool
# Expected: groups contains "default", nodes contains registered nodes
```

---

## 7. Connect Using Client (Full Workflow)

### 7.1 Create Client Configuration

```bash
# Extract fingerprint from server logs
FINGERPRINT=$(grep "TLS certificate fingerprint" /tmp/isoguard-server.log \
  | grep -oP 'fingerprint=\K[^\s]+' | head -1)
echo "Fingerprint: $FINGERPRINT"

# Create client config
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

### 7.2 Start Client

```bash
cd /root/IsoGuard

# Client requires root (to manage network interfaces)
sudo ./bin/isoguard-client --config ~/.config/isoguard/client.conf
```

**Expected Output**:
```
[isoguard] Starting client (pubkey: a1b2c3d4...)
[isoguard] Connecting to 127.0.0.1:8443 (group: default)
[isoguard] Registering with server...
[isoguard] Registered: VirtualIP=10.10.1.2/24 Endpoint=127.0.0.1:51820
[isoguard] Tunnel established on interface wg-isoguard
[isoguard] DNS proxy started (split-DNS: [])
[isoguard] Waiting for WireGuard handshake...
```

### 7.3 Verify Tunnel Interface (Open another terminal)

```bash
# Check if WireGuard interface is created
ip link show wg-isoguard
# Expected: wg-isoguard: <POINTOPOINT,NOARP,UP,LOWER_UP> mtu 1420 ...

# Check assigned Virtual IP
ip addr show wg-isoguard
# Expected: inet 10.10.1.2/24 ...

# Try to ping server gateway
ping -c 3 10.10.1.1
# Expected: 3 packets transmitted, 3 received
```

---

## 8. Stop Services & Cleanup

```bash
# Stop client (Ctrl+C or kill)

# Stop server
pkill -f isoguard-server

# Clean up interfaces and namespaces
ip link del isoh-default 2>/dev/null || true
ip netns del isoguard-default 2>/dev/null || true
ip link del wg-isoguard 2>/dev/null || true

# Clean up state data (optional)
rm -f /var/lib/isoguard/data.json
rm -f ~/.config/isoguard/privkey
```

---

## 9. Test Results Summary

| Item | Command | Expected Result | Status |
|---|---|---|---|
| Env Check | `ip link add wg-test type wireguard` | `WireGuard: OK` | ✅ |
| Server Startup | `./bin/isoguard-server` | Logs show `ready` and fingerprint | ✅ |
| Cert Generation | Check logs | Displays SHA-256 fingerprint | ✅ |
| Public IP Detect | Check logs | Detects and prints public IP | ✅ |
| Node Registration | `curl /register` | Returns full JSON config | ✅ |
| Virtual IP Alloc | Registration response | `10.10.1.2/24` | ✅ |
| API Key Auth | Wrong key | Returns 401 UNAUTHORIZED | ✅ |
| Idempotency | Re-register same pubkey | Returns same IP | ✅ |
| IP Increment | Register second node | Returns `10.10.1.3/24` | ✅ |
| netns Creation | `ip netns list` | Shows `isoguard-default` | ✅ |
| veth Bridge | `ip link show isoh-default` | veth interface UP | ✅ |
| WG Interface | Enter netns and check | `wg-default` UP status | ✅ |
| Persistence | Check data.json | Records groups and nodes correctly | ✅ |
| DNS Delivery | Registration response | `dns_servers` field returned | ✅ |

---

## 10. Troubleshooting

### Registration returns `ORCHESTRATION_FAILED`

```bash
# Check server logs
cat /tmp/isoguard-server.log | grep -i error

# Common causes:
# 1. MTU validation failed -> check mtu: 1420 in configs/config.yaml
# 2. Cannot create netns -> run as root, ensure kernel supports netns
# 3. WG interface failed -> ensure WireGuard kernel module is loaded
```

### Port 8443 Already in Use

```bash
ss -tlnp | grep 8443
# Change registration_port in configs/config.yaml
```

### Node cannot reconnect after server restart

```bash
# IsoGuard supports restart recovery. Just re-register the node.
# If WG interface is lost, server reconstructs it upon first registration.
```

### No IP on wg-isoguard client interface

```bash
# Check client logs
# Run as root/sudo (privilege required for wg and routes)
```
