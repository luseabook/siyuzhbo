# Design Document: 微信客诉管理系统

## Overview

本设计文档描述微信客诉管理系统的技术架构和实现方案。系统基于汇付天下（斗拱平台）微信客诉API，提供完整的投诉管理功能，包括投诉同步、查询、处理、通知、统计等核心能力。

### 技术栈

**后端：**
- 语言：Go 1.21+
- 框架：Gin (HTTP Router)
- 数据库：PostgreSQL (多租户架构)
- 缓存：Redis
- 消息队列：现有MQ基础设施

**前端：**
- 框架：Vue 3 + TypeScript
- UI库：Element Plus
- 状态管理：Pinia
- 图表：ECharts
- 构建工具：Vite

### 参考文档
- #[[file:docs/汇付微信客诉api.md]]

## Architecture

### 系统架构图

```mermaid
graph TB
    subgraph Frontend["前端 (tenant-web)"]
        UI[Vue 3 UI Components]
        API_Client[API Client]
        Store[Pinia Store]
    end

    subgraph Backend["后端 (tenant-backend)"]
        Handler[Complaint Handler]
        Service[Complaint Service]
        Repository[Complaint Repository]
        HuifuClient[Huifu Complaint Client]
        Scheduler[Sync Scheduler]
        Notifier[Notification Service]
    end

    subgraph External["外部服务"]
        HuifuAPI[汇付天下 API]
        RefundSvc[退款服务]
        OrderSvc[订单服务]
    end

    subgraph Storage["存储"]
        PostgreSQL[(PostgreSQL)]
        Redis[(Redis Cache)]
    end

    UI --> API_Client
    API_Client --> Handler
    Handler --> Service
    Service --> Repository
    Service --> HuifuClient
    Service --> Notifier
    Service --> RefundSvc
    Service --> OrderSvc
    HuifuClient --> HuifuAPI
    Repository --> PostgreSQL
    Scheduler --> Service
    Notifier --> Redis
```

### 数据流图

```mermaid
sequenceDiagram
    participant Scheduler as 定时任务
    participant Service as 客诉服务
    participant Huifu as 汇付API
    participant DB as 数据库
    participant Notifier as 通知服务
    participant Operator as 操作员

    %% 投诉同步流程
    Scheduler->>Service: 触发同步
    Service->>Huifu: 查询投诉列表
    Huifu-->>Service: 返回投诉数据
    Service->>DB: 保存/更新投诉
    Service->>Service: 检测新投诉
    Service->>Notifier: 发送新投诉通知
    Notifier-->>Operator: 推送通知

    %% 投诉处理流程
    Operator->>Service: 回复投诉
    Service->>Huifu: 调用回复API
    Huifu-->>Service: 返回结果
    Service->>DB: 记录操作日志
    Service-->>Operator: 返回处理结果
```

## Components and Interfaces

### 后端组件

#### 1. Huifu Complaint Client (`pkg/payment/huifu_complaint.go`)

汇付客诉API客户端，封装所有汇付客诉相关接口调用。

```go
// HuifuComplaintClient 汇付客诉API客户端
type HuifuComplaintClient struct {
    client *HuifuClient
}

// 接口方法
func (c *HuifuComplaintClient) QueryComplaintList(ctx context.Context, req *ComplaintListRequest) (*ComplaintListResponse, error)
func (c *HuifuComplaintClient) QueryNegotiationHistory(ctx context.Context, req *NegotiationHistoryRequest) (*NegotiationHistoryResponse, error)
func (c *HuifuComplaintClient) ResponseToComplaint(ctx context.Context, req *ComplaintResponseRequest) error
func (c *HuifuComplaintClient) CompleteComplaint(ctx context.Context, req *ComplaintCompleteRequest) error
func (c *HuifuComplaintClient) DownloadImage(ctx context.Context, req *ImageDownloadRequest) ([]byte, error)
```

#### 2. Complaint Service (`internal/tenant/service/complaint_service.go`)

核心业务逻辑层，处理投诉相关的所有业务操作。

