//go:build linux

package core

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"sync"
	"time"

	"isoguard/internal/config"
	"isoguard/internal/pkg/ipam"
	"isoguard/internal/pkg/logger"
	"isoguard/internal/pkg/resource"
	"isoguard/internal/pkg/routing"
	"isoguard/internal/pkg/veth"
	"isoguard/internal/pkg/wireguard"
	"isoguard/internal/storage"

	"go.uber.org/zap"
)

// Orchestrator is core of the server
//   - receive client registration request (TLS)
//   - for each network group, automatically create isolated network environment (netns + WireGuard + veth)
//   - assign virtual IP to each node and configure WireGuard Peer
//   - send complete connection configuration to client (IP, DNS, endpoint, etc.)
type Orchestrator struct {
	cfg    *config.Config
	store  *storage.Storage
	logger logger.Logger
	mu     sync.Mutex

	// cached public IP (detected once at startup)
	publicIP string

	// sub managers
	wgManager        wireguard.Manager
	vethManager      veth.VethManager
	routeManager     routing.NamespaceRouteManager
	forwardManager   routing.ForwardManager
	httpServer       *http.Server
	resourceRegistry *resource.Registry
	ipAllocator      *ipam.Allocator
}

// NewOrchestrator initialize orchestrator, detect public IP at startup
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

	vethMgr, err := veth.NewVethManager(veth.DefaultManagerOptions())
	if err != nil {
		return nil, fmt.Errorf("veth manager init failed: %w", err)
	}
	routeMgr, err := routing.NewNamespaceRouteManager(zlog)
	if err != nil {
		return nil, fmt.Errorf("route manager init failed: %w", err)
	}
	forwardMgr, err := routing.NewForwardManager(zlog)
	if err != nil {
		return nil, fmt.Errorf("forward manager init failed: %w", err)
	}

	o := &Orchestrator{
		cfg:              cfg,
		store:            store,
		logger:           log,
		wgManager:        wgMgr,
		vethManager:      vethMgr,
		routeManager:     routeMgr,
		forwardManager:   forwardMgr,
		resourceRegistry: resource.NewRegistry(),
		ipAllocator:      ipam.NewAllocator(),
	}
	o.bootstrapIPAMFromStore()
	o.registerResourcesFromStore()

	// detect and cache public IP at startup
	o.publicIP, err = o.resolvePublicIP()
	if err != nil {
		return nil, err
	}
	log.Info("Detected public IP", "ip", o.publicIP)

	return o, nil
}

// Serve starts the TLS registration service (blocking) and initializes WireGuard and veth subsystems.
func (o *Orchestrator) Serve() error {
	ctx := context.Background()
	if err := o.wgManager.Start(ctx); err != nil {
		return fmt.Errorf("wireguard manager start failed: %w", err)
	}
	if err := o.vethManager.Start(ctx); err != nil {
		_ = o.wgManager.Stop(ctx)
		return fmt.Errorf("veth manager start failed: %w", err)
	}

	// Enable kernel IP forwarding.
	if err := o.forwardManager.EnableIPv4Forward(); err != nil {
		o.logger.Warn("Failed to enable IPv4 forwarding", "error", err)
	}

	// Ensure TLS certificate is ready.
	tlsCert, fingerprint, err := o.ensureTLSCert()
	if err != nil {
		return fmt.Errorf("TLS setup failed: %w", err)
	}
	if fingerprint != "" {
		o.logger.Info("TLS certificate fingerprint (paste into client cert_fingerprint)", "fingerprint", fingerprint)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/register", o.handleRegister)
	mux.HandleFunc("/unregister", o.handleUnregister)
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
	o.mu.Lock()
	o.httpServer = server
	o.mu.Unlock()

	o.logger.Info("IsoGuard registration service ready",
		"addr", addr,
		"wireguard_base_port", o.cfg.Network.WireguardPort,
	)

	// ListenAndServeTLS with empty cert file args; certificate is taken from TLSConfig.
	err = server.ListenAndServeTLS("", "")
	o.mu.Lock()
	o.httpServer = nil
	o.mu.Unlock()
	return err
}
