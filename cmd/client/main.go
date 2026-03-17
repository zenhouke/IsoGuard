package main

import (
	"context"
	"flag"
	"fmt"
	"isoguard/client/agent"
	clientcfg "isoguard/client/config"
	"os"
	"os/signal"
	"syscall"
)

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

	a, err := agent.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Init error: %v\n", err)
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

	if err := a.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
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
