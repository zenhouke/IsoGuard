// 企业对等网络配置 API（仅企业用户可用）

import { getCurrentUser } from '../auth/mockAuthService';

export interface PeerSite {
  id: string;
  name: string;
  description: string;
  publicIP: string;
  publicKey: string;
  allowedIPs: string[];
  endpoint: string;
  persistentKeepalive: number;
  status: 'connected' | 'disconnected' | 'error';
  lastHandshake?: string;
  transferRx: number; // 接收流量 (GB)
  transferTx: number; // 发送流量 (GB)
  latency?: number; // 延迟 (ms)
  createdAt: string;
  updatedAt: string;
}

export interface PeerNetworkConfig {
  localSiteIP: string;
  localPublicKey: string;
  localListenPort: number;
  sites: PeerSite[];
}

export interface PeerNetworkData {
  config: PeerNetworkConfig;
  stats: {
    totalSites: number;
    connectedSites: number;
    totalTraffic: number;
    averageLatency: number;
  };
}

export interface AddPeerSiteRequest {
  name: string;
  description: string;
  publicIP: string;
  publicKey: string;
  allowedIPs: string[];
  persistentKeepalive?: number;
}

// 模拟数据库
const mockPeerNetworkDatabase: Record<string, PeerNetworkData> = {
  'enterprise@example.com': {
    config: {
      localSiteIP: '203.0.113.100',
      localPublicKey: 'MainOffice1234567890PublicKey==',
      localListenPort: 51820,
      sites: [
        {
          id: 'peer_1',
          name: '北京分公司',
          description: '北京研发中心',
          publicIP: '203.0.113.101',
          publicKey: 'BeijingOffice1234567890Key==',
          allowedIPs: ['10.2.0.0/16'],
          endpoint: '203.0.113.101:51820',
          persistentKeepalive: 25,
          status: 'connected',
          lastHandshake: '2分钟前',
          transferRx: 125.8,
          transferTx: 98.3,
          latency: 12,
          createdAt: '2025-09-15',
          updatedAt: '2025-10-31 09:00',
        },
        {
          id: 'peer_2',
          name: '上海分公司',
          description: '上海销售中心',
          publicIP: '203.0.113.102',
          publicKey: 'ShanghaiOffice0987654321Key==',
          allowedIPs: ['10.3.0.0/16'],
          endpoint: '203.0.113.102:51820',
          persistentKeepalive: 25,
          status: 'connected',
          lastHandshake: '5分钟前',
          transferRx: 85.2,
          transferTx: 67.5,
          latency: 18,
          createdAt: '2025-09-20',
          updatedAt: '2025-10-31 08:55',
        },
        {
          id: 'peer_3',
          name: '深圳办事处',
          description: '深圳客户支持中心',
          publicIP: '203.0.113.103',
          publicKey: 'ShenzhenOffice5555666677Key==',
          allowedIPs: ['10.4.0.0/16'],
          endpoint: '203.0.113.103:51820',
          persistentKeepalive: 25,
          status: 'disconnected',
          lastHandshake: '2小时前',
          transferRx: 42.1,
          transferTx: 35.8,
          latency: 25,
          createdAt: '2025-10-01',
          updatedAt: '2025-10-31 07:00',
        },
      ],
    },
    stats: {
      totalSites: 3,
      connectedSites: 2,
      totalTraffic: 454.7,
      averageLatency: 15,
    },
  },
};

/**
 * 获取当前用户邮箱
 */
function getCurrentUserEmail(): string | null {
  if (typeof window === 'undefined') return null;
  const userStr = localStorage.getItem('user');
  if (!userStr) return null;
  try {
    const user = JSON.parse(userStr);
    return user.email;
  } catch {
    return null;
  }
}

/**
 * 检查是否为企业用户
 */
function isEnterpriseUser(): boolean {
  const currentUser = getCurrentUser();
  return currentUser?.userType === 'enterprise';
}

/**
 * 获取对等网络配置数据
 */
export async function getPeerNetworkData(): Promise<{
  success: boolean;
  data?: PeerNetworkData;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, Math.random() * 800 + 400));

  // 检查是否为企业用户
  if (!isEnterpriseUser()) {
    return { success: false, error: '此功能仅对企业用户开放' };
  }

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: '用户未登录' };
  }

  const data = mockPeerNetworkDatabase[email];
  if (!data) {
    return { success: false, error: '对等网络数据未找到' };
  }

  return { success: true, data };
}

/**
 * 添加对等站点
 */
