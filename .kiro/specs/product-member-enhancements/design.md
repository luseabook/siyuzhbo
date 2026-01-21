# Design Document: 商品会员增强功能

## Overview

本设计文档描述商品管理和会员管理的增强功能实现方案，包括：
1. 商品复制功能
2. 商品独立分佣策略
3. 会员ID搜索
4. 会员导入导出
5. 订单导出增加分佣信息

所有功能设计遵循向后兼容原则，确保不影响现有功能。

## Architecture

### 系统架构图

```mermaid
graph TB
    subgraph Frontend["前端 (Vue3 + Element Plus)"]
        PL[商品列表 list.vue]
        PF[商品表单 ProductForm.vue]
        ML[会员列表 member.vue]
        OE[订单导出 OrderExport.vue]
    end
    
    subgraph Backend["后端 (Go + Gin)"]
        PH[ProductHandler]
        PS[ProductService]
        PR[ProductRepository]
        MH[MemberHandler]
        MS[MemberService]
        MR[MemberRepository]
        CS[CommissionService]
    end
    
    subgraph Database["PostgreSQL"]
        PT[(products)]
        PCP[(product_commission_policy)]
        MT[(members)]
        OT[(orders)]
    end
    
    PL --> PH
    PF --> PH
    ML --> MH
    OE --> PH
    
    PH --> PS --> PR --> PT
    PS --> PR --> PCP
    MH --> MS --> MR --> MT
    CS --> PCP
    CS --> OT
```

## Components and Interfaces

### 1. 商品复制功能

#### 后端接口

```go
// POST /api/v1/operator/products/:id/copy
// 复制商品
type CopyProductResponse struct {
    Product *Product `json:"product"`
    Message string   `json:"message"`
}
```

#### 前端组件修改

- `frontend/tenant-web/src/views/product/list.vue`: 添加「复制」按钮
- `frontend/tenant-web/src/api/product.ts`: 添加 `copyProduct` API函数

### 2. 商品独立分佣策略

#### 后端接口

```go
// 商品分佣策略模型
type ProductCommissionPolicy struct {
    ID         string    `json:"id"`
    ProductID  string    `json:"product_id"`
    Enabled    bool      `json:"enabled"`
    FirstRate  float64   `json:"first_rate"`   // 一级分佣比例 0-100
    SecondRate float64   `json:"second_rate"`  // 二级分佣比例 0-100
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
}

// GET /api/v1/operator/products/:id/commission
// 获取商品分佣策略

// PUT /api/v1/operator/products/:id/commission
// 更新商品分佣策略
type UpdateCommissionRequest struct {
    Enabled    bool    `json:"enabled"`
    FirstRate  float64 `json:"first_rate" validate:"min=0,max=100"`
    SecondRate float64 `json:"second_rate" validate:"min=0,max=100"`
}
```

#### 前端组件修改

- `frontend/tenant-web/src/components/product/ProductForm.vue`: 添加「分佣设置」Tab
- `frontend/tenant-web/src/api/product.ts`: 添加分佣相关API函数

### 3. 会员ID搜索

#### 后端接口修改

```go
// MemberFilter 增加 member_id 字段
type MemberFilter struct {
    MemberID   string      `json:"member_id"`    // 新增：会员ID精确搜索
    Keyword    string      `json:"keyword"`
    Level      MemberLevel `json:"level"`
    // ... 其他字段保持不变
}
```

#### 前端组件修改

- `frontend/tenant-web/src/views/user/member.vue`: 添加会员ID搜索输入框

### 4. 会员导入导出

#### 后端接口

