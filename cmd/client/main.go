package main

import (
	"context"
	"flag"
	"fmt"
	"isoguard/client/agent"
	clientcfg "isoguard/client/config"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const maxRestartBackoff = 2 * time.Minute

func main() {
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

	cfg, err := clientcfg.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		fmt.Fprintf(os.Stderr, "Create a config file at %s:\n\n", *configPath)
		fmt.Fprintln(os.Stderr, exampleConfig())
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		fmt.Printf("\n[isoguard] Received %s, shutting down...\n", sig)
		cancel()
	}()

	restartBackoff := time.Second
	for {
		exitCode := runAgent(ctx, cfg)
		if exitCode == 0 || ctx.Err() != nil {
			os.Exit(0)
		}

		fmt.Fprintf(os.Stderr, "[isoguard] Agent exited unexpectedly, restarting in %s...\n", restartBackoff)
		select {
		case <-ctx.Done():
			os.Exit(0)
		case <-time.After(restartBackoff):
		}
		restartBackoff = time.Duration(math.Min(float64(restartBackoff*2), float64(maxRestartBackoff)))
	}
}

func runAgent(ctx context.Context, cfg *clientcfg.ClientConfig) (exitCode int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "[isoguard] PANIC: %v\n", r)
			exitCode = 1
		}
	}()

	a, err := agent.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Init error: %v\n", err)
		return 1
	}

	if err := a.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "[isoguard] Error: %v\n", err)
		return 1
	}
	return 0
}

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