```go
// ComplaintService 客诉服务
type ComplaintService struct {
    db               *database.PostgresPool
    log              *logger.Logger
    huifuClient      *payment.HuifuComplaintClient
    refundService    *RefundService
    orderService     *OrderService
    notificationSvc  *NotificationService
}

// 核心方法
func (s *ComplaintService) SyncComplaints(ctx context.Context, tenantSchema string) error
func (s *ComplaintService) GetComplaintList(ctx context.Context, tenantSchema string, filter *ComplaintFilter) (*ComplaintListResult, error)
func (s *ComplaintService) GetComplaintDetail(ctx context.Context, tenantSchema string, complaintID string) (*ComplaintDetail, error)
func (s *ComplaintService) GetNegotiationHistory(ctx context.Context, tenantSchema string, complaintID string) ([]NegotiationRecord, error)
func (s *ComplaintService) ResponseToComplaint(ctx context.Context, tenantSchema string, req *ResponseRequest) error
func (s *ComplaintService) CompleteComplaint(ctx context.Context, tenantSchema string, complaintID string) error
func (s *ComplaintService) AssignComplaint(ctx context.Context, tenantSchema string, complaintID string, operatorID string) error
func (s *ComplaintService) BatchResponse(ctx context.Context, tenantSchema string, req *BatchResponseRequest) (*BatchResult, error)
func (s *ComplaintService) BatchComplete(ctx context.Context, tenantSchema string, complaintIDs []string) (*BatchResult, error)
func (s *ComplaintService) GetStatistics(ctx context.Context, tenantSchema string, filter *StatisticsFilter) (*ComplaintStatistics, error)
func (s *ComplaintService) ExportComplaints(ctx context.Context, tenantSchema string, filter *ComplaintFilter) (string, error)
func (s *ComplaintService) InitiateRefund(ctx context.Context, tenantSchema string, complaintID string, orderID string) error
```

#### 3. Complaint Handler (`internal/tenant/handler/complaint_handler.go`)

HTTP请求处理层，处理API路由和请求响应。

```go
// ComplaintHandler HTTP处理器
type ComplaintHandler struct {
    service *service.ComplaintService
    log     *logger.Logger
}

// API端点
// GET    /operator/complaints              - 获取投诉列表
// GET    /operator/complaints/:id          - 获取投诉详情
// GET    /operator/complaints/:id/history  - 获取协商历史
// POST   /operator/complaints/:id/response - 回复投诉
// POST   /operator/complaints/:id/complete - 标记完成
// POST   /operator/complaints/:id/assign   - 分配投诉
// POST   /operator/complaints/batch/response - 批量回复
// POST   /operator/complaints/batch/complete - 批量完成
// GET    /operator/complaints/statistics   - 获取统计数据
// POST   /operator/complaints/export       - 导出数据
// POST   /operator/complaints/:id/refund   - 发起退款
// GET    /operator/complaints/image        - 下载图片
```

#### 4. Complaint Repository (`internal/tenant/repository/complaint_repository.go`)

数据访问层，处理数据库操作。

```go
// ComplaintRepository 数据仓库
type ComplaintRepository struct {
    db *database.PostgresPool
}

// 数据操作方法
func (r *ComplaintRepository) Create(ctx context.Context, schema string, complaint *Complaint) error
func (r *ComplaintRepository) Update(ctx context.Context, schema string, complaint *Complaint) error
func (r *ComplaintRepository) GetByID(ctx context.Context, schema string, id string) (*Complaint, error)
func (r *ComplaintRepository) GetByComplaintID(ctx context.Context, schema string, complaintID string) (*Complaint, error)
func (r *ComplaintRepository) List(ctx context.Context, schema string, filter *ComplaintFilter) ([]*Complaint, int, error)
func (r *ComplaintRepository) GetStatistics(ctx context.Context, schema string, filter *StatisticsFilter) (*ComplaintStatistics, error)
func (r *ComplaintRepository) CreateOperationLog(ctx context.Context, schema string, log *OperationLog) error
func (r *ComplaintRepository) GetOperationLogs(ctx context.Context, schema string, complaintID string) ([]*OperationLog, error)
```

#### 5. Notification Service (`internal/tenant/service/complaint_notification_service.go`)

通知服务，处理投诉相关的通知推送。

