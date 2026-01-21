# Design Document: Monthly Finance Report

## Overview

月度财务报表功能为租户运营者提供财务数据的汇总视图。系统将从订单、退款、佣金、提现等数据源聚合财务指标，支持月度/年度汇总、每日明细、趋势图表和数据导出。

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Frontend (Vue 3)                         │
│  ┌─────────────────┐  ┌─────────────────┐  ┌────────────────┐  │
│  │ MonthlyReport   │  │ YearlyReport    │  │ ExportDialog   │  │
│  │ Page            │  │ Page            │  │ Component      │  │
│  └────────┬────────┘  └────────┬────────┘  └───────┬────────┘  │
│           │                    │                    │           │
│           └────────────────────┼────────────────────┘           │
│                                │                                │
│                    ┌───────────▼───────────┐                   │
│                    │   Finance Report API   │                   │
│                    └───────────┬───────────┘                   │
└────────────────────────────────┼────────────────────────────────┘
                                 │ HTTP
┌────────────────────────────────┼────────────────────────────────┐
│                        Backend (Go)                             │
│                    ┌───────────▼───────────┐                   │
│                    │ FinanceReportHandler  │                   │
│                    └───────────┬───────────┘                   │
│                                │                                │
│                    ┌───────────▼───────────┐                   │
│                    │ FinanceReportService  │                   │
│                    └───────────┬───────────┘                   │
│                                │                                │
│           ┌────────────────────┼────────────────────┐          │
│           │                    │                    │          │
│  ┌────────▼────────┐  ┌───────▼────────┐  ┌───────▼────────┐  │
│  │ OrderRepository │  │RefundRepository│  │CommissionRepo  │  │
│  └────────┬────────┘  └───────┬────────┘  └───────┬────────┘  │
└───────────┼───────────────────┼───────────────────┼────────────┘
            │                   │                   │
            └───────────────────┼───────────────────┘
                                │
                    ┌───────────▼───────────┐
                    │       MySQL           │
                    │  - orders             │
                    │  - refunds            │
                    │  - commissions        │
                    │  - withdrawals        │
                    │  - daily_finance      │
                    │  - monthly_finance    │
                    └───────────────────────┘
```

## Components and Interfaces

### Backend Components

#### 1. FinanceReportHandler

```go
// tenant-backend/internal/tenant/handler/finance_report_handler.go

type FinanceReportHandler struct {
    service *service.FinanceReportService
}

// GetMonthlyReport 获取月度报表
// GET /api/v1/operator/finance/reports/monthly
func (h *FinanceReportHandler) GetMonthlyReport(c *gin.Context)

// GetYearlyReport 获取年度报表
// GET /api/v1/operator/finance/reports/yearly
func (h *FinanceReportHandler) GetYearlyReport(c *gin.Context)

// ExportMonthlyReport 导出月度报表
// POST /api/v1/operator/finance/reports/monthly/export
func (h *FinanceReportHandler) ExportMonthlyReport(c *gin.Context)
```

#### 2. FinanceReportService

```go
// tenant-backend/internal/tenant/service/finance_report_service.go

type FinanceReportService struct {
    orderRepo      repository.OrderRepository
    refundRepo     repository.RefundRepository
    commissionRepo repository.CommissionRepository
    withdrawRepo   repository.WithdrawRepository
    financeRepo    repository.FinanceRepository
}

func (s *FinanceReportService) GetMonthlyReport(ctx context.Context, tenantID string, year, month int) (*MonthlyReportResponse, error)
func (s *FinanceReportService) GetYearlyReport(ctx context.Context, tenantID string, year int) (*YearlyReportResponse, error)
func (s *FinanceReportService) ExportMonthlyReport(ctx context.Context, tenantID string, req *ExportRequest) ([]byte, error)
func (s *FinanceReportService) AggregateDailyFinance(ctx context.Context, tenantID string, date time.Time) error
```

#### 3. FinanceRepository

```go
// tenant-backend/internal/tenant/repository/finance_repository.go

