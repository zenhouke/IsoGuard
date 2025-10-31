# 企业对等网络配置功能

## 📋 功能概述

为企业用户提供**站点到站点（Site-to-Site）VPN 连接**功能，允许企业配置多个分支机构的公网IP地址，建立安全的内部通信网络。

## 🎯 功能特点

### 1. 企业专属功能
- ✅ **权限控制**：仅企业用户可见和访问
- ✅ **菜单标识**：导航菜单显示 "Enterprise" 徽章
- ✅ **自动跳转**：个人用户访问时自动重定向到 Dashboard

### 2. 核心功能

#### 📊 统计概览
- 总站点数
- 已连接站点数
- 总流量统计
- 平均延迟

#### 🏢 本地站点信息
- 公网IP地址
- WireGuard 公钥
- 监听端口

#### 🌐 对等站点管理
- **添加站点**：配置对方站点信息
- **测试连接**：实时测试站点连通性
- **下载配置**：生成 WireGuard 配置文件
- **删除站点**：移除不需要的站点
- **状态监控**：实时显示连接状态

#### 🔐 配置参数
- 站点名称
- 描述信息
- 公网IP地址
- 对方公钥
- 允许的IP段（CIDR格式）
- 持久保活时间

## 🚀 使用场景

### 场景 1：总部与分支机构互联
```
总部（上海）     ←→    北京分公司
203.0.113.100          203.0.113.101
10.1.0.0/16            10.2.0.0/16
```

### 场景 2：多分支互联
```
        总部（上海）
       203.0.113.100
        10.1.0.0/16
         ↙    ↓    ↘
北京分公司  深圳分公司  广州分公司
.101       .102       .103
10.2/16    10.3/16    10.4/16
```

### 场景 3：研发与生产环境互联
```
研发环境           生产环境
203.0.113.100  ←→  203.0.113.200
10.10.0.0/16       10.20.0.0/16
```

## 📚 测试说明

### 测试账号

#### 企业用户（可访问对等网络）
- **邮箱**：`enterprise@example.com`
- **密码**：`123456`
- **公司**：TechCorp Inc.
- **员工**：50人

#### 个人用户（无法访问对等网络）
- **邮箱**：`test@example.com`
- **密码**：`123456`

### 测试步骤

#### 1. 企业用户测试

1. **登录企业账号**
   ```
   访问 /login
   输入：enterprise@example.com / 123456
   ```

2. **查看对等网络菜单**
   - 侧边栏应显示 "对等网络" 菜单项
   - 菜单项右侧有 "Enterprise" 紫色徽章

3. **访问对等网络页面**
   ```
   点击 "对等网络" 或访问 /dashboard/peer-network
   ```

4. **查看统计信息**
   - 总站点数：3
   - 已连接：2
   - 总流量：454.7GB
   - 平均延迟：15ms

5. **查看本地站点信息**
   - 公网IP：203.0.113.100
   - 公钥：MainOffice1234567890PublicKey==
   - 监听端口：51820

6. **查看对等站点列表**
   - 北京分公司（已连接）
   - 上海分公司（已连接）
   - 深圳办事处（未连接）

7. **测试连接**
   ```
   点击任意站点的 "测试连接" 按钮
   应显示连接成功和延迟时间
   ```

8. **下载配置文件**
   ```
   点击 "下载配置" 按钮
   应下载 .conf 配置文件
   ```

9. **添加新站点**
   ```
   点击 "添加站点" 按钮
   填写表单：
   - 站点名称：广州分公司
   - 描述：广州销售中心
   - 公网IP：203.0.113.104
   - 公钥：点击 "生成密钥" 或手动输入
   - 允许IP段：10.5.0.0/16
   - 持久保活：25秒
   提交表单
   ```

10. **删除站点**
    ```
    点击任意站点的 "删除" 按钮
    确认删除
    ```

#### 2. 个人用户测试（权限验证）

1. **登录个人账号**
   ```
   访问 /login
   输入：test@example.com / 123456
   ```

2. **检查菜单**
   - 侧边栏**不应显示** "对等网络" 菜单项

3. **尝试直接访问**
   ```
   在地址栏输入：/dashboard/peer-network
   应自动跳转到：/dashboard
   ```

## 🔧 技术实现

### 文件结构

```
src/
├── lib/
│   ├── api/
│   │   └── mockPeerNetworkApi.ts        # 对等网络 API
│   ├── auth/
│   │   └── mockAuthService.ts           # 用户类型判断
│   └── i18n/
│       └── messages/
│           ├── zh.json                  # 中文翻译
│           └── en.json                  # 英文翻译
├── components/
│   └── dashboard/
│       ├── DashboardNav.tsx             # 导航菜单（条件显示）
│       └── PeerNetworkPage.tsx          # 对等网络页面
└── pages/
    └── dashboard/
        └── peer-network.tsx             # 路由页面（权限验证）
```

### API 接口

#### `getPeerNetworkData()`
获取对等网络配置数据
- ✅ 企业用户权限验证
- ✅ 返回本地站点信息
- ✅ 返回对等站点列表
- ✅ 返回统计信息