```go
// ComplaintNotificationService 通知服务
type ComplaintNotificationService struct {
    messageSvc *MessageService
    redis      *redis.Client
}

// 通知方法
func (s *ComplaintNotificationService) NotifyNewComplaint(ctx context.Context, tenantSchema string, complaint *Complaint) error
func (s *ComplaintNotificationService) NotifySLAWarning(ctx context.Context, tenantSchema string, complaint *Complaint) error
func (s *ComplaintNotificationService) NotifySLABreach(ctx context.Context, tenantSchema string, complaint *Complaint) error
func (s *ComplaintNotificationService) GetUnreadCount(ctx context.Context, tenantSchema string, operatorID string) (int, error)
func (s *ComplaintNotificationService) MarkAsRead(ctx context.Context, tenantSchema string, operatorID string, complaintIDs []string) error
```

### 前端组件

#### 1. API模块 (`src/api/complaint.ts`)

```typescript
// 投诉API接口
export function getComplaintList(params: ComplaintFilter): Promise<ComplaintListResponse>
export function getComplaintDetail(id: string): Promise<ComplaintDetail>
export function getNegotiationHistory(id: string): Promise<NegotiationRecord[]>
export function responseToComplaint(id: string, data: ResponseRequest): Promise<void>
export function completeComplaint(id: string): Promise<void>
export function assignComplaint(id: string, operatorId: string): Promise<void>
export function batchResponse(data: BatchResponseRequest): Promise<BatchResult>
export function batchComplete(ids: string[]): Promise<BatchResult>
export function getStatistics(params: StatisticsFilter): Promise<ComplaintStatistics>
export function exportComplaints(params: ComplaintFilter): Promise<string>
export function initiateRefund(complaintId: string, orderId: string): Promise<void>
export function downloadImage(mediaUrl: string): Promise<Blob>
```

#### 2. 页面组件

| 组件路径 | 功能描述 |
|---------|---------|
| `src/views/complaint/index.vue` | 投诉列表页面 |
| `src/views/complaint/detail.vue` | 投诉详情页面 |
| `src/views/complaint/dashboard.vue` | 统计仪表盘页面 |
| `src/components/complaint/ComplaintTable.vue` | 投诉列表表格组件 |
| `src/components/complaint/ComplaintFilter.vue` | 筛选条件组件 |
| `src/components/complaint/ComplaintDetail.vue` | 投诉详情组件 |
| `src/components/complaint/NegotiationHistory.vue` | 协商历史组件 |
| `src/components/complaint/ResponseForm.vue` | 回复表单组件 |
| `src/components/complaint/OrderRefundCard.vue` | 订单退款卡片组件 |
| `src/components/complaint/StatisticsCard.vue` | 统计卡片组件 |
| `src/components/complaint/TrendChart.vue` | 趋势图表组件 |
| `src/components/complaint/ImageViewer.vue` | 图片查看器组件 |

#### 3. 状态管理 (`src/store/complaint.ts`)

```typescript
// Pinia Store
export const useComplaintStore = defineStore('complaint', {
  state: () => ({
    complaints: [] as Complaint[],
    currentComplaint: null as ComplaintDetail | null,
    statistics: null as ComplaintStatistics | null,
    unreadCount: 0,
    loading: false,
    filter: {} as ComplaintFilter
  }),
  
  actions: {
    async fetchComplaints(filter: ComplaintFilter): Promise<void>
    async fetchComplaintDetail(id: string): Promise<void>
    async responseToComplaint(id: string, content: string): Promise<void>
    async completeComplaint(id: string): Promise<void>
    async fetchStatistics(): Promise<void>
    async refreshUnreadCount(): Promise<void>
  }
})
```

## Data Models

### 数据库表结构

#### 1. complaints 投诉主表

```sql
CREATE TABLE {schema}.complaints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    complaint_id VARCHAR(64) NOT NULL UNIQUE,      -- 微信投诉单号
    complaint_time TIMESTAMP NOT NULL,              -- 投诉时间
    complaint_detail TEXT,                          -- 投诉内容
    complaint_state VARCHAR(20) NOT NULL,           -- 状态: PENDING/PROCESSING/PROCESSED
    payer_phone VARCHAR(20),                        -- 用户电话(掩码)
    payer_openid VARCHAR(64),                       -- 用户OpenID
    problem_description VARCHAR(255),               -- 投诉类型描述
    complainted_mchid VARCHAR(32),                  -- 被诉商户号
    
    -- 分配信息
    assigned_operator_id UUID,                      -- 分配的操作员ID
    assigned_at TIMESTAMP,                          -- 分配时间
    
    -- SLA信息
    first_response_at TIMESTAMP,                    -- 首次响应时间
    sla_deadline TIMESTAMP,                         -- SLA截止时间
    sla_breached BOOLEAN DEFAULT FALSE,             -- 是否超时
    
    -- 处理信息
    completed_at TIMESTAMP,                         -- 完成时间
    completed_by UUID,                              -- 完成操作员
    
    -- 同步信息
    last_synced_at TIMESTAMP,                       -- 最后同步时间
    
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_complaints_state ON {schema}.complaints(complaint_state);
CREATE INDEX idx_complaints_time ON {schema}.complaints(complaint_time DESC);
CREATE INDEX idx_complaints_assigned ON {schema}.complaints(assigned_operator_id);
CREATE INDEX idx_complaints_sla ON {schema}.complaints(sla_deadline) WHERE complaint_state != 'PROCESSED';
```

