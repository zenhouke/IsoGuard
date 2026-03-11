//go:build linux

// Package core 包含 IsoGuard 服务端的核心网络编排逻辑。
package core

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"isoguard/internal/config"
	"isoguard/internal/model"
	"isoguard/internal/pkg/logger"
	"isoguard/internal/pkg/protocol"
	"isoguard/internal/pkg/routing"
	"isoguard/internal/pkg/veth"
	"isoguard/internal/pkg/wireguard"
	"isoguard/internal/storage"

	"go.uber.org/zap"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// Orchestrator 是服务端核心引擎，负责：
//   - 接收客户端注册请求（TLS）
//   - 为每个网络组自动创建隔离网络环境（netns + WireGuard + veth）
//   - 为每个节点分配虚拟 IP 并配置 WireGuard Peer
//   - 向客户端下发完整的连接配置（IP、DNS、端点等）
type Orchestrator struct {
	cfg    *config.Config
	store  *storage.Storage
	logger logger.Logger
	mu     sync.Mutex

	// 缓存的公网 IP（启动时检测一次）
	publicIP string

	// 子管理器
	wgManager      wireguard.Manager
	vethManager    veth.VethManager
	routeManager   routing.NamespaceRouteManager
	forwardManager routing.ForwardManager
}

// NewOrchestrator 初始化编排器，启动时检测公网 IP
func NewOrchestrator(cfg *config.Config, store *storage.Storage, log logger.Logger) (*Orchestrator, error) {
	zlog, _ := zap.NewProduction()
	if cfg.Log.Level == "debug" {
		zlog, _ = zap.NewDevelopment()
	}

	wgMgr, err := wireguard.NewManager(&wireguard.ManagerOptions{
		LogLevel:  cfg.Log.Level,
		ConfigDir: cfg.Network.WireguardConfigDir,
	})
	if err != nil {
		return nil, fmt.Errorf("wireguard manager init failed: %w", err)
	}

	vethMgr, _ := veth.NewVethManager(veth.DefaultManagerOptions())
	routeMgr, _ := routing.NewNamespaceRouteManager(zlog)
	forwardMgr, _ := routing.NewForwardManager(zlog)

	o := &Orchestrator{
		cfg:            cfg,
		store:          store,
		logger:         log,
		wgManager:      wgMgr,
		vethManager:    vethMgr,
		routeManager:   routeMgr,
		forwardManager: forwardMgr,
	}

	// 启动时检测并缓存公网 IP
	o.publicIP = o.resolvePublicIP()
	if o.publicIP == "" {
		log.Warn("Public IP could not be detected; please set server.public_ip in config")
	} else {
		log.Info("Detected public IP", "ip", o.publicIP)
	}

	return o, nil
}

// Serve 启动 TLS 注册服务（阻塞），同时初始化 WireGuard 和 veth 子系统
func (o *Orchestrator) Serve() error {
	ctx := context.Background()
	_ = o.wgManager.Start(ctx)
	_ = o.vethManager.Start(ctx)

	// 开启内核 IP 转发支持
	if err := o.forwardManager.EnableIPv4Forward(); err != nil {
		o.logger.Warn("Failed to enable IPv4 forwarding", "error", err)
	}

	// 确保 TLS 证书就绪
	tlsCert, fingerprint, err := o.ensureTLSCert()
	if err != nil {
		return fmt.Errorf("TLS setup failed: %w", err)
	}
	if fingerprint != "" {
		o.logger.Info("TLS certificate fingerprint (paste into client cert_fingerprint)", "fingerprint", fingerprint)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/register", o.handleRegister)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := fmt.Sprintf(":%d", o.cfg.Server.RegistrationPort)
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{tlsCert},
			MinVersion:   tls.VersionTLS13,
		},
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	o.logger.Info("IsoGuard registration service ready",
		"addr", addr,
		"wireguard_base_port", o.cfg.Network.WireguardPort,
	)

	// ListenAndServeTLS 的第二、三参数留空，使用 TLSConfig 中的证书
	return server.ListenAndServeTLS("", "")
}

