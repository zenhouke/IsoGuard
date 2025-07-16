# WireGuard 管理系统 - 前端

这是一个基于React + TypeScript + Ant Design构建的WireGuard管理系统前端界面。

## 功能特性

- 🔐 用户认证和授权
- 🌐 网络命名空间管理
- 🔧 WireGuard接口管理
- 📊 IP地址池管理
- 📱 响应式设计
- 🎨 现代化UI界面

## 技术栈

- **框架**: React 19.1.0
- **语言**: TypeScript
- **UI库**: Ant Design
- **路由**: React Router DOM
- **HTTP客户端**: Axios
- **构建工具**: Vite
- **包管理器**: PNPM

## 项目结构

```
web/
├── src/
│   ├── components/          # 通用组件
│   │   ├── Login.tsx       # 登录组件
│   │   └── Layout.tsx      # 主布局组件
│   ├── contexts/           # React上下文
│   │   └── AuthContext.tsx # 认证上下文
│   ├── hooks/              # 自定义hooks
│   │   └── useAuth.ts      # 认证hook
│   ├── pages/              # 页面组件
│   │   ├── Dashboard.tsx   # 仪表板
│   │   ├── Namespaces.tsx  # 命名空间管理
│   │   ├── Interfaces.tsx  # 接口管理
│   │   └── IPPools.tsx     # IP地址池管理
│   ├── services/           # API服务
│   │   └── api.ts          # API客户端
│   ├── types/              # TypeScript类型定义
│   │   └── api.ts          # API相关类型
│   ├── App.tsx             # 主应用组件
│   └── main.tsx            # 应用入口
├── package.json
└── vite.config.ts
```

## 快速开始

### 安装依赖

```bash
cd web
pnpm install
```

### 启动开发服务器

```bash
pnpm dev
```

服务器将在 http://localhost:5173 启动。

### 构建生产版本

```bash
pnpm build
```

### 预览生产版本

```bash
pnpm preview
```

## 页面功能

### 1. 登录页面 (/login)
- 用户名/密码登录
- 自动令牌刷新
- 登录状态持久化

### 2. 仪表板 (/dashboard)
- 系统状态概览
- 统计数据展示
- 实时监控信息

### 3. 网络命名空间管理 (/namespaces)
- 创建/删除网络命名空间
- 支持不同环境类型（开发/测试/生产/用户）
- 为命名空间创建WireGuard接口

### 4. WireGuard接口管理 (/interfaces)
- 创建/编辑/删除WireGuard接口
- 查看接口配置和状态
- 流量统计和监控

### 5. IP地址池管理 (/ip-pools)
- 创建/管理IP地址池
- CIDR地址段分配
- DNS服务器配置

## API配置

默认API基础URL为 `http://localhost:8080/api/v1`。

可以在 `src/services/api.ts` 中修改：

```typescript
this.api = axios.create({
  baseURL: 'http://localhost:8080/api/v1', // 修改为你的API地址
  timeout: 10000,
});
```

## 认证机制

- 使用JWT令牌进行认证
- 支持访问令牌和刷新令牌
- 自动令牌刷新和重试机制
- 令牌过期自动跳转登录页

## 开发指南

### 添加新页面

1. 在 `src/pages/` 创建页面组件
2. 在 `src/types/api.ts` 添加相关类型定义
3. 在 `src/services/api.ts` 添加API方法
4. 在 `src/App.tsx` 添加路由配置
5. 在 `src/components/Layout.tsx` 添加菜单项

### 代码规范

- 使用TypeScript编写所有代码
- 遵循ESLint配置规则
- 使用Ant Design组件库
- 采用函数式组件和Hooks

## 部署

### 使用Docker

```bash
# 构建生产版本
pnpm build

# 使用nginx服务静态文件
docker run -d \
  --name wg-manager-frontend \
  -p 80:80 \
  -v $(pwd)/dist:/usr/share/nginx/html \
  nginx:alpine
```

### 使用传统服务器

1. 运行 `pnpm build` 构建静态文件
2. 将 `dist/` 目录内容部署到Web服务器
3. 配置服务器支持SPA路由（所有路由指向index.html）

## 环境变量

可以创建 `.env` 文件配置环境变量：

```bash
VITE_API_BASE_URL=http://localhost:8080/api/v1
VITE_APP_TITLE=WireGuard管理系统
```

## 故障排除

### 1. 登录失败
- 检查API服务器是否运行
- 确认API地址配置正确
- 检查网络连接

### 2. 页面加载失败
- 检查浏览器控制台错误
- 确认路由配置正确
- 检查组件导入路径

### 3. API请求失败
- 检查浏览器Network面板
- 确认API端点存在
- 检查CORS配置

## 许可证

MIT License 