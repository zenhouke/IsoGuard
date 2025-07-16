// 模拟API服务，用于开发环境
import { ApiResponse, LoginRequest, LoginResponse, User } from '../types/api';

// 模拟延迟
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

// 模拟用户数据
const mockUser: User = {
  id: 1,
  username: 'admin',
  email: 'admin@example.com',
  status: 'active',
  created_at: new Date().toISOString(),
  updated_at: new Date().toISOString()
};

// 模拟登录响应
const mockLoginResponse: LoginResponse = {
  access_token: 'mock_access_token_' + Date.now(),
  refresh_token: 'mock_refresh_token_' + Date.now(),
  expires_in: 3600,
  user_info: mockUser
};

class MockApiService {
  async login(credentials: LoginRequest): Promise<ApiResponse<LoginResponse>> {
    await delay(1000); // 模拟网络延迟
    
    console.log('Mock login with credentials:', credentials);
    
    // 简单的模拟验证
    if (credentials.username && credentials.password) {
      return {
        code: 200,
        message: 'Login successful',
        data: mockLoginResponse,
        timestamp: Date.now()
      };
    } else {
      throw new Error('Invalid credentials');
    }
  }

  async getProfile(): Promise<ApiResponse<{ user: User }>> {
    await delay(500);
    
    console.log('Mock getProfile called');
    
    return {
      code: 200,
      message: 'Profile retrieved successfully',
      data: { user: mockUser },
      timestamp: Date.now()
    };
  }

  async logout(): Promise<ApiResponse<{ message: string }>> {
    await delay(500);
    
    console.log('Mock logout called');
    
    return {
      code: 200,
      message: 'Logout successful',
      data: { message: 'Logged out successfully' },
      timestamp: Date.now()
    };
  }

  async refreshToken(refreshToken: string): Promise<ApiResponse<LoginResponse>> {
    await delay(500);
    
    console.log('Mock refreshToken called with:', refreshToken);
    
    return {
      code: 200,
      message: 'Token refreshed successfully',
      data: {
        ...mockLoginResponse,
        access_token: 'mock_access_token_refreshed_' + Date.now(),
        refresh_token: 'mock_refresh_token_refreshed_' + Date.now()
      },
      timestamp: Date.now()
    };
  }

  async healthCheck(): Promise<ApiResponse<{ status: string }>> {
    await delay(200);
    
    return {
      code: 200,
      message: 'Health check successful',
      data: { status: 'healthy' },
      timestamp: Date.now()
    };
  }
}

export const mockApiService = new MockApiService();
export default mockApiService;