// Package agent 实现客户端主控制循环：
// 注册 → 建立隧道 → 启动 DNS → 监控 → 断线重连
package agent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	clientcfg "isoguard/client/config"
	"isoguard/client/dns"
	"isoguard/client/tunnel"
	"isoguard/internal/pkg/protocol"
)

const (
	// clientVersion 当前客户端版本，发送给服务端
	clientVersion = "1.0.0"
	// maxBackoff 断线重连最大退避时间
	maxBackoff = 60 * time.Second
	// healthCheckInterval 隧道健康检查间隔
	healthCheckInterval = 30 * time.Second
)

// Agent 客户端主控制器
type Agent struct {
	cfg        *clientcfg.ClientConfig
	keyPair    *clientcfg.KeyPair
	tunnelMgr  tunnel.Manager
	dnsMgr     *dns.Manager
	httpClient *http.Client
}

// New 创建 Agent 实例
func New(cfg *clientcfg.ClientConfig) (*Agent, error) {
	// 加载或生成密钥对
	keyPair, err := clientcfg.LoadOrGenerateKeyPair(cfg.Client.StateDir)
	if err != nil {
		return nil, fmt.Errorf("keypair: %w", err)
	}

	// 创建平台相关的隧道管理器
	tunMgr, err := tunnel.New()
	if err != nil {
		return nil, fmt.Errorf("tunnel manager: %w", err)
	}

	// 构建带证书锁定的 HTTPS 客户端
	httpClient, err := buildHTTPClient(cfg.Server.CertFingerprint)
	if err != nil {
		return nil, fmt.Errorf("http client: %w", err)
	}

	return &Agent{
		cfg:       cfg,
		keyPair:   keyPair,
		tunnelMgr: tunMgr,
		httpClient: httpClient,
	}, nil
}

// Run 启动主控制循环（阻塞，直到 ctx 被取消）
//
// 循环逻辑:
//
//	for {
//	    1. 向服务端注册并获取配置
//	    2. 建立 WireGuard 隧道
//	    3. 启动本地 DNS 代理
//	    4. 等待: 隧道断开 OR ctx 取消
//	    5. 清理 → 指数退避 → 重试
//	}
func (a *Agent) Run(ctx context.Context) error {
	fmt.Printf("[isoguard] Starting client (pubkey: %s)\n", a.keyPair.Fingerprint())
	fmt.Printf("[isoguard] Connecting to %s (group: %s)\n",
		a.cfg.Server.Endpoint, a.cfg.Server.Group)

	backoff := time.Second
	attempt := 0

	for {
		select {
		case <-ctx.Done():
			return a.shutdown()
		default:
		}

		attempt++
		if attempt > 1 {
			fmt.Printf("[isoguard] Reconnecting in %s (attempt %d)...\n", backoff, attempt)
			select {
			case <-ctx.Done():
				return a.shutdown()
			case <-time.After(backoff):
			}
			// 指数退避（1s → 2s → 4s → ... → 60s）
			backoff = time.Duration(math.Min(float64(backoff*2), float64(maxBackoff)))
		}

		// ── 步骤 1: 向服务端注册 ──────────────────────────────────────
		fmt.Printf("[isoguard] Registering with server...\n")
		serverCfg, err := a.register(ctx)
		if err != nil {
			fmt.Printf("[isoguard] Registration failed: %v\n", err)
			continue
		}
		fmt.Printf("[isoguard] Registered: VirtualIP=%s Endpoint=%s\n",
			serverCfg.VirtualIP, serverCfg.ServerEndpoint)

		// 注册成功后重置退避
		backoff = time.Second

		// ── 步骤 2: 建立 WireGuard 隧道 ──────────────────────────────
		tunCfg := &tunnel.Config{
			PrivateKey:      a.keyPair.PrivateKey,
			ServerPublicKey: serverCfg.ServerPublicKey,
			ServerEndpoint:  serverCfg.ServerEndpoint,
			VirtualIP:       serverCfg.VirtualIP,
			AllowedIPs:      serverCfg.AllowedIPs,
			InterfaceName:   a.cfg.Client.InterfaceName,
			MTU:             serverCfg.MTU,
			Keepalive:       serverCfg.Keepalive,
		}
		if err := a.tunnelMgr.Setup(tunCfg); err != nil {
			fmt.Printf("[isoguard] Tunnel setup failed: %v\n", err)
			continue
		}
		fmt.Printf("[isoguard] Tunnel established on interface %s\n", a.cfg.Client.InterfaceName)

		// ── 步骤 3: 启动本地 DNS 进程 ────────────────────────────────
		a.dnsMgr = dns.NewManager(serverCfg.DNSServers, serverCfg.SearchDomains)
		if err := a.dnsMgr.Start(); err != nil {
			// DNS 失败不中断主流程，仅打印警告
			fmt.Printf("[isoguard] DNS proxy failed (VPN still active): %v\n", err)
		} else {
			fmt.Printf("[isoguard] DNS proxy started (split-DNS: %v)\n", serverCfg.SearchDomains)
		}

		// ── 步骤 4: 等待隧道断开或退出信号 ───────────────────────────
		disconnected := a.waitForDisconnect(ctx)

		// ── 步骤 5: 清理 ──────────────────────────────────────────────
		if a.dnsMgr != nil {
			_ = a.dnsMgr.Stop()
		}

		if !disconnected {
			// ctx 已取消（收到退出信号），正常退出
			return a.shutdown()
		}

		fmt.Printf("[isoguard] Tunnel disconnected, will reconnect...\n")
	}
}

