# Design Document: Refund Data Export

## Overview

退款数据导出功能允许租户运营者按条件筛选退款记录并导出为 Excel 文件。支持明细数据导出（含手机号脱敏）、汇总统计导出，以及按操作人和日期分组的统计分析。

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Frontend (Vue 3)                         │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │              RefundList Page                             │   │
│  │  ┌─────────────────────────────────────────────────┐    │   │
│  │  │         RefundExportDialog Component            │    │   │
│  │  │  - Date Range Picker                            │    │   │
│  │  │  - Status Multi-Select                          │    │   │
│  │  │  - Operator Select                              │    │   │
│  │  │  - Export Type Radio                            │    │   │
│  │  └─────────────────────────────────────────────────┘    │   │
│  └────────────────────────┬────────────────────────────────┘   │
│                           │                                     │
│               ┌───────────▼───────────┐                        │
│               │   Refund Export API    │                        │
│               └───────────┬───────────┘                        │
└───────────────────────────┼─────────────────────────────────────┘
                            │ HTTP POST (returns blob)
┌───────────────────────────┼─────────────────────────────────────┐
│                        Backend (Go)                             │
│               ┌───────────▼───────────┐                        │
│               │  RefundExportHandler  │                        │
│               └───────────┬───────────┘                        │
│                           │                                     │
│               ┌───────────▼───────────┐                        │
│               │  RefundExportService  │                        │
│               │  - Query refunds      │                        │
│               │  - Mask phone numbers │                        │
│               │  - Generate summary   │                        │
│               │  - Create Excel file  │                        │
│               └───────────┬───────────┘                        │
│                           │                                     │
│               ┌───────────▼───────────┐                        │
│               │   RefundRepository    │                        │
│               └───────────┬───────────┘                        │
└───────────────────────────┼─────────────────────────────────────┘
                            │
                ┌───────────▼───────────┐
                │       MySQL           │
                │  - refunds            │
                │  - orders             │
                │  - members            │
                │  - operators          │
                └───────────────────────┘
```

## Components and Interfaces

### Backend Components

#### 1. RefundExportHandler

```go
// tenant-backend/internal/tenant/handler/refund_export_handler.go

type RefundExportHandler struct {
    service *service.RefundExportService
}

// ExportRefunds 导出退款数据
// POST /api/v1/operator/refunds/export
func (h *RefundExportHandler) ExportRefunds(c *gin.Context)
```

#### 2. RefundExportService

```go
// tenant-backend/internal/tenant/service/refund_export_service.go

type RefundExportService struct {
    refundRepo   repository.RefundRepository
    memberRepo   repository.MemberRepository
    operatorRepo repository.OperatorRepository
}

func (s *RefundExportService) ExportRefunds(ctx context.Context, tenantID string, req *RefundExportRequest) ([]byte, error)
func (s *RefundExportService) buildDetailRows(refunds []*Refund) []RefundExportRow
func (s *RefundExportService) buildSummary(refunds []*Refund) *RefundExportSummary
func (s *RefundExportService) maskPhone(phone string) string
func (s *RefundExportService) generateExcel(rows []RefundExportRow, summary *RefundExportSummary, exportType string) ([]byte, error)
```

### Frontend Components

#### 1. RefundExportDialog

```vue
<!-- frontend/tenant-web/src/components/refund/RefundExportDialog.vue -->
<template>
  <el-dialog title="导出退款数据" v-model="visible" width="500px">
    <el-form :model="form" label-width="100px">
      <el-form-item label="时间范围">
        <el-date-picker
          v-model="form.dateRange"
          type="daterange"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
        />
      </el-form-item>
      <el-form-item label="退款状态">
        <el-select v-model="form.status" multiple placeholder="全部状态">
          <el-option label="待审核" value="pending" />
          <el-option label="已通过" value="approved" />
          <el-option label="已拒绝" value="rejected" />
          <el-option label="已退款" value="refunded" />
        </el-select>
      </el-form-item>
      <el-form-item label="操作人">
        <el-select v-model="form.operatorId" placeholder="全部操作人" clearable>
          <el-option v-for="op in operators" :key="op.id" :label="op.name" :value="op.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="导出类型">
        <el-radio-group v-model="form.exportType">
          <el-radio label="detail">明细数据</el-radio>
          <el-radio label="summary">汇总数据</el-radio>
          <el-radio label="all">全部</el-radio>
        </el-radio-group>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="handleExport" :loading="loading">导出Excel</el-button>
    </template>
  </el-dialog>
</template>
```

#### 2. Refund Export API

```typescript
// frontend/tenant-web/src/api/refund.ts

export interface RefundExportParams {
  start_date: string
  end_date: string
  status?: string[]
  operator_id?: string
  export_type: 'detail' | 'summary' | 'all'
}

export function exportRefunds(params: RefundExportParams): Promise<Blob>
```

## Data Models

### API Request/Response Models

```go
// 退款导出请求
type RefundExportRequest struct {
    StartDate  string   `json:"start_date" binding:"required"`  // 格式: 2025-01-01
    EndDate    string   `json:"end_date" binding:"required"`    // 格式: 2025-01-31
    Status     []string `json:"status"`                         // pending, approved, rejected, refunded
    OperatorID string   `json:"operator_id"`
    ExportType string   `json:"export_type" binding:"required,oneof=detail summary all"`
}

