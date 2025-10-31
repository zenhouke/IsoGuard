# WireGuard VPN 计费系统设计文档

## 1. 系统概述

### 1.1 设计目标

本计费系统基于网络命名空间隔离的 WireGuard 多租户架构，实现精准的流量计量、灵活的计费策略和完善的支付管理。

#### 核心目标
- **精准计量**：多层级流量统计，确保计费数据准确可靠
- **灵活计费**：支持多种计费模式（流量、时长、套餐）
- **实时监控**：分钟级使用量监控和配额检查
- **防欺诈**：多数据源交叉验证，异常行为检测
- **自动化**：自动生成账单、扣款、欠费处理

### 1.2 计费模式

#### 个人用户计费
```
基础费用：
├─ 套餐费：月付/年付订阅制
├─ 独立出口IP费：每个IP按天/月计费
└─ 功能费：多设备、优先支持等

使用费用（超额计费）：
├─ 流量费：按GB计费
├─ 时长费：按小时计费
└─ 带宽费：按峰值带宽计费
```

#### 企业用户计费
```
基础费用：
├─ 企业套餐费：按人数阶梯定价
├─ 企业出口IP费：共享IP或独立IP
└─ SD-WAN组网费：企业互通功能

增值服务：
├─ 额外用户席位
├─ 独立命名空间资源
├─ 专线带宽保障
└─ 高级安全审计
```

### 1.3 定价策略矩阵

| 套餐类型 | 免费版 | 标准版 | 专业版 | 企业版 |
|---------|--------|--------|--------|--------|
| **个人用户** |
| 月流量配额 | 5GB | 100GB | 无限 | N/A |
| 出口IP | 共享 | 独立 | 多地域 | N/A |
| 带宽限制 | 5Mbps | 50Mbps | 不限速 | N/A |
| 并发设备 | 1台 | 3台 | 10台 | N/A |
| 价格/月 | $0 | $9.99 | $29.99 | N/A |
| **企业用户** |
| 最小用户数 | N/A | 5人 | 20人 | 50人 |
| 人均流量 | N/A | 500GB | 无限 | 无限 |
| 企业互通 | N/A | ✓ | ✓ | ✓ |
| 出口IP | N/A | 共享 | 独立 | 多个 |
| 专属支持 | N/A | - | ✓ | ✓ |
| 价格/月 | N/A | $49.99 | $299.99 | 定制 |

**超额计费：**
- 流量超额：$0.10/GB
- 额外用户席位：$8/人/月
- 额外出口IP：$5/个/月
- 带宽加速包：$19.99/月（+50Mbps）

## 2. 计量架构

### 2.1 多层级计量系统

```
┌────────────────────────────────────────────────────────────┐
│              数据采集层（Data Collection Layer）            │
└────────────────────────────────────────────────────────────┘

Level 1: WireGuard接口统计（主要数据源）
┌──────────────────────────────────────────────────────────┐
│ 命名空间: netns-user-{id}                                 │
│                                                           │
│ # 执行采集命令                                             │
│ ip netns exec netns-user-{id} wg show wg-user-{id} dump  │
│                                                           │
│ # 输出格式：                                               │
│ private_key public_key listen_port fwmark                 │
│ peer_public_key preshared_key endpoint allowed_ips       │
│   latest_handshake rx_bytes tx_bytes persistent_keepalive│
│                                                           │
│ 数据精度：字节级                                           │
│ 采集频率：每60秒                                           │
│ 可靠性：★★★★★（内核级统计）                               │
└──────────────────────────────────────────────────────────┘

Level 2: 网络接口统计（备份数据源）
┌──────────────────────────────────────────────────────────┐
│ veth接口统计：                                             │
│ /sys/class/net/veth-u{id}-ns/statistics/rx_bytes        │
│ /sys/class/net/veth-u{id}-ns/statistics/tx_bytes        │
│                                                           │
│ WireGuard接口统计：                                        │
│ ip netns exec netns-user-{id} \                          │
│   cat /sys/class/net/wg-user-{id}/statistics/rx_bytes   │
│                                                           │
│ 用途：交叉验证、异常检测                                    │
│ 可靠性：★★★★☆                                            │
└──────────────────────────────────────────────────────────┘

Level 3: iptables计数器（防篡改验证）
┌──────────────────────────────────────────────────────────┐
│ SNAT规则计数：                                             │
│ iptables -t nat -L POSTROUTING -n -v -x                  │
│ | grep "172.16.{x}.0/30"                                 │
│                                                           │
│ FORWARD规则计数：                                          │
│ iptables -L FORWARD -n -v -x | grep "veth-u{id}"        │
│                                                           │
│ 用途：                                                     │
│ • 检测流量绕过                                             │
│ • 审计合规                                                │
│ • 防止计量数据被篡改                                       │
└──────────────────────────────────────────────────────────┘

Level 4: 出口IP级别统计（最终验证）
┌──────────────────────────────────────────────────────────┐
│ 云厂商流量统计API（如果可用）：                            │
│ • AWS CloudWatch Metrics                                 │
│ • GCP Cloud Monitoring                                   │
│ • 阿里云监控                                              │
│                                                           │
│ 用途：月度账单对账                                         │
└──────────────────────────────────────────────────────────┘
```

### 2.2 实时采集流程

```
┌─────────────────────────────────────────────────────────┐
│ Metrics Collector Service (Go程序)                      │
├─────────────────────────────────────────────────────────┤
│                                                          │
│ func collectMetrics() {                                  │
│   ticker := time.NewTicker(1 * time.Minute)            │
│                                                          │
│   for range ticker.C {                                   │
│     // 1. 获取所有活跃命名空间                            │
│     namespaces := getActiveNamespaces()                  │
│                                                          │
│     for _, ns := range namespaces {                      │
│       // 2. 采集WireGuard统计                            │
│       stats := collectWireGuardStats(ns)                 │
│                                                          │
│       // 3. 计算增量                                     │
│       delta := calculateDelta(ns, stats)                │
│                                                          │
│       // 4. 写入时序数据库                               │
│       writeToInfluxDB(delta)                             │
│                                                          │
│       // 5. 更新Redis缓存（实时累计）                     │
│       updateRealtimeUsage(ns.UserID, delta)             │
│                                                          │
│       // 6. 检查配额                                     │
│       checkQuota(ns.UserID, delta)                      │
│     }                                                    │
│   }                                                      │
│ }                                                        │
└─────────────────────────────────────────────────────────┘
         ↓                    ↓                    ↓
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│  InfluxDB       │  │  Redis Cache     │  │  PostgreSQL     │
│  (时序数据)      │  │  (实时累计)      │  │  (持久化存储)    │
│                 │  │                  │  │                 │
│ • 原始数据点     │  │ • 日使用量       │  │ • 日聚合记录    │
│ • 1分钟粒度     │  │ • 月使用量       │  │ • 账单数据      │
│ • 保留30天      │  │ • TTL: 48小时    │  │ • 永久保留      │
└─────────────────┘  └─────────────────┘  └─────────────────┘
```

### 2.3 数据存储策略

