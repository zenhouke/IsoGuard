# WireGuard Manager API 文档

## 概述

本项目已经集成了 Swagger UI，可以通过 Web 界面查看和测试 API。

## 功能特点

- ✅ 所有路由已从 main 函数移动到 `internal/handler/router.go`
- ✅ 自动生成 Swagger 文档
- ✅ 支持 Swagger UI 界面
- ✅ JWT 认证支持
- ✅ 模块化路由管理

## 使用方法

### 1. 启动服务器

```bash
# 编译
go build -o server cmd/server/main.go

# 运行（需要配置数据库）
./server
```

### 2. 访问 Swagger UI

服务器启动后，可以通过以下 URL 访问 Swagger 文档：

- Swagger UI: `http://localhost:8080/swagger/index.html`
- JSON 文档: `http://localhost:8080/swagger/doc.json`
- 健康检查: `http://localhost:8080/health`

### 3. 认证

API 使用 JWT 认证，需要在请求头中包含 `Authorization: Bearer <token>`。

在 Swagger UI 中：
1. 点击右上角的 "Authorize" 按钮
2. 输入 `Bearer <your-token>`
3. 点击 "Authorize"

### 4. 重新生成文档

当修改了 API 注释后，需要重新生成 Swagger 文档：

```bash
# 生成文档
go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/server/main.go

# 重新编译
go build -o server cmd/server/main.go
```

## 路由结构

### 认证路由 (`/api/v1/auth`)
- `POST /auth/login` - 用户登录
- `POST /auth/refresh` - 刷新令牌
- `POST /auth/logout` - 用户登出
- `GET /auth/profile` - 获取用户资料
- `POST /auth/verify` - 验证令牌

### 用户管理 (`/api/v1/users`)
- `GET /users` - 获取用户列表
- `POST /users` - 创建用户
- `GET /users/{id}` - 获取用户详情
- `PUT /users/{id}` - 更新用户
- `DELETE /users/{id}` - 删除用户
- `POST /users/{id}/activate` - 激活用户
- `POST /users/{id}/deactivate` - 停用用户

### 网络管理 (`/api/v1/network`)
- `GET /network/ip-pools` - IP地址池列表
- `POST /network/ip-pools` - 创建IP地址池
- `GET /network/ip-pools/{id}` - 获取IP地址池详情
- `PUT /network/ip-pools/{id}` - 更新IP地址池
- `DELETE /network/ip-pools/{id}` - 删除IP地址池

### 网络隔离 (`/api/v1/namespaces`)
- `GET /namespaces` - 获取命名空间列表
- `POST /namespaces` - 创建命名空间
- `GET /namespaces/{id}` - 获取命名空间详情
- `DELETE /namespaces/{id}` - 删除命名空间

### 系统路由
- `GET /health` - 健康检查
- `GET /swagger/*any` - Swagger UI

## 添加新的 API

1. 在相应的 handler 文件中添加方法
2. 为方法添加 Swagger 注释：
   ```go
   // @Summary 方法摘要
   // @Description 详细描述
   // @Tags 标签名
   // @Accept json
   // @Produce json
   // @Param id path uint64 true "ID"
   // @Success 200 {object} Response "成功响应"
   // @Failure 400 {object} Response "错误响应"
   // @Router /path [method]
   ```
3. 在 `router.go` 中注册路由
4. 重新生成 Swagger 文档

## 注意事项

- 所有需要认证的路由都应该添加 `@Security Bearer` 注释
- 请求和响应的数据结构应该使用具体的结构体类型
- 路由路径应该与实际的 Gin 路由保持一致
- IP映射功能暂时被禁用（IPMappingService 设为 nil）

## 依赖

- [gin-gonic/gin](https://github.com/gin-gonic/gin) - Web 框架
- [swaggo/swag](https://github.com/swaggo/swag) - Swagger 生成器
- [swaggo/gin-swagger](https://github.com/swaggo/gin-swagger) - Gin Swagger 中间件
- [swaggo/files](https://github.com/swaggo/files) - Swagger 文件服务 