# WireGuard企业级网卡隔离系统

一个基于WireGuard的企业级网络隔离管理系统，支持用户间网络隔离、企业异地互联和灵活的网络策略控制。

## 🚀 功能特性

### 核心功能
- **用户管理**：完整的用户注册、认证、权限管理系统
- **网络隔离**：基于Linux网络命名空间的用户网络隔离
- **IP地址管理**：灵活的IP地址池管理和自动分配
- **WireGuard接口管理**：自动化的WireGuard接口创建和配置
- **网络策略控制**：基于规则的网络访问控制
- **企业异地互联**：支持多站点VPN连接

### 技术特性
- **RESTful API**：标准化的API接口设计
- **JWT认证**：安全的用户认证机制
- **RBAC权限控制**：基于角色的访问控制
- **实时监控**：网络连接状态和流量监控
- **日志审计**：完整的操作日志记录
- **高可用性**：支持集群部署和负载均衡

## 🏗️ 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Web管理界面                               │
├─────────────────────────────────────────────────────────────┤
│                    API网关层                                │
├─────────────────────────────────────────────────────────────┤
│  用户管理  │  网络配置  │  策略引擎  │  监控告警  │  日志审计  │
├─────────────────────────────────────────────────────────────┤
│                  网络隔离引擎                               │
├─────────────────────────────────────────────────────────────┤
│  PostgreSQL  │   Redis   │  InfluxDB  │ Elasticsearch      │
└─────────────────────────────────────────────────────────────┘
```

## 📋 系统要求

### 硬件要求
- **CPU**: 2核心以上
- **内存**: 4GB以上
- **存储**: 20GB以上可用空间
- **网络**: 支持WireGuard的网络环境

### 软件要求
- **操作系统**: Linux (Ubuntu 20.04+ / CentOS 8+ / Debian 11+)
- **内核版本**: 5.6+ (支持WireGuard内核模块)
- **Docker**: 20.10+
- **Docker Compose**: 2.0+

### 权限要求
- 需要root权限或具有网络管理权限的用户
- 需要加载WireGuard内核模块的权限

## 🚀 快速开始

### 1. 克隆项目
```bash
git clone https://github.com/wg-manager/wg-manager.git
cd wg-manager
```

### 2. 安装依赖
```bash
# 安装Go依赖
make deps

# 安装开发工具
make install-tools
```

### 3. 启动开发环境
```bash
# 启动数据库和Redis
make dev-env

# 初始化数据库
make db-init

# 运行应用
make run
```

### 4. 访问系统
- **API接口**: http://localhost:8080
- **健康检查**: http://localhost:8080/health
- **API文档**: http://localhost:8080/swagger/index.html

## 🔧 配置说明

### 环境变量配置
```bash
# 服务器配置
WG_SERVER_PORT=8080
WG_SERVER_MODE=development

# 数据库配置
WG_DATABASE_HOST=localhost
WG_DATABASE_PORT=5432
WG_DATABASE_USER=postgres
WG_DATABASE_PASSWORD=postgres
WG_DATABASE_DBNAME=wg_manager

# Redis配置
WG_REDIS_HOST=localhost
WG_REDIS_PORT=6379
WG_REDIS_PASSWORD=""
WG_REDIS_DB=0

# JWT配置
WG_JWT_SECRET=your-secret-key
WG_JWT_ACCESS_TOKEN_TTL=3600
WG_JWT_REFRESH_TOKEN_TTL=604800

# 日志配置
WG_LOG_LEVEL=info
WG_LOG_FORMAT=json

# 网络配置
WG_NETWORK_WIREGUARD_CONFIG_DIR=/etc/wireguard
WG_NETWORK_WIREGUARD_BINARY=/usr/bin/wg
WG_NETWORK_IP_POOL_CIDR=10.0.0.0/8
```

### 配置文件
配置文件位于 `configs/config.yaml`，支持YAML格式配置。

## 📚 API文档

### 认证接口
```bash
# 用户登录
POST /api/v1/auth/login
{
  "username": "admin",
  "password": "password123"
}

