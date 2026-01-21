# Design Document: Multi-Merchant Payment Service

## Overview

本设计文档描述租户端微信多商户收款服务的技术实现方案。该服务允许租户配置多个微信支付商户号，在用户支付时根据配置的策略（随机、加权随机、轮询、智能路由）选择商户号进行收款。

系统核心目标是**降低微信支付风控风险**，通过以下策略实现：
1. **金额离散化** - 随机立减/随机尾数，避免整数金额和固定金额重复
2. **流量分散** - 多商户号轮询，分散单商户号交易压力
3. **智能路由** - 基于商户号当日限额使用率、成功率动态分配
4. **频率控制** - 交易冷却时间、流量整形，模拟真实营业时间分布
5. **数据透传** - 详尽的商品信息、真实IP、用户行为轨迹

系统基于现有的支付配置架构进行扩展，保持与现有微信支付、支付宝、汇付天下支付的兼容性。

## Architecture

```mermaid
graph TB
    subgraph Frontend["租户管理端 (Vue3 + Element Plus)"]
        UI[PaymentConfig.vue]
        MerchantList[商户号列表组件]
        MerchantForm[商户号表单组件]
        StrategyConfig[策略配置组件]
        RandomAmountConfig[随机金额配置组件]
    end

    subgraph Backend["租户后端 (Go + Gin)"]
        Handler[Payment Handler]
        MerchantService[Merchant Account Service]
        RouterService[Payment Router Service]
        RandomService[Random Amount Service]
        MonitorService[Merchant Monitor Service]
        CallbackHandler[Callback Handler]
        RefundService[Refund Service]
    end

    subgraph Database["PostgreSQL"]
        MerchantTable[(wechat_merchant_accounts)]
        ConfigTable[(payment_router_config)]
        StatsTable[(merchant_payment_stats)]
        AuditTable[(merchant_audit_logs)]
    end

    subgraph External["外部服务"]
        WechatPay[微信支付API]
    end

    UI --> MerchantList
    UI --> StrategyConfig
    UI --> RandomAmountConfig
    MerchantList --> MerchantForm

    MerchantList --> Handler
    StrategyConfig --> Handler
    RandomAmountConfig --> Handler

    Handler --> MerchantService
    Handler --> RouterService
    Handler --> RandomService
    Handler --> MonitorService

    MerchantService --> MerchantTable
    MerchantService --> AuditTable
    RouterService --> ConfigTable
    MonitorService --> StatsTable

    RouterService --> MerchantService
    CallbackHandler --> MerchantService
    RefundService --> MerchantService

    RouterService --> WechatPay
    CallbackHandler --> WechatPay
    RefundService --> WechatPay
```

## Components and Interfaces

### 1. 数据模型

#### WechatMerchantAccount (商户号账户)

```go
type WechatMerchantAccount struct {
    ID           string    `json:"id" db:"id"`
    TenantID     string    `json:"tenant_id" db:"tenant_id"`
    Name         string    `json:"name" db:"name"`                   // 商户号名称（便于识别）
    AppID        string    `json:"app_id" db:"app_id"`               // 微信AppID
    MchID        string    `json:"mch_id" db:"mch_id"`               // 商户号
    APIKey       string    `json:"-" db:"api_key"`                   // API密钥（加密存储）
    APIKeyV3     string    `json:"-" db:"api_key_v3"`                // API V3密钥（加密存储）
    SerialNo     string    `json:"serial_no" db:"serial_no"`         // 证书序列号
    PrivateKey   string    `json:"-" db:"private_key"`               // 私钥（加密存储）
    Certificate  string    `json:"-" db:"certificate"`               // 证书（加密存储）
    NotifyURL    string    `json:"notify_url" db:"notify_url"`       // 回调地址
    Weight       int       `json:"weight" db:"weight"`               // 权重（用于加权随机）
    Enabled      bool      `json:"enabled" db:"enabled"`             // 是否启用
    IsDeleted    bool      `json:"is_deleted" db:"is_deleted"`       // 软删除标记
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
    DeletedAt    *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}
```

#### PaymentRouterConfig (路由配置)

