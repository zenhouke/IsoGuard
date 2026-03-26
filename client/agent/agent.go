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
	clientcfg "isoguard/client/config"
	"isoguard/client/dns"
	"isoguard/client/tunnel"
	"isoguard/internal/pkg/protocol"
	"math"
	"net/http"
	"strings"
	"time"
)

const (
	clientVersion = "1.0.0"

	maxBackoff          = 60 * time.Second
	healthCheckInterval = 10 * time.Second
	handshakeTimeout    = 30 * time.Second
	disconnectConfirm   = 3
)

type Agent struct {
	cfg        *clientcfg.ClientConfig
	keyPair    *clientcfg.KeyPair
	tunnelMgr  tunnel.Manager
	dnsMgr     *dns.Manager
	httpClient *http.Client
}

func New(cfg *clientcfg.ClientConfig) (*Agent, error) {

	keyPair, err := clientcfg.LoadOrGenerateKeyPair(cfg.Client.StateDir)
	if err != nil {
		return nil, fmt.Errorf("keypair: %w", err)
	}

	tunMgr, err := tunnel.New()
	if err != nil {
		return nil, fmt.Errorf("tunnel manager: %w", err)
	}

	httpClient, err := buildHTTPClient(cfg.Server.CertFingerprint)
	if err != nil {
		return nil, fmt.Errorf("http client: %w", err)
	}
	return &Agent{
		cfg:        cfg,
		keyPair:    keyPair,
		tunnelMgr:  tunMgr,
		httpClient: httpClient,
	}, nil
}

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
			backoff = time.Duration(math.Min(float64(backoff*2), float64(maxBackoff)))
		}

		fmt.Printf("[isoguard] Registering with server...\n")
		serverCfg, err := a.register(ctx)
		if err != nil {
			fmt.Printf("[isoguard] Registration failed: %v\n", err)
			continue
		}
		fmt.Printf("[isoguard] Registered: VirtualIP=%s Endpoint=%s\n",
			serverCfg.VirtualIP, serverCfg.ServerEndpoint)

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

		_ = a.tunnelMgr.Teardown()
		if err := a.tunnelMgr.Setup(tunCfg); err != nil {
			fmt.Printf("[isoguard] Tunnel setup failed: %v\n", err)
			continue
		}
		fmt.Printf("[isoguard] Tunnel established on interface %s\n", a.cfg.Client.InterfaceName)

		a.dnsMgr = dns.NewManager(serverCfg.DNSServers, serverCfg.SearchDomains)
		if err := a.dnsMgr.Start(); err != nil {
			fmt.Printf("[isoguard] DNS proxy failed (VPN still active): %v\n", err)
		} else {
			fmt.Printf("[isoguard] DNS proxy started (split-DNS: %v)\n", serverCfg.SearchDomains)
		}

		disconnected := a.waitForDisconnect(ctx)

		if a.dnsMgr != nil {
			_ = a.dnsMgr.Stop()
			a.dnsMgr = nil
		}
		if !disconnected {
			return a.shutdown()
		}
		if err := a.tunnelMgr.Teardown(); err != nil {
			fmt.Printf("[isoguard] Teardown warning before reconnect: %v\n", err)
		}
		fmt.Printf("[isoguard] Tunnel disconnected, will reconnect...\n")
		backoff = time.Second
		attempt = 0
	}
}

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

func (a *Agent) waitForDisconnect(ctx context.Context) bool {
	fmt.Printf("[isoguard] Waiting for WireGuard handshake...\n")
	deadline := time.Now().Add(handshakeTimeout)
	handshakeOK := false
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(2 * time.Second):
		}
		if a.tunnelMgr.IsAlive() {
			fmt.Printf("[isoguard] Handshake successful, VPN is active!\n")
			handshakeOK = true
			break
		}
	}
	if !handshakeOK {
		fmt.Printf("[isoguard] Handshake timed out after %s, will reconnect\n", handshakeTimeout)
		return true
	}

	failCount := 0
	ticker := time.NewTicker(healthCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			if a.tunnelMgr.IsAlive() {
				failCount = 0
				continue
			}
			failCount++
			if failCount >= disconnectConfirm {
				return true
			}
			fmt.Printf("[isoguard] Health check failed (%d/%d), rechecking...\n",
				failCount, disconnectConfirm)
		}
	}
}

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

func buildHTTPClient(fingerprint string) (*http.Client, error) {
	var tlsCfg *tls.Config
	if fingerprint != "" {

		tlsCfg = &tls.Config{
			InsecureSkipVerify: true,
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
						return nil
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