#### 2. complaint_orders 投诉关联订单表

```sql
CREATE TABLE {schema}.complaint_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    complaint_id VARCHAR(64) NOT NULL,              -- 投诉单号
    transaction_id VARCHAR(64),                     -- 微信支付单号
    out_trade_no VARCHAR(64),                       -- 商户订单号
    order_id UUID,                                  -- 本地订单ID
    refund_status VARCHAR(20),                      -- 退款状态
    created_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (complaint_id) REFERENCES {schema}.complaints(complaint_id)
);

CREATE INDEX idx_complaint_orders_complaint ON {schema}.complaint_orders(complaint_id);
```

#### 3. complaint_media 投诉图片表

```sql
CREATE TABLE {schema}.complaint_media (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    complaint_id VARCHAR(64) NOT NULL,              -- 投诉单号
    media_url TEXT NOT NULL,                        -- 原始媒体URL
    local_path TEXT,                                -- 本地存储路径
    downloaded_at TIMESTAMP,                        -- 下载时间
    created_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (complaint_id) REFERENCES {schema}.complaints(complaint_id)
);
```

#### 4. complaint_operation_logs 操作日志表

```sql
CREATE TABLE {schema}.complaint_operation_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    complaint_id VARCHAR(64) NOT NULL,              -- 投诉单号
    operator_id UUID,                               -- 操作员ID
    operator_name VARCHAR(64),                      -- 操作员名称
    operation_type VARCHAR(32) NOT NULL,            -- 操作类型
    operation_content TEXT,                         -- 操作内容
    operation_result VARCHAR(20),                   -- 操作结果: success/failed
    error_message TEXT,                             -- 错误信息
    created_at TIMESTAMP DEFAULT NOW(),
    
    FOREIGN KEY (complaint_id) REFERENCES {schema}.complaints(complaint_id)
);

CREATE INDEX idx_complaint_logs_complaint ON {schema}.complaint_operation_logs(complaint_id);
CREATE INDEX idx_complaint_logs_time ON {schema}.complaint_operation_logs(created_at DESC);
```

#### 5. complaint_quick_replies 快捷回复模板表

```sql
CREATE TABLE {schema}.complaint_quick_replies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(64) NOT NULL,                     -- 模板标题
    content VARCHAR(200) NOT NULL,                  -- 模板内容
    sort_order INT DEFAULT 0,                       -- 排序
    is_active BOOLEAN DEFAULT TRUE,                 -- 是否启用
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### TypeScript 类型定义

```typescript
// 投诉状态
export type ComplaintState = 'PENDING' | 'PROCESSING' | 'PROCESSED'

// 投诉筛选条件
export interface ComplaintFilter {
  begin_date?: string
  end_date?: string
  status?: ComplaintState
  assigned_operator_id?: string
  keyword?: string  // 投诉单号或订单号
  page?: number
  per_page?: number
}

// 投诉列表项
export interface Complaint {
  id: string
  complaint_id: string
  complaint_time: string
  complaint_detail: string
  complaint_state: ComplaintState
  problem_description: string
  assigned_operator_id?: string
  assigned_operator_name?: string
  sla_deadline: string
  sla_breached: boolean
  first_response_at?: string
  created_at: string
}

// 投诉详情
export interface ComplaintDetail extends Complaint {
  payer_phone: string
  payer_openid: string
  complainted_mchid: string
  orders: ComplaintOrder[]
  media_list: ComplaintMedia[]
  operation_logs: OperationLog[]
}