```go
type PaymentRouterConfig struct {
    ID                  string  `json:"id" db:"id"`
    TenantID            string  `json:"tenant_id" db:"tenant_id"`
    
    // 商户号选择策略
    SelectionStrategy   string  `json:"selection_strategy" db:"selection_strategy"` // random, weighted, round_robin, smart
    
    // 随机金额配置
    RandomAmountEnabled bool    `json:"random_amount_enabled" db:"random_amount_enabled"`
    RandomAmountMin     int     `json:"random_amount_min" db:"random_amount_min"`   // 最小随机分（1-99）
    RandomAmountMax     int     `json:"random_amount_max" db:"random_amount_max"`   // 最大随机分（1-99）
    RandomAmountMode    string  `json:"random_amount_mode" db:"random_amount_mode"` // reduce(立减), add(加价), both(双向)
    
    // 自动禁用配置
    AutoDisableEnabled  bool    `json:"auto_disable_enabled" db:"auto_disable_enabled"`
    AutoDisableThreshold float64 `json:"auto_disable_threshold" db:"auto_disable_threshold"` // 成功率阈值
    
    // 频率控制配置
    CooldownEnabled     bool    `json:"cooldown_enabled" db:"cooldown_enabled"`
    CooldownSeconds     int     `json:"cooldown_seconds" db:"cooldown_seconds"`     // 同一用户支付冷却时间
    DailyLimitPerUser   int     `json:"daily_limit_per_user" db:"daily_limit_per_user"` // 单用户每日支付次数限制
    
    // 新号养护配置
    NewMerchantProtection bool   `json:"new_merchant_protection" db:"new_merchant_protection"`
    NewMerchantDays       int    `json:"new_merchant_days" db:"new_merchant_days"`       // 养护期天数
    NewMerchantMaxAmount  float64 `json:"new_merchant_max_amount" db:"new_merchant_max_amount"` // 养护期单笔限额
    NewMerchantDailyLimit float64 `json:"new_merchant_daily_limit" db:"new_merchant_daily_limit"` // 养护期日限额
    
    // 时间控制配置
    NightModeEnabled    bool    `json:"night_mode_enabled" db:"night_mode_enabled"`
    NightModeStart      string  `json:"night_mode_start" db:"night_mode_start"`     // 夜间模式开始时间 "01:00"
    NightModeEnd        string  `json:"night_mode_end" db:"night_mode_end"`         // 夜间模式结束时间 "05:00"
    NightModeMaxAmount  float64 `json:"night_mode_max_amount" db:"night_mode_max_amount"` // 夜间单笔限额
    
    MaxRetryCount       int     `json:"max_retry_count" db:"max_retry_count"`       // 最大重试次数
    CreatedAt           time.Time `json:"created_at" db:"created_at"`
    UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}
```

#### MerchantPaymentStats (商户支付统计)

```go
type MerchantPaymentStats struct {
    ID              string    `json:"id" db:"id"`
    MerchantID      string    `json:"merchant_id" db:"merchant_id"`
    Date            string    `json:"date" db:"date"`                 // 统计日期 YYYY-MM-DD
    TotalCount      int       `json:"total_count" db:"total_count"`
    SuccessCount    int       `json:"success_count" db:"success_count"`
    FailureCount    int       `json:"failure_count" db:"failure_count"`
    TotalAmount     float64   `json:"total_amount" db:"total_amount"`
    SuccessAmount   float64   `json:"success_amount" db:"success_amount"`
    SuccessRate     float64   `json:"success_rate" db:"success_rate"`
    DailyLimitUsage float64   `json:"daily_limit_usage" db:"daily_limit_usage"` // 日限额使用率
    LastFailReason  string    `json:"last_fail_reason" db:"last_fail_reason"`
    RiskScore       int       `json:"risk_score" db:"risk_score"`     // 风险评分 0-100
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}
```

#### UserPaymentBehavior (用户支付行为)

```go
type UserPaymentBehavior struct {
    ID              string    `json:"id" db:"id"`
    UserID          string    `json:"user_id" db:"user_id"`           // OpenID 或 会员ID
    Date            string    `json:"date" db:"date"`
    PaymentCount    int       `json:"payment_count" db:"payment_count"`
    TotalAmount     float64   `json:"total_amount" db:"total_amount"`
    LastPaymentAt   time.Time `json:"last_payment_at" db:"last_payment_at"`
    LastClientIP    string    `json:"last_client_ip" db:"last_client_ip"`
    CreatedAt       time.Time `json:"created_at" db:"created_at"`
    UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}
```