#### Redis缓存结构
```
实时使用量缓存（快速查询）：

Key格式：
├─ usage:user:{user_id}:daily:{YYYY-MM-DD}:rx
├─ usage:user:{user_id}:daily:{YYYY-MM-DD}:tx
├─ usage:user:{user_id}:monthly:{YYYY-MM}:rx
├─ usage:user:{user_id}:monthly:{YYYY-MM}:tx
└─ usage:user:{user_id}:last_update

操作：
├─ INCRBY - 累加流量
├─ GET - 查询当前使用量
├─ EXPIRE - 48小时后自动清理
└─ 每小时同步到PostgreSQL
```

#### InfluxDB时序数据
```
Measurement: wireguard_traffic

Tags:
├─ user_id
├─ namespace_id
├─ peer_public_key
└─ region

Fields:
├─ rx_bytes (BIGINT)
├─ tx_bytes (BIGINT)
├─ rx_packets (BIGINT)
├─ tx_packets (BIGINT)
└─ handshake_timestamp

Retention Policy:
├─ Raw data: 30天
└─ Downsampled (1小时): 2年
```

#### PostgreSQL持久化
```
每日聚合数据（usage_records表）：
├─ 每天凌晨0点，聚合前一天的数据
├─ 从InfluxDB读取，写入PostgreSQL
├─ 用于账单生成和历史查询
└─ 按月分区存储
```

### 2.4 配额检查机制

```
实时配额检查流程：

┌─────────────────────────────────────────────────────────┐
│ 每分钟执行（在metrics采集后）                            │
├─────────────────────────────────────────────────────────┤
│ func checkQuota(userID int, delta UsageDelta) {         │
│   // 1. 获取用户套餐                                     │
│   subscription := getActiveSubscription(userID)         │
│   plan := subscription.Plan                             │
│                                                          │
│   // 2. 获取本月使用量                                   │
│   monthlyUsage := getMonthlyUsage(userID)               │
│   totalGB := (monthlyUsage.RxBytes + TxBytes) / GB     │
│                                                          │
│   // 3. 检查配额                                         │
│   if plan.MonthlyTrafficGB != nil {                     │
│     quota := *plan.MonthlyTrafficGB                     │
│                                                          │
│     // 配额使用率                                        │
│     usagePercent := (totalGB / quota) * 100             │
│                                                          │
│     // 触发不同阈值的动作                                │
│     switch {                                             │
│     case usagePercent >= 100:                           │
│       handleQuotaExceeded(userID, totalGB, quota)       │
│     case usagePercent >= 90:                            │
│       sendQuotaWarning(userID, "90%", quota-totalGB)    │
│     case usagePercent >= 80:                            │
│       sendQuotaWarning(userID, "80%", quota-totalGB)    │
│     }                                                    │
│   }                                                      │
│ }                                                        │
└─────────────────────────────────────────────────────────┘

配额超限处理策略：

方案A：限速模式（推荐）
├─ 降低用户带宽到1Mbps
├─ 保持服务可用
├─ 通知用户升级套餐或购买流量包
└─ 实现：tc qdisc限速

方案B：停止服务模式
├─ 从WireGuard移除Peer
├─ 完全停止服务
├─ 通知用户充值或升级
└─ 用户付费后自动恢复

方案C：超额计费模式
├─ 继续提供服务
├─ 按超额流量计费（$0.10/GB）
├─ 月底账单包含超额费用
└─ 需要用户授权自动扣款
```

## 3. 数据库设计

### 3.1 核心表结构

