// API响应基础类型
export interface ApiResponse<T = unknown> {
  code: number;
  message: string;
  data: T;
  timestamp?: number;
}

// 用户相关类型
export interface User {
  id: number;
  username: string;
  email: string;
  status: 'active' | 'inactive';
  created_at: string;
  updated_at: string;
}

// 认证相关类型
export interface LoginRequest {
  username: string;
  password: string;
  captcha?: string;
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  user_info: User;
}

// 网络命名空间类型
export interface NetworkNamespace {
  id: number;
  name: string;
  user_id?: number;
  namespace_type: 'development' | 'testing' | 'production' | 'user';
  status: 'active' | 'inactive';
  created_at: string;
  updated_at: string;
}

export interface CreateNamespaceRequest {
  name: string;
  user_id?: number;
  namespace_type: 'development' | 'testing' | 'production' | 'user';
}

export interface ListNamespacesRequest {
  page?: number;
  size?: number;
  user_id?: number;
  namespace_type?: string;
  status?: string;
}

export interface ListNamespacesResponse {
  total: number;
  page: number;
  size: number;
  items: NetworkNamespace[];
}

// WireGuard接口类型
export interface WGInterface {
  id: number;
  name: string;
  user_id?: number;
  ip_allocation_id?: number;
  public_key: string;
  listen_port?: number;
  endpoint: string;
  allowed_ips: string[];
  persistent_keepalive: number;
  status: 'active' | 'inactive';
  namespace_name: string;
  config_version: number;
  last_handshake?: string;
  rx_bytes: number;
  tx_bytes: number;
  created_at: string;
  updated_at: string;
  config?: unknown; // 用于临时存储配置数据
}

export interface CreateInterfaceRequest {
  name: string;
  user_id?: number;
  ip_allocation_id?: number;
  listen_port?: number;
  endpoint?: string;
  allowed_ips?: string[];
  persistent_keepalive?: number;
}

// IP地址池类型
export interface IPPool {
  id: number;
  name: string;
  cidr: string;
  gateway?: string;
  dns_servers?: string[];
  namespace_type: string;
  description?: string;
  status: 'active' | 'inactive';
  created_at: string;
  updated_at: string;
}

export interface CreateIPPoolRequest {
  name: string;
  cidr: string;
  gateway?: string;
  dns_servers?: string[];
  namespace_type: string;
  description?: string;
}

// IP分配类型
export interface IPAllocation {
  id: number;
  pool_id: number;
  ip_address: string;
  user_id?: number;
  interface_id?: number;
  status: 'allocated' | 'available' | 'reserved';
  allocated_at?: string;
  expires_at?: string;
  created_at: string;
  updated_at: string;
}

// 路由配置类型
export interface RouteConfig {
  destination: string;
  gateway: string;
  interface: string;
  metric: number;
}

// 防火墙规则类型
export interface FirewallRule {
  chain: string;
  source: string;
  destination: string;
  protocol: string;
  port: string;
  action: string;
}

// 分页请求基础类型
export interface PaginationRequest {
  page?: number;
  size?: number;
}

// 分页响应基础类型
export interface PaginationResponse<T> {
  total: number;
  page: number;
  size: number;
  items: T[];
} 