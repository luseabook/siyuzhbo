# Design Document: Distribution Enhancement

## Overview

本设计文档描述了分销系统增强功能的技术实现方案，包括推广关系换绑、后台管理人员权限控制、推广员后台绑定及分佣政策关联等功能。系统采用Go语言后端 + Vue3前端的技术栈，使用PostgreSQL数据库存储数据。

## Architecture

### 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend (Vue3 + Element Plus)            │
├─────────────────────────────────────────────────────────────┤
│  推广关系管理  │  权限管理  │  分佣政策管理  │  换绑日志    │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Backend (Go + Echo)                       │
├─────────────────────────────────────────────────────────────┤
│  SpreadRebindHandler  │  OperatorHandler  │  PolicyHandler  │
├─────────────────────────────────────────────────────────────┤
│  SpreadRebindService  │  OperatorService  │  PolicyService  │
├─────────────────────────────────────────────────────────────┤
│                    PostgreSQL Database                       │
└─────────────────────────────────────────────────────────────┘
```

### 模块划分

1. **推广关系管理模块** - 处理客户换绑、推广员换绑、关系清除
2. **权限管理模块** - 操作员管理、角色管理、权限分配
3. **分佣政策模块** - 政策创建、关联、佣金计算
4. **日志审计模块** - 操作日志记录、查询、导出

## Components and Interfaces

### 1. 推广关系换绑服务 (SpreadRebindService)

```go
type SpreadRebindService interface {
    // 单个客户换绑
    RebindCustomer(ctx context.Context, tenantID, customerID, newPromoterID, operatorID string) error
    
    // 批量客户换绑
    BatchRebindCustomers(ctx context.Context, tenantID string, customerIDs []string, newPromoterID, operatorID string) error
    
    // 清除单个客户绑定
    ClearCustomerBinding(ctx context.Context, tenantID, customerID, operatorID string) error
    
    // 批量清除客户绑定
    BatchClearCustomerBindings(ctx context.Context, tenantID string, customerIDs []string, operatorID string) error
    
    // 推广员换绑上级
    RebindPromoterParent(ctx context.Context, tenantID, promoterID, newParentID, operatorID string) error
    
    // 清除推广员上级
    ClearPromoterParent(ctx context.Context, tenantID, promoterID, operatorID string) error
    
    // 检查循环绑定
    CheckCircularBinding(ctx context.Context, tenantID, sourceID, targetID string) bool
}
```

### 2. 操作员权限服务 (OperatorPermissionService)

```go
type OperatorPermissionService interface {
    // 创建操作员
    CreateOperator(ctx context.Context, tenantID string, req *CreateOperatorRequest) (*Operator, error)
    
    // 更新操作员
    UpdateOperator(ctx context.Context, tenantID, operatorID string, req *UpdateOperatorRequest) error
    
    // 分配权限
    AssignPermissions(ctx context.Context, tenantID, operatorID string, permissions []string) error
    
    // 检查权限
    CheckPermission(ctx context.Context, tenantID, operatorID, permission string) bool
    
    // 获取操作员权限列表
    GetOperatorPermissions(ctx context.Context, tenantID, operatorID string) ([]string, error)
    
    // 禁用操作员
    DisableOperator(ctx context.Context, tenantID, operatorID string) error
    
    // 终止操作员会话
    TerminateOperatorSessions(ctx context.Context, tenantID, operatorID string) error
}
```

### 3. 分佣政策服务 (CommissionPolicyService)

```go
type CommissionPolicyService interface {
    // 创建分佣政策
    CreatePolicy(ctx context.Context, tenantID string, req *CreatePolicyRequest) (*CommissionPolicy, error)
    
    // 更新分佣政策
    UpdatePolicy(ctx context.Context, tenantID, policyID string, req *UpdatePolicyRequest) error
    
    // 删除分佣政策
    DeletePolicy(ctx context.Context, tenantID, policyID string) error
    
    // 关联推广员与政策
    AssociatePromoterPolicy(ctx context.Context, tenantID, promoterID, policyID string) error
    
    // 获取推广员的分佣政策
    GetPromoterPolicy(ctx context.Context, tenantID, promoterID string) (*CommissionPolicy, error)
    
    // 计算订单佣金
    CalculateOrderCommission(ctx context.Context, tenantID, orderID string) (*CommissionResult, error)
}
```

### 4. 换绑日志服务 (RebindLogService)

```go
type RebindLogService interface {
    // 记录换绑日志
    LogRebind(ctx context.Context, tenantID string, log *RebindLog) error
    
    // 查询换绑日志
    QueryLogs(ctx context.Context, tenantID string, filter *RebindLogFilter) ([]*RebindLog, int64, error)
    
    // 导出换绑日志
    ExportLogs(ctx context.Context, tenantID string, filter *RebindLogFilter) ([]byte, error)
}
```

## Data Models

### 1. 操作员表 (operators)

```sql
CREATE TABLE operators (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    username VARCHAR(64) NOT NULL,
    password_hash VARCHAR(256) NOT NULL,
    name VARCHAR(64),
    phone VARCHAR(20),
    email VARCHAR(128),
    role_id UUID,
    status INT DEFAULT 1,  -- 1:启用 0:禁用
    last_login_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, username)
);
```

### 2. 角色表 (roles)

```sql
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    description TEXT,
    permissions JSONB DEFAULT '[]',
    is_system BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name)
);
```

### 3. 分佣政策表 (commission_policies)

```sql
CREATE TABLE commission_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    description TEXT,
    level1_rate DECIMAL(5,2) DEFAULT 0,      -- 一级佣金比例(%)
    level2_rate DECIMAL(5,2) DEFAULT 0,      -- 二级佣金比例(%)
    team_rate DECIMAL(5,2) DEFAULT 0,        -- 团队佣金比例(%)
    director_rate DECIMAL(5,2) DEFAULT 0,    -- 总监佣金比例(%)
    is_default BOOLEAN DEFAULT FALSE,
    status INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name)
);
```

### 4. 推广员政策关联表 (promoter_policies)

```sql
CREATE TABLE promoter_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    promoter_id UUID NOT NULL,
    policy_id UUID NOT NULL,
    effective_from TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    effective_to TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, promoter_id, policy_id)
);
```

### 5. 换绑日志表 (spread_rebind_logs)

```sql
CREATE TABLE spread_rebind_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL,
    operation_type VARCHAR(32) NOT NULL,  -- rebind_customer, clear_customer, rebind_promoter, clear_promoter
    operator_id UUID NOT NULL,
    operator_name VARCHAR(64),
    target_ids TEXT[],                     -- 受影响的用户ID列表
    old_value VARCHAR(64),                 -- 原推广员ID
    new_value VARCHAR(64),                 -- 新推广员ID
    affected_count INT DEFAULT 0,
    remark TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_rebind_logs_tenant_time ON spread_rebind_logs(tenant_id, created_at DESC);
