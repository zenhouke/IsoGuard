//go:build linux

package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"isoguard/internal/config"
	"isoguard/internal/model"
	"isoguard/internal/pkg/ipam"
	"isoguard/internal/pkg/logger"
	"isoguard/internal/pkg/protocol"
	"isoguard/internal/storage"
)

func newTestStore(t *testing.T) *storage.Storage {
	t.Helper()
	storePath := filepath.Join(t.TempDir(), "data.json")
	s, err := storage.NewStorage(storePath)
	if err != nil {
		t.Fatalf("failed to create storage: %v", err)
	}
	return s
}

func newTestOrchestrator(t *testing.T) *Orchestrator {
	t.Helper()
	return &Orchestrator{
		cfg: &config.Config{
			Server:  config.ServerConfig{APIKey: "test-key", PublicIP: "203.0.113.10"},
			Network: config.NetworkConfig{DefaultSubnet: "10.10.1.0/24"},
		},
		store:       newTestStore(t),
		logger:      logger.New("error", "json"),
		publicIP:    "203.0.113.10",
		ipAllocator: ipam.NewAllocator(),
	}
}

func TestAllocateVirtualIP(t *testing.T) {
	o := newTestOrchestrator(t)
	now := time.Now()

	_ = o.store.AddNode(&model.Node{ID: "n1", GroupID: "g1", PublicKey: "pk1", VirtualIP: "10.10.1.9", CreatedAt: now, UpdatedAt: now})
	_ = o.store.AddNode(&model.Node{ID: "n2", GroupID: "g1", PublicKey: "pk2", VirtualIP: "10.10.1.2", CreatedAt: now, UpdatedAt: now})
	_ = o.store.AddNode(&model.Node{ID: "n3", GroupID: "other", PublicKey: "pkx", VirtualIP: "10.10.1.3", CreatedAt: now, UpdatedAt: now})

	ip, isNew, err := o.allocateVirtualIP("g1", "pk1", "10.10.1.0/24")
	if err != nil {
		t.Fatalf("unexpected allocation error: %v", err)
	}
	if isNew {
		t.Fatalf("expected existing node, got new")
	}
	if ip != "10.10.1.9" {
		t.Fatalf("expected existing ip 10.10.1.9, got %s", ip)
	}

	ip, isNew, err = o.allocateVirtualIP("g1", "pk3", "10.10.1.0/24")
	if err != nil {
		t.Fatalf("unexpected allocation error: %v", err)
	}
	if !isNew {
		t.Fatalf("expected new node allocation")
	}
	if ip != "10.10.1.3" {
		t.Fatalf("expected first free ip 10.10.1.3, got %s", ip)
	}
}

func TestAllocateVirtualIPExhausted(t *testing.T) {
	o := newTestOrchestrator(t)
	now := time.Now()

	for host := 2; host <= 254; host++ {
		_ = o.store.AddNode(&model.Node{
			ID:        "n",
			GroupID:   "g1",
			PublicKey: fmt.Sprintf("pk-%d", host),
			VirtualIP: fmt.Sprintf("10.10.1.%d", host),
			CreatedAt: now,
			UpdatedAt: now,
		})
	}

	_, _, err := o.allocateVirtualIP("g1", "newpk", "10.10.1.0/24")
	if err == nil {
		t.Fatalf("expected allocation exhaustion error")
	}
}

func TestResolvePublicIPFromConfig(t *testing.T) {
	o := newTestOrchestrator(t)
	o.cfg.Server.PublicIP = "198.51.100.5"

	ip, err := o.resolvePublicIP()
	if err != nil {
		t.Fatalf("resolvePublicIP returned error: %v", err)
	}
	if ip != "198.51.100.5" {
		t.Fatalf("expected configured ip, got %s", ip)
	}
}

func TestResolvePublicIPInvalidConfig(t *testing.T) {
	o := newTestOrchestrator(t)
	o.cfg.Server.PublicIP = "not-an-ip"

	if _, err := o.resolvePublicIP(); err == nil {
		t.Fatalf("expected invalid public_ip error")
	}
}

func TestHandleRegisterMethodNotAllowed(t *testing.T) {
	o := newTestOrchestrator(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/register", nil)

	o.handleRegister(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}

	var errResp protocol.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if errResp.Code != protocol.ErrBadRequest {
		t.Fatalf("expected error code %s, got %s", protocol.ErrBadRequest, errResp.Code)
	}
}

func TestHandleRegisterUnauthorized(t *testing.T) {
	o := newTestOrchestrator(t)
	rec := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"api_key":"wrong","public_key":"abc"}`)
	req := httptest.NewRequest(http.MethodPost, "/register", body)

	o.handleRegister(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	var errResp protocol.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if errResp.Code != protocol.ErrUnauthorized {
		t.Fatalf("expected error code %s, got %s", protocol.ErrUnauthorized, errResp.Code)
	}
}

func TestHandleUnregisterMethodNotAllowed(t *testing.T) {
	o := newTestOrchestrator(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/unregister", nil)

	o.handleUnregister(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
	}
}

func TestHandleUnregisterUnauthorized(t *testing.T) {
	o := newTestOrchestrator(t)
	rec := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"api_key":"wrong","group_id":"g1","public_key":"pk1"}`)
	req := httptest.NewRequest(http.MethodPost, "/unregister", body)

	o.handleUnregister(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestHandleUnregisterReleasesIP(t *testing.T) {
	o := newTestOrchestrator(t)
	now := time.Now()

	_ = o.store.AddGroup(&model.Group{ID: "g1", Subnet: "10.10.1.0/24", Interface: ""})
	_ = o.store.AddNode(&model.Node{ID: "n1", GroupID: "g1", PublicKey: "pk1", VirtualIP: "10.10.1.2", CreatedAt: now, UpdatedAt: now})
	if err := o.store.Save(); err != nil {
		t.Fatalf("failed to save test data: %v", err)
	}

	if err := o.ipAllocator.Reserve("10.10.1.0/24", ipamOwnerKey("g1", "pk1"), "10.10.1.2"); err != nil {
		t.Fatalf("failed to seed ipam: %v", err)
	}

	rec := httptest.NewRecorder()
	body := bytes.NewBufferString(`{"api_key":"test-key","group_id":"g1","public_key":"pk1"}`)
	req := httptest.NewRequest(http.MethodPost, "/unregister", body)
	o.handleUnregister(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp protocol.UnregisterResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !resp.Removed {
		t.Fatalf("expected removed=true")
	}
	if resp.ReleasedIP != "10.10.1.2" {
		t.Fatalf("expected released_ip=10.10.1.2, got %s", resp.ReleasedIP)
	}

	nodes := o.store.GetNodes()
	if len(nodes) != 0 {
		t.Fatalf("expected node removed from store, got %d nodes", len(nodes))
	}

	ip, isNew, err := o.allocateVirtualIP("g1", "pk2", "10.10.1.0/24")
	if err != nil {
		t.Fatalf("allocateVirtualIP after unregister failed: %v", err)
	}
	if !isNew {
		t.Fatalf("expected new allocation")
	}
	if ip != "10.10.1.2" {
		t.Fatalf("expected recycled ip 10.10.1.2, got %s", ip)
	}
}
