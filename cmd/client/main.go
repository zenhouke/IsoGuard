package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"isoguard/client/agent"
	clientcfg "isoguard/client/config"
)

func main() {
	// ── 命令行参数 ────────────────────────────────────────────────────
	var (
		configPath = flag.String("config", clientcfg.DefaultConfigPath(),
			"Path to client config file (TOML)")
		showVersion = flag.Bool("version", false, "Show version and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("isoguard-client v1.0.0")
		os.Exit(0)
	}

	// ── 加载配置 ──────────────────────────────────────────────────────
	cfg, err := clientcfg.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		fmt.Fprintf(os.Stderr, "Create a config file at %s:\n\n", *configPath)
		fmt.Fprintln(os.Stderr, exampleConfig())
		os.Exit(1)
	}

	// ── 初始化 Agent ──────────────────────────────────────────────────
	a, err := agent.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Init error: %v\n", err)
		os.Exit(1)
	}

	// ── 信号处理（优雅退出）──────────────────────────────────────────
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		fmt.Printf("\n[isoguard] Received %s, shutting down...\n", sig)
		cancel()
	}()

	// ── 启动主循环（阻塞）────────────────────────────────────────────
	if err := a.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// exampleConfig 返回最小配置文件示例（用于错误提示）
func exampleConfig() string {
	return `[server]
endpoint         = "YOUR_SERVER_IP:8443"
api_key          = "your-api-key"
group            = "default"
cert_fingerprint = ""   # paste fingerprint from server startup log

[client]
name = "my-device"
`
}