### 2. 服务接口

#### MerchantAccountService

```go
type MerchantAccountService interface {
    // 商户号管理
    Create(ctx context.Context, tenantID string, account *WechatMerchantAccount) error
    Update(ctx context.Context, tenantID string, id string, account *WechatMerchantAccount) error
    Delete(ctx context.Context, tenantID string, id string) error
    GetByID(ctx context.Context, tenantID string, id string) (*WechatMerchantAccount, error)
    List(ctx context.Context, tenantID string) ([]*WechatMerchantAccount, error)
    SetEnabled(ctx context.Context, tenantID string, id string, enabled bool) error
    
    // 凭证验证
    ValidateCredentials(ctx context.Context, account *WechatMerchantAccount) error
    
    // 根据商户号查找
    GetByMchID(ctx context.Context, tenantID string, mchID string) (*WechatMerchantAccount, error)
}
```

#### PaymentRouterService

```go
type PaymentRouterService interface {
    // 商户号选择
    SelectMerchant(ctx context.Context, tenantID string, req *PaymentRequest) (*WechatMerchantAccount, error)
    SelectMerchantExcluding(ctx context.Context, tenantID string, excludeIDs []string) (*WechatMerchantAccount, error)
    
    // 智能路由（基于限额使用率、成功率、风险评分）
    SmartSelectMerchant(ctx context.Context, tenantID string, amount float64) (*WechatMerchantAccount, error)
    
    // 配置管理
    GetConfig(ctx context.Context, tenantID string) (*PaymentRouterConfig, error)
    UpdateConfig(ctx context.Context, tenantID string, config *PaymentRouterConfig) error
    
    // 获取可用商户号列表
    GetAvailableMerchants(ctx context.Context, tenantID string) ([]*WechatMerchantAccount, error)
    
    // 频率控制检查
    CheckCooldown(ctx context.Context, tenantID string, userID string) (bool, int, error) // 返回是否可支付、剩余冷却秒数
    CheckDailyLimit(ctx context.Context, tenantID string, userID string) (bool, int, error) // 返回是否可支付、剩余次数
    
    // 时间控制检查
    CheckNightMode(ctx context.Context, tenantID string, amount float64) (bool, string, error) // 返回是否允许、原因
}
```

#### RandomAmountService

```go
type RandomAmountService interface {
    // 计算随机金额
    // mode: "reduce" 立减, "add" 加价, "both" 双向随机
    CalculateRandomAmount(ctx context.Context, tenantID string, orderID string, originalAmount float64) (actualAmount float64, randomCents int, err error)
    
    // 配置管理
    IsEnabled(ctx context.Context, tenantID string) (bool, error)
    GetConfig(ctx context.Context, tenantID string) (min int, max int, mode string, err error)
}
```

#### RiskControlService (风控服务)

```go
type RiskControlService interface {
    // 支付前风控检查
    PrePaymentCheck(ctx context.Context, tenantID string, req *PaymentRiskCheckRequest) (*RiskCheckResult, error)
    
    // 记录用户支付行为
    RecordUserBehavior(ctx context.Context, tenantID string, userID string, clientIP string, amount float64) error
    
    // 获取用户今日支付统计
    GetUserDailyStats(ctx context.Context, tenantID string, userID string) (*UserPaymentBehavior, error)
    
    // 检查是否为高风险交易
    IsHighRiskTransaction(ctx context.Context, tenantID string, req *PaymentRiskCheckRequest) (bool, []string, error)
}

type PaymentRiskCheckRequest struct {
    UserID       string  `json:"user_id"`
    OpenID       string  `json:"open_id"`
    ClientIP     string  `json:"client_ip"`
    Amount       float64 `json:"amount"`
    ProductName  string  `json:"product_name"`
    ProductCount int     `json:"product_count"`
    PageViewTime int     `json:"page_view_time"` // 用户在页面停留时间（秒）
}

type RiskCheckResult struct {
    Allowed       bool     `json:"allowed"`
    RiskLevel     string   `json:"risk_level"`     // low, medium, high
    Reasons       []string `json:"reasons"`
    RequireVerify bool     `json:"require_verify"` // 是否需要额外验证
    SuggestDelay  int      `json:"suggest_delay"`  // 建议延迟秒数
}
```

