//go:build linux

package wireguard

import (
	"context"
	"net"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestUDPAddrString(t *testing.T) {
	t.Run("nil endpoint", func(t *testing.T) {
		if got := udpAddrString(nil); got != "" {
			t.Fatalf("expected empty string for nil endpoint, got %q", got)
		}
	})

	t.Run("non nil endpoint", func(t *testing.T) {
		addr := &net.UDPAddr{IP: net.ParseIP("192.0.2.10"), Port: 51820}
		if got := udpAddrString(addr); got != addr.String() {
			t.Fatalf("expected %q, got %q", addr.String(), got)
		}
	})
}

func TestShutdownReturnsQuicklyWithoutBackgroundWorkers(t *testing.T) {
	m := &manager{
		logger: zap.NewNop(),
	}

	start := time.Now()
	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}

	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("expected shutdown to return quickly, took %v", elapsed)
	}
}

func TestShutdownWaitsForBackgroundWorkers(t *testing.T) {
	m := &manager{
		logger: zap.NewNop(),
	}

	m.backgroundWg.Add(1)
	go func() {
		time.Sleep(100 * time.Millisecond)
		m.backgroundWg.Done()
	}()

	start := time.Now()
	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}

	elapsed := time.Since(start)
	if elapsed < 100*time.Millisecond {
		t.Fatalf("expected shutdown to wait for background workers, took %v", elapsed)
	}
	if elapsed > time.Second {
		t.Fatalf("shutdown waited too long for background workers: %v", elapsed)
	}
}
