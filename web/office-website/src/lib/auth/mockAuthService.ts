// 模拟认证服务
export interface LoginCredentials {
  email: string;
  password: string;
  rememberMe?: boolean;
}

export interface SignupData {
  name: string;
  email: string;
  password: string;
}

export interface AuthResponse {
  success: boolean;
  token?: string;
  user?: {
    id: string;
    name: string;
    email: string;
    userType: UserType;
    companyName?: string;
    employeeCount?: number;
  };
  error?: string;
}

export type UserType = 'personal' | 'enterprise';

// 模拟用户数据库
const mockUsers = new Map<string, { 
  name: string; 
  email: string; 
  password: string; 
  userType: UserType;
  companyName?: string;
  employeeCount?: number;
}>();

// 添加测试用户（个人和企业）
mockUsers.set('test@example.com', {
  name: 'Test User',
  email: 'test@example.com',
  password: '123456',
  userType: 'personal',
});

mockUsers.set('enterprise@example.com', {
  name: 'Enterprise Admin',
  email: 'enterprise@example.com',
  password: '123456',
  userType: 'enterprise',
  companyName: 'TechCorp Inc.',
  employeeCount: 50,
});

/**
 * 模拟登录 API
 * 测试账号: test@example.com / 123456
 */
export async function mockLogin(credentials: LoginCredentials): Promise<AuthResponse> {
  // 模拟网络延迟
  await new Promise((resolve) => setTimeout(resolve, 1000));

  const user = mockUsers.get(credentials.email);

  if (!user || user.password !== credentials.password) {
    return {
      success: false,
      error: 'Invalid email or password',
    };
  }

  // 生成模拟 token
  const token = btoa(JSON.stringify({ email: user.email, timestamp: Date.now() }));

  // 保存认证状态到 localStorage (总是保存，用于会话认证)
  if (typeof window !== 'undefined') {
    localStorage.setItem('auth_token', token);
    localStorage.setItem('user', JSON.stringify({
      id: btoa(user.email),
      name: user.name,
      email: user.email,
      userType: user.userType,
      companyName: user.companyName,
      employeeCount: user.employeeCount,
    }));
    localStorage.setItem('isAuthenticated', 'true');
    
    // 如果选择记住我，设置标记
    if (credentials.rememberMe) {
      localStorage.setItem('remember_me', 'true');
    } else {
      localStorage.removeItem('remember_me');
    }
  }

  return {
    success: true,
    token,
    user: {
      id: btoa(user.email),
      name: user.name,
      email: user.email,
      userType: user.userType,
      companyName: user.companyName,
      employeeCount: user.employeeCount,
    },
  };
}

/**
 * 模拟注册 API
 */
export async function mockSignup(data: SignupData): Promise<AuthResponse> {
  // 模拟网络延迟
  await new Promise((resolve) => setTimeout(resolve, 1000));

  // 检查邮箱是否已存在
  if (mockUsers.has(data.email)) {
    return {
      success: false,
      error: 'Email already exists',
    };
  }

  // 创建新用户（默认为个人用户）
  mockUsers.set(data.email, {
    name: data.name,
    email: data.email,
    password: data.password,
    userType: 'personal',
  });

  // 生成模拟 token
  const token = btoa(JSON.stringify({ email: data.email, timestamp: Date.now() }));

  // 创建的新用户默认为个人用户
  const newUser = mockUsers.get(data.email)!;

  // 自动登录
  if (typeof window !== 'undefined') {
    localStorage.setItem('auth_token', token);
    localStorage.setItem('user', JSON.stringify({
      id: btoa(data.email),
      name: data.name,
      email: data.email,
      userType: newUser.userType,
    }));
    localStorage.setItem('isAuthenticated', 'true');
  }

  return {
    success: true,
    token,
    user: {
      id: btoa(data.email),
      name: data.name,
      email: data.email,
      userType: newUser.userType,
    },
  };
}

/**
 * 模拟登出
 */
export function mockLogout(): void {
  if (typeof window !== 'undefined') {
    localStorage.removeItem('auth_token');
    localStorage.removeItem('user');
    localStorage.removeItem('isAuthenticated');
    localStorage.removeItem('remember_me');
  }
}

/**
 * 检查是否已登录
 */
export function isAuthenticated(): boolean {
  if (typeof window === 'undefined') return false;
  return !!localStorage.getItem('auth_token');
}

/**
 * 获取当前用户
 */
export function getCurrentUser(): { 
  id: string; 
  name: string; 
  email: string; 
  userType: UserType;
  companyName?: string;
  employeeCount?: number;
} | null {
  if (typeof window === 'undefined') return null;
  const userStr = localStorage.getItem('user');
  if (!userStr) return null;
  try {
    return JSON.parse(userStr);
  } catch {
    return null;
  }
}

/**
 * 获取用户类型
 */
export function getUserType(): UserType | null {
  const user = getCurrentUser();
  return user?.userType || null;
}

/**
 * 检查是否为企业用户
 */
export function isEnterpriseUser(): boolean {
  return getUserType() === 'enterprise';
}