```go
// GET /api/v1/operator/members/export
// 导出会员数据
type MemberExportFilter struct {
    MemberIDs []string    `json:"member_ids"`   // 指定导出的会员ID
    Level     MemberLevel `json:"level"`
    StartDate *time.Time  `json:"start_date"`
    EndDate   *time.Time  `json:"end_date"`
}

// POST /api/v1/operator/members/import/preview
// 导入预览
type MemberImportPreviewRequest struct {
    Members []MemberImportUpdateItem `json:"members"`
}

type MemberImportUpdateItem struct {
    MemberID string      `json:"member_id" validate:"required"`
    Level    MemberLevel `json:"level"`
    Remark   string      `json:"remark"`
}

type MemberImportPreviewResponse struct {
    Total      int                      `json:"total"`
    Valid      int                      `json:"valid"`
    Invalid    int                      `json:"invalid"`
    Items      []MemberImportPreviewItem `json:"items"`
}

type MemberImportPreviewItem struct {
    MemberID    string `json:"member_id"`
    Nickname    string `json:"nickname"`
    CurrentLevel string `json:"current_level"`
    NewLevel    string `json:"new_level"`
    Status      string `json:"status"`  // valid, invalid, not_found
    Error       string `json:"error,omitempty"`
}

// POST /api/v1/operator/members/import/confirm
// 确认导入
type MemberImportConfirmRequest struct {
    Members []MemberImportUpdateItem `json:"members"`
}

type MemberImportConfirmResponse struct {
    Total   int      `json:"total"`
    Success int      `json:"success"`
    Failed  int      `json:"failed"`
    Errors  []string `json:"errors,omitempty"`
}
```

#### 前端组件

- `frontend/tenant-web/src/views/user/member.vue`: 添加导出按钮
- `frontend/tenant-web/src/components/user/MemberExport.vue`: 新建导出弹窗组件
- `frontend/tenant-web/src/components/user/MemberImport.vue`: 修改导入组件支持等级更新

### 5. 订单导出增加分佣信息

#### 后端接口修改

```go
// Order 模型增加分佣信息字段（用于导出）
type OrderExportItem struct {
    // ... 现有字段
    CommissionType   string  `json:"commission_type"`    // 系统默认/商品独立
    FirstRate        float64 `json:"first_rate"`         // 一级分佣比例
    SecondRate       float64 `json:"second_rate"`        // 二级分佣比例
    FirstCommission  float64 `json:"first_commission"`   // 一级分佣金额
    SecondCommission float64 `json:"second_commission"`  // 二级分佣金额
}
```

#### 前端组件修改

- `frontend/tenant-web/src/components/order/OrderExport.vue`: 添加分佣相关导出字段选项

## Data Models

### 数据库表设计

#### 新增表：product_commission_policy

```sql
CREATE TABLE product_commission_policy (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    product_id UUID NOT NULL UNIQUE,
    enabled BOOLEAN DEFAULT false,
    first_rate DECIMAL(5,2) DEFAULT 0,
    second_rate DECIMAL(5,2) DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT fk_product FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
);

CREATE INDEX idx_pcp_tenant_id ON product_commission_policy(tenant_id);
CREATE INDEX idx_pcp_product_id ON product_commission_policy(product_id);
```

### 数据流图