```

### 6. Members表扩展字段

```sql
ALTER TABLE members ADD COLUMN IF NOT EXISTS parent_promoter_id UUID;  -- 上级推广员ID
ALTER TABLE members ADD COLUMN IF NOT EXISTS policy_id UUID;           -- 关联的分佣政策ID
ALTER TABLE members ADD COLUMN IF NOT EXISTS promoter_level INT DEFAULT 0;  -- 推广员层级
ALTER TABLE members ADD COLUMN IF NOT EXISTS team_count INT DEFAULT 0;      -- 团队人数
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 客户换绑后推广关系正确更新
*For any* customer and valid new promoter, after rebind operation, the customer's spread_uid should equal the new promoter's ID
**Validates: Requirements 1.1, 1.2**

### Property 2: 批量换绑影响所有选中客户
*For any* set of customers and valid new promoter, after batch rebind, all customers in the set should have spread_uid equal to the new promoter's ID
**Validates: Requirements 1.2**

### Property 3: 清除绑定后推广关系为空
*For any* customer with existing spread_uid, after clear binding operation, the customer's spread_uid should be empty
**Validates: Requirements 1.3, 1.4**

### Property 4: 循环绑定检测
*For any* chain of promoter relationships A→B→C, attempting to bind C→A should be rejected
**Validates: Requirements 1.5, 2.3**

### Property 5: 换绑操作产生完整日志
*For any* rebind operation, a log entry should exist containing operator_id, operation_type, old_value, new_value, and target_ids
**Validates: Requirements 1.6, 6.1, 6.4**

### Property 6: 权限检查正确拒绝无权限操作
*For any* operator without specific permission, attempting that operation should return permission denied error
**Validates: Requirements 3.4**

