// 模拟网络 API

export interface Device {
  id: string;
  name: string;
  type: 'desktop' | 'mobile' | 'tablet' | 'other';
  os: string;
  ipAddress: string;
  lastConnected: string;
  status: 'online' | 'offline';
  trafficUsed: number;
  publicKey: string;
}

export interface NetworkNode {
  id: string;
  name: string;
  location: string;
  country: string;
  latency: number;
  load: number;
  status: 'online' | 'maintenance' | 'offline';
}

export interface ConnectionLog {
  id: string;
  timestamp: string;
  device: string;
  action: 'connected' | 'disconnected';
  duration?: string;
  trafficUsed?: number;
  ipAddress: string;
}

export interface NetworkStats {
  totalDevices: number;
  onlineDevices: number;
  totalTraffic: number;
  uploadTraffic: number;
  downloadTraffic: number;
  averageLatency: number;
}

export interface NetworkData {
  devices: Device[];
  nodes: NetworkNode[];
  connectionLogs: ConnectionLog[];
  stats: NetworkStats;
  currentNode: string;
}

// 模拟数据库
const mockNetworkDatabase: Record<string, NetworkData> = {
  'test@example.com': {
    devices: [
      {
        id: 'dev_1',
        name: 'MacBook Pro',
        type: 'desktop',
        os: 'macOS 14.0',
        ipAddress: '10.0.0.2',
        lastConnected: '5分钟前',
        status: 'online',
        trafficUsed: 45.2,
        publicKey: 'AbCdEfGh1234567890==',
      },
      {
        id: 'dev_2',
        name: 'iPhone 13',
        type: 'mobile',
        os: 'iOS 17.0',
        ipAddress: '10.0.0.3',
        lastConnected: '2小时前',
        status: 'offline',
        trafficUsed: 20.3,
        publicKey: 'XyZaBcDe0987654321==',
      },
      {
        id: 'dev_3',
        name: 'Windows PC',
        type: 'desktop',
        os: 'Windows 11',
        ipAddress: '10.0.0.4',
        lastConnected: '昨天',
        status: 'offline',
        trafficUsed: 30.0,
        publicKey: 'QwErTyUi5678901234==',
      },
    ],
    nodes: [
      {
        id: 'node_1',
        name: '北京节点',
        location: '北京, 中国',
        country: 'CN',
        latency: 18,
        load: 45,
        status: 'online',
      },
      {
        id: 'node_2',
        name: '上海节点',
        location: '上海, 中国',
        country: 'CN',
        latency: 25,
        load: 62,
        status: 'online',
      },
      {
        id: 'node_3',
        name: '东京节点',
        location: '东京, 日本',
        country: 'JP',
        latency: 68,
        load: 38,
        status: 'online',
      },
      {
        id: 'node_4',
        name: '新加坡节点',
        location: '新加坡',
        country: 'SG',
        latency: 85,
        load: 71,
        status: 'online',
      },
      {
        id: 'node_5',
        name: '洛杉矶节点',
        location: '洛杉矶, 美国',
        country: 'US',
        latency: 150,
        load: 20,
        status: 'maintenance',
      },
    ],
    connectionLogs: [
      {
        id: 'log_1',
        timestamp: '2025-10-31 09:15',
        device: 'MacBook Pro',
        action: 'connected',
        duration: '2小时15分',
        trafficUsed: 3.8,
        ipAddress: '10.0.0.2',
      },
      {
        id: 'log_2',
        timestamp: '2025-10-30 14:20',
        device: 'iPhone 13',
        action: 'disconnected',
        duration: '4小时25分',
        trafficUsed: 2.3,
        ipAddress: '10.0.0.3',
      },
      {
        id: 'log_3',
        timestamp: '2025-10-30 08:30',
        device: 'Windows PC',
        action: 'connected',
        duration: '5小时30分',
        trafficUsed: 5.2,
        ipAddress: '10.0.0.4',
      },
    ],
    stats: {
      totalDevices: 3,
      onlineDevices: 1,
      totalTraffic: 95.5,
      uploadTraffic: 15.2,
      downloadTraffic: 80.3,
      averageLatency: 18,
    },
    currentNode: 'node_1',
  },
  'enterprise@example.com': {
    devices: [
      {
        id: 'dev_ent_1',
        name: '办公室主服务器',
        type: 'desktop',
        os: 'Ubuntu Server 22.04',
        ipAddress: '10.1.0.2',
        lastConnected: '1分钟前',
        status: 'online',
        trafficUsed: 250.5,
        publicKey: 'EntServ1234567890==',
      },
      {
        id: 'dev_ent_2',
        name: '会议室电脑',
        type: 'desktop',
        os: 'Windows 11 Pro',
        ipAddress: '10.1.0.3',
        lastConnected: '10分钟前',
        status: 'online',
        trafficUsed: 120.8,
        publicKey: 'MeetRoom0987654321==',
      },
      {
        id: 'dev_ent_3',
        name: '研发部网关',
        type: 'other',
        os: 'CentOS 8',
        ipAddress: '10.1.0.4',
        lastConnected: '5分钟前',
        status: 'online',
        trafficUsed: 480.2,
        publicKey: 'DevGateway1234567==',
      },
    ],
    nodes: [
      {
        id: 'node_1',
        name: '北京节点',
        location: '北京, 中国',
        country: 'CN',
        latency: 15,
        load: 35,
        status: 'online',
      },
      {
        id: 'node_2',
        name: '上海节点',
        location: '上海, 中国',
        country: 'CN',
        latency: 22,
        load: 48,
        status: 'online',
      },
      {
        id: 'node_3',
        name: '深圳节点',
        location: '深圳, 中国',
        country: 'CN',
        latency: 28,
        load: 42,
        status: 'online',
      },
      {
        id: 'node_4',
        name: '东京节点',
        location: '东京, 日本',
        country: 'JP',
        latency: 65,
        load: 30,
        status: 'online',
      },
      {
        id: 'node_5',
        name: '新加坡节点',
        location: '新加坡',
        country: 'SG',
        latency: 82,
        load: 55,
        status: 'online',
      },
    ],
    connectionLogs: [
      {
        id: 'log_ent_1',
        timestamp: '2025-10-31 09:00',
        device: '办公室主服务器',
        action: 'connected',
        duration: '持续在线',
        trafficUsed: 250.5,
        ipAddress: '10.1.0.2',
      },
      {
        id: 'log_ent_2',
        timestamp: '2025-10-31 08:50',
        device: '会议室电脑',
        action: 'connected',
        duration: '持续在线',
        trafficUsed: 120.8,
        ipAddress: '10.1.0.3',
      },
      {
        id: 'log_ent_3',
        timestamp: '2025-10-31 08:45',
        device: '研发部网关',
        action: 'connected',
        duration: '持续在线',
        trafficUsed: 480.2,
        ipAddress: '10.1.0.4',
      },
    ],
    stats: {
      totalDevices: 50,
      onlineDevices: 35,
      totalTraffic: 850.5,
      uploadTraffic: 280.2,
      downloadTraffic: 570.3,
      averageLatency: 15,
    },
    currentNode: 'node_1',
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
 * 获取网络数据
 */
export async function getNetworkData(): Promise<{
  success: boolean;
  data?: NetworkData;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 600));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const networkData = mockNetworkDatabase[email];
  if (!networkData) {
    return { success: false, error: 'Network data not found' };
  }

  return { success: true, data: networkData };
}

