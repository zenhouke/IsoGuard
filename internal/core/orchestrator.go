package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"isoguard/internal/config"
	"isoguard/internal/model"
	"isoguard/internal/storage"
	"isoguard/pkg/logger"
	"isoguard/pkg/routing"
	"isoguard/pkg/veth"
	"isoguard/pkg/wireguard"

	"go.uber.org/zap"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// Orchestrator 核心网络编排引擎
type Orchestrator struct {
	cfg    *config.Config
	store  *storage.Storage
	logger logger.Logger
	mu     sync.Mutex

	// 管理组件
	wgManager    wireguard.Manager
	vethManager  veth.VethManager
	routeManager routing.NamespaceRouteManager
}

// NewOrchestrator 创建编排器
func NewOrchestrator(cfg *config.Config, store *storage.Storage, log logger.Logger) (*Orchestrator, error) {
	// 桥接 zap 供内部库引用
	zlog, _ := zap.NewProduction()
	if cfg.Log.Level == "debug" {
		zlog, _ = zap.NewDevelopment()
	}

	wgMgr, err := wireguard.NewManager(&wireguard.ManagerOptions{
		LogLevel:  cfg.Log.Level,
		ConfigDir: cfg.Network.WireguardConfigDir,
	})
	if err != nil {
		return nil, fmt.Errorf("wg init failed: %w", err)
	}

	vethMgr, _ := veth.NewVethManager(veth.DefaultManagerOptions())
	routeMgr, _ := routing.NewNamespaceRouteManager(zlog)

	return &Orchestrator{
		cfg:          cfg,
		store:        store,
		logger:       log,
		wgManager:    wgMgr,
		vethManager:  vethMgr,
		routeManager: routeMgr,
	}, nil
}

// NodeRegisterRequest 注册报文
type NodeRegisterRequest struct {
	GroupID   string `json:"group_id"`   // 网络组 ID
	PublicKey string `json:"public_key"` // 节点 WireGuard 公钥
	Name      string `json:"name"`       // 节点显示名称
}

// NodeRegisterResponse 注册响应 (客户端配置凭据)
type NodeRegisterResponse struct {
	ServerPublicKey string `json:"server_public_key"`
	ServerEndpoint  string `json:"server_endpoint"`
	VirtualIP       string `json:"virtual_ip"`
	SubnetMask      string `json:"subnet_mask"`
	AllowedIPs      string `json:"allowed_ips"`
}