// 退款导出行
type RefundExportRow struct {
    RefundNo       string    `json:"refund_no"`
    OrderNo        string    `json:"order_no"`
    MemberNickname string    `json:"member_nickname"`
    MemberPhone    string    `json:"member_phone"`    // 已脱敏
    RefundAmount   float64   `json:"refund_amount"`
    RefundType     string    `json:"refund_type"`
    RefundReason   string    `json:"refund_reason"`
    RefundChannel  string    `json:"refund_channel"`
    Status         string    `json:"status"`
    OperatorName   string    `json:"operator_name"`
    ApplyTime      time.Time `json:"apply_time"`
    RefundTime     time.Time `json:"refund_time"`
}

// 退款导出汇总
type RefundExportSummary struct {
    TotalCount  int                          `json:"total_count"`
    TotalAmount float64                      `json:"total_amount"`
    AvgAmount   float64                      `json:"avg_amount"`
    ByOperator  map[string]*OperatorStats    `json:"by_operator"`
    ByDate      map[string]*DailyStats       `json:"by_date"`
}

// 按操作人统计
type OperatorStats struct {
    OperatorName string  `json:"operator_name"`
    Count        int     `json:"count"`
    Amount       float64 `json:"amount"`
}

// 按日期统计
type DailyStats struct {
    Date   string  `json:"date"`
    Count  int     `json:"count"`
    Amount float64 `json:"amount"`
}
```

### Excel Export Columns

| 列名 | 字段 | 格式 |
|-----|------|------|
| 退款单号 | refund_no | 文本 |
| 订单号 | order_no | 文本 |
| 会员昵称 | member_nickname | 文本 |
| 会员手机 | member_phone | 文本 (脱敏) |
| 退款金额 | refund_amount | 数字 (2位小数) |
| 退款类型 | refund_type | 文本 |
| 退款原因 | refund_reason | 文本 |
| 退款渠道 | refund_channel | 文本 |
| 状态 | status | 文本 |
| 操作人 | operator_name | 文本 |
| 申请时间 | apply_time | 日期时间 |
| 退款时间 | refund_time | 日期时间 |

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Date range validation
*For any* date range input, the system SHALL reject ranges where start_date is after end_date.
**Validates: Requirements 1.2**

### Property 2: Status filter correctness
*For any* set of selected statuses and refund data, all returned records SHALL have a status that is one of the selected statuses.
**Validates: Requirements 1.3**

### Property 3: Export row contains all required fields
*For any* exported refund record, the row SHALL contain all 12 required fields: refund_no, order_no, member_nickname, member_phone, refund_amount, refund_type, refund_reason, refund_channel, status, operator_name, apply_time, refund_time.
**Validates: Requirements 2.1**

### Property 4: Phone number masking format
*For any* 11-digit phone number, the masked output SHALL match the pattern `XXX****XXXX` where X represents visible digits.
**Validates: Requirements 2.2**

### Property 5: Date format consistency
*For any* date/time field in the export, the format SHALL match `YYYY-MM-DD HH:mm:ss` pattern.
**Validates: Requirements 2.3**

### Property 6: Monetary value precision
*For any* monetary value (refund_amount, total_amount, avg_amount), the value SHALL have exactly 2 decimal places.
**Validates: Requirements 2.4**

### Property 7: Summary totals correctness
*For any* export summary, the total_count SHALL equal the number of detail rows, and total_amount SHALL equal the sum of all refund_amount values.
**Validates: Requirements 3.1**

### Property 8: Operator grouping sum equals total
*For any* export summary, the sum of all by_operator amounts SHALL equal the total_amount.
**Validates: Requirements 3.2**

### Property 9: Date grouping sum equals total
*For any* export summary, the sum of all by_date amounts SHALL equal the total_amount.
**Validates: Requirements 3.3**

### Property 10: Export type produces correct structure
*For any* export request with type 'all', the Excel file SHALL contain exactly 2 sheets named '明细数据' and '汇总数据'.
**Validates: Requirements 4.1, 4.2**

## Error Handling

| Error Scenario | HTTP Status | Error Code | Message |
|---------------|-------------|------------|---------|
| Invalid date format | 400 | INVALID_DATE | 日期格式无效，请使用 YYYY-MM-DD |
| Start date after end date | 400 | INVALID_DATE_RANGE | 开始日期不能晚于结束日期 |
| Invalid export type | 400 | INVALID_EXPORT_TYPE | 导出类型无效 |
| No data found | 200 | - | 返回空 Excel 文件 |
| Export failed | 500 | EXPORT_FAILED | 导出失败，请稍后重试 |

## Testing Strategy

### Unit Tests
- Test phone number masking function
- Test date format conversion
- Test summary calculation logic

### Property-Based Tests
使用 Go 的 `testing/quick` 或 `gopter` 库进行属性测试：

1. **Property 1**: 生成随机日期对，验证日期范围校验
2. **Property 4**: 生成随机11位手机号，验证脱敏格式
3. **Property 7, 8, 9**: 生成随机退款数据集，验证汇总计算
4. **Property 6**: 生成随机金额，验证小数精度

### Integration Tests
- Test export API with various filter combinations
- Test Excel file generation and structure
