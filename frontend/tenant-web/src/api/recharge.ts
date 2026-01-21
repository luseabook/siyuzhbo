import request from './request'

// Types
export type RechargeStatus = 'pending' | 'success' | 'failed' | 'refunded'
export type RechargePaymentMethod = 'wechat' | 'alipay' | 'manual'

export interface RechargeRecord {
  id: string
  tenant_id: string
  user_id: string
  user_name: string
  user_phone: string
  user_avatar: string
  order_no: string
  amount: number
  payment_method: RechargePaymentMethod
  status: RechargeStatus
  status_name: string
  transaction_id?: string
  remark?: string
  operator?: string
  paid_at?: string
  created_at: string
  updated_at: string
}

export interface RechargeFilter {
  user_id?: string
  status?: RechargeStatus
  payment_method?: RechargePaymentMethod
  keyword?: string
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface RechargeStatistics {
  total_amount: number
  today_amount: number
  total_count: number
  today_count: number
  pending_amount: number
  pending_count: number
  success_amount: number
  success_count: number
  wechat_amount: number
  alipay_amount: number
  manual_amount: number
}

export interface RechargeListResponse {
  list: RechargeRecord[]
  total: number
  stats: RechargeStatistics
}

export interface ManualRechargeRequest {
  user_id: string
  amount: number
  transaction_id?: string
  remark?: string
}

export interface ConfirmRechargeRequest {
  transaction_id?: string
  remark?: string
}

// Helper functions
export function getRechargeStatusLabel(status: RechargeStatus): string {
  const labels: Record<RechargeStatus, string> = {
    pending: '待支付',
    success: '充值成功',
    failed: '充值失败',
    refunded: '已退款'
  }
  return labels[status] || status
}

export function getRechargeStatusType(status: RechargeStatus): 'warning' | 'success' | 'danger' | 'info' {
  const types: Record<RechargeStatus, 'warning' | 'success' | 'danger' | 'info'> = {
    pending: 'warning',
    success: 'success',
    failed: 'danger',
    refunded: 'info'
  }
  return types[status] || 'info'
}

export function getPaymentMethodLabel(method: RechargePaymentMethod): string {
  const labels: Record<RechargePaymentMethod, string> = {
    wechat: '微信支付',
    alipay: '支付宝',
    manual: '手动补单'
  }
  return labels[method] || method
}

export function getPaymentMethodType(method: RechargePaymentMethod): 'success' | 'primary' | 'warning' {
  const types: Record<RechargePaymentMethod, 'success' | 'primary' | 'warning'> = {
    wechat: 'success',
    alipay: 'primary',
    manual: 'warning'
  }
  return types[method] || 'primary'
}

// API functions

/**
 * Get recharge list
 * GET /api/v1/operator/finance/recharges
 * Requirements 7.4.1: List recharge records with filters
 */
export function getRechargeList(params: RechargeFilter): Promise<RechargeListResponse> {
  return request.get('/operator/finance/recharges', { params })
}

/**
 * Get recharge by ID
 * GET /api/v1/operator/finance/recharges/:id
 */
export function getRechargeById(id: string): Promise<RechargeRecord> {
  return request.get(`/operator/finance/recharges/${id}`)
}

/**
 * Get recharge statistics
 * GET /api/v1/operator/finance/recharges/statistics
 */
export function getRechargeStatistics(): Promise<RechargeStatistics> {
  return request.get('/operator/finance/recharges/statistics')
}

/**
 * Create manual recharge (补单)
 * POST /api/v1/operator/finance/recharges/manual
 * Requirements 7.4.1: Manual recharge for callback failures
 */
export function createManualRecharge(data: ManualRechargeRequest): Promise<{ message: string; data: RechargeRecord }> {
  return request.post('/operator/finance/recharges/manual', data)
}

/**
 * Confirm pending recharge (补单)
 * POST /api/v1/operator/finance/recharges/:id/confirm
 * Requirements 7.4.1: Confirm pending recharge for callback failures
 */
export function confirmRecharge(id: string, data?: ConfirmRechargeRequest): Promise<{ message: string; data: RechargeRecord }> {
  return request.post(`/operator/finance/recharges/${id}/confirm`, data || {})
}

/**
 * Export recharge records
 * GET /api/v1/operator/finance/recharges/export
 */
export function exportRecharges(params: RechargeFilter): Promise<{ data: RechargeRecord[] }> {
  return request.get('/operator/finance/recharges/export', { params })
}