#### MerchantMonitorService

```go
type MerchantMonitorService interface {
    // 记录支付结果
    RecordPaymentResult(ctx context.Context, merchantID string, success bool, failReason string, amount float64) error
    
    // 获取统计
    GetStats(ctx context.Context, merchantID string, date string) (*MerchantPaymentStats, error)
    GetStatsSummary(ctx context.Context, merchantID string, days int) (*MerchantStatsSummary, error)
    
    // 健康检查
    CheckAndAutoDisable(ctx context.Context, tenantID string) error
    
    // 计算风险评分
    CalculateRiskScore(ctx context.Context, merchantID string) (int, error)
    
    // 获取商户号日限额使用率
    GetDailyLimitUsage(ctx context.Context, merchantID string) (float64, error)
}

type MerchantStatsSummary struct {
    MerchantID      string  `json:"merchant_id"`
    TotalDays       int     `json:"total_days"`
    TotalCount      int     `json:"total_count"`
    SuccessCount    int     `json:"success_count"`
    FailureCount    int     `json:"failure_count"`
    TotalAmount     float64 `json:"total_amount"`
    AvgSuccessRate  float64 `json:"avg_success_rate"`
    AvgRiskScore    int     `json:"avg_risk_score"`
    IsHealthy       bool    `json:"is_healthy"`
}
```

### 3. API 接口

#### 商户号管理 API

```
GET    /api/v1/operator/payment/merchants           # 获取商户号列表
POST   /api/v1/operator/payment/merchants           # 添加商户号
GET    /api/v1/operator/payment/merchants/:id       # 获取商户号详情
PUT    /api/v1/operator/payment/merchants/:id       # 更新商户号
DELETE /api/v1/operator/payment/merchants/:id       # 删除商户号
PUT    /api/v1/operator/payment/merchants/:id/enable  # 启用/禁用商户号
POST   /api/v1/operator/payment/merchants/:id/test  # 测试商户号连接
```

#### 路由配置 API

```
GET    /api/v1/operator/payment/router/config       # 获取路由配置
PUT    /api/v1/operator/payment/router/config       # 更新路由配置
```

#### 统计 API

```
GET    /api/v1/operator/payment/merchants/:id/stats # 获取商户号统计
GET    /api/v1/operator/payment/stats/summary       # 获取汇总统计
```

## Data Models

### 数据库表结构

#### wechat_merchant_accounts 表

```sql
CREATE TABLE {tenant_schema}.wechat_merchant_accounts (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    name VARCHAR(100) NOT NULL,
    app_id VARCHAR(100) NOT NULL,
    mch_id VARCHAR(50) NOT NULL,
    api_key TEXT NOT NULL,           -- AES-256 加密
    api_key_v3 TEXT,                 -- AES-256 加密
    serial_no VARCHAR(100),
    private_key TEXT,                -- AES-256 加密
    certificate TEXT,                -- AES-256 加密
    notify_url VARCHAR(500),
    weight INT DEFAULT 1,
    enabled BOOLEAN DEFAULT true,
    is_deleted BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP,
    UNIQUE(mch_id) WHERE is_deleted = false
);

CREATE INDEX idx_merchant_accounts_enabled ON {tenant_schema}.wechat_merchant_accounts(enabled) WHERE is_deleted = false;
CREATE INDEX idx_merchant_accounts_mch_id ON {tenant_schema}.wechat_merchant_accounts(mch_id);
```

#### payment_router_config 表