```sql
-- =====================================================
-- 套餐管理
-- =====================================================

CREATE TABLE billing_plans (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    plan_type VARCHAR(20) NOT NULL,              -- individual | enterprise
    tier VARCHAR(20) NOT NULL,                    -- free | standard | professional | enterprise
    
    -- 配额限制
    monthly_traffic_gb INT,                       -- NULL=无限
    max_bandwidth_mbps INT,                       -- 最大带宽
    max_concurrent_devices INT DEFAULT 1,
    max_regions INT DEFAULT 1,                    -- 最大可用地域数
    
    -- 企业特有配置
    min_users INT,                                -- 最小用户数
    max_users INT,                                -- 最大用户数
    included_users INT,                           -- 套餐包含用户数
    price_per_additional_user DECIMAL(10,2),      -- 额外用户单价
    
    -- 功能权限
    dedicated_ip BOOLEAN DEFAULT false,
    multi_region BOOLEAN DEFAULT false,
    enterprise_interconnect BOOLEAN DEFAULT false,
    priority_support BOOLEAN DEFAULT false,
    advanced_analytics BOOLEAN DEFAULT false,
    api_access BOOLEAN DEFAULT false,
    
    -- 价格
    price_monthly DECIMAL(10,2) NOT NULL,
    price_yearly DECIMAL(10,2),
    currency VARCHAR(10) DEFAULT 'USD',
    
    -- 超额计费配置
    allow_overage BOOLEAN DEFAULT false,
    overage_price_per_gb DECIMAL(10,4),
    overage_auto_charge BOOLEAN DEFAULT false,
    
    -- 状态
    status VARCHAR(20) DEFAULT 'active',
    display_order INT DEFAULT 0,
    is_public BOOLEAN DEFAULT true,               -- 是否公开展示
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 初始化套餐数据
INSERT INTO billing_plans (name, plan_type, tier, monthly_traffic_gb, max_bandwidth_mbps, 
                           max_concurrent_devices, dedicated_ip, price_monthly, price_yearly) 
VALUES
('免费版', 'individual', 'free', 5, 5, 1, false, 0, 0),
('标准版', 'individual', 'standard', 100, 50, 3, true, 9.99, 99.99),
('专业版', 'individual', 'professional', NULL, NULL, 10, true, 29.99, 299.99),
('企业标准版', 'enterprise', 'standard', NULL, 100, 100, true, 49.99, 499.99),
('企业专业版', 'enterprise', 'professional', NULL, NULL, 500, true, 299.99, 2999.99);

-- =====================================================
-- 订阅管理
-- =====================================================

CREATE TABLE user_subscriptions (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    plan_id INT NOT NULL,
    enterprise_id INT,
    
    -- 订阅周期
    billing_cycle VARCHAR(20) NOT NULL,           -- monthly | yearly
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    current_period_start DATE NOT NULL,
    current_period_end DATE NOT NULL,
    next_billing_date DATE NOT NULL,
    
    -- 价格快照（记录订阅时的价格）
    price DECIMAL(10,2) NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    
    -- 企业特有
    purchased_users INT,                          -- 购买的用户席位数
    used_users INT DEFAULT 0,                     -- 已使用席位数
    
    -- 折扣
    discount_code VARCHAR(50),
    discount_percent DECIMAL(5,2),
    discount_amount DECIMAL(10,2),
    
    -- 状态管理
    status VARCHAR(20) DEFAULT 'active',          -- active | suspended | cancelled | expired
    auto_renew BOOLEAN DEFAULT true,
    cancellation_reason TEXT,
    
    -- 试用
    trial_end_date DATE,
    is_trial BOOLEAN DEFAULT false,
    
    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    cancelled_at TIMESTAMP,
    suspended_at TIMESTAMP,
    
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (plan_id) REFERENCES billing_plans(id),
    FOREIGN KEY (enterprise_id) REFERENCES enterprises(id)
);

CREATE INDEX idx_subscriptions_user ON user_subscriptions(user_id);
CREATE INDEX idx_subscriptions_next_billing ON user_subscriptions(next_billing_date) 
    WHERE status = 'active';
CREATE INDEX idx_subscriptions_enterprise ON user_subscriptions(enterprise_id);

-- =====================================================
-- 使用量记录（按天聚合）
-- =====================================================

CREATE TABLE usage_records (
    id BIGSERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    namespace_id VARCHAR(100),
    record_date DATE NOT NULL,
    
    -- 流量统计（字节）
    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,
    total_bytes BIGINT GENERATED ALWAYS AS (rx_bytes + tx_bytes) STORED,
    total_gb DECIMAL(10,2) GENERATED ALWAYS AS (
        ROUND((rx_bytes + tx_bytes)::NUMERIC / 1073741824, 2)
    ) STORED,
    
    -- 连接统计
    online_seconds INT DEFAULT 0,
    connection_count INT DEFAULT 0,
    handshake_count INT DEFAULT 0,
    
    -- 峰值统计
    peak_bandwidth_mbps INT DEFAULT 0,
    peak_time TIMESTAMP,
    
    -- 超额计费
    quota_gb DECIMAL(10,2),                       -- 当日配额
    overage_gb DECIMAL(10,2) DEFAULT 0,
    overage_cost DECIMAL(10,2) DEFAULT 0,
    
    -- 数据来源标记
    data_source VARCHAR(20) DEFAULT 'wireguard',  -- wireguard | veth | manual
    is_verified BOOLEAN DEFAULT false,            -- 是否经过多源验证
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(user_id, record_date)
) PARTITION BY RANGE (record_date);

-- 创建分区（按月）
CREATE TABLE usage_records_2025_01 PARTITION OF usage_records
    FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');
CREATE TABLE usage_records_2025_02 PARTITION OF usage_records
    FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');
-- ... 根据需要继续创建分区

CREATE INDEX idx_usage_user_date ON usage_records(user_id, record_date DESC);
CREATE INDEX idx_usage_date ON usage_records(record_date);

-- =====================================================
-- 账单管理
-- =====================================================

CREATE TABLE invoices (
    id SERIAL PRIMARY KEY,
    invoice_number VARCHAR(50) UNIQUE NOT NULL,   -- INV-2025-01-00001
    user_id INT NOT NULL,
    enterprise_id INT,
    subscription_id INT,
    
    -- 账单周期
    billing_period_start DATE NOT NULL,
    billing_period_end DATE NOT NULL,
    
    -- 金额
    subtotal DECIMAL(10,2) NOT NULL,
    tax_rate DECIMAL(5,2) DEFAULT 0,
    tax_amount DECIMAL(10,2) DEFAULT 0,
    discount_amount DECIMAL(10,2) DEFAULT 0,
    total DECIMAL(10,2) NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    
    -- 支付状态
    status VARCHAR(20) DEFAULT 'pending',          -- pending | paid | overdue | cancelled | refunded
    payment_status VARCHAR(20),                    -- unpaid | processing | paid | failed
    due_date DATE NOT NULL,
    paid_date TIMESTAMP,
    
    -- 支付方式
    payment_method VARCHAR(50),
    payment_transaction_id VARCHAR(100),
    
    -- 备注
    notes TEXT,
    internal_notes TEXT,
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (enterprise_id) REFERENCES enterprises(id),
    FOREIGN KEY (subscription_id) REFERENCES user_subscriptions(id)
);

CREATE INDEX idx_invoices_user ON invoices(user_id);
CREATE INDEX idx_invoices_status ON invoices(status);
CREATE INDEX idx_invoices_due_date ON invoices(due_date) WHERE status IN ('pending', 'overdue');
CREATE INDEX idx_invoices_number ON invoices(invoice_number);

-- =====================================================
-- 账单明细
-- =====================================================

CREATE TABLE invoice_items (
    id SERIAL PRIMARY KEY,
    invoice_id INT NOT NULL,
    
    -- 项目信息
    item_type VARCHAR(50) NOT NULL,               -- subscription | overage | addon | ip | adjustment
    description TEXT NOT NULL,
    
    -- 计量
    quantity DECIMAL(10,2) NOT NULL,
    unit_price DECIMAL(10,4) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    
    -- 关联资源
    plan_id INT,
    usage_record_id BIGINT,
    
    -- 时间段（如果适用）
    period_start DATE,
    period_end DATE,
    
    created_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE CASCADE,
    FOREIGN KEY (plan_id) REFERENCES billing_plans(id)
);

CREATE INDEX idx_invoice_items_invoice ON invoice_items(invoice_id);

-- =====================================================
-- 支付交易
-- =====================================================

CREATE TABLE payment_transactions (
    id SERIAL PRIMARY KEY,
    transaction_id VARCHAR(100) UNIQUE NOT NULL,
    user_id INT NOT NULL,
    invoice_id INT,
    
    -- 金额
    amount DECIMAL(10,2) NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    
    -- 支付方式
    payment_method VARCHAR(50) NOT NULL,           -- credit_card | paypal | stripe | alipay | wechat | crypto
    payment_provider VARCHAR(50) NOT NULL,         -- stripe | paypal | alipay | blockchain
    provider_transaction_id VARCHAR(100),
    provider_metadata JSONB,
    
    -- 状态
    status VARCHAR(20) NOT NULL,                   -- pending | processing | success | failed | refunded | cancelled
    failure_reason TEXT,
    failure_code VARCHAR(50),
    
    -- 退款
    refund_amount DECIMAL(10,2),
    refund_reason TEXT,
    refunded_at TIMESTAMP,
    
    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP,
    
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (invoice_id) REFERENCES invoices(id)
);

CREATE INDEX idx_payment_user ON payment_transactions(user_id);
CREATE INDEX idx_payment_invoice ON payment_transactions(invoice_id);
CREATE INDEX idx_payment_status ON payment_transactions(status, created_at DESC);
CREATE INDEX idx_payment_provider_id ON payment_transactions(provider_transaction_id);
```

### 3.2 钱包和余额系统

```sql
-- =====================================================
-- 用户钱包（预付费）
-- =====================================================

CREATE TABLE user_wallets (
    id SERIAL PRIMARY KEY,
    user_id INT UNIQUE NOT NULL,
    
    -- 余额
    balance DECIMAL(10,2) DEFAULT 0 CHECK (balance >= 0),
    frozen_balance DECIMAL(10,2) DEFAULT 0,       -- 冻结金额
    available_balance DECIMAL(10,2) GENERATED ALWAYS AS (balance - frozen_balance) STORED,
    currency VARCHAR(10) DEFAULT 'USD',
    
    -- 自动充值设置
    auto_recharge BOOLEAN DEFAULT false,
    recharge_threshold DECIMAL(10,2),             -- 低于此金额自动充值
    recharge_amount DECIMAL(10,2),
    recharge_payment_method VARCHAR(50),
    
    -- 信用额度（企业用户）
    credit_limit DECIMAL(10,2) DEFAULT 0,
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- =====================================================
-- 钱包交易记录
-- =====================================================

CREATE TABLE wallet_transactions (
    id BIGSERIAL PRIMARY KEY,
    wallet_id INT NOT NULL,
    user_id INT NOT NULL,
    
    -- 交易类型
    transaction_type VARCHAR(20) NOT NULL,        -- deposit | deduct | refund | freeze | unfreeze | adjustment
    amount DECIMAL(10,2) NOT NULL,
    balance_before DECIMAL(10,2) NOT NULL,
    balance_after DECIMAL(10,2) NOT NULL,
    
    -- 描述
    description TEXT NOT NULL,
    related_invoice_id INT,
    related_payment_id INT,
    
    -- 操作人（用于手动调整）
    operator_id INT,
    
    created_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (wallet_id) REFERENCES user_wallets(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (related_invoice_id) REFERENCES invoices(id),
    FOREIGN KEY (related_payment_id) REFERENCES payment_transactions(id)
);

CREATE INDEX idx_wallet_trans_wallet ON wallet_transactions(wallet_id, created_at DESC);
CREATE INDEX idx_wallet_trans_user ON wallet_transactions(user_id, created_at DESC);
```

