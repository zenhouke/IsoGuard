//go:build linux

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"isoguard/internal/config"
	"isoguard/internal/core"
	"isoguard/internal/pkg/logger"
	"isoguard/internal/storage"
)

func main() {
	// 加载配置（文件 → 环境变量 → 默认值）
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	l := logger.New(cfg.Log.Level, cfg.Log.Format)
	l.Info("Starting IsoGuard server",
		"registration_port", cfg.Server.RegistrationPort,
		"wireguard_port", cfg.Network.WireguardPort,
	)

	// 初始化持久化存储
	store, err := storage.NewStorage(cfg.Storage.Path)
	if err != nil {
		l.Fatal("Failed to initialize storage", "error", err)
	}

	// 初始化编排器
	orchestrator, err := core.NewOrchestrator(cfg, store, l)
	if err != nil {
		l.Fatal("Failed to initialize orchestrator", "error", err)
	}

	// 启动 TLS 注册服务（后台运行）
	go func() {
		if err := orchestrator.Serve(); err != nil {
			l.Fatal("Registration service exited", "error", err)
		}
	}()

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	l.Info("Shutting down IsoGuard...")

	// 优雅关闭：先保存状态
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = ctx

	if err := store.Save(); err != nil {
		l.Error("Failed to save state on shutdown", "error", err)
	}

	l.Info("IsoGuard exited gracefully")
}