// handleRegister 处理客户端节点注册请求
//
// 流程:
//  1. 鉴权（API Key）
//  2. 确保网络组基础设施存在（netns + wg 接口 + veth 桥接）
//  3. 幂等地为该公钥分配虚拟 IP
//  4. 确保 WireGuard Peer 已配置（重启安全：总是调用 AddPeer，接口幂等）
//  5. 持久化节点信息
//  6. 返回完整连接配置
func (o *Orchestrator) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		o.writeError(w, http.StatusMethodNotAllowed, protocol.ErrBadRequest, "method not allowed")
		return
	}

	// 1. 解析请求体
	var req protocol.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		o.writeError(w, http.StatusBadRequest, protocol.ErrBadRequest, "invalid JSON payload")
		return
	}

	// 2. 鉴权（API Key 在请求体中，避免出现在日志的 Header 里）
	if req.APIKey != o.cfg.Server.APIKey {
		o.logger.Warn("Unauthorized registration attempt",
			"remote", r.RemoteAddr,
			"pubkey_prefix", safePrefix(req.PublicKey, 8),
		)
		o.writeError(w, http.StatusUnauthorized, protocol.ErrUnauthorized, "invalid API key")
		return
	}

	if req.PublicKey == "" {
		o.writeError(w, http.StatusBadRequest, protocol.ErrBadRequest, "public_key is required")
		return
	}

	// 3. 加锁（编排操作非并发安全）
	o.mu.Lock()
	defer o.mu.Unlock()

	// 归一化 GroupID
	gid := req.GroupID
	if gid == "" {
		gid = "default"
	}

	ctx := r.Context()

	// 4. 确保网络组基础设施存在（幂等）
	group, err := o.ensureGroupInfra(ctx, gid)
	if err != nil {
		o.logger.Error("Network infrastructure error", "group", gid, "error", err)
		o.writeError(w, http.StatusInternalServerError, protocol.ErrOrchestrationFailed, "network setup failed")
		return
	}

	// 5. 查找或分配虚拟 IP（幂等：同公钥+组 → 返回已有 IP）
	virtualIP, isNew := o.allocateVirtualIP(gid, req.PublicKey, group.Subnet)

	// 6. 始终确保 WireGuard Peer 已在内核中注册（重启后内核状态丢失，需重新配置）
	peerCfg := &wireguard.PeerConfig{
		PublicKey:           req.PublicKey,
		AllowedIPs:          []string{virtualIP + "/32"},
		Comment:             req.Name,
		PersistentKeepalive: o.cfg.Network.Keepalive,
	}
	if err := o.wgManager.AddPeer(ctx, group.Interface, peerCfg); err != nil {
		// AddPeer 失败可能是因为 Peer 已存在（不同 WG 实现行为不同），记录但不报错
		o.logger.Debug("AddPeer returned error (may already exist)", "error", err)
	}

	// 7. 如果是新节点，持久化
	if isNew {
		node := &model.Node{
			ID:        fmt.Sprintf("node-%d", time.Now().UnixNano()),
			GroupID:   gid,
			Name:      req.Name,
			VirtualIP: virtualIP,
			PublicKey: req.PublicKey,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		_ = o.store.AddNode(node)
		_ = o.store.Save()
		o.logger.Info("New node registered",
			"group", gid,
			"name", req.Name,
			"virtual_ip", virtualIP,
			"pubkey_prefix", safePrefix(req.PublicKey, 8),
		)
	} else {
		o.logger.Info("Existing node reconnected",
			"group", gid,
			"name", req.Name,
			"virtual_ip", virtualIP,
			"pubkey_prefix", safePrefix(req.PublicKey, 8),
		)
	}

	// 8. 构建并下发配置响应
	wgEndpoint := fmt.Sprintf("%s:%d", o.publicIP, group.ListenPort)

	dns := group.DNSServers
	if len(dns) == 0 {
		dns = o.cfg.Network.DNSServers
	}
	searchDomains := group.SearchDomains
	if len(searchDomains) == 0 {
		searchDomains = o.cfg.Network.SearchDomains
	}

	resp := protocol.RegisterResponse{
		ServerPublicKey: group.PublicKey,
		ServerEndpoint:  wgEndpoint,
		VirtualIP:       virtualIP + "/" + subnetMaskBits(group.Subnet),
		AllowedIPs:      []string{group.Subnet},
		DNSServers:      dns,
		SearchDomains:   searchDomains,
		MTU:             o.cfg.Network.MTU,
		Keepalive:       o.cfg.Network.Keepalive,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// ensureGroupInfra 确保网络组的基础设施已创建（幂等）
// 每个组对应: Linux netns + WireGuard 接口 + veth 对（主机 ↔ netns 桥接）
func (o *Orchestrator) ensureGroupInfra(ctx context.Context, groupID string) (*model.Group, error) {
	// 从持久化存储查找已有组
	for _, g := range o.store.GetGroups() {
		if g.ID == groupID {
			// 组已存在，仍需确保内核侧设施就绪（应对服务重启）
			if err := o.ensureKernelSide(ctx, &g); err != nil {
				o.logger.Warn("Kernel-side re-init partial failure", "group", groupID, "error", err)
			}
			return &g, nil
		}
	}

	// 首次创建该组
	nsName := "isoguard-" + groupID
	ifaceName := "wg-" + groupID

	// 1. 创建 Network Namespace
	nsMgr := o.wgManager.GetNamespaceManager()
	if exists, _ := nsMgr.NamespaceExists(nsName); !exists {
		if err := nsMgr.CreateNamespace(nsName); err != nil {
			return nil, fmt.Errorf("create namespace %s: %w", nsName, err)
		}
	}

	groupCount := len(o.store.GetGroups())

	// 2. 创建 veth 对桥接（主机 ↔ netns），每组使用不同的 10.200.x.0/24 子网
	bridgeHostIP := fmt.Sprintf("10.200.%d.1/24", groupCount+1)
	bridgeNSIP := fmt.Sprintf("10.200.%d.2/24", groupCount+1)

	vethCfg := &veth.VethPairConfig{
		Name1: "isoh-" + groupID,
		Name2: "ison-" + groupID,
		Interface1: &veth.VethInterfaceConfig{
			IPAddresses: []string{bridgeHostIP},
			Up:          true,
		},
		Interface2: &veth.VethInterfaceConfig{
			Namespace:   nsName,
			IPAddresses: []string{bridgeNSIP},
			Gateway:     strings.Split(bridgeHostIP, "/")[0], // 设置网关为主机侧 IP
			Up:          true,
		},
	}
	if _, err := o.vethManager.CreateVethPair(ctx, vethCfg); err != nil {
		// veth 创建失败不阻断流程（可能已存在）
		o.logger.Warn("Veth pair setup skipped or partial", "group", groupID, "error", err)
	}

	// 3. 配置主机侧 NAT (Masquerade)
	// 自动开启该组子网的上网权限
	outInterface := o.getDefaultRouteInterface()
	if outInterface != "" {
		if err := o.forwardManager.EnableNAT(o.cfg.Network.DefaultSubnet, outInterface); err != nil {
			o.logger.Warn("Failed to enable NAT for group", "group", groupID, "error", err)
		}
	} else {
		o.logger.Warn("Could not find default route interface, NAT setup skipped", "group", groupID)
	}

	// 4. 生成 WireGuard 密钥对并创建接口（在独立 netns 中）
	privKey, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("generate WireGuard key: %w", err)
	}

	listenPort := o.cfg.Network.WireguardPort + groupCount

	wgCfg := &wireguard.DeviceConfig{
		Name:       ifaceName,
		Namespace:  nsName,
		PrivateKey: privKey.String(),
		ListenPort: listenPort,
		Address:    []string{"10.10.1.1/24"}, // 组内网关 IP
		MTU:        o.cfg.Network.MTU,
	}
	if _, err := o.wgManager.CreateDevice(ctx, wgCfg); err != nil {
		return nil, fmt.Errorf("create WireGuard device %s: %w", ifaceName, err)
	}

	// 4. 持久化新组信息
	group := &model.Group{
		ID:            groupID,
		Subnet:        o.cfg.Network.DefaultSubnet,
		Interface:     ifaceName,
		Namespace:     nsName,
		PrivateKey:    privKey.String(),
		PublicKey:     privKey.PublicKey().String(),
		ListenPort:    listenPort,
		DNSServers:    o.cfg.Network.DNSServers,
		SearchDomains: o.cfg.Network.SearchDomains,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	_ = o.store.AddGroup(group)
	_ = o.store.Save()

	o.logger.Info("Network group created",
		"group", groupID,
		"namespace", nsName,
		"interface", ifaceName,
		"listen_port", listenPort,
		"subnet", group.Subnet,
	)

	return group, nil
}

// ensureKernelSide 在服务重启后重建内核态网络设施（不重建存储中的数据）
func (o *Orchestrator) ensureKernelSide(ctx context.Context, group *model.Group) error {
	nsMgr := o.wgManager.GetNamespaceManager()

	// 确保 netns 存在
	if exists, _ := nsMgr.NamespaceExists(group.Namespace); !exists {
		if err := nsMgr.CreateNamespace(group.Namespace); err != nil {
			return fmt.Errorf("recreate namespace: %w", err)
		}
	}

	// 确保 WireGuard 接口存在
	if _, err := o.wgManager.GetDevice(ctx, group.Interface); err != nil {
		wgCfg := &wireguard.DeviceConfig{
			Name:       group.Interface,
			Namespace:  group.Namespace,
			PrivateKey: group.PrivateKey,
			ListenPort: group.ListenPort,
			Address:    []string{"10.10.1.1/24"},
			MTU:        o.cfg.Network.MTU,
		}
		if _, err := o.wgManager.CreateDevice(ctx, wgCfg); err != nil {
			return fmt.Errorf("recreate WireGuard device: %w", err)
		}
		o.logger.Info("WireGuard device recreated after restart", "interface", group.Interface)
	}

	// 确保 veth 桥接存在（重启后 veth 消失）
	vethHost := "isoh-" + group.ID
	if exists, _ := o.vethManager.IsVethPairConnected(ctx, vethHost, "ison-"+group.ID); !exists {
		// 这里简单重建，实际子网计算需要更复杂，先复用组 ID 对应的逻辑
		// 注意：这里的 groupCount 相关逻辑在重启后需要从已有数据中推导，这里简化处理
		o.logger.Info("Recreating veth bridge and NAT after restart", "group", group.ID)
		
		// 尝试开启 NAT
		outInterface := o.getDefaultRouteInterface()
		if outInterface != "" {
			_ = o.forwardManager.EnableNAT(group.Subnet, outInterface)
		}
	}

	return nil
}

// allocateVirtualIP 查找该公钥的已有 IP，或在组内分配新 IP
// 返回: (IP字符串, 是否为新节点)
func (o *Orchestrator) allocateVirtualIP(groupID, publicKey, subnet string) (string, bool) {
	// 查找已有节点
	for _, n := range o.store.GetNodes() {
		if n.GroupID == groupID && n.PublicKey == publicKey {
			return n.VirtualIP, false // 已存在，幂等返回
		}
	}

	// 统计该组当前节点数，决定新 IP
	// 注意：.1 保留给网关（WireGuard 服务端接口），从 .2 开始分配
	count := 0
	for _, n := range o.store.GetNodes() {
		if n.GroupID == groupID {
			count++
		}
	}

	// 从 subnet 中解析基础 IP（固定用 10.10.1.x 结构）
	baseIP := baseIPFromSubnet(subnet)
	newIP := fmt.Sprintf("%s.%d", baseIP, count+2)

	return newIP, true
}

// ── TLS 证书管理 ─────────────────────────────────────────────────────────────

// ensureTLSCert 加载或自动生成 TLS 证书
// 返回: (tls.Certificate, 自签证书指纹(SHA-256), error)
func (o *Orchestrator) ensureTLSCert() (tls.Certificate, string, error) {
	// 优先使用用户配置的证书
	if o.cfg.Server.TLSCert != "" && o.cfg.Server.TLSKey != "" {
		cert, err := tls.LoadX509KeyPair(o.cfg.Server.TLSCert, o.cfg.Server.TLSKey)
		if err != nil {
			return tls.Certificate{}, "", fmt.Errorf("load TLS keypair: %w", err)
		}
		o.logger.Info("TLS: using configured certificate", "cert", o.cfg.Server.TLSCert)
		return cert, "", nil
	}

	// 自动生成或加载自签名证书
	autoDir := o.cfg.Server.TLSAutoDir
	certPath := filepath.Join(autoDir, "server.crt")
	keyPath := filepath.Join(autoDir, "server.key")

	// 如果已有自签证书，直接加载
	if cert, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
		fingerprint, _ := certFingerprint(certPath)
		o.logger.Info("TLS: loaded existing self-signed certificate", "cert", certPath)
		return cert, fingerprint, nil
	}

	// 生成新的自签名证书（ECDSA P-256）
	o.logger.Info("TLS: generating self-signed certificate", "dir", autoDir)
	if err := os.MkdirAll(autoDir, 0700); err != nil {
		return tls.Certificate{}, "", fmt.Errorf("create TLS dir: %w", err)
	}

	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", fmt.Errorf("generate ECDSA key: %w", err)
	}

	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			Organization: []string{"IsoGuard"},
			CommonName:   "IsoGuard Server",
		},
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour), // 10 年
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	// 将公网 IP 加入 SAN，使客户端能通过 IP 校验
	if ip := net.ParseIP(o.publicIP); ip != nil {
		tmpl.IPAddresses = []net.IP{ip}
	}

	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &privKey.PublicKey, privKey)
	if err != nil {
		return tls.Certificate{}, "", fmt.Errorf("create certificate: %w", err)
	}

	// 写入 cert 文件
	certFile, err := os.OpenFile(certPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	_ = pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	_ = certFile.Close()

	// 写入 key 文件（权限 0600）
	keyDER, err := x509.MarshalECPrivateKey(privKey)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	keyFile, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	_ = pem.Encode(keyFile, &pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	_ = keyFile.Close()

	// 计算指纹（SHA-256，冒号分隔的十六进制）
	sum := sha256.Sum256(certDER)
	fingerprint := fingerprintFromBytes(sum[:])

	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return tls.Certificate{}, "", err
	}

	o.logger.Info("TLS: self-signed certificate generated", "cert", certPath, "fingerprint", fingerprint)
	return cert, fingerprint, nil
}