/**
 * 添加设备
 */
export async function addDevice(deviceData: {
  name: string;
  type: Device['type'];
  os: string;
}): Promise<{
  success: boolean;
  data?: Device;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 1000));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const networkData = mockNetworkDatabase[email];
  if (!networkData) {
    return { success: false, error: 'Network data not found' };
  }

  const newDevice: Device = {
    ...deviceData,
    id: `dev_${Date.now()}`,
    ipAddress: `10.0.0.${networkData.devices.length + 2}`,
    lastConnected: '刚刚',
    status: 'online',
    trafficUsed: 0,
    publicKey: btoa(`${deviceData.name}-${Date.now()}`).slice(0, 20) + '==',
  };

  networkData.devices.push(newDevice);

  return { success: true, data: newDevice };
}

/**
 * 删除设备
 */
export async function deleteDevice(deviceId: string): Promise<{
  success: boolean;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const networkData = mockNetworkDatabase[email];
  if (!networkData) {
    return { success: false, error: 'Network data not found' };
  }

  const index = networkData.devices.findIndex((dev) => dev.id === deviceId);
  if (index === -1) {
    return { success: false, error: 'Device not found' };
  }

  networkData.devices.splice(index, 1);

  return { success: true };
}

/**
 * 切换节点
 */
export async function switchNode(nodeId: string): Promise<{
  success: boolean;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 1200));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const networkData = mockNetworkDatabase[email];
  if (!networkData) {
    return { success: false, error: 'Network data not found' };
  }

  const node = networkData.nodes.find((n) => n.id === nodeId);
  if (!node) {
    return { success: false, error: 'Node not found' };
  }

  if (node.status !== 'online') {
    return { success: false, error: 'Node is not available' };
  }

  networkData.currentNode = nodeId;

  return { success: true };
}

/**
 * 下载设备配置
 */
export async function downloadDeviceConfig(deviceId: string): Promise<{
  success: boolean;
  data?: Blob;
  filename?: string;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const networkData = mockNetworkDatabase[email];
  if (!networkData) {
    return { success: false, error: 'Network data not found' };
  }

  const device = networkData.devices.find((dev) => dev.id === deviceId);
  if (!device) {
    return { success: false, error: 'Device not found' };
  }

  const configContent = `[Interface]
PrivateKey = ${device.publicKey}
Address = ${device.ipAddress}/24
DNS = 1.1.1.1, 8.8.8.8

[Peer]
PublicKey = ServerPublicKey==
Endpoint = vpn.example.com:51820
AllowedIPs = 0.0.0.0/0
PersistentKeepalive = 25
`;

  const blob = new Blob([configContent], { type: 'text/plain' });
  const filename = `${device.name.replace(/\s+/g, '-').toLowerCase()}.conf`;

  return { success: true, data: blob, filename };
}