### 3.3 附加功能表

```sql
-- =====================================================
-- 优惠码管理
-- =====================================================

CREATE TABLE discount_codes (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(100),
    
    -- 折扣类型
    discount_type VARCHAR(20) NOT NULL,           -- percent | fixed_amount | trial_extension
    discount_value DECIMAL(10,2) NOT NULL,
    
    -- 适用范围
    applicable_plans INT[],                       -- NULL=所有套餐
    applicable_user_type VARCHAR(20),             -- individual | enterprise | NULL=所有
    min_purchase_amount DECIMAL(10,2),
    
    -- 有效期
    valid_from DATE NOT NULL,
    valid_until DATE NOT NULL,
    
    -- 使用限制
    max_uses INT,                                 -- NULL=无限制
    used_count INT DEFAULT 0,
    max_uses_per_user INT DEFAULT 1,
    
    -- 状态
    status VARCHAR(20) DEFAULT 'active',
    
    created_at TIMESTAMP DEFAULT NOW(),
    created_by INT
);

-- =====================================================
-- 优惠码使用记录
-- =====================================================

CREATE TABLE discount_code_usage (
    id SERIAL PRIMARY KEY,
    discount_code_id INT NOT NULL,
    user_id INT NOT NULL,
    subscription_id INT,
    invoice_id INT,
    
    discount_amount DECIMAL(10,2) NOT NULL,
    
    used_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (discount_code_id) REFERENCES discount_codes(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (subscription_id) REFERENCES user_subscriptions(id),
    FOREIGN KEY (invoice_id) REFERENCES invoices(id)
);

-- =====================================================
-- 流量包（可选）
-- =====================================================

CREATE TABLE traffic_packages (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    traffic_gb INT NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    currency VARCHAR(10) DEFAULT 'USD',
    valid_days INT DEFAULT 30,                    -- 有效期（天）
    
    status VARCHAR(20) DEFAULT 'active',
    display_order INT DEFAULT 0,
    
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE user_traffic_packages (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    package_id INT NOT NULL,
    
    traffic_gb INT NOT NULL,
    used_gb DECIMAL(10,2) DEFAULT 0,
    remaining_gb DECIMAL(10,2) GENERATED ALWAYS AS (traffic_gb - used_gb) STORED,
    
    purchase_date DATE NOT NULL,
    expire_date DATE NOT NULL,
    
    status VARCHAR(20) DEFAULT 'active',          -- active | used | expired
    
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (package_id) REFERENCES traffic_packages(id)
);
```

## 4. 计费业务流程

### 4.1 账单生成流程

```
定时任务：每天凌晨2:00执行

┌────────────────────────────────────────────────────┐
│ 1. 识别待生成账单的订阅                             │
├────────────────────────────────────────────────────┤
│ SELECT * FROM user_subscriptions                   │
│ WHERE next_billing_date = CURRENT_DATE             │
│   AND status = 'active'                            │
│   AND auto_renew = true                            │
│ ORDER BY id                                        │
└───────────────────┬────────────────────────────────┘
                    ↓
┌────────────────────────────────────────────────────┐
│ 2. 遍历每个订阅，计算账单                           │
├────────────────────────────────────────────────────┤
│ FOR EACH subscription:                             │
│                                                    │
│   a) 获取订阅信息                                   │
│   plan = subscription.plan                         │
│   period_start = subscription.current_period_start │
│   period_end = subscription.current_period_end     │
│                                                    │
│   b) 计算基础费用                                   │
│   base_cost = subscription.price                   │
│                                                    │
│   c) 查询使用量                                     │
│   usage = SUM(total_bytes) FROM usage_records     │
│          WHERE user_id = subscription.user_id      │
│            AND record_date BETWEEN period_start    │
│            AND period_end                          │
│                                                    │
│   d) 计算超额费用                                   │
│   IF plan.monthly_traffic_gb IS NOT NULL:         │
│     quota_bytes = plan.monthly_traffic_gb * GB     │
│     IF usage > quota_bytes:                        │
│       overage_gb = (usage - quota_bytes) / GB      │
│       overage_cost = overage_gb *                  │
│                      plan.overage_price_per_gb     │
│     ELSE:                                          │
│       overage_cost = 0                             │
│                                                    │
│   e) 计算附加费用                                   │
│   addon_costs = calculate_addon_costs(             │
│     user_id,                                       │
│     period_start,                                  │
│     period_end                                     │
│   )                                                │
│   // 包括：额外IP、额外用户席位等                   │
│                                                    │
│   f) 计算总额                                       │
│   subtotal = base_cost + overage_cost + addon_costs│
│   tax = calculate_tax(subtotal, user.region)      │
│   discount = apply_discount_code(user_id)         │
│   total = subtotal + tax - discount                │
└───────────────────┬────────────────────────────────┘
                    ↓
┌────────────────────────────────────────────────────┐
│ 3. 创建账单记录                                     │
├────────────────────────────────────────────────────┤
│ invoice = INSERT INTO invoices (                   │
│   invoice_number: generate_invoice_number(),       │
│   user_id: subscription.user_id,                   │
│   subscription_id: subscription.id,                │
│   billing_period_start: period_start,              │
│   billing_period_end: period_end,                  │
│   subtotal: subtotal,                              │
│   tax_amount: tax,                                 │
│   discount_amount: discount,                       │
│   total: total,                                    │
│   due_date: CURRENT_DATE + 7,                      │
│   status: 'pending'                                │
│ )                                                  │
│                                                    │
│ // 添加账单明细                                     │
│ INSERT INTO invoice_items (                        │
│   invoice_id: invoice.id,                          │
│   item_type: 'subscription',                       │
│   description: plan.name + ' 订阅费',              │
│   quantity: 1,                                     │
│   unit_price: base_cost,                           │
│   amount: base_cost                                │
│ )                                                  │
│                                                    │
│ IF overage_cost > 0:                               │
│   INSERT INTO invoice_items (                      │
│     item_type: 'overage',                          │
│     description: '超额流量费 (' + overage_gb + 'GB)',│
│     quantity: overage_gb,                          │
│     unit_price: plan.overage_price_per_gb,         │
│     amount: overage_cost                           │
│   )                                                │
└───────────────────┬────────────────────────────────┘
                    ↓
┌────────────────────────────────────────────────────┐
│ 4. 发送账单通知                                     │
├────────────────────────────────────────────────────┤
│ // 邮件通知                                         │
│ send_email(                                        │
│   to: user.email,                                  │
│   subject: '账单已生成 - ' + invoice_number,        │
│   body: render_invoice_email_template(invoice),    │
│   attachments: [generate_invoice_pdf(invoice)]     │
│ )                                                  │
│                                                    │
│ // 站内通知                                         │
│ create_notification(                               │
│   user_id: user.id,                                │
│   type: 'invoice_created',                         │
│   message: '新账单已生成，请及时支付'              │
│ )                                                  │
│                                                    │
│ // 短信通知（可选）                                 │
│ IF user.sms_notification_enabled:                  │
│   send_sms(user.phone, '账单' + invoice_number +   │
│            '已生成，金额$' + total)                 │
└───────────────────┬────────────────────────────────┘
                    ↓
┌────────────────────────────────────────────────────┐
│ 5. 尝试自动支付                                     │
├────────────────────────────────────────────────────┤
│ IF subscription.auto_renew = true                  │
│    AND user.default_payment_method IS NOT NULL:    │
│                                                    │
│   payment_result = charge_payment(                 │
│     user_id: user.id,                              │
│     invoice_id: invoice.id,                        │
│     amount: invoice.total,                         │
│     payment_method: user.default_payment_method    │
│   )                                                │
│                                                    │
│   IF payment_result.success:                       │
│     // 标记账单已支付                              │
│     UPDATE invoices                                │
│     SET status = 'paid',                           │
│         paid_date = NOW(),                         │
│         payment_transaction_id =                   │
│           payment_result.transaction_id            │
│     WHERE id = invoice.id                          │
│                                                    │
│     // 更新订阅周期                                 │
│     UPDATE user_subscriptions                      │
│     SET current_period_start = period_end + 1,     │
│         current_period_end =                       │
│           period_end + INTERVAL '1 month',         │
│         next_billing_date =                        │
│           next_billing_date + INTERVAL '1 month'   │
│     WHERE id = subscription.id                     │
│                                                    │
│     send_payment_success_notification()            │
│   ELSE:                                            │
│     send_payment_failed_notification()             │
└────────────────────────────────────────────────────┘
```

