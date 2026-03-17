//go:build linux

package main

import (
	"context"
	"errors"
	"isoguard/internal/config"
	"isoguard/internal/core"
	"isoguard/internal/pkg/logger"
	"isoguard/internal/storage"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	l := logger.New(cfg.Log.Level, cfg.Log.Format)
	l.Info("Starting IsoGuard server",
		"registration_port", cfg.Server.RegistrationPort,
		"wireguard_port", cfg.Network.WireguardPort,
	)
	if cfg.Server.APIKey == "isoguard-change-me-in-production" {
		l.Warn("Server is using default API key; set server.api_key before production use")
	}

	store, err := storage.NewStorage(cfg.Storage.Path)
	if err != nil {
		l.Fatal("Failed to initialize storage", "error", err)
	}

	orchestrator, err := core.NewOrchestrator(cfg, store, l)
	if err != nil {
		l.Fatal("Failed to initialize orchestrator", "error", err)
	}

	go func() {
		if err := orchestrator.Serve(); err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				return
			}
			l.Fatal("Registration service exited", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	l.Info("Shutting down IsoGuard...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := orchestrator.Shutdown(ctx); err != nil {
		l.Error("Failed to shutdown orchestrator cleanly", "error", err)
	}
	if err := store.Save(); err != nil {
		l.Error("Failed to save state on shutdown", "error", err)
	}
	l.Info("IsoGuard exited gracefully")
}