type FinanceRepository interface {
    GetMonthlySummary(ctx context.Context, tenantID, yearMonth string) (*MonthlySummary, error)
    GetDailyDetails(ctx context.Context, tenantID string, startDate, endDate time.Time) ([]*DailyDetail, error)
    SaveDailyDetail(ctx context.Context, detail *DailyDetail) error
    SaveMonthlySummary(ctx context.Context, summary *MonthlySummary) error
}
```

### Frontend Components

#### 1. MonthlyReportPage

```typescript
// frontend/tenant-web/src/views/finance/MonthlyReport.vue

interface MonthlyReportState {
  year: number
  month: number
  summary: MonthlySummary | null
  dailyDetails: DailyDetail[]
  comparison: MonthComparison | null
  loading: boolean
}
```

#### 2. Finance Report API

```typescript
// frontend/tenant-web/src/api/financeReport.ts

export function getMonthlyReport(year: number, month?: number): Promise<MonthlyReportResponse>
export function getYearlyReport(year: number): Promise<YearlyReportResponse>
export function exportMonthlyReport(params: ExportParams): Promise<Blob>
```

## Data Models

### Database Tables

```sql
-- 月度财务汇总表
CREATE TABLE monthly_finance_summary (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    year_month VARCHAR(7) NOT NULL,  -- 格式: 2025-01
    
    -- 收入相关
    total_income DECIMAL(12,2) DEFAULT 0,
    order_income DECIMAL(12,2) DEFAULT 0,
    order_count INT DEFAULT 0,
    paid_order_count INT DEFAULT 0,
    
    -- 退款相关
    total_refund DECIMAL(12,2) DEFAULT 0,
    refund_count INT DEFAULT 0,
    
    -- 佣金相关
    total_commission DECIMAL(12,2) DEFAULT 0,
    settled_commission DECIMAL(12,2) DEFAULT 0,
    pending_commission DECIMAL(12,2) DEFAULT 0,
    
    -- 提现相关
    total_withdraw DECIMAL(12,2) DEFAULT 0,
    withdraw_count INT DEFAULT 0,
    
    -- 净收入
    net_income DECIMAL(12,2) DEFAULT 0,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    UNIQUE KEY uk_tenant_month (tenant_id, year_month),
    INDEX idx_year_month (year_month)
);

-- 每日财务明细表
CREATE TABLE daily_finance_detail (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id VARCHAR(36) NOT NULL,
    stat_date DATE NOT NULL,
    
    -- 收入
    order_income DECIMAL(12,2) DEFAULT 0,
    order_count INT DEFAULT 0,
    
    -- 退款
    refund_amount DECIMAL(12,2) DEFAULT 0,
    refund_count INT DEFAULT 0,
    
    -- 佣金
    commission_amount DECIMAL(12,2) DEFAULT 0,
    
    -- 提现
    withdraw_amount DECIMAL(12,2) DEFAULT 0,
    
    -- 净收入
    net_income DECIMAL(12,2) DEFAULT 0,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE KEY uk_tenant_date (tenant_id, stat_date),
    INDEX idx_stat_date (stat_date)
);
```

### API Request/Response Models

```go
// 月度报表请求
type MonthlyReportRequest struct {
    Year  int `form:"year" binding:"required,min=2020,max=2100"`
    Month int `form:"month" binding:"omitempty,min=1,max=12"`
}

// 月度报表响应
type MonthlyReportResponse struct {
    Summary      *MonthlySummary       `json:"summary"`
    DailyDetails []*DailyFinanceDetail `json:"daily_details"`
    Comparison   *MonthComparison      `json:"comparison"`
}

// 月度汇总
type MonthlySummary struct {
    YearMonth       string  `json:"year_month"`
    TotalIncome     float64 `json:"total_income"`
    TotalRefund     float64 `json:"total_refund"`
    TotalCommission float64 `json:"total_commission"`
    TotalWithdraw   float64 `json:"total_withdraw"`
    NetIncome       float64 `json:"net_income"`
    OrderCount      int     `json:"order_count"`
    RefundCount     int     `json:"refund_count"`
    AvgOrderAmount  float64 `json:"avg_order_amount"`
    RefundRate      float64 `json:"refund_rate"`
}

// 环比数据
type MonthComparison struct {
    IncomeChange     float64 `json:"income_change"`
    RefundChange     float64 `json:"refund_change"`
    OrderCountChange float64 `json:"order_count_change"`
}