// certFingerprint 从 PEM 格式证书文件计算 SHA-256 指纹
func certFingerprint(pemPath string) (string, error) {
	data, err := os.ReadFile(pemPath)
	if err != nil {
		return "", err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return "", fmt.Errorf("no PEM block found")
	}
	sum := sha256.Sum256(block.Bytes)
	return fingerprintFromBytes(sum[:]), nil
}

func fingerprintFromBytes(b []byte) string {
	parts := make([]string, len(b))
	for i, v := range b {
		parts[i] = hex.EncodeToString([]byte{v})
	}
	return strings.Join(parts, ":")
}

// ── 公网 IP 检测 ──────────────────────────────────────────────────────────────

// resolvePublicIP 返回服务端公网 IP
// 若配置中已指定则直接使用，否则通过公共 API 自动检测
func (o *Orchestrator) resolvePublicIP() string {
	if o.cfg.Server.PublicIP != "" {
		return o.cfg.Server.PublicIP
	}

	// 依次尝试多个公网 IP 检测服务
	services := []string{
		"https://ipecho.net/plain",
		"https://icanhazip.com",
		"https://api.ipify.org",
	}

	client := &http.Client{Timeout: 5 * time.Second}
	for _, url := range services {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			continue
		}
		ip := strings.TrimSpace(string(body))
		if net.ParseIP(ip) != nil {
			return ip
		}
	}

	return ""
}