### Property 7: 分佣政策正确应用于佣金计算
*For any* promoter with associated policy and order, the calculated commission should use the policy's rates instead of default rates
**Validates: Requirements 5.2, 5.4**

### Property 8: 未关联政策使用默认比例
*For any* promoter without associated policy and order, the calculated commission should use system default rates
**Validates: Requirements 5.3**

### Property 9: 团队佣金按层级正确计算
*For any* order from a customer bound to a promoter with parent, the parent should receive team commission based on their policy
**Validates: Requirements 7.1, 7.2**

### Property 10: 换绑后新订单按新关系计算佣金
*For any* promoter rebind operation, orders created after rebind should calculate commission based on new relationship
**Validates: Requirements 7.4**

## Error Handling

### 错误码定义

| 错误码 | 描述 |
|--------|------|
| 4001 | 客户不存在 |
| 4002 | 推广员不存在 |
| 4003 | 循环绑定检测失败 |
| 4004 | 权限不足 |
| 4005 | 分佣政策不存在 |
| 4006 | 操作员不存在 |
| 4007 | 层级超出限制 |
| 4008 | 批量操作部分失败 |

### 错误处理策略

1. **事务回滚** - 批量操作失败时回滚所有更改
2. **部分成功** - 可选择允许部分成功并返回失败列表
3. **日志记录** - 所有错误记录到系统日志
4. **用户提示** - 返回清晰的错误信息给前端

## Frontend Design

### 页面结构

```
分销管理
├── 分销统计 (overview.vue) - 已有
├── 分销配置 (config.vue) - 已有
├── 推广员管理
│   ├── 推广员列表 (promoter.vue) - 已有，需增强
│   ├── 推广员详情 (promoter-detail.vue) - 新增
│   └── 推广员等级 (level.vue) - 已有
├── 客户管理
│   └── 推广客户列表 (spread-customer.vue) - 新增
├── 分佣政策
│   └── 分佣政策管理 (commission-policy.vue) - 新增
├── 推广订单 (order.vue) - 已有
├── 佣金记录 (commission.vue) - 已有
├── 提现管理 (withdraw.vue) - 已有
└── 换绑日志 (rebind-log.vue) - 新增

系统设置
└── 操作员管理
    ├── 操作员列表 (operator-list.vue) - 新增
    └── 角色权限 (role-permission.vue) - 新增
```

### 新增页面设计

#### 1. 推广客户列表页面 (spread-customer.vue)

**功能特性：**
- 客户列表展示（头像、昵称、手机号、当前推广员、绑定时间、消费金额）
- 搜索筛选（关键词、推广员、绑定时间范围）
- 单选/多选客户
- 换绑推广员弹窗（选择新推广员）
- 批量换绑按钮
- 清除绑定按钮
- 批量清除绑定按钮

**UI组件：**
```vue
<template>
  <div class="spread-customer-page">
    <!-- 搜索筛选区 -->
    <el-card class="search-card">
      <el-form inline>
        <el-form-item label="关键词">
          <el-input placeholder="昵称/手机号" />
        </el-form-item>
        <el-form-item label="推广员">
          <PromoterSelect v-model="filter.promoterId" />
        </el-form-item>
        <el-form-item label="绑定时间">
          <el-date-picker type="daterange" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary">搜索</el-button>
          <el-button>重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 操作按钮区 -->
    <div class="action-bar">
      <el-button type="primary" @click="showRebindDialog">
        批量换绑
      </el-button>
      <el-button type="danger" @click="batchClearBinding">
        批量清除绑定
      </el-button>
    </div>

    <!-- 客户列表 -->
    <el-table :data="customers" @selection-change="handleSelectionChange">
      <el-table-column type="selection" />
      <el-table-column label="客户信息">
        <template #default="{ row }">
          <div class="user-info">
            <el-avatar :src="row.avatar" />
            <span>{{ row.nickname }}</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="phone" label="手机号" />
      <el-table-column label="当前推广员">
        <template #default="{ row }">
          <span>{{ row.promoterName || '无' }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="bindTime" label="绑定时间" />
      <el-table-column prop="totalConsume" label="消费金额" />
      <el-table-column label="操作">
        <template #default="{ row }">
          <el-button link @click="rebindSingle(row)">换绑</el-button>
          <el-button link type="danger" @click="clearSingle(row)">清除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 换绑弹窗 -->
    <RebindDialog v-model="rebindDialogVisible" :customers="selectedCustomers" />
  </div>
</template>
```