// 关联订单
export interface ComplaintOrder {
  transaction_id: string
  out_trade_no: string
  order_id?: string
  order_amount?: number
  order_status?: string
  refund_status?: string
}

// 投诉图片
export interface ComplaintMedia {
  id: string
  media_url: string
  local_path?: string
}

// 协商记录
export interface NegotiationRecord {
  log_id: string
  operate_time: string
  operator: string  // 用户/商户/平台客服
  operate_type: string
  operate_details: string
  image_list: string[]
}

// 操作日志
export interface OperationLog {
  id: string
  operator_name: string
  operation_type: string
  operation_content: string
  operation_result: string
  created_at: string
}

// 统计数据
export interface ComplaintStatistics {
  total_count: number
  pending_count: number
  processing_count: number
  processed_count: number
  sla_at_risk_count: number
  sla_breached_count: number
  avg_response_time_hours: number
  sla_compliance_rate: number
  trend_data: TrendDataPoint[]
  type_distribution: TypeDistribution[]
}

// 趋势数据点
export interface TrendDataPoint {
  date: string
  count: number
}

// 类型分布
export interface TypeDistribution {
  type: string
  count: number
  percentage: number
}

// 批量操作结果
export interface BatchResult {
  success_count: number
  failed_count: number
  failed_items: {
    id: string
    error: string
  }[]
}
```


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Based on the acceptance criteria analysis, the following correctness properties have been identified:

### Property 1: Date Range Filter Correctness
*For any* complaint list query with a date range filter, all returned complaints SHALL have complaint_time within the specified begin_date and end_date range.
**Validates: Requirements 1.1, 1.2**

### Property 2: Status Filter Correctness
*For any* complaint list query with a status filter, all returned complaints SHALL have complaint_state matching the specified status.
**Validates: Requirements 1.3**

### Property 3: Response Content Length Validation
*For any* response submission request, if the response_content exceeds 200 characters, the system SHALL reject the request with a validation error.
**Validates: Requirements 4.2**

### Property 4: SLA Breach Detection
*For any* complaint where the elapsed time since complaint_time exceeds 24 hours AND first_response_at is null, the system SHALL mark sla_breached as true.
**Validates: Requirements 9.2**

### Property 5: Statistics Count Consistency
*For any* statistics query, the sum of pending_count, processing_count, and processed_count SHALL equal total_count.
**Validates: Requirements 6.1, 6.2**

### Property 6: Batch Operation Limit
*For any* batch operation request, if the number of complaint IDs exceeds 50, the system SHALL reject the request with a validation error.
**Validates: Requirements 10.5**

### Property 7: Batch Result Consistency
*For any* batch operation result, success_count plus failed_count SHALL equal the total number of complaints in the request.
**Validates: Requirements 10.4**

### Property 8: Workload-Based Assignment
*For any* new complaint auto-assignment, the complaint SHALL be assigned to the operator with the lowest current workload among available operators.
**Validates: Requirements 8.1**

### Property 9: Round-Robin Distribution
*For any* sequence of N new complaints assigned when all operators have equal workload, the distribution across M operators SHALL be approximately N/M per operator (±1).
**Validates: Requirements 8.2**

### Property 10: Urgency Sort Order
*For any* complaint list sorted by urgency, complaints with smaller sla_remaining_time SHALL appear before complaints with larger sla_remaining_time.
**Validates: Requirements 9.5**

### Property 11: Operation Log Creation
*For any* complaint response or completion operation, a corresponding operation_log record SHALL be created with the correct operator_id, operation_type, and timestamp.
**Validates: Requirements 13.2, 13.3**

### Property 12: Refund Button State
*For any* order in a complaint detail, if the order's refund_status is 'completed' or 'processing', the refund action SHALL be disabled.
**Validates: Requirements 12.5**

### Property 13: Negotiation History Chronological Order
*For any* negotiation history response, the records SHALL be sorted by operate_time in ascending order.
**Validates: Requirements 3.1**

### Property 14: Export Data Completeness
*For any* export operation, the exported data SHALL contain all required fields: complaint_id, complaint_time, complaint_detail, complaint_state, response_content, response_time, and operator_name.
**Validates: Requirements 11.2**

### Property 15: Notification Trigger on New Complaint
*For any* newly synced complaint that does not exist in the local database, a notification SHALL be created for the assigned operator or all operators if unassigned.
**Validates: Requirements 7.1**

### Property 16: SLA Warning Trigger
*For any* complaint where sla_remaining_time is less than 4 hours AND sla_breached is false AND no warning has been sent, a warning notification SHALL be triggered.
**Validates: Requirements 7.2**

## Error Handling

### Backend Error Handling

| Error Type | HTTP Status | Error Code | Description |
|------------|-------------|------------|-------------|
| Validation Error | 400 | INVALID_REQUEST | 请求参数验证失败 |
| Not Found | 404 | COMPLAINT_NOT_FOUND | 投诉单不存在 |
| Huifu API Error | 502 | HUIFU_API_ERROR | 汇付API调用失败 |
| Rate Limit | 429 | RATE_LIMITED | 请求频率超限 |
| Internal Error | 500 | INTERNAL_ERROR | 服务器内部错误 |

### Error Response Format

```json
{
  "code": "HUIFU_API_ERROR",
  "message": "汇付API调用失败: 投诉单不存在",
  "details": {
    "huifu_code": "E0001",
    "huifu_message": "complaint not found"
  }
}
```

### Retry Strategy

- 汇付API调用失败时，自动重试最多3次
- 重试间隔：1s, 2s, 4s (指数退避)
- 网络超时设置：30秒

## Testing Strategy

### Unit Testing

使用 Go 标准测试框架进行单元测试：

- Service层方法的业务逻辑测试
- Repository层的数据操作测试
- Handler层的请求处理测试
- 汇付API客户端的请求构建和响应解析测试

### Property-Based Testing

使用 `fast-check` (前端) 和 `gopter` (后端) 进行属性测试：

**后端属性测试 (Go + gopter):**
- 每个属性测试运行最少100次迭代
- 测试文件命名：`*_property_test.go`
- 测试标注格式：`// **Feature: wechat-complaint, Property N: property_text**`

