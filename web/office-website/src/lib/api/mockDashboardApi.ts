// 模拟 Dashboard API

import { getUserType, type UserType } from '../auth/mockAuthService';

export interface CurrentPlan {
  name: string;
  status: 'active' | 'expired' | 'suspended';
  userType: UserType;
  companyName?: string;
  employeeCount?: number;
}

export interface BandwidthUsage {
  used: number;
  total: number;
  remaining: number;
  daysLeft: number;
}

export interface DeviceInfo {
  active: number;
  total: number;
}

export interface UsageData {
  bandwidth: BandwidthUsage;
  currentSpeed: number;
  maxSpeed: number;
  devices: DeviceInfo;
}

export interface ConnectionStatus {
  connected: boolean;
  latency: number;
}

export interface MonthlyCost {
  amount: number;
  overage: number;
}

export interface TrafficTrendData {
  day: string;
  traffic: number;
}

export interface DashboardData {
  currentPlan: CurrentPlan;
  usageData: UsageData;
  exitIP: string;
  connectionStatus: ConnectionStatus;
  monthlyCost: MonthlyCost;
  trafficTrend: TrafficTrendData[];
}

// 模拟数据库
const mockDashboardDatabase: Record<string, DashboardData> = {
  'test@example.com': {
    currentPlan: {
      name: '标准版',
      status: 'active',
      userType: 'personal',
    },
    usageData: {
      bandwidth: {
        used: 65.5,
        total: 100,
        remaining: 34.5,
        daysLeft: 12,
      },
      currentSpeed: 23,
      maxSpeed: 50,
      devices: {
        active: 2,
        total: 3,
      },
    },
    exitIP: '203.0.113.10',
    connectionStatus: {
      connected: true,
      latency: 18,
    },
    monthlyCost: {
      amount: 9.99,
      overage: 0,
    },
    trafficTrend: [
      { day: '10-25', traffic: 8.5 },
      { day: '10-26', traffic: 9.2 },
      { day: '10-27', traffic: 10.1 },
      { day: '10-28', traffic: 8.8 },
      { day: '10-29', traffic: 11.5 },
      { day: '10-30', traffic: 9.7 },
      { day: '10-31', traffic: 7.7 },
    ],
  },
  'enterprise@example.com': {
    currentPlan: {
      name: '企业专业版',
      status: 'active',
      userType: 'enterprise',
      companyName: 'TechCorp Inc.',
      employeeCount: 50,
    },
    usageData: {
      bandwidth: {
        used: 850.5,
        total: 2500,
        remaining: 1649.5,
        daysLeft: 12,
      },
      currentSpeed: 150,
      maxSpeed: 500,
      devices: {
        active: 35,
        total: 50,
      },
    },
    exitIP: '203.0.113.100',
    connectionStatus: {
      connected: true,
      latency: 12,
    },
    monthlyCost: {
      amount: 299.99,
      overage: 0,
    },
    trafficTrend: [
      { day: '10-25', traffic: 120.5 },
      { day: '10-26', traffic: 115.2 },
      { day: '10-27', traffic: 130.1 },
      { day: '10-28', traffic: 118.8 },
      { day: '10-29', traffic: 140.5 },
      { day: '10-30', traffic: 125.7 },
      { day: '10-31', traffic: 100.7 },
    ],
  },
};

/**
 * 获取当前用户邮箱（从 localStorage）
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
 * 获取 Dashboard 数据
 */
export async function getDashboardData(): Promise<{
  success: boolean;
  data?: DashboardData;
  error?: string;
}> {
  // 模拟网络延迟
  await new Promise((resolve) => setTimeout(resolve, 600));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const dashboardData = mockDashboardDatabase[email];
  if (!dashboardData) {
    return {
      success: false,
      error: 'Dashboard data not found',
    };
  }

  return {
    success: true,
    data: dashboardData,
  };
}

/**
 * 获取实时带宽使用情况
 */
export async function getCurrentBandwidth(): Promise<{
  success: boolean;
  data?: { currentSpeed: number; maxSpeed: number };
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 300));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const dashboardData = mockDashboardDatabase[email];
  if (!dashboardData) {
    return {
      success: false,
      error: 'Data not found',
    };
  }

  // 模拟实时数据变化
  const currentSpeed = dashboardData.usageData.currentSpeed + Math.random() * 5 - 2.5;

  return {
    success: true,
    data: {
      currentSpeed: Math.max(0, Math.round(currentSpeed * 10) / 10),
      maxSpeed: dashboardData.usageData.maxSpeed,
    },
  };
}

/**
 * 获取连接状态
 */
export async function getConnectionStatus(): Promise<{
  success: boolean;
  data?: ConnectionStatus;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 200));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const dashboardData = mockDashboardDatabase[email];
  if (!dashboardData) {
    return {
      success: false,
      error: 'Data not found',
    };
  }

  // 模拟延迟变化
  const latency = dashboardData.connectionStatus.latency + Math.random() * 10 - 5;

  return {
    success: true,
    data: {
      connected: dashboardData.connectionStatus.connected,
      latency: Math.max(1, Math.round(latency)),
    },
  };
}

/**
 * 获取流量趋势数据（支持不同时间范围）
 */
export async function getTrafficTrend(
  range: '7days' | '30days' | '90days' = '7days'
): Promise<{
  success: boolean;
  data?: TrafficTrendData[];
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 400));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const dashboardData = mockDashboardDatabase[email];
  if (!dashboardData) {
    return {
      success: false,
      error: 'Data not found',
    };
  }

  // 根据范围生成不同的数据
  let trendData: TrafficTrendData[] = [];

  if (range === '7days') {
    trendData = dashboardData.trafficTrend;
  } else if (range === '30days') {
    // 生成 30 天的模拟数据
    for (let i = 29; i >= 0; i--) {
      const date = new Date();
      date.setDate(date.getDate() - i);
      const day = `${date.getMonth() + 1}-${date.getDate()}`;
      const traffic = 5 + Math.random() * 8;
      trendData.push({ day, traffic: Math.round(traffic * 10) / 10 });
    }
  } else if (range === '90days') {
    // 生成 90 天的模拟数据（每周一个点）
    for (let i = 12; i >= 0; i--) {
      const date = new Date();
      date.setDate(date.getDate() - i * 7);
      const day = `${date.getMonth() + 1}-${date.getDate()}`;
      const traffic = 40 + Math.random() * 30;
      trendData.push({ day, traffic: Math.round(traffic * 10) / 10 });
    }
  }

  return {
    success: true,
    data: trendData,
  };
}

/**
 * 下载配置文件
 */
export async function downloadConfig(): Promise<{
  success: boolean;
  data?: Blob;
  filename?: string;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  // 生成 WireGuard 配置文件内容
  const configContent = `[Interface]
PrivateKey = ${btoa(email).slice(0, 44)}
Address = 10.0.0.2/24
DNS = 1.1.1.1, 8.8.8.8

[Peer]
PublicKey = ${btoa('server-key').slice(0, 44)}
Endpoint = vpn.example.com:51820
AllowedIPs = 0.0.0.0/0
PersistentKeepalive = 25
`;

  const blob = new Blob([configContent], { type: 'text/plain' });
  const filename = `wireguard-${email.split('@')[0]}.conf`;

  return {
    success: true,
    data: blob,
    filename,
  };
}

/**
 * 重置密钥
 */
export async function resetKey(): Promise<{
  success: boolean;
  newPublicKey?: string;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 800));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  // 生成新的公钥（模拟）
  const newPublicKey = btoa(`${email}-${Date.now()}`).slice(0, 44);

  return {
    success: true,
    newPublicKey,
  };
}

