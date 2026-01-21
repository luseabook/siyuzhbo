import request from './request'

// Types
export type CommissionStatus = 'pending' | 'settled' | 'withdrawn' | 'rollback'

export interface Commission {
  id: string
  order_id: string
  order_no: string
  promoter_id: string
  promoter_name: string
  level: number // 1=一级, 2=二级
  order_amount: number
  commission_rate: number
  commission_amount: number
  status: CommissionStatus
  settled_at?: string
  created_at: string
}

export interface CommissionFilter {
  promoter_id?: string
  order_id?: string
  order_no?: string
  status?: CommissionStatus
  level?: number
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface CommissionListResponse {
  list: Commission[]
  total: number
  stats: CommissionStatistics
}

export interface CommissionStatistics {
  total_commission: number
  pending_commission: number
  settled_commission: number
  withdrawn_amount: number
  rollback_amount: number
  total_orders: number
}

export interface BatchSettleRequest {
  ids: string[]
}

export interface BatchSettleResponse {
  success_count: number
  failed_count: number
  failed_ids: string[]
  total_amount: number
}

export interface CommissionExportFilter {
  promoter_id?: string
  status?: CommissionStatus
  level?: number
  start_date?: string
  end_date?: string
}

// Helper functions
export function getCommissionStatusLabel(status: CommissionStatus): string {
  const labels: Record<CommissionStatus, string> = {
    pending: '待结算',
    settled: '已结算',
    withdrawn: '已提现',
    rollback: '已回滚'
  }
  return labels[status] || status
}

export function getCommissionStatusType(status: CommissionStatus): 'warning' | 'success' | 'info' | 'danger' {
  const types: Record<CommissionStatus, 'warning' | 'success' | 'info' | 'danger'> = {
    pending: 'warning',
    settled: 'success',
    withdrawn: 'info',
    rollback: 'danger'
  }
  return types[status] || 'info'
}

export function getCommissionLevelLabel(level: number): string {
  return level === 1 ? '一级佣金' : level === 2 ? '二级佣金' : '-'
}

export function getCommissionLevelType(level: number): 'primary' | 'success' | 'info' {
  return level === 1 ? 'primary' : level === 2 ? 'success' : 'info'
}

// API functions

/**
 * Get commission list
 * GET /api/v1/operator/finance/commissions
 * Requirements 19.5: List commissions with filters
 */
export function getCommissionList(params: CommissionFilter): Promise<CommissionListResponse> {
  return request.get('/operator/finance/commissions', { params })
}

/**
 * Get commission by ID
 * GET /api/v1/operator/finance/commissions/:id
 * Requirements 19.6: Get commission detail
 */
export function getCommissionById(id: string): Promise<Commission> {
  return request.get(`/operator/finance/commissions/${id}`)
}

/**
 * Settle a single commission
 * POST /api/v1/operator/finance/commissions/:id/settle
 * Requirements 19.7: Settle commission
 */
export function settleCommission(id: string): Promise<{ message: string }> {
  return request.post(`/operator/finance/commissions/${id}/settle`)
}

/**
 * Batch settle commissions
 * POST /api/v1/operator/finance/commissions/batch-settle
 * Requirements 19.7: Batch settle commissions
 */
export function batchSettleCommissions(data: BatchSettleRequest): Promise<BatchSettleResponse> {
  return request.post('/operator/finance/commissions/batch-settle', data)
}

/**
 * Get commission statistics
 * GET /api/v1/operator/finance/commissions/statistics
 * Requirements 19.8: Get commission statistics
 */
export function getCommissionStatistics(promoterId?: string): Promise<CommissionStatistics> {
  const params = promoterId ? { promoter_id: promoterId } : {}
  return request.get('/operator/finance/commissions/statistics', { params })
}

/**
 * Export commissions
 * GET /api/v1/operator/finance/commissions/export
 * Requirements 19.9: Export commissions
 */
export function exportCommissions(params: CommissionExportFilter): Promise<{ data: Commission[] }> {
  return request.get('/operator/finance/commissions/export', { params })
}
