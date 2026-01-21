import request from './request'

// Types
export type WithdrawStatus = 'pending' | 'approved' | 'rejected' | 'paid'

export interface Withdraw {
  id: string
  promoter_id: string
  promoter_name: string
  promoter_phone: string
  promoter_avatar: string
  amount: number
  status: WithdrawStatus
  status_name: string
  remark: string
  reject_reason: string
  payment_proof: string
  reviewed_by: string
  reviewed_at?: string
  paid_at?: string
  created_at: string
}

export interface WithdrawFilter {
  promoter_id?: string
  status?: WithdrawStatus
  keyword?: string
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface WithdrawStatistics {
  total_amount: number
  pending_amount: number
  approved_amount: number
  rejected_amount: number
  paid_amount: number
  total_count: number
  pending_count: number
}

export interface WithdrawListResponse {
  list: Withdraw[]
  total: number
  stats: WithdrawStatistics
}

export interface BatchApproveRequest {
  ids: string[]
}

export interface BatchApproveResponse {
  success_count: number
  failed_count: number
  failed_ids: string[]
  total_amount: number
}

export interface ApproveRequest {
  remark?: string
}

export interface RejectRequest {
  reject_reason: string
}

export interface PayRequest {
  payment_proof?: string
}

export interface WithdrawExportFilter {
  promoter_id?: string
  status?: WithdrawStatus
  keyword?: string
  start_date?: string
  end_date?: string
}

// Helper functions
export function getWithdrawStatusLabel(status: WithdrawStatus): string {
  const labels: Record<WithdrawStatus, string> = {
    pending: '待审核',
    approved: '已通过',
    rejected: '已拒绝',
    paid: '已打款'
  }
  return labels[status] || status
}

export function getWithdrawStatusType(status: WithdrawStatus): 'warning' | 'success' | 'danger' | 'info' {
  const types: Record<WithdrawStatus, 'warning' | 'success' | 'danger' | 'info'> = {
    pending: 'warning',
    approved: 'success',
    rejected: 'danger',
    paid: 'info'
  }
  return types[status] || 'info'
}

// API functions

/**
 * Get withdraw list
 * GET /api/v1/operator/finance/withdraws
 * Requirements 19.10: List withdraws with filters
 */
export function getWithdrawList(params: WithdrawFilter): Promise<WithdrawListResponse> {
  return request.get('/operator/finance/withdraws', { params })
}

/**
 * Get withdraw by ID
 * GET /api/v1/operator/finance/withdraws/:id
 */
export function getWithdrawById(id: string): Promise<Withdraw> {
  return request.get(`/operator/finance/withdraws/${id}`)
}

/**
 * Approve a withdraw request
 * POST /api/v1/operator/finance/withdraws/:id/approve
 * Requirements 19.11: Approve withdraw
 */
export function approveWithdraw(id: string, data?: ApproveRequest): Promise<{ message: string }> {
  return request.post(`/operator/finance/withdraws/${id}/approve`, data || {})
}

/**
 * Reject a withdraw request
 * POST /api/v1/operator/finance/withdraws/:id/reject
 * Requirements 19.11: Reject withdraw
 */
export function rejectWithdraw(id: string, data: RejectRequest): Promise<{ message: string }> {
  return request.post(`/operator/finance/withdraws/${id}/reject`, data)
}

/**
 * Mark a withdraw as paid
 * POST /api/v1/operator/finance/withdraws/:id/pay
 * Requirements 19.12: Mark withdraw as paid
 */
export function payWithdraw(id: string, data?: PayRequest): Promise<{ message: string }> {
  return request.post(`/operator/finance/withdraws/${id}/pay`, data || {})
}

/**
 * Batch approve withdraws
 * POST /api/v1/operator/finance/withdraws/batch-approve
 * Requirements 19.14: Batch approve withdraws
 */
export function batchApproveWithdraws(data: BatchApproveRequest): Promise<BatchApproveResponse> {
  return request.post('/operator/finance/withdraws/batch-approve', data)
}

/**
 * Get withdraw statistics
 * GET /api/v1/operator/finance/withdraws/statistics
 */
export function getWithdrawStatistics(): Promise<WithdrawStatistics> {
  return request.get('/operator/finance/withdraws/statistics')
}

/**
 * Export withdraws
 * GET /api/v1/operator/finance/withdraws/export
 * Requirements 19.13: Export withdraws
 */
export function exportWithdraws(params: WithdrawExportFilter): Promise<{ data: Withdraw[] }> {
  return request.get('/operator/finance/withdraws/export', { params })
}