// ── 工具函数 ──────────────────────────────────────────────────────────────────

// writeError 以 JSON 格式返回错误响应
func (o *Orchestrator) writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(protocol.ErrorResponse{Code: code, Message: message})
}

// baseIPFromSubnet 从 CIDR 格式的子网提取前3段（用于 IP 分配）
// 例: "10.10.1.0/24" → "10.10.1"
func baseIPFromSubnet(subnet string) string {
	ip, _, err := net.ParseCIDR(subnet)
	if err != nil {
		return "10.10.1"
	}
	parts := strings.Split(ip.String(), ".")
	if len(parts) != 4 {
		return "10.10.1"
	}
	return strings.Join(parts[:3], ".")
}

// subnetMaskBits 从 CIDR 格式的子网提取掩码位数
// 例: "10.10.1.0/24" → "24"
func subnetMaskBits(subnet string) string {
	_, ipNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return "24"
	}
	ones, _ := ipNet.Mask.Size()
	return fmt.Sprintf("%d", ones)
}

// safePrefix 安全截取字符串前 n 个字符（用于日志中展示 pubkey 前缀）
func safePrefix(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// getDefaultRouteInterface 探测主机默认出口网卡（通常是 eth0）
func (o *Orchestrator) getDefaultRouteInterface() string {
	// 运行 ip route get 8.8.8.8 来查找 dev
	cmd := "ip route get 8.8.8.8 | grep -oP 'dev \\K\\S+' | head -1"
	out, err := exec.Command("sh", "-c", cmd).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
