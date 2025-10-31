// 模拟计费 API

export interface BillingPlan {
  name: string;
  price: number;
  billingCycle: 'monthly' | 'yearly';
  renewalDate: string;
  autoRenew: boolean;
  features: string[];
}

export interface Invoice {
  id: string;
  date: string;
  description: string;
  amount: number;
  status: 'paid' | 'pending' | 'overdue';
  pdfUrl: string;
}

export interface PaymentMethod {
  id: string;
  type: 'card' | 'paypal' | 'alipay' | 'wechat';
  lastFour?: string;
  expiryDate?: string;
  isDefault: boolean;
}

export interface CurrentBill {
  subscriptionFee: number;
  overageFee: number;
  subtotal: number;
  tax: number;
  total: number;
  nextBillingDate: string;
}

export interface BillingData {
  currentPlan: BillingPlan;
  currentBill: CurrentBill;
  invoices: Invoice[];
  paymentMethods: PaymentMethod[];
  usageDetails: {
    bandwidth: number;
    overageBandwidth: number;
    overageRate: number;
  };
}

// 模拟数据库
const mockBillingDatabase: Record<string, BillingData> = {
  'test@example.com': {
    currentPlan: {
      name: '标准版',
      price: 9.99,
      billingCycle: 'monthly',
      renewalDate: '2025-12-01',
      autoRenew: true,
      features: [
        '100GB/月 流量配额',
        '50Mbps 带宽',
        '独立出口IP',
        '3台并发设备',
      ],
    },
    currentBill: {
      subscriptionFee: 9.99,
      overageFee: 0,
      subtotal: 9.99,
      tax: 1.0,
      total: 10.99,
      nextBillingDate: '2025-12-01',
    },
    invoices: [
      {
        id: 'INV-2025-001',
        date: '2025-11-01',
        description: '标准版月费',
        amount: 10.99,
        status: 'paid',
        pdfUrl: '#',
      },
      {
        id: 'INV-2025-002',
        date: '2025-10-01',
        description: '标准版月费',
        amount: 10.99,
        status: 'paid',
        pdfUrl: '#',
      },
      {
        id: 'INV-2025-003',
        date: '2025-09-01',
        description: '标准版月费',
        amount: 10.99,
        status: 'paid',
        pdfUrl: '#',
      },
      {
        id: 'INV-2025-004',
        date: '2025-08-01',
        description: '标准版月费+超额',
        amount: 15.49,
        status: 'paid',
        pdfUrl: '#',
      },
    ],
    paymentMethods: [
      {
        id: 'pm_1',
        type: 'card',
        lastFour: '1234',
        expiryDate: '12/2026',
        isDefault: true,
      },
    ],
    usageDetails: {
      bandwidth: 65.5,
      overageBandwidth: 0,
      overageRate: 0.1,
    },
  },
  'enterprise@example.com': {
    currentPlan: {
      name: '企业专业版',
      price: 299.99,
      billingCycle: 'monthly',
      renewalDate: '2025-12-01',
      autoRenew: true,
      features: [
        '2500GB/月 流量配额',
        '500Mbps 带宽',
        '多出口IP',
        '50台并发设备',
        '7x24 优先技术支持',
        '专属客户经理',
        'SLA 99.9%',
        'API 访问权限',
      ],
    },
    currentBill: {
      subscriptionFee: 299.99,
      overageFee: 0,
      subtotal: 299.99,
      tax: 24.0,
      total: 323.99,
      nextBillingDate: '2025-12-01',
    },
    invoices: [
      {
        id: 'INV-ENT-2025-001',
        date: '2025-11-01',
        description: '企业专业版月费',
        amount: 323.99,
        status: 'paid',
        pdfUrl: '#',
      },
      {
        id: 'INV-ENT-2025-002',
        date: '2025-10-01',
        description: '企业专业版月费',
        amount: 323.99,
        status: 'paid',
        pdfUrl: '#',
      },
      {
        id: 'INV-ENT-2025-003',
        date: '2025-09-01',
        description: '企业专业版月费',
        amount: 323.99,
        status: 'paid',
        pdfUrl: '#',
      },
      {
        id: 'INV-ENT-2025-004',
        date: '2025-08-01',
        description: '企业专业版月费',
        amount: 323.99,
        status: 'paid',
        pdfUrl: '#',
      },
    ],
    paymentMethods: [
      {
        id: 'pm_ent_1',
        type: 'card',
        lastFour: '8888',
        expiryDate: '06/2028',
        isDefault: true,
      },
      {
        id: 'pm_ent_2',
        type: 'card',
        lastFour: '5678',
        expiryDate: '03/2027',
        isDefault: false,
      },
    ],
    usageDetails: {
      bandwidth: 850.5,
      overageBandwidth: 0,
      overageRate: 0.08,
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
 * 获取计费数据
 */
export async function getBillingData(): Promise<{
  success: boolean;
  data?: BillingData;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 600));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const billingData = mockBillingDatabase[email];
  if (!billingData) {
    return { success: false, error: 'Billing data not found' };
  }

  return { success: true, data: billingData };
}

/**
 * 下载账单 PDF
 */
export async function downloadInvoice(invoiceId: string): Promise<{
  success: boolean;
  data?: Blob;
  filename?: string;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 800));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const billingData = mockBillingDatabase[email];
  if (!billingData) {
    return { success: false, error: 'Billing data not found' };
  }

  const invoice = billingData.invoices.find((inv) => inv.id === invoiceId);
  if (!invoice) {
    return { success: false, error: 'Invoice not found' };
  }

  // 生成模拟 PDF 内容
  const pdfContent = `Invoice ${invoice.id}
Date: ${invoice.date}
Description: ${invoice.description}
Amount: $${invoice.amount}
Status: ${invoice.status}

Thank you for your business!`;

  const blob = new Blob([pdfContent], { type: 'text/plain' });
  const filename = `${invoice.id}.txt`;

  return { success: true, data: blob, filename };
}

/**
 * 切换自动续费
 */
export async function toggleAutoRenew(enabled: boolean): Promise<{
  success: boolean;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const billingData = mockBillingDatabase[email];
  if (!billingData) {
    return { success: false, error: 'Billing data not found' };
  }

  billingData.currentPlan.autoRenew = enabled;

  return { success: true };
}

/**
 * 添加支付方式
 */
export async function addPaymentMethod(method: Omit<PaymentMethod, 'id'>): Promise<{
  success: boolean;
  data?: PaymentMethod;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 1000));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const billingData = mockBillingDatabase[email];
  if (!billingData) {
    return { success: false, error: 'Billing data not found' };
  }

  const newMethod: PaymentMethod = {
    ...method,
    id: `pm_${Date.now()}`,
  };

  billingData.paymentMethods.push(newMethod);

  return { success: true, data: newMethod };
}

/**
 * 删除支付方式
 */
export async function deletePaymentMethod(methodId: string): Promise<{
  success: boolean;
  error?: string;
}> {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const email = getCurrentUserEmail();
  if (!email) {
    return { success: false, error: 'User not authenticated' };
  }

  const billingData = mockBillingDatabase[email];
  if (!billingData) {
    return { success: false, error: 'Billing data not found' };
  }

  const index = billingData.paymentMethods.findIndex((pm) => pm.id === methodId);
  if (index === -1) {
    return { success: false, error: 'Payment method not found' };
  }

  billingData.paymentMethods.splice(index, 1);

  return { success: true };
}

