import request from './request'

// Types
export type CapitalFlowType = 'income' | 'expense'
export type TradingType = 'order_income' | 'refund_expense' | 'commission_expense' | 'withdraw_expense' | 'recharge_income'

export interface CapitalFlow {
  id: string
  tenant_id: string
  type: CapitalFlowType
  trading_type: TradingType
  amount: number
  before_balance: number
  after_balance: number
  order_id?: string
  order_no?: string
  user_id?: string
  user_name?: string
  related_id?: string
  mark?: string
  created_at: string
}

export interface CapitalFlowFilter {
  type?: CapitalFlowType
  trading_type?: TradingType
  keyword?: string
  order_no?: string
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface CapitalFlowListResponse {
  items: CapitalFlow[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface CapitalFlowStatistics {
  total_income: number
  total_expense: number
  today_income: number
  today_expense: number
  current_balance: number
  order_income: number
  refund_expense: number
  commission_expense: number
  withdraw_expense: number
}

export interface CapitalFlowExportFilter {
  type?: CapitalFlowType
  trading_type?: TradingType
  start_date?: string
  end_date?: string
}

export interface CapitalFlowExportResponse {
  data: CapitalFlowExportRow[]
  headers: string[]
}

export interface CapitalFlowExportRow {
  id: string
  type: string
  trading_type: string
  amount: number
  before_balance: number
  after_balance: number
  order_no: string
  user_name: string
  mark: string
  created_at: string
}

// Helper functions
export function getFlowTypeLabel(type: CapitalFlowType): string {
  const labels: Record<CapitalFlowType, string> = {
    income: '收入',
    expense: '支出'
  }
  return labels[type] || type
}

export function getFlowTypeTagType(type: CapitalFlowType): 'success' | 'danger' {
  return type === 'income' ? 'success' : 'danger'
}

export function getTradingTypeLabel(type: TradingType): string {
  const labels: Record<TradingType, string> = {
    order_income: '订单收入',
    refund_expense: '退款支出',
    commission_expense: '佣金支出',
    withdraw_expense: '提现支出',
    recharge_income: '充值收入'
  }
  return labels[type] || type
}

export function getTradingTypeTagType(type: TradingType): 'success' | 'warning' | 'danger' | 'info' {
  const types: Record<TradingType, 'success' | 'warning' | 'danger' | 'info'> = {
    order_income: 'success',
    refund_expense: 'danger',
    commission_expense: 'warning',
    withdraw_expense: 'danger',
    recharge_income: 'success'
  }
  return types[type] || 'info'
}

// API functions

/**
 * Get capital flow list
 * GET /api/v1/operator/finance/capital-flows
 * Requirements 19.1, 19.2: List capital flows with filters
 */
export function getCapitalFlowList(params: CapitalFlowFilter): Promise<CapitalFlowListResponse> {
  return request.get('/operator/finance/capital-flows', { params })
}

/**
 * Get capital flow by ID
 * GET /api/v1/operator/finance/capital-flows/:id
 */
export function getCapitalFlowById(id: string): Promise<CapitalFlow> {
  return request.get(`/operator/finance/capital-flows/${id}`)
}

/**
 * Get capital flow statistics
 * GET /api/v1/operator/finance/capital-flows/statistics
 */
export function getCapitalFlowStatistics(): Promise<CapitalFlowStatistics> {
  return request.get('/operator/finance/capital-flows/statistics')
}

/**
 * Export capital flows
 * GET /api/v1/operator/finance/capital-flows/export
 * Requirements 19.3: Export capital flows
 */
export function exportCapitalFlows(params: CapitalFlowExportFilter): Promise<CapitalFlowExportResponse> {
  return request.get('/operator/finance/capital-flows/export', { params })
}
