// Mock API 数据

export interface Plan {
  id: string;
  name: string;
  price: number;
  billingPeriod: 'monthly' | 'yearly';
  popular?: boolean;
  features: {
    traffic: string;
    bandwidth: string;
    ip: string;
    devices: string;
    support: string[];
  };
  extraFeatures?: string[];
}

export interface UsageStats {
  traffic: {
    used: number;
    total: number;
    unit: string;
  };
  bandwidth: {
    current: number;
    max: number;
    unit: string;
  };
  devices: {
    online: number;
    total: number;
  };
}

// 套餐数据
export const plans: Plan[] = [
  {
    id: 'free',
    name: '免费版',
    price: 0,
    billingPeriod: 'monthly',
    features: {
      traffic: '5GB/月',
      bandwidth: '5Mbps',
      ip: '共享',
      devices: '1台',
      support: ['基础支持', '社区论坛'],
    },
  },
  {
    id: 'standard',
    name: '标准版',
    price: 9.99,
    billingPeriod: 'monthly',
    popular: true,
    features: {
      traffic: '100GB/月',
      bandwidth: '50Mbps',
      ip: '独立',
      devices: '3台',
      support: ['邮件支持', '独立IP', '多设备'],
    },
  },
  {
    id: 'pro',
    name: '专业版',
    price: 29.99,
    billingPeriod: 'monthly',
    features: {
      traffic: '无限',
      bandwidth: '不限速',
      ip: '多地域独立',
      devices: '10台',
      support: ['优先支持', '电话支持', '专属客服', 'API访问'],
    },
  },
  {
    id: 'enterprise',
    name: '企业版',
    price: 0,
    billingPeriod: 'monthly',
    features: {
      traffic: '定制',
      bandwidth: '专线带宽',
      ip: '企业互通',
      devices: '无限制',
      support: ['7x24支持', '专线接入', '定制开发', 'SLA保障'],
    },
  },
];

// 企业套餐
export const enterprisePlans: Plan[] = [
  {
    id: 'enterprise-standard',
    name: '企业标准版',
    price: 49.99,
    billingPeriod: 'monthly',
    features: {
      traffic: '人均500GB',
      bandwidth: '100Mbps',
      ip: '共享出口IP',
      devices: '5-20人',
      support: ['企业互通', '统一管理', '使用报告'],
    },
  },
  {
    id: 'enterprise-pro',
    name: '企业专业版',
    price: 299.99,
    billingPeriod: 'monthly',
    features: {
      traffic: '无限',
      bandwidth: '不限速',
      ip: '独立出口IP',
      devices: '20-50人',
      support: ['企业互通', '安全审计', '专属支持', 'API访问'],
    },
  },
  {
    id: 'enterprise-custom',
    name: '企业定制版',
    price: 0,
    billingPeriod: 'monthly',
    features: {
      traffic: '定制',
      bandwidth: '定制',
      ip: '定制',
      devices: '50人起',
      support: ['全部功能', '专线接入', '定制开发', 'SLA保障', '7x24支持'],
    },
  },
];

// 使用量统计（模拟）
export const mockUsageStats: UsageStats = {
  traffic: {
    used: 65.5,
    total: 100,
    unit: 'GB',
  },
  bandwidth: {
    current: 23,
    max: 50,
    unit: 'Mbps',
  },
  devices: {
    online: 2,
    total: 3,
  },
};

// 账单历史（模拟）
export interface Invoice {
  id: string;
  date: string;
  description: string;
  amount: number;
  status: 'paid' | 'pending' | 'failed';
}

export const mockInvoices: Invoice[] = [
  {
    id: 'inv-001',
    date: '2025-11-01',
    description: '标准版月费',
    amount: 10.99,
    status: 'paid',
  },
  {
    id: 'inv-002',
    date: '2025-10-01',
    description: '标准版月费',
    amount: 10.99,
    status: 'paid',
  },
  {
    id: 'inv-003',
    date: '2025-09-01',
    description: '标准版月费',
    amount: 10.99,
    status: 'paid',
  },
  {
    id: 'inv-004',
    date: '2025-08-01',
    description: '标准版月费+超额',
    amount: 15.49,
    status: 'paid',
  },
];

// 流量使用趋势数据（模拟）
export interface TrafficData {
  date: string;
  upload: number;
  download: number;
}

export const mockTrafficData: TrafficData[] = [
  { date: '11-01', upload: 2.1, download: 8.3 },
  { date: '11-02', upload: 1.8, download: 6.9 },
  { date: '11-03', upload: 2.3, download: 9.1 },
  { date: '11-04', upload: 1.9, download: 7.5 },
  { date: '11-05', upload: 2.5, download: 10.2 },
  { date: '11-06', upload: 2.0, download: 8.0 },
  { date: '11-07', upload: 2.2, download: 8.8 },
];

// API 函数
export async function getPlans(): Promise<Plan[]> {
  // 模拟 API 延迟
  await new Promise(resolve => setTimeout(resolve, 300));
  return plans;
}

export async function getEnterprisePlans(): Promise<Plan[]> {
  await new Promise(resolve => setTimeout(resolve, 300));
  return enterprisePlans;
}

export async function getUsageStats(): Promise<UsageStats> {
  await new Promise(resolve => setTimeout(resolve, 300));
  return mockUsageStats;
}

export async function getInvoices(): Promise<Invoice[]> {
  await new Promise(resolve => setTimeout(resolve, 300));
  return mockInvoices;
}

export async function getTrafficData(): Promise<TrafficData[]> {
  await new Promise(resolve => setTimeout(resolve, 300));
  return mockTrafficData;
}

// 仪表板使用数据
export interface DashboardUsage {
  bandwidth: { used: number; total: number };
  devices: { active: number; total: number };
  billing: { current: number };
  connectionTime: number;
  recentActivity: Array<{
    action: string;
    device: string;
    time: string;
    status: string;
  }>;
}

export function getUsageData(): DashboardUsage {
  return {
    bandwidth: {
      used: 45,
      total: 100,
    },
    devices: {
      active: 2,
      total: 3,
    },
    billing: {
      current: 9.99,
    },
    connectionTime: 156,
    recentActivity: [
      {
        action: '设备连接',
        device: 'iPhone 13 Pro',
        time: '2小时前',
        status: 'success',
      },
      {
        action: '配置文件下载',
        device: 'MacBook Pro',
        time: '5小时前',
        status: 'success',
      },
      {
        action: '设备断开',
        device: 'iPad Air',
        time: '1天前',
        status: 'success',
      },
    ],
  };
}