```sql
CREATE TABLE {tenant_schema}.payment_router_config (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    
    -- 商户号选择策略
    selection_strategy VARCHAR(20) DEFAULT 'random',  -- random, weighted, round_robin, smart
    
    -- 随机金额配置
    random_amount_enabled BOOLEAN DEFAULT false,
    random_amount_min INT DEFAULT 1,
    random_amount_max INT DEFAULT 50,
    random_amount_mode VARCHAR(10) DEFAULT 'reduce',  -- reduce, add, both
    
    -- 自动禁用配置
    auto_disable_enabled BOOLEAN DEFAULT false,
    auto_disable_threshold DECIMAL(5,2) DEFAULT 0.80,
    
    -- 频率控制配置
    cooldown_enabled BOOLEAN DEFAULT false,
    cooldown_seconds INT DEFAULT 60,
    daily_limit_per_user INT DEFAULT 10,
    
    -- 新号养护配置
    new_merchant_protection BOOLEAN DEFAULT true,
    new_merchant_days INT DEFAULT 7,
    new_merchant_max_amount DECIMAL(12,2) DEFAULT 500.00,
    new_merchant_daily_limit DECIMAL(12,2) DEFAULT 5000.00,
    
    -- 时间控制配置
    night_mode_enabled BOOLEAN DEFAULT false,
    night_mode_start VARCHAR(5) DEFAULT '01:00',
    night_mode_end VARCHAR(5) DEFAULT '05:00',
    night_mode_max_amount DECIMAL(12,2) DEFAULT 200.00,
    
    max_retry_count INT DEFAULT 3,
    round_robin_index INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

#### merchant_payment_stats 表

```sql
CREATE TABLE {tenant_schema}.merchant_payment_stats (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    merchant_id VARCHAR(36) NOT NULL REFERENCES {tenant_schema}.wechat_merchant_accounts(id),
    date DATE NOT NULL,
    total_count INT DEFAULT 0,
    success_count INT DEFAULT 0,
    failure_count INT DEFAULT 0,
    total_amount DECIMAL(12,2) DEFAULT 0,
    success_amount DECIMAL(12,2) DEFAULT 0,
    success_rate DECIMAL(5,4) DEFAULT 0,
    daily_limit_usage DECIMAL(5,4) DEFAULT 0,
    last_fail_reason TEXT,
    risk_score INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(merchant_id, date)
);

CREATE INDEX idx_merchant_stats_date ON {tenant_schema}.merchant_payment_stats(date);
CREATE INDEX idx_merchant_stats_risk ON {tenant_schema}.merchant_payment_stats(risk_score);
```

#### user_payment_behavior 表

```sql
CREATE TABLE {tenant_schema}.user_payment_behavior (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    user_id VARCHAR(100) NOT NULL,
    date DATE NOT NULL,
    payment_count INT DEFAULT 0,
    total_amount DECIMAL(12,2) DEFAULT 0,
    last_payment_at TIMESTAMP,
    last_client_ip VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(user_id, date)
);