export async function addPeerSite(
  request: AddPeerSiteRequest
): Promise<{ success: boolean; site?: PeerSite; error?: string }> {
  await new Promise((resolve) => setTimeout(resolve, Math.random() * 1000 + 500));

  if (!isEnterpriseUser()) {
    return { success: false, error: '此功能仅对企业用户开放' };
  }

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: '用户未登录' };
  }

  // 验证输入
  if (!request.name || request.name.length < 2) {
    return { success: false, error: '站点名称至少需要2个字符' };
  }

  if (!request.publicIP || !/^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(request.publicIP)) {
    return { success: false, error: '请输入有效的公网IP地址' };
  }

  if (!request.publicKey || request.publicKey.length < 20) {
    return { success: false, error: '请输入有效的公钥' };
  }

  if (!request.allowedIPs || request.allowedIPs.length === 0) {
    return { success: false, error: '请至少指定一个允许的IP段' };
  }

  // 创建新站点
  const newSite: PeerSite = {
    id: `peer_${Date.now()}`,
    name: request.name,
    description: request.description,
    publicIP: request.publicIP,
    publicKey: request.publicKey,
    allowedIPs: request.allowedIPs,
    endpoint: `${request.publicIP}:51820`,
    persistentKeepalive: request.persistentKeepalive || 25,
    status: 'disconnected',
    transferRx: 0,
    transferTx: 0,
    createdAt: new Date().toISOString().split('T')[0],
    updatedAt: new Date().toISOString().split('T')[0],
  };

  // 添加到数据库（模拟）
  const data = mockPeerNetworkDatabase[email];
  if (data) {
    data.config.sites.push(newSite);
    data.stats.totalSites += 1;
  }

  return { success: true, site: newSite };
}

/**
 * 删除对等站点
 */
export async function deletePeerSite(siteId: string): Promise<{ success: boolean; error?: string }> {
  await new Promise((resolve) => setTimeout(resolve, Math.random() * 800 + 300));

  if (!isEnterpriseUser()) {
    return { success: false, error: '此功能仅对企业用户开放' };
  }

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: '用户未登录' };
  }

  const data = mockPeerNetworkDatabase[email];
  if (!data) {
    return { success: false, error: '数据未找到' };
  }

  const siteIndex = data.config.sites.findIndex((s) => s.id === siteId);
  if (siteIndex === -1) {
    return { success: false, error: '站点未找到' };
  }

  // 删除站点
  const site = data.config.sites[siteIndex];
  data.config.sites.splice(siteIndex, 1);
  data.stats.totalSites -= 1;
  if (site.status === 'connected') {
    data.stats.connectedSites -= 1;
  }

  return { success: true };
}

/**
 * 测试连接
 */
export async function testPeerConnection(siteId: string): Promise<{
  success: boolean;
  latency?: number;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, Math.random() * 2000 + 1000));

  if (!isEnterpriseUser()) {
    return { success: false, error: '此功能仅对企业用户开放' };
  }

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: '用户未登录' };
  }

  const data = mockPeerNetworkDatabase[email];
  if (!data) {
    return { success: false, error: '数据未找到' };
  }

  const site = data.config.sites.find((s) => s.id === siteId);
  if (!site) {
    return { success: false, error: '站点未找到' };
  }

  // 模拟测试连接
  const latency = Math.floor(Math.random() * 50) + 10;
  site.status = 'connected';
  site.latency = latency;
  site.lastHandshake = '刚刚';

  if (site.status === 'connected') {
    data.stats.connectedSites += 1;
  }

  return { success: true, latency };
}

/**
 * 下载站点配置文件
 */
export async function downloadSiteConfig(siteId: string): Promise<{
  success: boolean;
  data?: Blob;
  filename?: string;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 500));

  if (!isEnterpriseUser()) {
    return { success: false, error: '此功能仅对企业用户开放' };
  }

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: '用户未登录' };
  }

  const data = mockPeerNetworkDatabase[email];
  if (!data) {
    return { success: false, error: '数据未找到' };
  }

  const site = data.config.sites.find((s) => s.id === siteId);
  if (!site) {
    return { success: false, error: '站点未找到' };
  }

  // 生成 WireGuard 配置文件
  const config = `[Interface]
# 站点名称: ${site.name}
# 描述: ${site.description}
PrivateKey = [请填入您的私钥]
Address = ${site.allowedIPs.join(', ')}
ListenPort = 51820

[Peer]
# 主站点
PublicKey = ${data.config.localPublicKey}
Endpoint = ${data.config.localSiteIP}:${data.config.localListenPort}
AllowedIPs = 10.1.0.0/16
PersistentKeepalive = ${site.persistentKeepalive}
`;

  const blob = new Blob([config], { type: 'text/plain' });
  const filename = `${site.name.replace(/\s+/g, '_')}_wg0.conf`;

  return { success: true, data: blob, filename };
}

/**
 * 生成公钥/私钥对（模拟）
 */
export async function generateKeyPair(): Promise<{
  success: boolean;
  privateKey?: string;
  publicKey?: string;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 300));

  // 生成模拟的密钥对
  const randomStr = () => {
    const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
    let result = '';
    for (let i = 0; i < 42; i++) {
      result += chars.charAt(Math.floor(Math.random() * chars.length));
    }
    return result + '=';
  };

  return {
    success: true,
    privateKey: randomStr(),
    publicKey: randomStr(),
  };
}