// 每日明细
type DailyFinanceDetail struct {
    Date             string  `json:"date"`
    OrderIncome      float64 `json:"order_income"`
    OrderCount       int     `json:"order_count"`
    RefundAmount     float64 `json:"refund_amount"`
    RefundCount      int     `json:"refund_count"`
    CommissionAmount float64 `json:"commission_amount"`
    NetIncome        float64 `json:"net_income"`
}

// 导出请求
type ExportMonthlyReportRequest struct {
    Year       int    `json:"year" binding:"required"`
    Month      int    `json:"month" binding:"required,min=1,max=12"`
    ExportType string `json:"export_type" binding:"required,oneof=summary detail all"`
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Monthly summary contains all required fields
*For any* valid year and month combination, the monthly report response SHALL contain all required summary fields (total_income, total_refund, total_commission, total_withdraw, net_income, order_count, refund_count, avg_order_amount, refund_rate) with non-null values.
**Validates: Requirements 1.1, 1.2**

### Property 2: Average order amount calculation correctness
*For any* monthly summary where order_count > 0, the avg_order_amount SHALL equal total_income divided by order_count, rounded to 2 decimal places.
**Validates: Requirements 1.2**

### Property 3: Refund rate calculation correctness
*For any* monthly summary where order_count > 0, the refund_rate SHALL equal refund_count divided by order_count, expressed as a percentage.
**Validates: Requirements 1.2**

### Property 4: Month-over-month comparison calculation
*For any* two consecutive months with data, the income_change percentage SHALL equal ((current_month_income - previous_month_income) / previous_month_income) * 100.
**Validates: Requirements 1.3**

### Property 5: Daily details count matches month days
*For any* selected month, the number of daily detail records SHALL equal the number of days in that month (28-31 depending on month and year).
**Validates: Requirements 2.1**

### Property 6: Daily detail contains all required fields
*For any* daily finance detail record, it SHALL contain date, order_income, order_count, refund_amount, refund_count, commission_amount, and net_income fields.
**Validates: Requirements 2.2**

### Property 7: Yearly report contains 12 months
*For any* selected year, the yearly report SHALL return exactly 12 monthly summary records, one for each month.
**Validates: Requirements 3.1**

### Property 8: Yearly totals equal sum of monthly values
*For any* yearly report, the yearly total for each metric SHALL equal the sum of all 12 monthly values for that metric.
**Validates: Requirements 3.2**

### Property 9: Export produces valid file with correct structure
*For any* export request, the generated Excel file SHALL contain data matching the requested export type (summary sheet for 'summary', detail sheet for 'detail', both sheets for 'all').
**Validates: Requirements 4.1, 4.2**

### Property 10: Monthly aggregation equals daily sum
*For any* month, the monthly summary values SHALL equal the sum of all daily detail values for that month.
**Validates: Requirements 5.2**

### Property 11: Monetary values have 2 decimal precision
*For any* monetary value in the system (income, refund, commission, withdraw, net_income), the value SHALL have exactly 2 decimal places.
**Validates: Requirements 5.3**

## Error Handling

| Error Scenario | HTTP Status | Error Code | Message |
|---------------|-------------|------------|---------|
| Invalid year parameter | 400 | INVALID_YEAR | 年份参数无效 |
| Invalid month parameter | 400 | INVALID_MONTH | 月份参数无效 |
| No data for period | 200 | - | 返回空数据，summary 字段为零值 |
| Export failed | 500 | EXPORT_FAILED | 导出失败，请稍后重试 |
| Database error | 500 | DB_ERROR | 数据库错误 |

## Testing Strategy

### Unit Tests
- Test calculation functions for average, percentage, and comparison
- Test date range generation for different months
- Test data aggregation logic

### Property-Based Tests
使用 Go 的 `testing/quick` 或 `gopter` 库进行属性测试：

1. **Property 2 & 3**: 生成随机的订单数量和金额，验证平均值和退款率计算
2. **Property 4**: 生成随机的两个月数据，验证环比计算
3. **Property 8**: 生成随机的12个月数据，验证年度汇总
4. **Property 10**: 生成随机的每日数据，验证月度聚合
5. **Property 11**: 生成随机金额，验证小数精度

### Integration Tests
- Test API endpoints with real database
- Test export functionality with various data sizes