```mermaid
sequenceDiagram
    participant U as 用户
    participant F as 前端
    participant B as 后端
    participant DB as 数据库

    Note over U,DB: 商品复制流程
    U->>F: 点击复制按钮
    F->>B: POST /products/:id/copy
    B->>DB: 查询原商品数据
    DB-->>B: 返回商品数据
    B->>DB: 插入新商品(名称加副本后缀)
    B->>DB: 复制SKU数据
    B->>DB: 复制分佣策略
    DB-->>B: 返回新商品ID
    B-->>F: 返回新商品数据
    F-->>U: 显示成功提示

    Note over U,DB: 分佣计算流程
    U->>F: 创建订单
    F->>B: POST /orders
    B->>DB: 查询商品分佣策略
    alt 商品有独立分佣策略
        DB-->>B: 返回商品分佣策略
        B->>B: 使用商品分佣比例计算
    else 商品无独立分佣策略
        DB-->>B: 返回空
        B->>DB: 查询系统默认分佣策略
        DB-->>B: 返回系统分佣策略
        B->>B: 使用系统分佣比例计算
    end
    B->>DB: 保存订单和分佣记录
    B-->>F: 返回订单数据
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 商品复制保持数据完整性
*For any* 商品，复制后的新商品应包含原商品的所有基本信息（除ID、名称、销量、状态外），且原商品数据保持不变
**Validates: Requirements 1.2, 6.3**

### Property 2: 商品复制名称后缀
*For any* 商品名称，复制后的新商品名称应为原名称加上"(副本)"后缀
**Validates: Requirements 1.1**

### Property 3: SKU编码唯一性
*For any* 复制的商品，其SKU编码应与原商品的SKU编码不同
**Validates: Requirements 1.3**

### Property 4: 分佣比例范围验证
*For any* 分佣比例设置，一级和二级分佣比例值应在0-100之间
**Validates: Requirements 2.3**

### Property 5: 分佣策略优先级
*For any* 订单分佣计算，若商品设置了独立分佣策略且已启用，则使用商品分佣比例；否则使用系统默认分佣比例
**Validates: Requirements 2.4, 6.1**

### Property 6: 会员ID搜索精确匹配
*For any* 会员ID搜索，返回的会员记录ID应与搜索条件完全匹配
**Validates: Requirements 3.2**

### Property 7: 会员导出字段完整性
*For any* 会员导出操作，导出数据应包含所有必需字段：会员ID、昵称、手机号、等级、余额、积分、注册时间、上级推荐人
**Validates: Requirements 4.2**

### Property 8: 会员导入安全限制
*For any* 会员导入操作，系统应拒绝对余额和积分字段的修改
**Validates: Requirements 4.6**

### Property 9: 会员导入字段隔离
*For any* 会员导入操作，只有指定的字段（等级、备注）被更新，其他字段保持不变
**Validates: Requirements 6.4**

### Property 10: 订单导出分佣信息完整性
*For any* 订单导出操作，导出数据应包含分佣类型、一级分佣比例、二级分佣比例、一级分佣金额、二级分佣金额字段
**Validates: Requirements 5.1, 5.2, 5.3**

## Error Handling

### 错误码定义

| 错误码 | 描述 | 处理方式 |
|--------|------|----------|
| PRODUCT_NOT_FOUND | 商品不存在 | 返回404，提示商品不存在 |
| PRODUCT_COPY_FAILED | 商品复制失败 | 返回500，记录日志，提示重试 |
| INVALID_COMMISSION_RATE | 分佣比例无效 | 返回400，提示比例范围0-100 |
| MEMBER_NOT_FOUND | 会员不存在 | 返回404，在导入预览中标记 |
| IMPORT_SECURITY_VIOLATION | 导入安全限制 | 返回400，提示不允许修改余额积分 |
| EXPORT_TOO_LARGE | 导出数据过大 | 返回400，提示缩小筛选范围 |

### 异常处理流程

```mermaid
flowchart TD
    A[接收请求] --> B{参数校验}
    B -->|失败| C[返回400错误]
    B -->|成功| D{业务逻辑处理}
    D -->|数据不存在| E[返回404错误]
    D -->|权限不足| F[返回403错误]
    D -->|处理异常| G[记录日志]
    G --> H[返回500错误]
    D -->|成功| I[返回成功响应]
```

## Testing Strategy

### 单元测试

1. **商品复制服务测试**
   - 测试复制后名称添加后缀
   - 测试SKU编码生成唯一性
   - 测试销量重置为0
   - 测试状态设置为下架

2. **分佣策略服务测试**
   - 测试分佣比例范围验证
   - 测试分佣策略优先级逻辑
   - 测试默认策略回退

3. **会员导入服务测试**
   - 测试文件格式校验
   - 测试安全字段过滤
   - 测试批量更新逻辑

### 属性测试

使用 Go 的 `testing/quick` 包进行属性测试：

1. **Property 1-3**: 商品复制相关属性
2. **Property 4-5**: 分佣策略相关属性
3. **Property 6**: 会员搜索属性
4. **Property 7-9**: 会员导入导出属性
5. **Property 10**: 订单导出属性

### 集成测试

1. 商品复制完整流程测试
2. 分佣计算端到端测试
3. 会员导入导出完整流程测试
4. 订单导出分佣信息测试

### 回归测试

确保以下现有功能不受影响：
- 商品CRUD操作
- 会员CRUD操作
- 订单创建和管理
- 现有分佣计算逻辑
