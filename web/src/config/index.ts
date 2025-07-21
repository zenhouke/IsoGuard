// 应用配置
export const config = {
  // 是否使用模拟API（开发模式）
  useMockApi: true, // 设置为 false 来使用真实API
  
  // API基础URL
  apiBaseUrl: 'http://localhost:8080/api/v1',
  
  // 其他配置
  tokenKey: 'access_token',
  refreshTokenKey: 'refresh_token',
};