### 4.2 欠费处理流程

```
定时检查：每小时执行

┌────────────────────────────────────────────────────┐
│ 1. 识别逾期账单                                     │
├────────────────────────────────────────────────────┤
│ overdue_invoices = SELECT i.*, u.*                 │
│   FROM invoices i                                  │
│   JOIN users u ON i.user_id = u.id                │
│   WHERE i.status = 'pending'                       │
│     AND i.due_date < CURRENT_DATE                  │
│   ORDER BY i.due_date ASC                          │
└───────────────────┬────────────────────────────────┘
                    ↓
┌────────────────────────────────────────────────────┐
│ 2. 计算逾期天数并分级处理                           │
├────────────────────────────────────────────────────┤
│ FOR EACH invoice IN overdue_invoices:              │
│   days_overdue = CURRENT_DATE - invoice.due_date   │
│                                                    │
│   // 第一阶段：宽限期（1-3天）                       │
│   IF days_overdue >= 1 AND days_overdue <= 3:     │
│     handle_grace_period(invoice, user)             │
│                                                    │
│   // 第二阶段：限制服务（4-7天）                     │
│   ELSE IF days_overdue >= 4 AND days_overdue <= 7: │
│     handle_service_restriction(invoice, user)      │
│                                                    │
│   // 第三阶段：暂停服务（8-14天）                    │
│   ELSE IF days_overdue >= 8 AND days_overdue <= 14:│
│     handle_service_suspension(invoice, user)       │
│                                                    │
│   // 第四阶段：终止服务（>14天）                     │
│   ELSE IF days_overdue > 14:                       │
│     handle_service_termination(invoice, user)      │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ handle_grace_period() - 宽限期处理                  │
├────────────────────────────────────────────────────┤
│ 动作：                                              │
│ • 发送友好提醒邮件（第1、2、3天）                   │
│ • 站内通知提醒                                      │
│ • 限速至50% 原速度                                  │
│                                                    │
│ 实现：                                              │
│ send_reminder_email(user, invoice, days_overdue)   │
│ apply_speed_limit(user.namespace_id,               │
│                   user.plan.max_bandwidth * 0.5)   │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ handle_service_restriction() - 限制服务             │
├────────────────────────────────────────────────────┤
│ 动作：                                              │
│ • 发送警告邮件和短信                                │
│ • 限速至10Mbps                                     │
│ • 限制部分功能（如多设备登录）                       │
│ • 添加滞纳金（可选）                                │
│                                                    │
│ 实现：                                              │
│ send_warning_notification(user, invoice)           │
│ apply_speed_limit(user.namespace_id, 10)           │
│ disable_multi_device(user.id)                      │
│                                                    │
│ // 添加滞纳金                                       │
│ late_fee = invoice.total * 0.05  // 5%滞纳金       │
│ UPDATE invoices                                    │
│ SET total = total + late_fee,                      │
│     notes = '已添加滞纳金$' + late_fee              │
│ WHERE id = invoice.id                              │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ handle_service_suspension() - 暂停服务              │
├────────────────────────────────────────────────────┤
│ 动作：                                              │
│ • 发送服务暂停通知                                  │
│ • 从WireGuard移除Peer（断开连接）                  │
│ • 保留命名空间和数据（允许恢复）                     │
│ • 更新用户状态为suspended                          │
│                                                    │
│ 实现：                                              │
│ send_suspension_notice(user, invoice)              │
│                                                    │
│ // 移除WireGuard Peer                              │
│ ip netns exec netns-user-{id} wg set wg-user-{id} \│
│   peer {user.client_public_key} remove             │
│                                                    │
│ // 更新用户状态                                     │
│ UPDATE users                                       │
│ SET status = 'suspended',                          │
│     suspended_at = NOW(),                          │
│     suspension_reason = 'payment_overdue'          │
│ WHERE id = user.id                                 │
│                                                    │
│ // 记录事件日志                                     │
│ log_event('user_suspended', user.id, invoice.id)   │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ handle_service_termination() - 终止服务             │
├────────────────────────────────────────────────────┤
│ 动作：                                              │
│ • 发送服务终止通知                                  │
│ • 删除网络命名空间                                  │
│ • 释放出口IP和端口资源                              │
│ • 更新用户状态为terminated                          │
│ • 计划30天后删除所有数据                            │
│                                                    │
│ 实现：                                              │
│ send_termination_notice(user, invoice)             │
│                                                    │
│ // 完全清理网络资源                                 │
│ terminate_user_network_resources(user.id):         │
│   - 删除命名空间: ip netns delete netns-user-{id}  │
│   - 释放出口IP                                      │
│   - 回收端口到端口池                                │
│   - 清理iptables规则                                │
│                                                    │
│ // 更新账单状态                                     │
│ UPDATE invoices                                    │
│ SET status = 'cancelled',                          │
│     notes = '逾期超过14天，服务已终止'              │
│ WHERE id = invoice.id                              │
│                                                    │
│ // 更新订阅状态                                     │
│ UPDATE user_subscriptions                          │
│ SET status = 'cancelled',                          │
│     cancelled_at = NOW(),                          │
│     cancellation_reason = 'payment_overdue_termination'│
│ WHERE user_id = user.id AND status = 'active'      │
│                                                    │
│ // 计划数据删除                                     │
│ schedule_data_deletion(user.id, days: 30)          │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ 恢复服务流程（用户付款后）                          │
├────────────────────────────────────────────────────┤
│ ON payment_received(invoice_id):                   │
│                                                    │
│   invoice = get_invoice(invoice_id)                │
│   user = get_user(invoice.user_id)                │
│                                                    │
│   // 标记账单已支付                                 │
│   UPDATE invoices                                  │
│   SET status = 'paid',                             │
│       paid_date = NOW()                            │
│   WHERE id = invoice_id                            │
│                                                    │
│   // 根据用户当前状态决定恢复方式                    │
│   IF user.status = 'suspended':                    │
│     // 快速恢复：重新添加Peer                       │
│     restore_user_service_quick(user.id)            │
│                                                    │
│   ELSE IF user.status = 'terminated':              │
│     // 完全重建：需要重新创建所有资源                │
│     restore_user_service_full(user.id)             │
│                                                    │
│   // 更新用户状态                                   │
│   UPDATE users                                     │
│   SET status = 'active',                           │
│       suspended_at = NULL                          │
│   WHERE id = user.id                               │
│                                                    │
│   // 发送恢复通知                                   │
│   send_service_restored_notification(user)         │
└────────────────────────────────────────────────────┘
```