#### 2. 推广员详情页面 (promoter-detail.vue)

**功能特性：**
- 推广员基本信息展示
- 上下级关系树展示
- 换绑上级按钮
- 添加下级按钮
- 关联分佣政策
- 团队成员列表
- 佣金统计

**UI布局：**
```
┌─────────────────────────────────────────────────────────────┐
│  推广员详情                                    [返回列表]    │
├─────────────────────────────────────────────────────────────┤
│  ┌──────────────┐  ┌──────────────────────────────────────┐ │
│  │   头像       │  │  姓名: xxx    手机: xxx              │ │
│  │              │  │  等级: xxx    状态: 已激活           │ │
│  │              │  │  分佣政策: [选择政策 ▼] [关联]       │ │
│  └──────────────┘  └──────────────────────────────────────┘ │
├─────────────────────────────────────────────────────────────┤
│  佣金统计                                                    │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐               │
│  │累计佣金│ │待结算  │ │已结算  │ │已提现  │               │
│  │¥10000  │ │¥1000   │ │¥8000   │ │¥5000   │               │
│  └────────┘ └────────┘ └────────┘ └────────┘               │
├─────────────────────────────────────────────────────────────┤
│  上下级关系                          [换绑上级] [添加下级]   │
│  ┌─────────────────────────────────────────────────────────┐│
│  │  上级: 张三 (总监)                                      ││
│  │    └── 当前推广员: 李四                                 ││
│  │          ├── 下级1: 王五                                ││
│  │          └── 下级2: 赵六                                ││
│  └─────────────────────────────────────────────────────────┘│
├─────────────────────────────────────────────────────────────┤
│  团队成员 (共50人)                                          │
│  [搜索框]                                                   │
│  ┌─────────────────────────────────────────────────────────┐│
│  │ 头像 | 昵称 | 手机号 | 层级 | 绑定时间 | 贡献佣金       ││
│  └─────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────┘
```

#### 3. 分佣政策管理页面 (commission-policy.vue)

**功能特性：**
- 政策列表展示
- 创建/编辑政策弹窗
- 设置默认政策
- 查看关联推广员
- 删除政策（无关联时）

**政策表单字段：**
- 政策名称
- 一级佣金比例 (%)
- 二级佣金比例 (%)
- 团队佣金比例 (%)
- 总监佣金比例 (%)
- 政策描述

#### 4. 换绑日志页面 (rebind-log.vue)

**功能特性：**
- 日志列表展示
- 筛选条件（时间范围、操作类型、操作人）
- 导出Excel

**列表字段：**
- 操作时间
- 操作人
- 操作类型（客户换绑/客户清除/推广员换绑/推广员清除）
- 原推广员
- 新推广员
- 影响人数
- 备注

#### 5. 操作员管理页面 (operator-list.vue)

**功能特性：**
- 操作员列表
- 创建/编辑操作员
- 分配角色
- 启用/禁用账号
- 重置密码

#### 6. 角色权限页面 (role-permission.vue)

**功能特性：**
- 角色列表
- 创建/编辑角色
- 权限树选择
- 删除角色（无关联时）

**权限树结构：**
```
├── 商品管理
│   ├── 查看商品
│   ├── 创建商品
│   ├── 编辑商品
│   └── 删除商品
├── 订单管理
│   ├── 查看订单
│   ├── 发货
│   └── 退款审核
├── 分销管理
│   ├── 查看推广员
│   ├── 审核推广员
│   ├── 换绑客户
│   ├── 换绑推广员
│   ├── 管理分佣政策
│   └── 查看换绑日志
├── 财务管理
│   ├── 查看佣金
│   └── 提现审核
└── 系统设置
    ├── 管理操作员
    └── 管理角色
```

### 公共组件

#### 1. PromoterSelect 推广员选择器

```vue
<template>
  <el-select
    v-model="modelValue"
    filterable
    remote
    :remote-method="searchPromoters"
    placeholder="搜索推广员"
  >
    <el-option
      v-for="item in promoters"
      :key="item.id"
      :label="item.name"
      :value="item.id"
    >
      <div class="promoter-option">
        <el-avatar :src="item.avatar" :size="24" />
        <span>{{ item.name }}</span>
        <span class="phone">{{ item.phone }}</span>
      </div>
    </el-option>
  </el-select>
</template>
```