**前端属性测试 (TypeScript + fast-check):**
- 每个属性测试运行最少100次迭代
- 测试文件命名：`*.property.test.ts`
- 测试标注格式：`// **Feature: wechat-complaint, Property N: property_text**`

### Integration Testing

- 汇付API集成测试（使用Mock Server）
- 数据库操作集成测试
- 前后端API集成测试

### Test Coverage Requirements

- 核心业务逻辑：>80% 覆盖率
- API Handler：>70% 覆盖率
- 属性测试：覆盖所有16个正确性属性

## Frontend Design

### 页面布局

#### 1. 投诉列表页 (`/complaint`)

```
┌─────────────────────────────────────────────────────────────────┐
│ 微信客诉管理                                    [导出] [刷新]    │
├─────────────────────────────────────────────────────────────────┤
│ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐                │
│ │ 全部    │ │ 待处理  │ │ 处理中  │ │ 已处理  │                │
│ │  156    │ │   23    │ │   45    │ │   88    │                │
│ └─────────┘ └─────────┘ └─────────┘ └─────────┘                │
├─────────────────────────────────────────────────────────────────┤
│ 日期范围: [____] - [____]  状态: [全部▼]  处理人: [全部▼]       │
│ 搜索: [投诉单号/订单号________________] [搜索]                  │
├─────────────────────────────────────────────────────────────────┤
│ □ │ 投诉单号      │ 投诉时间    │ 投诉内容   │ 状态  │ 处理人  │
│───┼───────────────┼─────────────┼────────────┼───────┼─────────│
│ □ │ 200000001     │ 01-08 10:30 │ 商品质量...│ 待处理│ 张三    │
│ □ │ 200000002     │ 01-08 09:15 │ 申请退款...│ 处理中│ 李四    │
│ □ │ 200000003     │ 01-07 18:20 │ 服务态度...│ 已处理│ 王五    │
├─────────────────────────────────────────────────────────────────┤
│ [批量回复] [批量完成]              共156条 < 1 2 3 ... 16 >     │
└─────────────────────────────────────────────────────────────────┘
```

#### 2. 投诉详情页 (`/complaint/:id`)