#### `addPeerSite(request)`
添加对等站点
- ✅ 表单验证
- ✅ IP地址格式验证
- ✅ CIDR格式验证
- ✅ 公钥格式验证

#### `deletePeerSite(siteId)`
删除对等站点
- ✅ 站点存在性验证
- ✅ 统计信息自动更新

#### `testPeerConnection(siteId)`
测试站点连接
- ✅ 模拟连接测试
- ✅ 返回延迟信息
- ✅ 更新连接状态

#### `downloadSiteConfig(siteId)`
下载站点配置文件
- ✅ 生成 WireGuard 配置
- ✅ 返回 .conf 文件

#### `generateKeyPair()`
生成密钥对
- ✅ 生成随机公钥/私钥
- ✅ Base64 编码

### 权限控制

```typescript
// 1. 路由级别权限验证
useEffect(() => {
  if (!isAuthenticated()) {
    router.push('/login');
  } else if (!isEnterpriseUser()) {
    router.push('/dashboard');
  }
}, []);

// 2. 菜单级别条件显示
const enterpriseTabs = isEnterpriseUser() ? [
  { id: 'peer-network', name: '对等网络', icon: ServerIcon, href: '/dashboard/peer-network', badge: 'Enterprise' },
] : [];

// 3. API 级别权限验证
export async function getPeerNetworkData() {
  if (!isEnterpriseUser()) {
    return { success: false, error: '此功能仅对企业用户开放' };
  }
  // ...
}
```

## 🌐 国际化支持

### 中文 (zh.json)
```json
{
  "peerNetwork": {
    "title": "对等网络配置",
    "subtitle": "配置其他站点的公网IP地址，建立站点到站点的安全连接",
    // ... 更多翻译
  }
}
```

### 英文 (en.json)
```json
{
  "peerNetwork": {
    "title": "Peer Network Configuration",
    "subtitle": "Configure public IP addresses of other sites and establish site-to-site secure connections",
    // ... 更多翻译
  }
}
```

## 🎨 UI 特性

### 1. 企业徽章
```tsx
<span className="px-2 py-0.5 text-[10px] font-semibold bg-gradient-to-r from-blue-500 to-purple-500 text-white rounded-full">
  Enterprise
</span>
```

### 2. 状态徽章
- **已连接**：绿色徽章 + CheckCircleIcon
- **未连接**：灰色徽章 + XCircleIcon

### 3. 统计卡片
- 蓝色：总站点数
- 绿色：已连接
- 紫色：总流量
- 黄色：平均延迟

### 4. 模态框
- 全屏遮罩
- 居中显示
- 响应式设计
- 滚动支持

## 📊 示例数据

### 企业用户（enterprise@example.com）

**对等站点列表：**

| 站点名称 | 公网IP | 状态 | 流量 (↓/↑) | 延迟 |
|---------|--------|------|-----------|------|
| 北京分公司 | 203.0.113.101 | 已连接 | 125.8GB / 98.3GB | 12ms |
| 上海分公司 | 203.0.113.102 | 已连接 | 85.2GB / 67.5GB | 18ms |
| 深圳办事处 | 203.0.113.103 | 未连接 | 42.1GB / 35.8GB | 25ms |

**网络拓扑：**
```
总部（主站点）
203.0.113.100:51820
10.1.0.0/16
├── 北京分公司 (10.2.0.0/16)
├── 上海分公司 (10.3.0.0/16)
└── 深圳办事处 (10.4.0.0/16)
```

## 🔒 安全特性

1. **权限验证**：多层权限检查
2. **输入验证**：严格的表单验证
3. **CIDR验证**：IP段格式验证
4. **密钥验证**：公钥格式验证
5. **确认对话框**：删除操作需要确认

## 🚦 路由保护

```
/dashboard/peer-network
    ↓
判断是否登录？
├── 否 → 跳转到 /login
└── 是 ↓
    判断是否企业用户？
    ├── 否 → 跳转到 /dashboard
    └── 是 → 显示对等网络页面
```

## 📝 配置文件示例

下载的 WireGuard 配置文件格式：

```ini
[Interface]
# 站点名称: 北京分公司
# 描述: 北京研发中心
PrivateKey = [请填入您的私钥]
Address = 10.2.0.0/16
ListenPort = 51820

[Peer]
# 主站点
PublicKey = MainOffice1234567890PublicKey==
Endpoint = 203.0.113.100:51820
AllowedIPs = 10.1.0.0/16
PersistentKeepalive = 25
```

## 🎯 优势

1. **简化配置**：可视化界面，无需手动编辑配置文件
2. **实时监控**：查看连接状态和流量统计
3. **快速部署**：一键下载配置文件
4. **安全可靠**：基于 WireGuard 协议
5. **企业级**：支持多站点互联

## 🔄 未来扩展

- [ ] 拓扑图可视化
- [ ] 自动发现对等站点
- [ ] 负载均衡配置
- [ ] 多路径路由
- [ ] 流量限速配置
- [ ] 防火墙规则管理
- [ ] 监控告警通知
- [ ] 日志审计功能

