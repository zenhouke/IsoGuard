//go:build linux

package core

import (
	"context"
	"errors"
	"fmt"
	"isoguard/internal/pkg/utils"
	"net/http"
)

// Shutdown stops serving traffic and cleans up kernel-side resources.
func (o *Orchestrator) Shutdown(ctx context.Context) error {
	var shutdownErr error

	o.mu.Lock()
	httpServer := o.httpServer
	o.mu.Unlock()

	if httpServer != nil {
		if err := httpServer.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			shutdownErr = errors.Join(shutdownErr, fmt.Errorf("http shutdown failed: %w", err))
		}
	}

	if err := o.resourceRegistry.Cleanup(ctx); err != nil {
		shutdownErr = errors.Join(shutdownErr, fmt.Errorf("resource registry cleanup failed: %w", err))
	}

	if outInterface := utils.GetDefaultRouteInterface(); outInterface != "" {
		if err := o.forwardManager.DisableNAT(o.cfg.Network.DefaultSubnet, outInterface); err != nil {
			o.logger.Warn("Failed to disable NAT during shutdown", "subnet", o.cfg.Network.DefaultSubnet, "interface", outInterface, "error", err)
		}
	}

	if err := o.vethManager.Cleanup(ctx); err != nil {
		o.logger.Warn("Veth cleanup failed during shutdown", "error", err)
	}
	if err := o.vethManager.Stop(ctx); err != nil {
		shutdownErr = errors.Join(shutdownErr, fmt.Errorf("veth manager stop failed: %w", err))
	}
	if err := o.wgManager.Shutdown(ctx); err != nil {
		shutdownErr = errors.Join(shutdownErr, fmt.Errorf("wireguard manager shutdown failed: %w", err))
	}

	return shutdownErr
}
