package ipam

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
)

// Allocator manages per-subnet IPv4 lease pools with owner-based idempotent allocation.
type Allocator struct {
	mu    sync.Mutex
	pools map[string]*pool
}

type pool struct {
	subnet    string
	start     uint32
	end       uint32
	ownerToIP map[string]uint32
	ipToOwner map[uint32]string
}

// NewAllocator creates an empty allocator.
func NewAllocator() *Allocator {
	return &Allocator{pools: make(map[string]*pool)}
}

// Acquire returns an existing IP for owner or allocates a new available IP from subnet.
// isNew indicates whether a new lease was created.
func (a *Allocator) Acquire(subnet, owner string) (ip string, isNew bool, err error) {
	if owner == "" {
		return "", false, fmt.Errorf("owner is required")
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	p, err := a.getOrCreatePoolLocked(subnet)
	if err != nil {
		return "", false, err
	}

	if leased, ok := p.ownerToIP[owner]; ok {
		return uint32ToIP(leased).String(), false, nil
	}

	candidate, ok := p.findFreeLocked()
	if !ok {
		return "", false, fmt.Errorf("subnet %s has no available addresses", p.subnet)
	}

	p.ownerToIP[owner] = candidate
	p.ipToOwner[candidate] = owner
	return uint32ToIP(candidate).String(), true, nil
}

// Reserve binds an existing owner->IP lease into subnet.
// It is idempotent for identical owner/IP pairs.
func (a *Allocator) Reserve(subnet, owner, ip string) error {
	if owner == "" {
		return fmt.Errorf("owner is required")
	}

	parsed := net.ParseIP(ip)
	if parsed == nil || parsed.To4() == nil {
		return fmt.Errorf("invalid ipv4 address: %s", ip)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	p, err := a.getOrCreatePoolLocked(subnet)
	if err != nil {
		return err
	}

	target := ipToUint32(parsed)
	if target < p.start || target > p.end {
		return fmt.Errorf("ip %s outside allocatable range for subnet %s", ip, p.subnet)
	}

	if existing, ok := p.ownerToIP[owner]; ok {
		if existing == target {
			return nil
		}
		return fmt.Errorf("owner %s already reserved with %s in subnet %s", owner, uint32ToIP(existing), p.subnet)
	}

	if existingOwner, ok := p.ipToOwner[target]; ok && existingOwner != owner {
		return fmt.Errorf("ip %s already reserved by %s in subnet %s", ip, existingOwner, p.subnet)
	}

	p.ownerToIP[owner] = target
	p.ipToOwner[target] = owner
	return nil
}

// Release removes owner lease from subnet. Missing leases are ignored.
func (a *Allocator) Release(subnet, owner string) {
	if owner == "" {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	p, err := a.getOrCreatePoolLocked(subnet)
	if err != nil {
		return
	}

	ip, ok := p.ownerToIP[owner]
	if !ok {
		return
	}
	delete(p.ownerToIP, owner)
	delete(p.ipToOwner, ip)
}

func (a *Allocator) getOrCreatePoolLocked(subnet string) (*pool, error) {
	_, ipNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return nil, fmt.Errorf("invalid subnet %s: %w", subnet, err)
	}

	ipv4 := ipNet.IP.To4()
	if ipv4 == nil {
		return nil, fmt.Errorf("only ipv4 subnet supported: %s", subnet)
	}

	canonical := (&net.IPNet{IP: ipv4.Mask(ipNet.Mask), Mask: ipNet.Mask}).String()
	if p, ok := a.pools[canonical]; ok {
		return p, nil
	}

	maskBits, totalBits := ipNet.Mask.Size()
	if totalBits != 32 {
		return nil, fmt.Errorf("only ipv4 subnet supported: %s", subnet)
	}

	network := ipToUint32(ipv4.Mask(ipNet.Mask))
	hostBits := 32 - maskBits
	if hostBits <= 1 {
		return nil, fmt.Errorf("subnet %s has no allocatable host addresses", canonical)
	}
	broadcast := network | (1<<hostBits - 1)

	// Reserve network(.0), gateway(.1) and broadcast(last).
	start := network + 2
	end := broadcast - 1
	if start > end {
		return nil, fmt.Errorf("subnet %s has no allocatable host addresses", canonical)
	}

	p := &pool{
		subnet:    canonical,
		start:     start,
		end:       end,
		ownerToIP: make(map[string]uint32),
		ipToOwner: make(map[uint32]string),
	}
	a.pools[canonical] = p
	return p, nil
}

func (p *pool) findFreeLocked() (uint32, bool) {
	if len(p.ipToOwner) >= int(p.end-p.start+1) {
		return 0, false
	}

	for candidate := p.start; candidate <= p.end; candidate++ {
		if _, used := p.ipToOwner[candidate]; !used {
			return candidate, true
		}
	}

	return 0, false
}

func ipToUint32(ip net.IP) uint32 {
	return binary.BigEndian.Uint32(ip.To4())
}

func uint32ToIP(v uint32) net.IP {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, v)
	return net.IP(buf)
}
