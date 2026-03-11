// Package dns 提供客户端本地 DNS 进程管理。
//
// 架构：
//
//	客户端程序
//	  └── DNS Manager
//	       ├── 启动本地 DNS 代理（127.0.0.1:53, TCP+UDP）
//	       ├── Split-DNS 路由规则：
//	       │     - 匹配 search_domains → 转发至 VPN DNS
//	       │     - 其余查询 → 转发至系统原始 DNS
//	       └── 平台相关的系统 DNS 配置（resolv.conf / scutil / netsh）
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
	// localListenAddr 本地 DNS 代理监听地址
	localListenAddr = "127.0.0.1:53"
	// upstreamTimeout DNS 上游查询超时
	upstreamTimeout = 5 * time.Second
)

// Manager 本地 DNS 进程管理器
type Manager struct {
	// VPN DNS 服务器列表（来自服务端下发）
	vpnDNS []string
	// 系统原始 DNS 服务器列表（DNS Manager 启动前备份）
	systemDNS []string
	// Split-DNS 匹配的域名后缀（来自服务端下发的 search_domains）
	searchDomains []string

	udpServer *dns.Server
	tcpServer *dns.Server
	mu        sync.Mutex
	running   bool
}

// NewManager 创建 DNS 管理器
//
//   - vpnDNS:       VPN DNS 服务器列表（如 ["10.10.1.1", "8.8.8.8"]），来自服务端下发
//   - searchDomains: Split-DNS 匹配的域名后缀（如 ["vpn.internal"]），来自服务端下发
func NewManager(vpnDNS []string, searchDomains []string) *Manager {
	return &Manager{
		vpnDNS:        normalizeDNSAddrs(vpnDNS),
		searchDomains: normalizeDomains(searchDomains),
	}
}

// Start 启动本地 DNS 代理：
//  1. 读取并备份系统当前 DNS 配置
//  2. 启动本地 UDP+TCP DNS 服务（127.0.0.1:53）
//  3. 将系统 DNS 指向 127.0.0.1
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		return nil
	}

	// 1. 备份系统 DNS
	sysDNS, err := readSystemDNS()
	if err != nil {
		// 无法读取系统 DNS，使用安全兜底（公共 DNS）
		sysDNS = []string{"8.8.8.8:53", "1.1.1.1:53"}
	}
	m.systemDNS = sysDNS

	// 2. 创建 DNS 请求处理器
	mux := dns.NewServeMux()
	mux.HandleFunc(".", m.handleQuery)

	// 3. 启动 UDP DNS 服务
	m.udpServer = &dns.Server{
		Addr:    localListenAddr,
		Net:     "udp",
		Handler: mux,
	}
	// 4. 启动 TCP DNS 服务（部分系统/查询会使用 TCP）
	m.tcpServer = &dns.Server{
		Addr:    localListenAddr,
		Net:     "tcp",
		Handler: mux,
	}

	udpReady := make(chan error, 1)
	tcpReady := make(chan error, 1)

	m.udpServer.NotifyStartedFunc = func() { udpReady <- nil }
	m.tcpServer.NotifyStartedFunc = func() { tcpReady <- nil }

	go func() {
		if err := m.udpServer.ListenAndServe(); err != nil {
			udpReady <- err
		}
	}()
	go func() {
		if err := m.tcpServer.ListenAndServe(); err != nil {
			tcpReady <- err
		}
	}()

	// 等待两个服务器就绪
	if err := <-udpReady; err != nil {
		return fmt.Errorf("start DNS UDP server: %w", err)
	}
	if err := <-tcpReady; err != nil {
		return fmt.Errorf("start DNS TCP server: %w", err)
	}

	// 5. 将系统 DNS 配置指向本地代理
	if err := setSystemDNS("127.0.0.1"); err != nil {
		// DNS 设置失败不阻断连接，VPN 仍然可用
		fmt.Printf("[dns] WARNING: could not set system DNS: %v\n", err)
	}

	m.running = true
	return nil
}

// Stop 停止本地 DNS 代理并恢复系统 DNS 配置
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return nil
	}

	// 先恢复系统 DNS
	if len(m.systemDNS) > 0 {
		// 从 "host:port" 中提取 host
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
	}
	if m.tcpServer != nil {
		_ = m.tcpServer.ShutdownContext(ctx)
	}

	m.running = false
	return nil
}

// handleQuery 处理 DNS 查询请求（Split-DNS 路由核心逻辑）
func (m *Manager) handleQuery(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) == 0 {
		dns.HandleFailed(w, r)
		return
	}

	qname := r.Question[0].Name // DNS 查询域名（以 "." 结尾）

	// Split-DNS：决定使用 VPN DNS 还是系统 DNS
	upstream := m.selectUpstream(qname)

	// 转发查询到上游
	resp, err := m.forward(r, upstream)
	if err != nil {
		// 上游失败，返回 SERVFAIL
		fail := new(dns.Msg)
		fail.SetRcode(r, dns.RcodeServerFailure)
		_ = w.WriteMsg(fail)
		return
	}

	_ = w.WriteMsg(resp)
}

// selectUpstream 根据域名选择上游 DNS 服务器列表
// 匹配 search_domains → VPN DNS；其余 → 系统原始 DNS
func (m *Manager) selectUpstream(qname string) []string {
	// 将域名转为小写后匹配
	qnameLower := strings.ToLower(qname)

	for _, domain := range m.searchDomains {
		// 域名后缀匹配（例如 "vpn.internal." 匹配 "svc.vpn.internal."）
		suffix := strings.ToLower(domain)
		if !strings.HasSuffix(suffix, ".") {
			suffix += "."
		}
		if strings.HasSuffix(qnameLower, suffix) || qnameLower == suffix {
			return m.vpnDNS
		}
	}

	// 无匹配 → 使用系统原始 DNS
	return m.systemDNS
}

// forward 将 DNS 请求转发至上游服务器列表（依次尝试，首个成功即返回）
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

// normalizeDNSAddrs 将 DNS 服务器地址标准化为 "host:53" 格式
func normalizeDNSAddrs(addrs []string) []string {
	result := make([]string, 0, len(addrs))
	for _, addr := range addrs {
		if addr == "" {
			continue
		}
		if _, _, err := net.SplitHostPort(addr); err != nil {
			// 没有端口，补充 :53
			addr = net.JoinHostPort(addr, "53")
		}
		result = append(result, addr)
	}
	return result
}

// normalizeDomains 清理域名列表（去空、去重）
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
