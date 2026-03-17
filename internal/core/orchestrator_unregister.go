//go:build linux

package core

import (
	"encoding/json"
	"net/http"

	"isoguard/internal/pkg/protocol"
	"isoguard/internal/pkg/utils"
)

// handleUnregister removes a node lease and releases its virtual IP.
func (o *Orchestrator) handleUnregister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		o.writeError(w, http.StatusMethodNotAllowed, protocol.ErrBadRequest, "method not allowed")
		return
	}

	var req protocol.UnregisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		o.writeError(w, http.StatusBadRequest, protocol.ErrBadRequest, "invalid JSON payload")
		return
	}
	if req.APIKey != o.cfg.Server.APIKey {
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
		o.writeError(w, http.StatusBadRequest, protocol.ErrBadRequest, "invalid group_id")
		return
	}

	groupSubnet := ""
	groupInterface := ""
	for _, g := range o.store.GetGroups() {
		if g.ID == gid {
			groupSubnet = g.Subnet
			groupInterface = g.Interface
			break
		}
	}
	if groupSubnet == "" {
		o.writeError(w, http.StatusNotFound, protocol.ErrBadRequest, "group not found")
		return
	}

	removed, found, err := o.store.DeleteNodeByGroupAndPublicKey(gid, req.PublicKey)
	if err != nil {
		o.logger.Error("Failed to delete node from storage", "group", gid, "error", err)
		o.writeError(w, http.StatusInternalServerError, protocol.ErrInternalError, "failed to persist unregistration")
		return
	}

	resp := protocol.UnregisterResponse{Removed: found}
	if found {
		o.ipAllocator.Release(groupSubnet, ipamOwnerKey(gid, req.PublicKey))
		resp.ReleasedIP = removed.VirtualIP

		if o.wgManager != nil && groupInterface != "" {
			if err := o.wgManager.RemovePeer(r.Context(), groupInterface, req.PublicKey); err != nil {
				o.logger.Debug("RemovePeer returned error during unregister", "group", gid, "error", err)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
