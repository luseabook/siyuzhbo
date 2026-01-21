# Design Document: 支付风控优化

## Overview

本设计文档描述汇付天下支付接口的风控规避优化方案。通过金额随机化、商品描述差异化、请求流水号优化等技术手段，降低触发风控的概率，提升支付成功率。

### 核心策略

1. **金额随机化**：在原订单金额基础上添加 0.01-0.99 元随机零头
2. **商品描述差异化**：包含商品名称和时间戳
3. **请求流水号优化**：增加随机字符提高唯一性
4. **前端防重复点击**：小程序支付按钮加载状态管理

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        小程序前端                                │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  订单详情页 (packageOrder/pages/detail/index.js)         │   │
│  │  - 支付按钮状态管理 (paying: boolean)                    │   │
│  │  - 加载提示 ("支付中...")                                │   │
│  │  - 重复点击 toast 提示                                   │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼ POST /api/v1/user/payment
┌─────────────────────────────────────────────────────────────────┐
│                        后端服务                                  │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  PaymentService.createHuifuPayment()                     │   │
│  │  1. 生成随机零头 (1-99分)                                │   │
│  │  2. 构建差异化商品描述                                   │   │
│  │  3. 生成优化的请求流水号                                 │   │
│  │  4. 记录原始金额和实际支付金额                           │   │
│  └─────────────────────────────────────────────────────────┘   │
│                              │                                   │
│                              ▼                                   │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  payment.GenerateReqSeqID() - 优化后的流水号生成         │   │
│  │  payment.BuildGoodsDesc() - 差异化商品描述生成           │   │
│  │  payment.GenerateRandomCents() - 随机零头生成            │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      汇付天下 API                                │
│  POST /v3/trade/payment/jspay                                   │
│  - trans_amt: 实际支付金额（含随机零头）                        │
│  - goods_desc: 差异化商品描述                                   │
│  - req_seq_id: 优化后的请求流水号                               │
└─────────────────────────────────────────────────────────────────┘
```

## Components and Interfaces

### 1. 后端组件

#### 1.1 随机零头生成器 (pkg/payment/random_cents.go)

```go
// 常量定义
const (
    MinRandomCents = 1  // 最小随机分（1分 = 0.01元）
    MaxRandomCents = 99 // 最大随机分（99分 = 0.99元）
)

// GenerateRandomCents 生成随机零头（单位：分）
func GenerateRandomCents() int

// ApplyRandomCents 将随机零头应用到金额上
// 返回：实际支付金额、随机零头金额
func ApplyRandomCents(originalAmount float64) (actualAmount float64, randomCents int)
```

#### 1.2 商品描述生成器 (pkg/payment/goods_desc.go)

```go
// BuildGoodsDesc 构建差异化商品描述
// 格式：商品名前8字符-HHMMSS
func BuildGoodsDesc(productName string) string
```

#### 1.3 请求流水号生成器 (pkg/payment/huifu_client.go)

```go
// GenerateReqSeqID 生成优化的请求流水号
// 格式：yyyyMMddHHmmss + 6位随机字符（字母数字混合）
// 总长度：20字符
func GenerateReqSeqID() string
```

#### 1.4 支付服务修改 (internal/tenant/service/payment_service.go)

```go
// PaymentRecord 新增字段
type PaymentRecord struct {
    // ... 现有字段
    OriginalAmount float64 // 原始订单金额
    ActualAmount   float64 // 实际支付金额（含随机零头）
    RandomCents    int     // 随机零头（分）
}

// createHuifuPayment 修改
// 1. 调用 ApplyRandomCents 生成随机零头
// 2. 调用 BuildGoodsDesc 生成商品描述
// 3. 记录 OriginalAmount 和 ActualAmount
```

### 2. 前端组件

#### 2.1 订单详情页 (frontend/miniprogram/packageOrder/pages/detail/index.js)

```javascript
data: {
    paying: false,  // 支付中状态
}