```
┌─────────────────────────────────────────────────────────────────┐
│ ← 返回列表    投诉详情 #200000001                               │
├────────────────────────────┬────────────────────────────────────┤
│ 投诉信息                   │ 协商历史                           │
│ ─────────────────────────  │ ────────────────────────────────   │
│ 投诉单号: 200000001        │ ┌──────────────────────────────┐   │
│ 投诉时间: 2026-01-08 10:30 │ │ 👤 用户  01-08 10:30         │   │
│ 状态: 待处理 ⚠️ SLA: 13h   │ │ 商品质量有问题，要求退款     │   │
│ 投诉类型: 申请退款         │ │ [图片1] [图片2]              │   │
│ 用户电话: 138****8888      │ └──────────────────────────────┘   │
│                            │ ┌──────────────────────────────┐   │
│ 投诉内容:                  │ │ 🏪 商户  01-08 14:20         │   │
│ ┌────────────────────────┐ │ │ 您好，已为您处理退款...      │   │
│ │ 收到的商品有破损，     │ │ └──────────────────────────────┘   │
│ │ 与描述不符，要求退款   │ │                                    │
│ └────────────────────────┘ │                                    │
│                            ├────────────────────────────────────┤
│ 投诉图片:                  │ 回复用户                           │
│ [📷] [📷] [📷]             │ ┌──────────────────────────────┐   │
│                            │ │                              │   │
│ 关联订单:                  │ │                              │   │
│ ┌────────────────────────┐ │ │                              │   │
│ │ 订单号: ORD202601080001│ │ └──────────────────────────────┘   │
│ │ 金额: ¥299.00          │ │ 快捷回复: [选择模板▼]  0/200      │
│ │ 状态: 已支付           │ │ [发送回复]  [标记完成]            │
│ │ [发起退款]             │ │                                    │
│ └────────────────────────┘ │                                    │
└────────────────────────────┴────────────────────────────────────┘
```

#### 3. 统计仪表盘 (`/complaint/dashboard`)

```
┌─────────────────────────────────────────────────────────────────┐
│ 客诉统计仪表盘                          日期: [最近7天▼]        │
├─────────────────────────────────────────────────────────────────┤
│ ┌───────────┐ ┌───────────┐ ┌───────────┐ ┌───────────┐        │
│ │ 待处理    │ │ SLA预警   │ │ SLA超时   │ │ 合规率    │        │
│ │    23     │ │     5     │ │     2     │ │   95.2%   │        │
│ │  ⚠️ 警告  │ │  🔴 紧急  │ │  ❌ 超时  │ │  ✅ 良好  │        │
│ └───────────┘ └───────────┘ └───────────┘ └───────────┘        │
├─────────────────────────────────────────────────────────────────┤
│ 投诉趋势 (最近7天)                                              │
│ ┌─────────────────────────────────────────────────────────────┐ │
│ │     📈                                                      │ │
│ │  15 ┤      ╭─╮                                              │ │
│ │  10 ┤   ╭──╯ ╰──╮                                           │ │
│ │   5 ┤╭──╯       ╰──╮                                        │ │
│ │   0 ┼──┬──┬──┬──┬──┬──┬──                                   │ │
│ │      02 03 04 05 06 07 08                                   │ │
│ └─────────────────────────────────────────────────────────────┘ │
├────────────────────────────────┬────────────────────────────────┤
│ 投诉类型分布                   │ 处理效率                       │
│ ┌────────────────────────────┐ │ 平均响应时间: 4.2 小时         │
│ │      🥧                    │ │ 平均处理时间: 18.5 小时        │
│ │   申请退款 45%             │ │ 今日处理: 12 件                │
│ │   商品问题 30%             │ │ 本周处理: 67 件                │
│ │   服务问题 15%             │ │                                │
│ │   其他 10%                 │ │                                │
│ └────────────────────────────┘ │                                │
└────────────────────────────────┴────────────────────────────────┘
```

### 组件设计

#### 状态标签颜色

| 状态 | 颜色 | Element Plus Type |
|------|------|-------------------|
| PENDING (待处理) | 红色 | danger |
| PROCESSING (处理中) | 橙色 | warning |
| PROCESSED (已处理) | 绿色 | success |

#### SLA指示器

| 状态 | 显示 | 颜色 |
|------|------|------|
| 正常 (>4h) | 剩余时间 | 绿色 |
| 预警 (≤4h) | 剩余时间 + ⚠️ | 橙色 |
| 超时 | 已超时 + ❌ | 红色 |

### 路由配置