### 4.3 支付处理流程

```
支付网关集成流程：

┌────────────────────────────────────────────────────┐
│ 1. 用户发起支付                                     │
├────────────────────────────────────────────────────┤
│ POST /api/v1/billing/pay                           │
│ {                                                  │
│   "invoice_id": 123,                               │
│   "payment_method": "credit_card",                 │
│   "payment_provider": "stripe"                     │
│ }                                                  │
└───────────────────┬────────────────────────────────┘
                    ↓
┌────────────────────────────────────────────────────┐
│ 2. 创建支付交易记录                                 │
├────────────────────────────────────────────────────┤
│ transaction = INSERT INTO payment_transactions (    │
│   transaction_id: generate_unique_id(),            │
│   user_id: user.id,                                │
│   invoice_id: invoice.id,                          │
│   amount: invoice.total,                           │
│   payment_method: 'credit_card',                   │
│   payment_provider: 'stripe',                      │
│   status: 'pending'                                │
│ )                                                  │
└───────────────────┬────────────────────────────────┘
                    ↓
┌────────────────────────────────────────────────────┐
│ 3. 调用支付网关API                                  │
├────────────────────────────────────────────────────┤
│ IF provider == 'stripe':                           │
│   result = stripe.PaymentIntents.create(           │
│     amount: invoice.total * 100,  // cents         │
│     currency: 'usd',                               │
│     customer: user.stripe_customer_id,             │
│     payment_method: user.stripe_payment_method_id, │
│     confirm: true,                                 │
│     metadata: {                                    │
│       invoice_id: invoice.id,                      │
│       transaction_id: transaction.transaction_id   │
│     }                                              │
│   )                                                │
│                                                    │
│ ELSE IF provider == 'paypal':                      │
│   result = paypal.create_payment(...)              │
│                                                    │
│ ELSE IF provider == 'alipay':                      │
│   result = alipay.trade_create(...)                │
└───────────────────┬────────────────────────────────┘
                    ↓
┌────────────────────────────────────────────────────┐
│ 4. 处理支付结果                                     │
├────────────────────────────────────────────────────┤
│ IF result.status == 'succeeded':                   │
│   // 更新交易状态                                   │
│   UPDATE payment_transactions                      │
│   SET status = 'success',                          │
│       provider_transaction_id = result.id,         │
│       completed_at = NOW()                         │
│   WHERE id = transaction.id                        │
│                                                    │
│   // 更新账单状态                                   │
│   UPDATE invoices                                  │
│   SET status = 'paid',                             │
│       payment_status = 'paid',                     │
│       paid_date = NOW(),                           │
│       payment_transaction_id = transaction.id      │
│   WHERE id = invoice.id                            │
│                                                    │
│   // 如果用户被暂停，恢复服务                        │
│   IF user.status == 'suspended':                   │
│     restore_user_service(user.id)                  │
│                                                    │
│   // 发送支付成功通知                               │
│   send_payment_success_email(user, invoice)        │
│                                                    │
│ ELSE IF result.status == 'requires_action':        │
│   // 需要3D验证等额外操作                           │
│   return {                                         │
│     status: 'requires_action',                     │
│     client_secret: result.client_secret            │
│   }                                                │
│                                                    │
│ ELSE:  // failed                                   │
│   // 更新交易状态为失败                             │
│   UPDATE payment_transactions                      │
│   SET status = 'failed',                           │
│       failure_reason = result.error.message        │
│   WHERE id = transaction.id                        │
│                                                    │
│   // 发送支付失败通知                               │
│   send_payment_failed_email(user, invoice)         │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ Webhook处理（异步支付通知）                         │
├────────────────────────────────────────────────────┤
│ POST /webhooks/stripe                              │
│                                                    │
│ // 验证签名                                         │
│ IF NOT verify_webhook_signature(request):          │
│   return 400                                       │
│                                                    │
│ event = parse_webhook_event(request.body)          │
│                                                    │
│ SWITCH event.type:                                 │
│   CASE 'payment_intent.succeeded':                 │
│     handle_payment_success(event.data)             │
│                                                    │
│   CASE 'payment_intent.payment_failed':            │
│     handle_payment_failed(event.data)              │
│                                                    │
│   CASE 'charge.refunded':                          │
│     handle_refund(event.data)                      │
└────────────────────────────────────────────────────┘
```

## 5. 与命名空间架构的集成

### 5.1 集成点设计

