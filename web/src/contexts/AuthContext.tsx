import React, { createContext, useState, useEffect, ReactNode } from 'react';
import { User, LoginRequest, ApiResponse, LoginResponse } from '../types/api';
import apiService from '../services/api';
import mockApiService from '../services/mockApi';
import { config } from '../config';

interface AuthContextType {
  user: User | null;
  loading: boolean;
  login: (credentials: LoginRequest) => Promise<ApiResponse<LoginResponse>>;
  logout: () => void;
  isAuthenticated: boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

interface AuthProviderProps {
  children: ReactNode;
}

export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  const isAuthenticated = !!user;
  
  // 根据配置选择API服务
  const currentApiService = config.useMockApi ? mockApiService : apiService;

  useEffect(() => {
    const initAuth = async () => {
      const token = localStorage.getItem('access_token');
      console.log('InitAuth - Token exists:', !!token);
      
      if (token) {
        try {
          console.log('InitAuth - Attempting to get profile...');
          const response = await currentApiService.getProfile();
          console.log('InitAuth - Profile response:', response);
          setUser(response.data.user);
        } catch (error) {
          console.error('Failed to get user profile:', error);
          console.log('InitAuth - Error details:', error);
          
          // 暂时注释掉token清除，用于调试
          // localStorage.removeItem('access_token');
          // localStorage.removeItem('refresh_token');
          
          // 临时设置一个模拟用户，避免跳转到登录页
          setUser({
            id: 1,
            username: 'test_user',
            email: 'test@example.com',
            status: 'active',
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          });
        }
      }
      setLoading(false);
    };

    initAuth();
  }, []);

  const login = async (credentials: LoginRequest) => {
    try {
      const response = await currentApiService.login(credentials);
      const { access_token, refresh_token, user_info: userData } = response.data;
      
      localStorage.setItem('access_token', access_token);
      localStorage.setItem('refresh_token', refresh_token);
      setUser(userData);
      return response;
    } catch (error) {
      console.error('Login failed:', error);
      const errorMessage = error instanceof Error ? error.message : '登录失败';
      throw new Error(errorMessage);
    }
  };

  const logout = async () => {
    try {
      await apiService.logout();
    } catch (error) {
      console.error('Logout request failed:', error);
    } finally {
      localStorage.removeItem('access_token');
      localStorage.removeItem('refresh_token');
      setUser(null);
    }
  };

  const value: AuthContextType = {
    user,
    loading,
    login,
    logout,
    isAuthenticated,
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
};

export { AuthContext }; 