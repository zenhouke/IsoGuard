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
	"isoguard/internal/storage"
	"isoguard/pkg/logger"
)

func main() {
	// 初始化配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化日志
	l := logger.New(cfg.Log.Level, cfg.Log.Format)

	// 初始化持久化存储
	store, err := storage.NewStorage(cfg.Storage.Path)
	if err != nil {
		l.Fatal("Failed to initialize storage", "error", err)
	}

	// 初始化编排器 (这是现在的核心逻辑)
	orchestrator, err := core.NewOrchestrator(cfg, store, l)
	if err != nil {
		l.Fatal("Failed to initialize orchestrator", "error", err)
	}

	// 启动注册监听服务
	go func() {
		l.Info("Starting IsoGuard Orchestrator...", "port", cfg.Server.Port)
		if err := orchestrator.ServeRegistrationHTTP(); err != nil {
			l.Fatal("Orchestrator listener stopped", "error", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	l.Info("Shutting down IsoGuard...")

	// 优雅关闭前保存数据
	if err := store.Save(); err != nil {
		l.Error("Failed to save state on shutdown", "error", err)
	}

	// 这里可以添加清理网络接口的逻辑
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = ctx

	l.Info("IsoGuard exited safely")
}