// register 向服务端发送注册请求，返回下发的连接配置
func (a *Agent) register(ctx context.Context) (*protocol.RegisterResponse, error) {
	req := protocol.RegisterRequest{
		GroupID:   a.cfg.Server.Group,
		PublicKey: a.keyPair.PublicKey,
		Name:      a.cfg.Client.Name,
		APIKey:    a.cfg.Server.APIKey,
		Version:   clientVersion,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://%s/register", a.cfg.Server.Endpoint)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("connect to server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp protocol.ErrorResponse
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("server error %d: %s - %s", resp.StatusCode, errResp.Code, errResp.Message)
	}

	var serverCfg protocol.RegisterResponse
	if err := json.NewDecoder(resp.Body).Decode(&serverCfg); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &serverCfg, nil
}

// waitForDisconnect 监控隧道状态，返回 true 表示隧道断开，false 表示 ctx 取消
func (a *Agent) waitForDisconnect(ctx context.Context) bool {
	// 等待首次握手建立（最多 30s）
	fmt.Printf("[isoguard] Waiting for WireGuard handshake...\n")
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(2 * time.Second):
		}
		if a.tunnelMgr.IsAlive() {
			fmt.Printf("[isoguard] Handshake successful, VPN is active!\n")
			break
		}
	}

	// 持续监控隧道健康状态
	ticker := time.NewTicker(healthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			if !a.tunnelMgr.IsAlive() {
				return true // 隧道断开
			}
		}
	}
}

// shutdown 优雅关闭（清理隧道和 DNS）
func (a *Agent) shutdown() error {
	fmt.Printf("[isoguard] Shutting down...\n")
	if a.dnsMgr != nil {
		_ = a.dnsMgr.Stop()
	}
	if err := a.tunnelMgr.Teardown(); err != nil {
		fmt.Printf("[isoguard] Teardown warning: %v\n", err)
	}
	fmt.Printf("[isoguard] Goodbye.\n")
	return nil
}

// buildHTTPClient 构建支持证书锁定（Certificate Pinning）的 HTTPS 客户端
//
// 若 fingerprint 非空，则仅接受指纹匹配的证书；
// 若为空，则使用系统 CA 池（适用于正规 CA 签发的证书）。
func buildHTTPClient(fingerprint string) (*http.Client, error) {
	var tlsCfg *tls.Config

	if fingerprint != "" {
		// 证书锁定模式：跳过系统 CA 验证，改为手动比对指纹
		tlsCfg = &tls.Config{
			InsecureSkipVerify: true, // 禁用系统 CA 验证
			VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
				for _, raw := range rawCerts {
					cert, err := x509.ParseCertificate(raw)
					if err != nil {
						continue
					}
					sum := sha256.Sum256(cert.Raw)
					parts := make([]string, len(sum))
					for i, b := range sum {
						parts[i] = hex.EncodeToString([]byte{b})
					}
					got := strings.Join(parts, ":")
					if strings.EqualFold(got, fingerprint) {
						return nil // 指纹匹配，接受证书
					}
				}
				return fmt.Errorf("server certificate fingerprint mismatch\nExpected: %s", fingerprint)
			},
		}
	}

	transport := &http.Transport{
		TLSClientConfig:     tlsCfg,
		TLSHandshakeTimeout: 10 * time.Second,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   15 * time.Second,
	}, nil
}