```typescript
// router/index.ts
{
  path: '/complaint',
  component: () => import('@/views/complaint/index.vue'),
  meta: { title: '客诉管理', icon: 'Warning' }
},
{
  path: '/complaint/dashboard',
  component: () => import('@/views/complaint/dashboard.vue'),
  meta: { title: '客诉统计' }
},
{
  path: '/complaint/:id',
  component: () => import('@/views/complaint/detail.vue'),
  meta: { title: '投诉详情' }
}
```


## Menu Configuration

### 菜单结构

在现有菜单系统中添加"客诉管理"菜单项：

```
├── 首页
├── 商品管理
├── 订单管理
│   ├── 订单列表
│   ├── 售后管理
│   └── 退款管理
├── 客诉管理 (新增)          ← 新增一级菜单
│   ├── 投诉列表             ← 投诉列表页
│   └── 客诉统计             ← 统计仪表盘
├── 用户管理
├── 营销管理
├── 财务管理
├── 直播管理
└── 系统设置
```

### 菜单配置数据

```typescript
// 菜单配置
const complaintMenu = {
  path: '/complaint',
  name: 'Complaint',
  meta: {
    title: '客诉管理',
    icon: 'Warning',  // Element Plus 图标
    order: 35,        // 排序，放在订单管理之后
  },
  children: [
    {
      path: '/complaint',
      name: 'ComplaintList',
      component: () => import('@/views/complaint/index.vue'),
      meta: {
        title: '投诉列表',
        icon: 'List',
        keepAlive: true,
        badge: 'pendingCount'  // 显示待处理数量角标
      }
    },
    {
      path: '/complaint/dashboard',
      name: 'ComplaintDashboard',
      component: () => import('@/views/complaint/dashboard.vue'),
      meta: {
        title: '客诉统计',
        icon: 'DataAnalysis'
      }
    }
  ]
}
```

### 菜单图标

| 菜单项 | 图标名称 | 图标预览 |
|--------|----------|----------|
| 客诉管理 | Warning | ⚠️ |
| 投诉列表 | List | 📋 |
| 客诉统计 | DataAnalysis | 📊 |

### 菜单角标

投诉列表菜单项显示待处理投诉数量角标：

```vue
<!-- 菜单项角标示例 -->
<el-menu-item index="/complaint">
  <el-icon><List /></el-icon>
  <span>投诉列表</span>
  <el-badge 
    v-if="pendingCount > 0" 
    :value="pendingCount" 
    :max="99"
    class="menu-badge"
  />
</el-menu-item>
```

### 权限配置

```typescript
// 权限标识
const complaintPermissions = {
  'complaint:list': '查看投诉列表',
  'complaint:detail': '查看投诉详情',
  'complaint:response': '回复投诉',
  'complaint:complete': '标记完成',
  'complaint:assign': '分配投诉',
  'complaint:batch': '批量操作',
  'complaint:export': '导出数据',
  'complaint:refund': '发起退款',
  'complaint:statistics': '查看统计'
}
```

### 侧边栏菜单样式

```scss
// 客诉管理菜单样式
.complaint-menu {
  // 有待处理投诉时高亮显示
  &.has-pending {
    .el-menu-item {
      background-color: rgba(245, 108, 108, 0.1);
    }
  }
  
  // 角标样式
  .menu-badge {
    position: absolute;
    right: 20px;
    top: 50%;
    transform: translateY(-50%);
    
    .el-badge__content {
      background-color: #f56c6c;
    }
  }
}
```

### 顶部导航栏通知

在顶部导航栏添加客诉通知入口：

```
┌─────────────────────────────────────────────────────────────────┐
│ 🏠 商户后台                    🔔(3) 👤 管理员 ▼               │
└─────────────────────────────────────────────────────────────────┘
                                  ↑
                            点击显示通知面板
```

通知面板设计：

```
┌─────────────────────────────────┐
│ 通知 (3)              [全部已读] │
├─────────────────────────────────┤
│ 🔴 新投诉待处理                 │
│    投诉单号: 200000001          │
│    5分钟前                      │
├─────────────────────────────────┤
│ 🟠 投诉即将超时                 │
│    投诉单号: 200000002          │
│    剩余2小时                    │
├─────────────────────────────────┤
│ 🔴 投诉已超时                   │
│    投诉单号: 200000003          │
│    已超时4小时                  │
├─────────────────────────────────┤
│         [查看全部投诉]          │
└─────────────────────────────────┘
```