// 支付按钮点击处理
async handlePay() {
    if (this.data.paying) {
        wx.showToast({ title: '正在处理中，请稍候', icon: 'none' });
        return;
    }
    
    this.setData({ paying: true });
    
    try {
        // 调用支付接口
        await this.createPayment();
    } finally {
        this.setData({ paying: false });
    }
}
```

## Data Models

### PaymentRecord 表结构变更

```sql
-- 新增字段
ALTER TABLE payments ADD COLUMN IF NOT EXISTS original_amount DECIMAL(10,2);
ALTER TABLE payments ADD COLUMN IF NOT EXISTS actual_amount DECIMAL(10,2);
ALTER TABLE payments ADD COLUMN IF NOT EXISTS random_cents INTEGER DEFAULT 0;

-- 说明：
-- original_amount: 原始订单金额
-- actual_amount: 实际支付金额（含随机零头）
-- random_cents: 随机零头（单位：分）
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 随机零头范围正确性

*For any* 调用 GenerateRandomCents()，返回值 SHALL 在 [MinRandomCents, MaxRandomCents] 范围内（即 1-99 分）

**Validates: Requirements 1.1, 5.1**

### Property 2: 金额计算正确性

*For any* 原始金额 originalAmount，调用 ApplyRandomCents(originalAmount) 后：
- actualAmount = originalAmount + randomCents/100
- randomCents 在 [1, 99] 范围内
- actualAmount > originalAmount

**Validates: Requirements 1.1**

### Property 3: 商品描述格式正确性

*For any* 商品名称 productName，调用 BuildGoodsDesc(productName) 后：
- 结果包含 productName 的前 8 个字符（或全部字符如果不足8个）
- 结果包含 6 位数字的时间戳（HHMMSS 格式）
- 当 productName 为空时，使用"商品"作为前缀

**Validates: Requirements 2.1, 2.2, 2.3**

### Property 4: 请求流水号格式正确性

*For any* 调用 GenerateReqSeqID()：
- 结果前 14 位是有效的日期时间格式（yyyyMMddHHmmss）
- 结果包含字母数字混合的随机部分
- 结果总长度不超过 32 个字符

**Validates: Requirements 3.1, 3.2, 3.3**

### Property 5: 退款金额正确性

*For any* 支付记录，退款时使用的金额 SHALL 等于 actual_amount（实际支付金额），而非 original_amount

**Validates: Requirements 1.4**

## Error Handling

### 后端错误处理

| 场景 | 处理方式 |
|------|----------|
| 随机数生成失败 | 使用固定值 50 分作为降级方案 |
| 商品名称包含特殊字符 | 过滤非法字符，保留中英文和数字 |
| 数据库字段更新失败 | 记录日志，不影响支付流程 |

### 前端错误处理

| 场景 | 处理方式 |
|------|----------|
| 支付接口超时 | 恢复按钮状态，提示"网络超时，请重试" |
| 支付失败 | 恢复按钮状态，显示具体错误信息 |
| 用户取消支付 | 恢复按钮状态，无提示 |

## Testing Strategy

### 单元测试

使用 Go 标准测试框架：

1. **随机零头生成测试**
   - 测试 GenerateRandomCents() 返回值范围
   - 测试 ApplyRandomCents() 金额计算正确性

2. **商品描述生成测试**
   - 测试正常商品名称
   - 测试空商品名称
   - 测试超长商品名称
   - 测试包含特殊字符的商品名称

3. **请求流水号生成测试**
   - 测试格式正确性
   - 测试长度限制
   - 测试唯一性（多次调用不重复）

### 属性测试

使用 `github.com/leanovate/gopter` 进行属性测试：

1. **Property 1 测试**：随机零头范围
2. **Property 2 测试**：金额计算
3. **Property 3 测试**：商品描述格式
4. **Property 4 测试**：流水号格式

### 前端测试

手动测试：
1. 快速连续点击支付按钮
2. 验证加载状态显示
3. 验证 toast 提示显示