#### 2. RebindDialog 换绑弹窗

```vue
<template>
  <el-dialog title="换绑推广员" v-model="visible">
    <el-form>
      <el-form-item label="选择新推广员">
        <PromoterSelect v-model="newPromoterId" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input type="textarea" v-model="remark" />
      </el-form-item>
    </el-form>
    <div class="affected-info">
      将影响 {{ customers.length }} 个客户
    </div>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="confirmRebind">确认换绑</el-button>
    </template>
  </el-dialog>
</template>
```

#### 3. PromoterTree 推广员关系树

```vue
<template>
  <el-tree
    :data="treeData"
    :props="{ label: 'name', children: 'subordinates' }"
    default-expand-all
  >
    <template #default="{ node, data }">
      <div class="tree-node">
        <el-avatar :src="data.avatar" :size="24" />
        <span>{{ data.name }}</span>
        <el-tag size="small">{{ data.levelName }}</el-tag>
      </div>
    </template>
  </el-tree>
</template>
```

### 路由配置

```typescript
// 新增路由
{ path: 'distribution/spread-customer', name: 'SpreadCustomer', component: () => import('@/views/distribution/spread-customer.vue'), meta: { title: '推广客户' } },
{ path: 'distribution/promoter/:id', name: 'PromoterDetail', component: () => import('@/views/distribution/promoter-detail.vue'), meta: { title: '推广员详情' } },
{ path: 'distribution/commission-policy', name: 'CommissionPolicy', component: () => import('@/views/distribution/commission-policy.vue'), meta: { title: '分佣政策' } },
{ path: 'distribution/rebind-log', name: 'RebindLog', component: () => import('@/views/distribution/rebind-log.vue'), meta: { title: '换绑日志' } },
{ path: 'settings/operator', name: 'OperatorList', component: () => import('@/views/settings/operator-list.vue'), meta: { title: '操作员管理' } },
{ path: 'settings/role', name: 'RolePermission', component: () => import('@/views/settings/role-permission.vue'), meta: { title: '角色权限' } },
```

### 菜单配置更新

```vue
<el-sub-menu index="distribution">
  <template #title>
    <el-icon><Share /></el-icon>
    <span>分销管理</span>
  </template>
  <el-menu-item index="/distribution/overview">分销统计</el-menu-item>
  <el-menu-item index="/distribution/config">分销配置</el-menu-item>
  <el-menu-item index="/distribution/promoter">推广员列表</el-menu-item>
  <el-menu-item index="/distribution/spread-customer">推广客户</el-menu-item>
  <el-menu-item index="/distribution/level">推广员等级</el-menu-item>
  <el-menu-item index="/distribution/commission-policy">分佣政策</el-menu-item>
  <el-menu-item index="/distribution/order">推广订单</el-menu-item>
  <el-menu-item index="/distribution/commission">佣金记录</el-menu-item>
  <el-menu-item index="/distribution/withdraw">提现管理</el-menu-item>
  <el-menu-item index="/distribution/rebind-log">换绑日志</el-menu-item>
</el-sub-menu>

<el-sub-menu index="settings">
  <template #title>
    <el-icon><Setting /></el-icon>
    <span>系统设置</span>
  </template>
  <el-menu-item index="/settings/shop">店铺配置</el-menu-item>
  <el-menu-item index="/settings/operator">操作员管理</el-menu-item>
  <el-menu-item index="/settings/role">角色权限</el-menu-item>
</el-sub-menu>
```

## Testing Strategy

### 单元测试

- 测试循环绑定检测算法
- 测试佣金计算逻辑
- 测试权限检查逻辑

### 属性测试

使用 `github.com/leanovate/gopter` 进行属性测试：

1. **换绑一致性测试** - 验证换绑后数据一致性
2. **循环检测测试** - 生成随机关系图验证循环检测
3. **佣金计算测试** - 验证不同政策下佣金计算正确性
4. **权限测试** - 验证权限检查的完整性

### 集成测试

- API端到端测试
- 数据库事务测试
- 并发操作测试

### 测试框架

- 后端: Go testing + gopter (属性测试)
- 前端: Vitest + Vue Test Utils
