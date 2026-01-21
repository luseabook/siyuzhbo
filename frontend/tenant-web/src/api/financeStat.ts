import request from './request'

// Types
export type FinanceTrendPeriod = 'day' | 'week' | 'month'

export interface FinanceOverview {
  // Today statistics
  today_income: number
  today_expense: number
  today_profit: number
  today_orders: number
  today_refunds: number
  today_commission: number
  today_withdraw: number

  // This week statistics
  week_income: number
  week_expense: number
  week_profit: number
  week_orders: number
  week_refunds: number
  week_commission: number
  week_withdraw: number

  // This month statistics
  month_income: number
  month_expense: number
  month_profit: number
  month_orders: number
  month_refunds: number
  month_commission: number
  month_withdraw: number

  // Total statistics
  total_income: number
  total_expense: number
  total_profit: number
  current_balance: number
}

export interface FinanceOverviewResponse {
  overview: FinanceOverview
}

export interface FinanceBill {
  date: string
  period: string
  order_count: number
  order_income: number
  refund_count: number
  refund_expense: number
  commission_count: number
  commission_expense: number
  withdraw_count: number
  withdraw_expense: number
  recharge_count: number
  recharge_income: number
  total_income: number
  total_expense: number
  profit: number
}

export interface FinanceBillSummary {
  total_order_income: number
  total_refund_expense: number
  total_commission_expense: number
  total_withdraw_expense: number
  total_recharge_income: number
  total_income: number
  total_expense: number
  total_profit: number
}

export interface FinanceBillFilter {
  period?: string
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface FinanceBillListResponse {
  items: FinanceBill[]
  total: number
  page: number
  page_size: number
  total_pages: number
  summary?: FinanceBillSummary
}

export interface FinanceTrendItem {
  date: string
  income: number
  expense: number
  profit: number
  orders: number
}

export interface FinanceTrendRequest {
  period?: FinanceTrendPeriod
  start_date?: string
  end_date?: string
}

export interface FinanceTrendResponse {
  period: FinanceTrendPeriod
  items: FinanceTrendItem[]
}

export interface FinanceExportFilter {
  type?: string
  period?: string
  start_date?: string
  end_date?: string
}

export interface FinanceExportRow {
  date: string
  order_count: number
  order_income: number
  refund_count: number
  refund_expense: number
  commission_count: number
  commission_expense: number
  withdraw_count: number
  withdraw_expense: number
  recharge_count: number
  recharge_income: number
  total_income: number
  total_expense: number
  profit: number
}

export interface FinanceExportResponse {
  data: FinanceExportRow[]
  headers: string[]
}

// API functions

/**
 * Get finance overview statistics
 * GET /api/v1/operator/finance/stats/overview
 * Requirements 19.18: Finance overview
 */
export function getFinanceOverview(): Promise<FinanceOverviewResponse> {
  return request.get('/operator/finance/stats/overview')
}

/**
 * Get finance bills with filters
 * GET /api/v1/operator/finance/stats/bills
 * Requirements 19.19: Bill records
 */
export function getFinanceBills(params: FinanceBillFilter): Promise<FinanceBillListResponse> {
  return request.get('/operator/finance/stats/bills', { params })
}

/**
 * Get finance trend data
 * GET /api/v1/operator/finance/stats/trend
 * Requirements 19.20: Finance trend
 */
export function getFinanceTrend(params: FinanceTrendRequest): Promise<FinanceTrendResponse> {
  return request.get('/operator/finance/stats/trend', { params })
}

/**
 * Export finance data
 * GET /api/v1/operator/finance/stats/export
 * Requirements 19.21: Export finance report
 */
export function exportFinanceData(params: FinanceExportFilter): Promise<FinanceExportResponse> {
  return request.get('/operator/finance/stats/export', { params })
}