# 刷新令牌
POST /api/v1/auth/refresh
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}

# 用户登出
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

### 用户管理接口
```bash
# 获取用户列表
GET /api/v1/users?page=1&size=20

# 创建用户
POST /api/v1/users
{
  "username": "newuser",
  "email": "user@example.com",
  "password": "password123",
  "user_type": "individual"
}

# 获取用户详情
GET /api/v1/users/{id}

# 更新用户
PUT /api/v1/users/{id}

# 删除用户
DELETE /api/v1/users/{id}
```

### 网络配置接口
```bash
# 获取IP地址池列表
GET /api/v1/network/ip-pools

# 创建IP地址池
POST /api/v1/network/ip-pools
{
  "name": "个人用户池",
  "cidr": "10.1.0.0/16",
  "pool_type": "individual"
}

# 分配IP地址
POST /api/v1/network/ip-allocations
{
  "pool_id": 1,
  "user_id": 1
}

# 创建WireGuard接口
POST /api/v1/network/interfaces
{
  "name": "wg-user-001",
  "user_id": 1,
  "ip_allocation_id": 1
}
```

## 🛠️ 开发指南

### 项目结构
```
wg-manager/
├── cmd/server/          # 应用入口
├── internal/            # 内部包
│   ├── config/         # 配置管理
│   ├── database/       # 数据库连接
│   ├── handler/        # HTTP处理器
│   ├── middleware/     # 中间件
│   ├── model/          # 数据模型
│   └── service/        # 业务逻辑
├── pkg/                # 公共包
│   └── logger/         # 日志包
├── configs/            # 配置文件
├── docs/               # 文档
├── scripts/            # 脚本文件
└── Makefile           # 构建脚本
```

### 开发命令
```bash
# 代码格式化
make fmt

# 代码检查
make lint

# 运行测试
make test

# 查看测试覆盖率
make coverage

# 构建应用
make build

# 开发模式运行（热重载）
make dev

# 生成API文档
make docs
```

### 数据库操作
```bash
# 初始化数据库
make db-init

# 备份数据库
make db-backup

# 恢复数据库
make db-restore FILE=backup.sql

# 重置数据库
make db-reset
```

## 🐳 Docker部署

### 开发环境
```bash
# 启动完整开发环境
docker-compose up -d

# 仅启动数据库服务
docker-compose up -d postgres redis

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

### 生产环境
```bash
# 构建生产镜像
docker build -t wg-manager:latest .

# 运行生产容器
docker run -d \
  --name wg-manager \
  --cap-add=NET_ADMIN \
  --cap-add=SYS_MODULE \
  -p 8080:8080 \
  -v /etc/wireguard:/etc/wireguard \
  wg-manager:latest
```

## 📊 监控和日志

### Prometheus监控
```bash
# 启动监控服务
docker-compose --profile monitoring up -d

# 访问Prometheus
http://localhost:9090

# 访问Grafana
http://localhost:3000 (admin/admin)
```

### 日志管理
```bash
# 启动日志服务
docker-compose --profile logging up -d

# 访问Kibana
http://localhost:5601
```

## 🔒 安全考虑

### 网络安全
- 使用强密码策略
- 启用JWT令牌过期机制
- 实施IP白名单限制
- 定期更新WireGuard密钥

### 系统安全
- 最小权限原则
- 定期安全审计
- 及时更新系统补丁
- 启用防火墙规则

## 🤝 贡献指南

1. Fork项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建Pull Request

## 📄 许可证

本项目采用MIT许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 📞 支持

- **文档**: [项目文档](docs/)
- **问题反馈**: [GitHub Issues](https://github.com/wg-manager/wg-manager/issues)
- **讨论**: [GitHub Discussions](https://github.com/wg-manager/wg-manager/discussions)

## 🙏 致谢

感谢所有为这个项目做出贡献的开发者和用户。
