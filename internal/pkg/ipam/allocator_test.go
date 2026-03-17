package ipam

import (
	"fmt"
	"sync"
	"testing"
)

func TestAllocatorAcquireIdempotentAndReuseAfterRelease(t *testing.T) {
	a := NewAllocator()
	subnet := "10.10.1.0/24"

	ip1, isNew, err := a.Acquire(subnet, "g1|pk1")
	if err != nil {
		t.Fatalf("Acquire failed: %v", err)
	}
	if !isNew {
		t.Fatalf("expected new lease")
	}
	if ip1 != "10.10.1.2" {
		t.Fatalf("expected first ip 10.10.1.2, got %s", ip1)
	}

	again, isNew, err := a.Acquire(subnet, "g1|pk1")
	if err != nil {
		t.Fatalf("Acquire second time failed: %v", err)
	}
	if isNew {
		t.Fatalf("expected existing lease")
	}
	if again != ip1 {
		t.Fatalf("expected same ip %s, got %s", ip1, again)
	}

	ip2, _, err := a.Acquire(subnet, "g1|pk2")
	if err != nil {
		t.Fatalf("Acquire pk2 failed: %v", err)
	}
	if ip2 != "10.10.1.3" {
		t.Fatalf("expected second ip 10.10.1.3, got %s", ip2)
	}

	a.Release(subnet, "g1|pk1")

	ip3, _, err := a.Acquire(subnet, "g1|pk3")
	if err != nil {
		t.Fatalf("Acquire pk3 failed: %v", err)
	}
	if ip3 != "10.10.1.2" {
		t.Fatalf("expected recycled ip 10.10.1.2, got %s", ip3)
	}
}

func TestAllocatorExhaustion(t *testing.T) {
	a := NewAllocator()
	subnet := "10.0.0.0/30"

	// /30 only has .0 network, .1 gateway reserved, .2 allocatable, .3 broadcast.
	ip, isNew, err := a.Acquire(subnet, "owner-1")
	if err != nil {
		t.Fatalf("Acquire failed: %v", err)
	}
	if !isNew || ip != "10.0.0.2" {
		t.Fatalf("unexpected first allocation: %s new=%v", ip, isNew)
	}

	if _, _, err := a.Acquire(subnet, "owner-2"); err == nil {
		t.Fatalf("expected exhaustion error")
	}
}

func TestAllocatorConcurrentUnique(t *testing.T) {
	a := NewAllocator()
	subnet := "10.99.0.0/24"

	const workers = 64
	results := make(chan string, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ip, _, err := a.Acquire(subnet, fmt.Sprintf("owner-%d", i))
			if err != nil {
				errs <- err
				return
			}
			results <- ip
		}(i)
	}

	wg.Wait()
	close(results)
	close(errs)

	for err := range errs {
		t.Fatalf("unexpected acquire error: %v", err)
	}

	seen := make(map[string]struct{})
	for ip := range results {
		if _, exists := seen[ip]; exists {
			t.Fatalf("duplicate ip allocated: %s", ip)
		}
		seen[ip] = struct{}{}
	}
	if len(seen) != workers {
		t.Fatalf("expected %d unique ips, got %d", workers, len(seen))
	}
}

func TestAllocatorReserveValidation(t *testing.T) {
	a := NewAllocator()
	subnet := "10.10.2.0/24"

	if err := a.Reserve(subnet, "g1|pk1", "10.10.2.20"); err != nil {
		t.Fatalf("Reserve failed: %v", err)
	}

	if err := a.Reserve(subnet, "g1|pk1", "10.10.2.20"); err != nil {
		t.Fatalf("idempotent Reserve failed: %v", err)
	}

	if err := a.Reserve(subnet, "g1|pk2", "10.10.2.20"); err == nil {
		t.Fatalf("expected conflict on duplicate IP")
	}

	if err := a.Reserve(subnet, "g1|pk3", "10.10.2.1"); err == nil {
		t.Fatalf("expected reserved gateway conflict")
	}

	if err := a.Reserve(subnet, "g1|pk4", "10.10.3.2"); err == nil {
		t.Fatalf("expected out-of-range error")
	}
}
