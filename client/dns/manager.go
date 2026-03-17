package dns

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

const (
	localListenAddr = "127.0.0.1:53"

	upstreamTimeout = 5 * time.Second
)

type Manager struct {
	vpnDNS []string

	systemDNS []string

	searchDomains []string
	udpServer     *dns.Server
	tcpServer     *dns.Server
	mu            sync.Mutex
	running       bool
}

func NewManager(vpnDNS []string, searchDomains []string) *Manager {
	return &Manager{
		vpnDNS:        normalizeDNSAddrs(vpnDNS),
		searchDomains: normalizeDomains(searchDomains),
	}
}

func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return nil
	}

	sysDNS, err := readSystemDNS()
	if err != nil {

		sysDNS = []string{"8.8.8.8:53", "1.1.1.1:53"}
	}
	m.systemDNS = sysDNS

	mux := dns.NewServeMux()
	mux.HandleFunc(".", m.handleQuery)

	m.udpServer = &dns.Server{
		Addr:    localListenAddr,
		Net:     "udp",
		Handler: mux,
	}

	m.tcpServer = &dns.Server{
		Addr:    localListenAddr,
		Net:     "tcp",
		Handler: mux,
	}
	udpReady := make(chan error, 2)
	tcpReady := make(chan error, 2)
	m.udpServer.NotifyStartedFunc = func() { sendServerStatus(udpReady, nil) }
	m.tcpServer.NotifyStartedFunc = func() { sendServerStatus(tcpReady, nil) }
	go func() {
		if err := m.udpServer.ListenAndServe(); err != nil {
			sendServerStatus(udpReady, err)
		}
	}()
	go func() {
		if err := m.tcpServer.ListenAndServe(); err != nil {
			sendServerStatus(tcpReady, err)
		}
	}()

	if err := <-udpReady; err != nil {
		m.udpServer = nil
		m.tcpServer = nil
		return fmt.Errorf("start DNS UDP server: %w", err)
	}
	if err := <-tcpReady; err != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if m.udpServer != nil {
			_ = m.udpServer.ShutdownContext(ctx)
		}
		if m.tcpServer != nil {
			_ = m.tcpServer.ShutdownContext(ctx)
		}
		m.udpServer = nil
		m.tcpServer = nil
		return fmt.Errorf("start DNS TCP server: %w", err)
	}

	if err := setSystemDNS("127.0.0.1"); err != nil {

		fmt.Printf("[dns] WARNING: could not set system DNS: %v\n", err)
	}
	m.running = true
	return nil
}

func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running && m.udpServer == nil && m.tcpServer == nil {
		return nil
	}

	if len(m.systemDNS) > 0 {

		var hosts []string
		for _, addr := range m.systemDNS {
			h, _, err := net.SplitHostPort(addr)
			if err == nil {
				hosts = append(hosts, h)
			}
		}
		_ = restoreSystemDNS(hosts)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if m.udpServer != nil {
		_ = m.udpServer.ShutdownContext(ctx)
		m.udpServer = nil
	}
	if m.tcpServer != nil {
		_ = m.tcpServer.ShutdownContext(ctx)
		m.tcpServer = nil
	}
	m.running = false
	return nil
}

func sendServerStatus(ch chan error, err error) {
	select {
	case ch <- err:
	default:
	}
}

func (m *Manager) handleQuery(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) == 0 {
		dns.HandleFailed(w, r)
		return
	}
	qname := r.Question[0].Name

	upstream := m.selectUpstream(qname)

	resp, err := m.forward(r, upstream)
	if err != nil {

		fail := new(dns.Msg)
		fail.SetRcode(r, dns.RcodeServerFailure)
		_ = w.WriteMsg(fail)
		return
	}
	_ = w.WriteMsg(resp)
}

func (m *Manager) selectUpstream(qname string) []string {

	qnameLower := strings.ToLower(qname)
	for _, domain := range m.searchDomains {

		suffix := strings.ToLower(domain)
		if !strings.HasSuffix(suffix, ".") {
			suffix += "."
		}
		if strings.HasSuffix(qnameLower, suffix) || qnameLower == suffix {
			return m.vpnDNS
		}
	}

	return m.systemDNS
}

func (m *Manager) forward(r *dns.Msg, upstreams []string) (*dns.Msg, error) {
	c := &dns.Client{Timeout: upstreamTimeout}
	for _, upstream := range upstreams {
		resp, _, err := c.Exchange(r, upstream)
		if err == nil && resp != nil {
			return resp, nil
		}
	}
	return nil, fmt.Errorf("all upstreams failed for %s", r.Question[0].Name)
}

func normalizeDNSAddrs(addrs []string) []string {
	result := make([]string, 0, len(addrs))
	for _, addr := range addrs {
		if addr == "" {
			continue
		}
		if _, _, err := net.SplitHostPort(addr); err != nil {

			addr = net.JoinHostPort(addr, "53")
		}
		result = append(result, addr)
	}
	return result
}

func normalizeDomains(domains []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(domains))
	for _, d := range domains {
		d = strings.TrimSpace(d)
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		result = append(result, d)
	}
	return result
}