```
计费系统与netns架构的集成：

┌────────────────────────────────────────────────────┐
│ 集成点1: 用户创建时                                 │
├────────────────────────────────────────────────────┤
│ CreateUser(userInfo):                              │
│   1. 检查是否有有效订阅                             │
│      subscription = get_active_subscription(        │
│                       userInfo.user_id)            │
│      IF subscription IS NULL:                      │
│        return error("需要订阅套餐")                 │
│                                                    │
│   2. 验证套餐配额                                   │
│      IF subscription.plan.max_concurrent_devices:  │
│        active_devices = count_active_devices(      │
│                          userInfo.user_id)         │
│        IF active_devices >= max_concurrent_devices: │
│          return error("超过设备数限制")             │
│                                                    │
│   3. 初始化使用量记录                               │
│      INSERT INTO usage_records (                   │
│        user_id, record_date,                       │
│        rx_bytes: 0, tx_bytes: 0                    │
│      )                                             │
│                                                    │
│   4. 初始化Redis计数器                              │
│      redis.SET("usage:user:{id}:daily:{date}:rx", 0)│
│      redis.SET("usage:user:{id}:monthly:{month}:rx",0)│
│                                                    │
│   5. 继续创建命名空间流程...                        │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ 集成点2: 命名空间创建后                             │
├────────────────────────────────────────────────────┤
│ OnNamespaceCreated(namespace):                     │
│   1. 记录资源成本                                   │
│      IF user.plan.dedicated_ip:                    │
│        egress_ip_cost = 5.00  // $5/月             │
│      port_cost = 0  // 端口免费                    │
│                                                    │
│   2. 启动流量采集器                                 │
│      start_metrics_collector(namespace.id)         │
│                                                    │
│   3. 配置配额限制（如果有）                          │
│      IF plan.monthly_traffic_gb IS NOT NULL:       │
│        quota_bytes = plan.monthly_traffic_gb * GB  │
│        redis.SET("quota:user:{id}:monthly",        │
│                  quota_bytes)                      │
│                                                    │
│   4. 配置带宽限制                                   │
│      IF plan.max_bandwidth_mbps IS NOT NULL:       │
│        apply_bandwidth_limit(                      │
│          namespace.id,                             │
│          plan.max_bandwidth_mbps                   │
│        )                                           │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ 集成点3: 流量统计时                                 │
├────────────────────────────────────────────────────┤
│ OnMetricsCollected(namespace, stats):              │
│   1. 更新Redis实时计数                              │
│      delta_rx = stats.rx_bytes - last_stats.rx_bytes│
│      delta_tx = stats.tx_bytes - last_stats.tx_bytes│
│                                                    │
│      redis.INCRBY("usage:user:{id}:daily:{date}:rx",│
│                   delta_rx)                        │
│      redis.INCRBY("usage:user:{id}:monthly:{month}:rx",│
│                   delta_rx)                        │
│                                                    │
│   2. 检查配额                                       │
│      monthly_usage = redis.GET(                    │
│        "usage:user:{id}:monthly:{month}:rx"        │
│      ) + redis.GET(                                │
│        "usage:user:{id}:monthly:{month}:tx"        │
│      )                                             │
│                                                    │
│      quota = redis.GET("quota:user:{id}:monthly")  │
│                                                    │
│      IF monthly_usage >= quota:                    │
│        handle_quota_exceeded(user_id)              │
│      ELSE IF monthly_usage >= quota * 0.9:         │
│        send_quota_warning(user_id, "90%")          │
│      ELSE IF monthly_usage >= quota * 0.8:         │
│        send_quota_warning(user_id, "80%")          │
│                                                    │
│   3. 写入时序数据库                                 │
│      influxdb.write(                               │
│        measurement: "wireguard_traffic",           │
│        tags: {user_id, namespace_id},              │
│        fields: {delta_rx, delta_tx},               │
│        timestamp: now()                            │
│      )                                             │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ 集成点4: 配额超限处理                               │
├────────────────────────────────────────────────────┤
│ handle_quota_exceeded(user_id):                    │
│   user = get_user(user_id)                         │
│   plan = user.subscription.plan                    │
│                                                    │
│   IF plan.allow_overage:                           │
│     // 策略A: 超额计费，继续服务                     │
│     log("用户{id}超额，启用超额计费")                │
│     // 不做任何限制，月底计费                        │
│                                                    │
│   ELSE:                                            │
│     // 策略B: 限速                                  │
│     log("用户{id}超额，限速至1Mbps")                │
│     apply_speed_limit(user.namespace_id, 1)        │
│                                                    │
│     // 发送通知                                     │
│     send_notification(user_id,                     │
│       "流量已用完，已限速至1Mbps，" +               │
│       "请升级套餐或购买流量包")                      │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ 集成点5: 欠费暂停服务                               │
├────────────────────────────────────────────────────┤
│ suspend_user_service(user_id):                     │
│   user = get_user(user_id)                         │
│   namespace = get_namespace(user.namespace_id)     │
│                                                    │
│   // 移除WireGuard Peer（断开连接）                 │
│   exec("ip netns exec {namespace.id} " +           │
│        "wg set {wg_interface} " +                  │
│        "peer {user.public_key} remove")            │
│                                                    │
│   // 保留命名空间（宽限期内可恢复）                  │
│   UPDATE network_namespaces                        │
│   SET status = 'suspended'                         │
│   WHERE namespace_id = namespace.id                │
│                                                    │
│   // 停止流量采集                                   │
│   stop_metrics_collector(namespace.id)             │
│                                                    │
│   // 更新用户状态                                   │
│   UPDATE users                                     │
│   SET status = 'suspended',                        │
│       connection_status = 'offline'                │
│   WHERE id = user_id                               │
└────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────┐
│ 集成点6: 恢复服务                                   │
├────────────────────────────────────────────────────┤
│ restore_user_service(user_id):                     │
│   user = get_user(user_id)                         │
│   namespace = get_namespace(user.namespace_id)     │
│                                                    │
│   // 重新添加Peer                                   │
│   exec("ip netns exec {namespace.id} " +           │
│        "wg set {wg_interface} " +                  │
│        "peer {user.public_key} " +                 │
│        "allowed-ips {user.vpn_ip}/32")             │
│                                                    │
│   // 恢复命名空间状态                               │
│   UPDATE network_namespaces                        │
│   SET status = 'active'                            │
│   WHERE namespace_id = namespace.id                │
│                                                    │
│   // 重启流量采集                                   │
│   start_metrics_collector(namespace.id)            │
│                                                    │
│   // 更新用户状态                                   │
│   UPDATE users                                     │
│   SET status = 'active',                           │
│       suspended_at = NULL                          │
│   WHERE id = user_id                               │
│                                                    │
│   // 发送恢复通知                                   │
│   send_notification(user_id, "服务已恢复")         │
└────────────────────────────────────────────────────┘
```

### 5.2 带宽限制实现

```bash
# 使用tc (Traffic Control) 实现带宽限制

# 函数：为命名空间内的WG接口限速
apply_bandwidth_limit() {
    local namespace_id=$1
    local wg_interface=$2
    local bandwidth_mbps=$3
    
    # 转换Mbps到kbit
    local rate_kbit=$((bandwidth_mbps * 1000))
    
    # 在命名空间内执行
    ip netns exec ${namespace_id} tc qdisc add dev ${wg_interface} root tbf \
        rate ${rate_kbit}kbit \
        burst 32kbit \
        latency 400ms
        
    echo "已为 ${namespace_id} 设置 ${bandwidth_mbps}Mbps 带宽限制"
}

# 函数：移除带宽限制
remove_bandwidth_limit() {
    local namespace_id=$1
    local wg_interface=$2
    
    ip netns exec ${namespace_id} tc qdisc del dev ${wg_interface} root
    
    echo "已移除 ${namespace_id} 的带宽限制"
}

# 示例：用户超额后限速
# apply_bandwidth_limit "netns-user-1" "wg-user-1" 1  # 限速至1Mbps
```

## 6. API设计

### 6.1 用户端API