CREATE INDEX idx_user_behavior_date ON {tenant_schema}.user_payment_behavior(date);
CREATE INDEX idx_user_behavior_user ON {tenant_schema}.user_payment_behavior(user_id);
```

#### merchant_audit_logs 表

```sql
CREATE TABLE {tenant_schema}.merchant_audit_logs (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid()::text,
    merchant_id VARCHAR(36) NOT NULL,
    action VARCHAR(50) NOT NULL,      -- create, update, delete, enable, disable
    operator_id VARCHAR(36),
    old_value JSONB,
    new_value JSONB,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_merchant ON {tenant_schema}.merchant_audit_logs(merchant_id);
CREATE INDEX idx_audit_logs_created ON {tenant_schema}.merchant_audit_logs(created_at);
```

### 支付记录扩展

在现有 payment_records 表中添加字段：

```sql
ALTER TABLE {tenant_schema}.payment_records 
ADD COLUMN merchant_account_id VARCHAR(36),
ADD COLUMN original_amount DECIMAL(12,2),
ADD COLUMN random_cents INT DEFAULT 0,
ADD COLUMN client_ip VARCHAR(50),
ADD COLUMN risk_check_result JSONB;
```

## 智能路由算法

### Smart Selection Algorithm

智能路由综合考虑以下因素选择最优商户号：

```go
func (s *PaymentRouterService) SmartSelectMerchant(ctx context.Context, tenantID string, amount float64) (*WechatMerchantAccount, error) {
    merchants := s.GetAvailableMerchants(ctx, tenantID)
    
    var bestMerchant *WechatMerchantAccount
    var bestScore float64 = -1
    
    for _, m := range merchants {
        stats := s.monitorService.GetStats(ctx, m.ID, today())
        
        // 计算综合评分 (0-100)
        score := calculateMerchantScore(m, stats, amount)
        
        if score > bestScore {
            bestScore = score
            bestMerchant = m
        }
    }
    
    return bestMerchant, nil
}

func calculateMerchantScore(m *WechatMerchantAccount, stats *MerchantPaymentStats, amount float64) float64 {
    // 权重配置
    const (
        weightSuccessRate    = 0.35  // 成功率权重
        weightLimitUsage     = 0.25  // 限额使用率权重（越低越好）
        weightRiskScore      = 0.20  // 风险评分权重（越低越好）
        weightConfigWeight   = 0.10  // 配置权重
        weightNewProtection  = 0.10  // 新号保护权重
    )
    
    // 成功率评分 (0-100)
    successScore := stats.SuccessRate * 100
    
    // 限额使用率评分 (越低越好)
    limitScore := (1 - stats.DailyLimitUsage) * 100
    
    // 风险评分 (越低越好)
    riskScore := float64(100 - stats.RiskScore)
    
    // 配置权重评分
    weightScore := float64(m.Weight) / 10 * 100
    
    // 新号保护评分（新号在养护期内降低评分）
    newProtectionScore := 100.0
    if isNewMerchant(m) && amount > config.NewMerchantMaxAmount {
        newProtectionScore = 0 // 新号不接受大额
    }
    
    return successScore*weightSuccessRate +
           limitScore*weightLimitUsage +
           riskScore*weightRiskScore +
           weightScore*weightConfigWeight +
           newProtectionScore*weightNewProtection
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Merchant Account Storage Integrity

*For any* tenant and any set of merchant accounts created, listing merchant accounts SHALL return all non-deleted accounts with correct data (excluding soft-deleted ones).

**Validates: Requirements 1.1, 1.4, 9.4**

### Property 2: Disabled Account Exclusion

*For any* payment routing request, the selected merchant account SHALL always be from the set of enabled, non-deleted accounts only.

**Validates: Requirements 1.5, 2.5**

### Property 3: Random Selection Validity

*For any* random selection from a pool of N enabled merchants, the selected merchant SHALL be one of the N enabled merchants.

**Validates: Requirements 2.1**

### Property 4: Weighted Selection Distribution

*For any* weighted random selection over a large number of iterations, the selection frequency of each merchant SHALL approximate its weight proportion (within statistical tolerance).

**Validates: Requirements 2.2**

### Property 5: Round-Robin Sequence

*For any* sequence of N round-robin selections from M merchants, each merchant SHALL be selected exactly floor(N/M) or ceil(N/M) times.

**Validates: Requirements 2.3**

### Property 6: Payment Record Integrity

*For any* payment transaction, the payment record SHALL contain the correct merchant_account_id, original_amount, and actual_amount (with random cents if enabled).

**Validates: Requirements 3.2, 4.4, 5.4, 7.4**

### Property 7: Retry Limit Enforcement

*For any* payment with failures, the number of retry attempts SHALL not exceed the configured max_retry_count (default 3).

**Validates: Requirements 3.3, 3.4**

### Property 8: Callback Merchant Identification

*For any* payment callback with mch_id, the system SHALL correctly identify and use the corresponding merchant account for signature verification.

**Validates: Requirements 4.1, 4.2, 4.5**

### Property 9: Refund Merchant Consistency

*For any* refund request, the refund SHALL use the same merchant account that processed the original payment.

**Validates: Requirements 5.1, 5.2**

### Property 10: Random Amount Range Invariant

*For any* payment with random amount enabled, the random cents SHALL be within [random_amount_min, random_amount_max] range, and actual_amount SHALL equal original_amount + random_cents/100.

**Validates: Requirements 7.1, 7.2, 7.9**

### Property 11: Random Amount Determinism

*For any* order ID, calculating random amount multiple times SHALL produce the same random cents value.

**Validates: Requirements 7.6**

### Property 12: Statistics Accuracy

*For any* merchant account, the statistics (total_count, success_count, failure_count, success_rate) SHALL accurately reflect the actual payment results.

**Validates: Requirements 6.1, 6.2, 6.4**

### Property 13: Auto-Disable Threshold

*For any* merchant account with success_rate below auto_disable_threshold (when auto_disable_enabled is true), the account SHALL be automatically disabled.

**Validates: Requirements 6.3**

### Property 14: Sensitive Data Encryption Round-Trip

*For any* merchant account configuration, encrypting then decrypting sensitive fields (api_key, private_key, certificate) SHALL produce the original values.

**Validates: Requirements 9.1, 9.3, 9.5**

### Property 15: Audit Trail Completeness

*For any* merchant account modification (create, update, delete, enable, disable), an audit log entry SHALL be created with correct action and values.

**Validates: Requirements 9.2**

## Error Handling

### 错误类型定义

```go
var (
    ErrNoAvailableMerchant    = errors.New("no available merchant account")
    ErrMerchantNotFound       = errors.New("merchant account not found")
    ErrMerchantDeleted        = errors.New("merchant account has been deleted")
    ErrInvalidCredentials     = errors.New("invalid merchant credentials")
    ErrPaymentFailed          = errors.New("payment failed after all retries")
    ErrCallbackVerifyFailed   = errors.New("callback signature verification failed")
    ErrRefundMerchantDeleted  = errors.New("cannot refund: original merchant account deleted")
    ErrCooldownActive         = errors.New("payment cooldown active, please wait")
    ErrDailyLimitExceeded     = errors.New("daily payment limit exceeded")
    ErrNightModeRestricted    = errors.New("large amount payment restricted during night hours")
    ErrNewMerchantLimitExceeded = errors.New("new merchant account limit exceeded")
    ErrHighRiskTransaction    = errors.New("high risk transaction detected")
)
```

### 错误处理策略

1. **商户号选择失败**: 返回 ErrNoAvailableMerchant，前端提示用户稍后重试
2. **支付重试耗尽**: 记录所有失败原因，返回最后一次失败的详细信息
3. **回调验签失败**: 记录日志，返回失败响应给微信，不更新订单状态
4. **退款商户号已删除**: 返回错误，提示管理员手动处理
5. **冷却时间未到**: 返回剩余等待秒数，前端显示倒计时
6. **夜间模式限制**: 返回限制原因，建议用户使用其他支付方式或减少金额
7. **高风险交易**: 要求额外验证（短信验证码）或拒绝交易

### 风控触发时的降级策略

```go
func (s *PaymentService) HandleRiskControl(ctx context.Context, err error, req *PaymentRequest) (*PaymentResponse, error) {
    switch {
    case errors.Is(err, ErrHighRiskTransaction):
        // 引导用户使用其他支付方式
        return &PaymentResponse{
            Status: "risk_control",
            Message: "当前微信支付通道繁忙，建议使用支付宝支付可享受立减优惠",
            AlternativePayments: []string{"alipay", "huifu"},
        }, nil
        
    case errors.Is(err, ErrNightModeRestricted):
        // 建议分拆订单
        return &PaymentResponse{
            Status: "night_restricted",
            Message: "夜间大额支付受限，建议拆分订单或明天再支付",
            MaxAllowedAmount: s.config.NightModeMaxAmount,
        }, nil
        
    default:
        return nil, err
    }
}

## Testing Strategy

### 单元测试

- 商户号 CRUD 操作测试
- 选择策略算法测试（随机、加权、轮询）
- 随机金额计算测试
- 加密解密测试
- 回调签名验证测试

### 属性测试 (Property-Based Testing)

使用 Go 的 `gopter` 库进行属性测试：

```go
import "github.com/leanovate/gopter"
import "github.com/leanovate/gopter/gen"
import "github.com/leanovate/gopter/prop"
```

每个属性测试运行至少 100 次迭代，使用随机生成的输入数据验证属性是否成立。

### 集成测试

- 完整支付流程测试（选择商户号 → 发起支付 → 处理回调）
- 重试机制测试（模拟商户号失败）
- 退款流程测试
- 并发支付测试

### 测试覆盖要求

- 单元测试覆盖率 > 80%
- 所有属性测试通过
- 关键路径集成测试通过

