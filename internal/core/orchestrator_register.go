//go:build linux

package core

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sort"
	"time"

	"isoguard/internal/model"
	"isoguard/internal/pkg/protocol"
	"isoguard/internal/pkg/utils"
	"isoguard/internal/pkg/wireguard"
)

// handleRegister handles client node registration requests.
//
// Flow:
//  1. Authenticate (API Key).
//  2. Ensure network group infrastructure exists (netns + wg interface + veth bridge).
//  3. Idempotently allocate virtual IP for the public key.
//  4. Ensure WireGuard peer is configured (restart-safe: always call AddPeer, idempotent).
//  5. Persist node info.
//  6. Return full connection config.
func (o *Orchestrator) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		o.writeError(w, http.StatusMethodNotAllowed, protocol.ErrBadRequest, "method not allowed")
		return
	}

	var req protocol.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		o.writeError(w, http.StatusBadRequest, protocol.ErrBadRequest, "invalid JSON payload")
		return
	}

	if req.APIKey != o.cfg.Server.APIKey {
		o.logger.Warn("Unauthorized registration attempt",
			"remote", r.RemoteAddr,
			"pubkey_prefix", utils.SafePrefix(req.PublicKey, 8),
		)
		o.writeError(w, http.StatusUnauthorized, protocol.ErrUnauthorized, "invalid API key")
		return
	}

	if req.PublicKey == "" {
		o.writeError(w, http.StatusBadRequest, protocol.ErrBadRequest, "public_key is required")
		return
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	gid := req.GroupID
	if gid == "" {
		gid = "default"
	}
	if err := utils.ValidateGroupID(gid); err != nil {
		o.writeError(w, http.StatusBadRequest, protocol.ErrBadRequest, fmt.Sprintf("invalid group_id: %v", err))
		return
	}

	ctx := r.Context()
	group, err := o.ensureGroupInfra(ctx, gid)
	if err != nil {
		o.logger.Error("Network infrastructure error", "group", gid, "error", err)
		o.writeError(w, http.StatusInternalServerError, protocol.ErrOrchestrationFailed, "network setup failed")
		return
	}

	virtualIP, isNew, err := o.allocateVirtualIP(gid, req.PublicKey, group.Subnet)
	if err != nil {
		o.logger.Error("Virtual IP allocation failed", "group", gid, "error", err)
		o.writeError(w, http.StatusServiceUnavailable, protocol.ErrOrchestrationFailed, "virtual ip pool exhausted")
		return
	}

	peerCfg := &wireguard.PeerConfig{
		PublicKey:           req.PublicKey,
		AllowedIPs:          []string{virtualIP + "/32"},
		Comment:             req.Name,
		PersistentKeepalive: o.cfg.Network.Keepalive,
	}
	if err := o.wgManager.AddPeer(ctx, group.Interface, peerCfg); err != nil {
		o.logger.Debug("AddPeer returned error (may already exist)", "error", err)
	}

	if isNew {
		owner := ipamOwnerKey(gid, req.PublicKey)
		node := &model.Node{
			ID:        fmt.Sprintf("node-%d", time.Now().UnixNano()),
			GroupID:   gid,
			Name:      req.Name,
			VirtualIP: virtualIP,
			PublicKey: req.PublicKey,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := o.store.AddNode(node); err != nil {
			o.ipAllocator.Release(group.Subnet, owner)
			o.logger.Error("Failed to add node to storage", "group", gid, "error", err)
			o.writeError(w, http.StatusInternalServerError, protocol.ErrInternalError, "failed to persist node")
			return
		}
		if err := o.store.Save(); err != nil {
			o.ipAllocator.Release(group.Subnet, owner)
			o.logger.Error("Failed to save storage after node registration", "group", gid, "error", err)
			o.writeError(w, http.StatusInternalServerError, protocol.ErrInternalError, "failed to persist registration")
			return
		}
		o.logger.Info("New node registered",
			"group", gid,
			"name", req.Name,
			"virtual_ip", virtualIP,
			"pubkey_prefix", utils.SafePrefix(req.PublicKey, 8),
		)
	} else {
		o.logger.Info("Existing node reconnected",
			"group", gid,
			"name", req.Name,
			"virtual_ip", virtualIP,
			"pubkey_prefix", utils.SafePrefix(req.PublicKey, 8),
		)
	}

	if net.ParseIP(o.publicIP) == nil {
		o.writeError(w, http.StatusServiceUnavailable, protocol.ErrInternalError, "server public IP unavailable")
		return
	}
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
		VirtualIP:       virtualIP + "/" + utils.SubnetMaskBits(group.Subnet),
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

// allocateVirtualIP finds existing IP for the public key or allocates a new one in the group.
// Returns (IP string, whether this is a new node, error).
func (o *Orchestrator) allocateVirtualIP(groupID, publicKey, subnet string) (string, bool, error) {
	owner := ipamOwnerKey(groupID, publicKey)
	if err := o.syncGroupIPAM(groupID, subnet); err != nil {
		return "", false, err
	}

	for _, n := range o.store.GetNodes() {
		if n.GroupID == groupID && n.PublicKey == publicKey {
			if err := o.ipAllocator.Reserve(subnet, owner, n.VirtualIP); err != nil {
				return "", false, err
			}
			return n.VirtualIP, false, nil
		}
	}

	newIP, isNew, err := o.ipAllocator.Acquire(subnet, owner)
	if err != nil {
		return "", false, err
	}
	return newIP, isNew, nil
}

func (o *Orchestrator) syncGroupIPAM(groupID, subnet string) error {
	nodes := o.store.GetNodes()
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].CreatedAt.Before(nodes[j].CreatedAt)
	})

	for _, n := range nodes {
		if n.GroupID != groupID || n.PublicKey == "" || n.VirtualIP == "" {
			continue
		}
		if err := o.ipAllocator.Reserve(subnet, ipamOwnerKey(n.GroupID, n.PublicKey), n.VirtualIP); err != nil {
			return fmt.Errorf("sync ipam lease for node %s failed: %w", n.ID, err)
		}
	}
	return nil
}

func (o *Orchestrator) bootstrapIPAMFromStore() {
	groups := o.store.GetGroups()
	groupSubnet := make(map[string]string, len(groups))
	for _, g := range groups {
		groupSubnet[g.ID] = g.Subnet
	}

	for _, n := range o.store.GetNodes() {
		if n.PublicKey == "" || n.VirtualIP == "" {
			continue
		}
		subnet := groupSubnet[n.GroupID]
		if subnet == "" {
			subnet = o.cfg.Network.DefaultSubnet
		}
		if err := o.ipAllocator.Reserve(subnet, ipamOwnerKey(n.GroupID, n.PublicKey), n.VirtualIP); err != nil {
			o.logger.Warn("Skip invalid IP lease while bootstrapping IPAM",
				"group", n.GroupID,
				"node", n.ID,
				"virtual_ip", n.VirtualIP,
				"error", err,
			)
		}
	}
}

func ipamOwnerKey(groupID, publicKey string) string {
	return groupID + "|" + publicKey
}

// writeError returns an error response as JSON.
func (o *Orchestrator) writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(protocol.ErrorResponse{Code: code, Message: message})
}