```
计费相关API端点：

套餐管理：
├─ GET    /api/v1/billing/plans
│  └─ 获取可用套餐列表（公开）
├─ GET    /api/v1/billing/plans/:id
│  └─ 获取套餐详情
└─ POST   /api/v1/billing/subscribe
   └─ 订阅套餐

订阅管理：
├─ GET    /api/v1/billing/subscription
│  └─ 查看当前订阅信息
├─ PUT    /api/v1/billing/subscription
│  └─ 修改订阅（升级/降级）
├─ POST   /api/v1/billing/subscription/cancel
│  └─ 取消订阅
└─ POST   /api/v1/billing/subscription/renew
   └─ 续订

使用量查询：
├─ GET    /api/v1/billing/usage/current
│  └─ 获取当前使用量（实时）
├─ GET    /api/v1/billing/usage/daily
│  └─ 获取每日使用量（最近30天）
├─ GET    /api/v1/billing/usage/monthly
│  └─ 获取每月使用量
└─ GET    /api/v1/billing/usage/history
   └─ 获取历史使用记录

账单管理：
├─ GET    /api/v1/billing/invoices
│  └─ 获取账单列表
├─ GET    /api/v1/billing/invoices/:id
│  └─ 获取账单详情
├─ GET    /api/v1/billing/invoices/:id/pdf
│  └─ 下载账单PDF
└─ GET    /api/v1/billing/invoices/upcoming
   └─ 预览下期账单

支付管理：
├─ POST   /api/v1/billing/pay
│  └─ 支付账单
├─ GET    /api/v1/billing/payment-methods
│  └─ 获取支付方式列表
├─ POST   /api/v1/billing/payment-methods
│  └─ 添加支付方式
├─ DELETE /api/v1/billing/payment-methods/:id
│  └─ 删除支付方式
└─ PUT    /api/v1/billing/payment-methods/:id/default
   └─ 设置默认支付方式

钱包管理：
├─ GET    /api/v1/billing/wallet
│  └─ 查看钱包余额
├─ POST   /api/v1/billing/wallet/recharge
│  └─ 充值
└─ GET    /api/v1/billing/wallet/transactions
   └─ 钱包交易记录

优惠码：
└─ POST   /api/v1/billing/apply-discount
   └─ 应用优惠码
```

### 6.2 管理端API

```
管理员专用API：

用户计费管理：
├─ GET    /api/v1/admin/billing/users
│  └─ 查看所有用户计费信息
├─ GET    /api/v1/admin/billing/users/:id
│  └─ 查看指定用户计费详情
├─ GET    /api/v1/admin/billing/users/:id/usage
│  └─ 查看用户使用量
├─ POST   /api/v1/admin/billing/users/:id/adjust
│  └─ 调整用户余额/配额
└─ POST   /api/v1/admin/billing/users/:id/grant-credit
   └─ 授予信用额度

账单管理：
├─ POST   /api/v1/admin/billing/generate-invoices
│  └─ 手动触发账单生成
├─ PUT    /api/v1/admin/billing/invoices/:id
│  └─ 修改账单
├─ POST   /api/v1/admin/billing/invoices/:id/void
│  └─ 作废账单
└─ POST   /api/v1/admin/billing/invoices/:id/write-off
   └─ 核销账单

套餐管理：
├─ POST   /api/v1/admin/billing/plans
│  └─ 创建新套餐
├─ PUT    /api/v1/admin/billing/plans/:id
│  └─ 修改套餐
└─ DELETE /api/v1/admin/billing/plans/:id
   └─ 删除套餐

优惠码管理：
├─ POST   /api/v1/admin/billing/discount-codes
│  └─ 创建优惠码
├─ PUT    /api/v1/admin/billing/discount-codes/:id
│  └─ 修改优惠码
├─ DELETE /api/v1/admin/billing/discount-codes/:id
│  └─ 删除优惠码
└─ GET    /api/v1/admin/billing/discount-codes/:code/usage
   └─ 查看优惠码使用情况

财务报表：
├─ GET    /api/v1/admin/billing/reports/revenue
│  └─ 收入报表
├─ GET    /api/v1/admin/billing/reports/usage
│  └─ 使用量统计
├─ GET    /api/v1/admin/billing/reports/churn
│  └─ 流失率报告
└─ GET    /api/v1/admin/billing/reports/arpu
   └─ 人均收入报告

异常处理：
├─ GET    /api/v1/admin/billing/overdue
│  └─ 查看逾期账单
├─ GET    /api/v1/admin/billing/anomalies
│  └─ 查看异常使用记录
└─ POST   /api/v1/admin/billing/reconcile
   └─ 账单对账
```

## 7. 监控和告警

### 7.1 关键监控指标

```
Prometheus Metrics:

计费系统健康：
├─ billing_invoice_generation_duration_seconds
│  └─ 账单生成耗时
├─ billing_invoice_generation_errors_total
│  └─ 账单生成失败次数
└─ billing_payment_processing_duration_seconds
   └─ 支付处理耗时

用户使用量：
├─ wireguard_user_traffic_bytes_total{user_id, direction}
│  └─ 用户总流量（rx/tx）
├─ wireguard_user_traffic_gb_current_month{user_id}
│  └─ 用户当月流量(GB)
├─ wireguard_user_quota_usage_percent{user_id}
│  └─ 配额使用百分比
└─ wireguard_user_bandwidth_mbps{user_id}
   └─ 用户当前带宽

收入指标：
├─ billing_mrr_usd
│  └─ 月度经常性收入(MRR)
├─ billing_arr_usd
│  └─ 年度经常性收入(ARR)
├─ billing_churn_rate_percent
│  └─ 流失率
└─ billing_arpu_usd
   └─ 人均收入(ARPU)

账单状态：
├─ billing_invoices_total{status}
│  └─ 各状态账单数量
├─ billing_overdue_invoices_total
│  └─ 逾期账单数量
└─ billing_revenue_total_usd{period}
   └─ 总收入
```

### 7.2 告警规则

```yaml
# Prometheus Alert Rules

groups:
- name: billing_alerts
  rules:
  
  # 账单生成失败
  - alert: InvoiceGenerationFailing
    expr: rate(billing_invoice_generation_errors_total[5m]) > 0.1
    for: 5m
    labels:
      severity: critical
    annotations:
      summary: "账单生成失败率过高"
      description: "最近5分钟账单生成失败率 > 10%"
  
  # 支付失败率过高
  - alert: HighPaymentFailureRate
    expr: rate(billing_payment_failed_total[1h]) / rate(billing_payment_attempted_total[1h]) > 0.2
    for: 10m
    labels:
      severity: warning
    annotations:
      summary: "支付失败率过高"
      description: "最近1小时支付失败率 > 20%"
  
  # 大量用户超额
  - alert: MassiveQuotaExceeded
    expr: count(wireguard_user_quota_usage_percent > 100) > 100
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "大量用户超出配额"
      description: "{{ $value }}个用户超出流量配额"
  
  # 流失率异常
  - alert: HighChurnRate
    expr: billing_churn_rate_percent > 10
    for: 1h
    labels:
      severity: warning
    annotations:
      summary: "用户流失率过高"
      description: "当前流失率: {{ $value }}%"
  
  # 逾期账单过多
  - alert: TooManyOverdueInvoices
    expr: billing_overdue_invoices_total > 50
    for: 1h
    labels:
      severity: info
    annotations:
      summary: "逾期账单过多"
      description: "当前有 {{ $value }} 个逾期账单"
```

---

**文档版本**: v1.0  
**创建日期**: 2025-01-01  
**最后更新**: 2025-01-01  
**作者**: WG-Manager Team  
**相关文档**: `netns-isolation-architecture.md`

