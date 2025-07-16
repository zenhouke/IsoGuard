import axios, { AxiosError, AxiosInstance, AxiosResponse } from 'axios';
import { 
  ApiResponse, 
  LoginRequest, 
  LoginResponse,
  User
} from '../types/api';

class ApiService {
  private api: AxiosInstance;
  private isRefreshing = false;
  private failedQueue: Array<{
    resolve: (value?: unknown) => void;
    reject: (reason?: unknown) => void;
  }> = [];

  constructor() {
    this.api = axios.create({
      baseURL: 'http://localhost:8080/api/v1',
      timeout: 10000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // 请求拦截器 - 添加认证token
    this.api.interceptors.request.use(
      (config) => {
        const token = localStorage.getItem('access_token');
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error) => {
        return Promise.reject(error);
      }
    );

    // 响应拦截器 - 处理统一的错误和token刷新
    this.api.interceptors.response.use(
      (response) => response,
      async (error) => {
        const originalRequest = error.config;
        
        if (error.response?.status === 401 && !originalRequest._retry) {
          if (this.isRefreshing) {
            // 如果正在刷新token，将请求加入队列
            return new Promise((resolve, reject) => {
              this.failedQueue.push({ resolve, reject });
            }).then(() => {
              return this.api.request(originalRequest);
            }).catch(err => {
              return Promise.reject(err);
            });
          }

          originalRequest._retry = true;
          this.isRefreshing = true;

          const refreshToken = localStorage.getItem('refresh_token');
          if (refreshToken) {
            try {
              const refreshResponse = await this.refreshToken(refreshToken);
              const { access_token, refresh_token } = refreshResponse.data;
              
              localStorage.setItem('access_token', access_token);
              localStorage.setItem('refresh_token', refresh_token);
              
              // 处理队列中的请求
              this.processQueue(null);
              
              // 重新发送原请求
              return this.api.request(originalRequest);
            } catch (refreshError) {
              // 刷新失败，清除token并处理队列
              console.log('Token refresh failed:', refreshError);
              this.processQueue(refreshError);
              localStorage.removeItem('access_token');
              localStorage.removeItem('refresh_token');
              // 暂时注释掉自动跳转，用于调试
              // window.location.href = '/login';
              console.log('Would redirect to login due to refresh failure');
              return Promise.reject(refreshError);
            } finally {
              this.isRefreshing = false;
            }
          } else {
            this.isRefreshing = false;
            console.log('No refresh token available, would redirect to login');
            window.location.href = '/login';
          }
        }
        return Promise.reject(error);
      }
    );
  }

  // 处理队列中的请求
  private processQueue(error: unknown) {
    this.failedQueue.forEach(({ resolve, reject }) => {
      if (error) {
        reject(error);
      } else {
        resolve();
      }
    });
    
    this.failedQueue = [];
  }

  // 通用请求方法
  private async request<T>(method: string, url: string, data?: unknown): Promise<ApiResponse<T>> {
    try {
      const response: AxiosResponse<ApiResponse<T>> = await this.api.request({
        method,
        url,
        data,
      });
      return response.data;
    } catch (error: unknown) {
      const axiosError = error as AxiosError;
      throw axiosError.response?.data || axiosError.message;
    }
  }

  // 认证相关API
  async login(credentials: LoginRequest): Promise<ApiResponse<LoginResponse>> {
    return this.request<LoginResponse>('POST', '/auth/login', credentials);
  }

  async refreshToken(refreshToken: string): Promise<ApiResponse<LoginResponse>> {
    // 直接使用axios发送请求，避免经过拦截器
    try {
      const response = await axios.post<ApiResponse<LoginResponse>>(
        `${this.api.defaults.baseURL}/auth/refresh`,
        { refresh_token: refreshToken },
        {
          headers: {
            'Content-Type': 'application/json',
          },
          timeout: 10000,
        }
      );
      return response.data;
    } catch (error: unknown) {
      const axiosError = error as AxiosError;
      throw axiosError.response?.data || axiosError.message;
    }
  }

  async logout(): Promise<ApiResponse<{ message: string }>> {
    return this.request<{ message: string }>('POST', '/auth/logout');
  }

  async getProfile(): Promise<ApiResponse<{ user: User }>> {
    return this.request<{ user: User }>('GET', '/auth/profile');
  }
  // 健康检查API
  async healthCheck(): Promise<ApiResponse<{ status: string }>> {
    return this.request<{ status: string }>('GET', '/health');
  }
}

export const apiService = new ApiService();
export default apiService; 