// ServeRegistrationHTTP 启动处理客户端入网请求的极简 HTTP 服务器
func (o *Orchestrator) ServeRegistrationHTTP() error {
	ctx := context.Background()
	_ = o.wgManager.Start(ctx)
	_ = o.vethManager.Start(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("/register", o.handleRegister)

	o.logger.Info("Registration service status: READY", "listen", o.cfg.Server.Port)
	return http.ListenAndServe(fmt.Sprintf(":%d", o.cfg.Server.Port), mux)
}

func (o *Orchestrator) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. 静态密钥校验 (最小化安全)
	if r.Header.Get("X-API-KEY") != o.cfg.Server.APIKey {
		o.logger.Warn("Unauthorized registration attempt", "remote", r.RemoteAddr)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req NodeRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	// 2. 调度逻辑加锁
	o.mu.Lock()
	defer o.mu.Unlock()

	ctx := r.Context()
	gid := req.GroupID
	if gid == "" {
		gid = "default"
	}

	// 3. 确保网络基础设施 (隔离环境)
	group, err := o.ensureGroupInfra(ctx, gid)
	if err != nil {
		o.logger.Error("Network infrastructure failure", "group", gid, "error", err)
		http.Error(w, "Orchestration failure", http.StatusInternalServerError)
		return
	}

	// 4. IP 分配 (幂等: 如果该公钥已存在, 返回之前的 IP)
	var virtualIP string
	for _, n := range o.store.GetNodes() {
		if n.PublicKey == req.PublicKey && n.GroupID == gid {
			virtualIP = n.VirtualIP
			break
		}
	}

	if virtualIP == "" {
		// 分配下一个 IP (跳过 .1)
		nodesInGroup := 0
		for _, n := range o.store.GetNodes() {
			if n.GroupID == gid {
				nodesInGroup++
			}
		}
		virtualIP = fmt.Sprintf("10.10.1.%d", nodesInGroup+2)

		// 5. 将节点注册为 Peer
		peerCfg := &wireguard.PeerConfig{
			PublicKey:  req.PublicKey,
			AllowedIPs: []string{virtualIP + "/32"},
			Comment:    req.Name,
		}
		if err := o.wgManager.AddPeer(ctx, group.Interface, peerCfg); err != nil {
			o.logger.Error("Peer addition failed", "peer", req.PublicKey, "error", err)
			http.Error(w, "WireGuard configuration failure", http.StatusInternalServerError)
			return
		}

		// 6. 持久化
		node := &model.Node{
			ID:        fmt.Sprintf("node-%d", time.Now().UnixNano()),
			GroupID:   gid,
			Name:      req.Name,
			VirtualIP: virtualIP,
			PublicKey: req.PublicKey,
			CreatedAt: time.Now(),
		}
		o.store.AddNode(node)
		o.store.Save()
	}

	// 7. 返回集群配置信息
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(NodeRegisterResponse{
		ServerPublicKey: group.PublicKey,
		ServerEndpoint:  fmt.Sprintf("%s:%d", o.detectPublicIP(), group.ListenPort),
		VirtualIP:       virtualIP,
		SubnetMask:      "255.255.255.0",
		AllowedIPs:      group.Subnet,
	})
}

// ensureGroupInfra 组自动隔离逻辑
func (o *Orchestrator) ensureGroupInfra(ctx context.Context, groupID string) (*model.Group, error) {
	// 查找当前存储
	var group *model.Group
	for _, g := range o.store.GetGroups() {
		if g.ID == groupID {
			group = &g
			break
		}
	}

	nsName := "isoguard-" + groupID
	ifaceName := "wg-" + groupID

	// 1. 检视内核命名空间
	nsMgr := o.wgManager.GetNamespaceManager()
	if ok, _ := nsMgr.NamespaceExists(nsName); !ok {
		if err := nsMgr.CreateNamespace(nsName); err != nil {
			return nil, err
		}
	}

	// 2. 检查 Veth 桥接 (HOST <-> NS)
	// 每次新组增加桥接地址段，避免冲突
	groupCount := len(o.store.GetGroups())
	if group == nil {
		bridgeHostIP := fmt.Sprintf("10.200.%d.1/24", groupCount+1)
		bridgeNSIP := fmt.Sprintf("10.200.%d.2/24", groupCount+1)

		vethCfg := &veth.VethPairConfig{
			Name1: "isoh-v-" + groupID,
			Name2: "ison-v-" + groupID,
			Interface1: &veth.VethInterfaceConfig{
				IPAddresses: []string{bridgeHostIP},
				Up:          true,
			},
			Interface2: &veth.VethInterfaceConfig{
				Namespace:   nsName,
				IPAddresses: []string{bridgeNSIP},
				Up:          true,
			},
		}
		if _, err := o.vethManager.CreateVethPair(ctx, vethCfg); err != nil {
			o.logger.Warn("Veth setup skipped or partial", "group", groupID, "error", err)
		}
	}

	// 3. 构建 WireGuard 实例 (如果持久化中没有)
	if group == nil {
		priv, _ := wgtypes.GeneratePrivateKey()
		group = &model.Group{
			ID:         groupID,
			Subnet:     "10.10.1.0/24", // 默认子网
			Interface:  ifaceName,
			PrivateKey: priv.String(),
			PublicKey:  priv.PublicKey().String(),
			ListenPort: 51820 + groupCount, // 自动偏置端口
			CreatedAt:  time.Now(),
		}

		wgCfg := &wireguard.DeviceConfig{
			Name:       ifaceName,
			Namespace:  nsName,
			PrivateKey: group.PrivateKey,
			ListenPort: group.ListenPort,
			Address:    []string{"10.10.1.1/24"}, // 网关 IP
		}
		if _, err := o.wgManager.CreateDevice(ctx, wgCfg); err != nil {
			return nil, fmt.Errorf("wg creation failure: %w", err)
		}

		o.store.AddGroup(group)
		o.store.Save()
	}

	return group, nil
}

func (o *Orchestrator) detectPublicIP() string {
	// 这里可以替换为动态检测逻辑，例如请求 ipecho.net
	if o.cfg.Server.PublicIP != "" {
		return o.cfg.Server.PublicIP
	}
	// 模拟检测
	return "YOUR_CLOUD_PUBLIC_IP"
}
