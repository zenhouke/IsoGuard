// 模拟用户资料 API

export interface UserProfile {
  avatar: string | null;
  name: string;
  email: string;
  emailVerified: boolean;
  phone: string;
  phoneVerified: boolean;
  userId: string;
  registeredAt: string;
  lastLogin: string;
}

export interface AccountStatus {
  plan: string;
  status: 'normal' | 'suspended' | 'overdue';
  memberLevel: string;
  memberDuration: string;
  points: number;
}

export interface SecuritySettings {
  passwordLastChanged: string;
  twoFactorEnabled: boolean;
  twoFactorMethod: string;
  activeDevices: number;
  apiKeys: number;
}

export interface UserPreferences {
  language: 'zh' | 'en';
  timezone: string;
  emailNotifications: boolean;
  smsNotifications: boolean;
  pushNotifications: boolean;
  trafficThreshold: number;
}

export interface ProfileData {
  user: UserProfile;
  account: AccountStatus;
  security: SecuritySettings;
  preferences: UserPreferences;
}

// 模拟数据库
const mockProfileDatabase: Record<string, ProfileData> = {
  'test@example.com': {
    user: {
      avatar: null,
      name: '张三',
      email: 'test@example.com',
      emailVerified: true,
      phone: '+86 138****8888',
      phoneVerified: true,
      userId: '01H8VZYX5Q2W4N3C6Z7F9M1G0J',
      registeredAt: '2025-09-15',
      lastLogin: '2分钟前',
    },
    account: {
      plan: '标准版',
      status: 'normal',
      memberLevel: '银牌会员',
      memberDuration: '6个月',
      points: 1250,
    },
    security: {
      passwordLastChanged: '2025-10-01',
      twoFactorEnabled: true,
      twoFactorMethod: 'TOTP',
      activeDevices: 3,
      apiKeys: 2,
    },
    preferences: {
      language: 'zh',
      timezone: 'Asia/Shanghai',
      emailNotifications: true,
      smsNotifications: true,
      pushNotifications: true,
      trafficThreshold: 80,
    },
  },
  'enterprise@example.com': {
    user: {
      avatar: null,
      name: 'Enterprise Admin',
      email: 'enterprise@example.com',
      emailVerified: true,
      phone: '+86 139****9999',
      phoneVerified: true,
      userId: '01H8VZYX5Q2W4N3C6Z7F9M1G0K',
      registeredAt: '2025-08-01',
      lastLogin: '1分钟前',
    },
    account: {
      plan: '企业专业版',
      status: 'normal',
      memberLevel: '钻石会员',
      memberDuration: '1年',
      points: 5800,
    },
    security: {
      passwordLastChanged: '2025-09-15',
      twoFactorEnabled: true,
      twoFactorMethod: 'Hardware Token',
      activeDevices: 8,
      apiKeys: 5,
    },
    preferences: {
      language: 'zh',
      timezone: 'Asia/Shanghai',
      emailNotifications: true,
      smsNotifications: true,
      pushNotifications: true,
      trafficThreshold: 90,
    },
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
 * 获取用户资料
 */
export async function getUserProfile(): Promise<{ success: boolean; data?: ProfileData; error?: string }> {
  // 模拟网络延迟
  await new Promise((resolve) => setTimeout(resolve, 800));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const profile = mockProfileDatabase[email];
  if (!profile) {
    return {
      success: false,
      error: 'Profile not found',
    };
  }

  return {
    success: true,
    data: profile,
  };
}

/**
 * 更新用户基本信息
 */
export async function updateUserProfile(
  updates: Partial<UserProfile>
): Promise<{ success: boolean; data?: UserProfile; error?: string }> {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const profile = mockProfileDatabase[email];
  if (!profile) {
    return {
      success: false,
      error: 'Profile not found',
    };
  }

  // 更新数据
  profile.user = { ...profile.user, ...updates };

  return {
    success: true,
    data: profile.user,
  };
}

/**
 * 更新用户偏好设置
 */
export async function updateUserPreferences(
  updates: Partial<UserPreferences>
): Promise<{ success: boolean; data?: UserPreferences; error?: string }> {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const profile = mockProfileDatabase[email];
  if (!profile) {
    return {
      success: false,
      error: 'Profile not found',
    };
  }

  // 更新偏好设置
  profile.preferences = { ...profile.preferences, ...updates };

  return {
    success: true,
    data: profile.preferences,
  };
}

/**
 * 修改密码
 */
export async function changePassword(
  oldPassword: string,
  newPassword: string
): Promise<{ success: boolean; error?: string }> {
  await new Promise((resolve) => setTimeout(resolve, 800));

  // 模拟密码验证
  if (oldPassword !== '123456') {
    return {
      success: false,
      error: '旧密码不正确',
    };
  }

  if (newPassword.length < 6) {
    return {
      success: false,
      error: '新密码至少需要 6 个字符',
    };
  }

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const profile = mockProfileDatabase[email];
  if (!profile) {
    return {
      success: false,
      error: 'Profile not found',
    };
  }

  // 更新密码修改时间
  profile.security.passwordLastChanged = new Date().toISOString().split('T')[0];

  return {
    success: true,
  };
}

/**
 * 上传头像
 */
export async function uploadAvatar(file: File): Promise<{ success: boolean; url?: string; error?: string }> {
  await new Promise((resolve) => setTimeout(resolve, 1000));

  // 验证文件类型
  if (!file.type.startsWith('image/')) {
    return {
      success: false,
      error: '请上传图片文件',
    };
  }

  // 验证文件大小（最大 2MB）
  if (file.size > 2 * 1024 * 1024) {
    return {
      success: false,
      error: '图片大小不能超过 2MB',
    };
  }

  // 模拟生成图片 URL
  const mockUrl = `https://api.dicebear.com/7.x/avataaars/svg?seed=${Date.now()}`;

  const email = getCurrentUserEmail();
  if (email && mockProfileDatabase[email]) {
    mockProfileDatabase[email].user.avatar = mockUrl;
  }

  return {
    success: true,
    url: mockUrl,
  };
}

/**
 * 导出个人数据
 */
export async function exportPersonalData(): Promise<{ success: boolean; data?: Blob; error?: string }> {
  await new Promise((resolve) => setTimeout(resolve, 1500));

  const email = getCurrentUserEmail();
  if (!email) {
    return {
      success: false,
      error: 'User not authenticated',
    };
  }

  const profile = mockProfileDatabase[email];
  if (!profile) {
    return {
      success: false,
      error: 'Profile not found',
    };
  }

  // 生成 JSON 数据
  const jsonData = JSON.stringify(profile, null, 2);
  const blob = new Blob([jsonData], { type: 'application/json' });

  return {
    success: true,
    data: blob,
  };
}

