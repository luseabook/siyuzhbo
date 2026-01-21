import request from './request'

// API base path for operator refund endpoints
const REFUND_BASE = '/operator/refunds'

// Types
export type RefundStatus = 'pending' | 'approved' | 'rejected' | 'completed' | 'cancelled'
export type RefundType = 'refund_only' | 'return'

export interface RefundItem {
  id: string
  refund_id: string
  order_item_id: string
  product_id: string
  product_name: string
  sku_spec?: string
  price: number
  quantity: number
  refund_amount: number
}

export interface Refund {
  id: string
  refund_no: string
  order_id: string
  order_no?: string
  member_id: string
  member_name?: string
  type: RefundType
  status: RefundStatus
  amount: number
  reason: string
  description?: string
  images?: string[]
  // Review info
  reviewed_by?: string
  reviewed_at?: string
  reject_reason?: string
  // Return info
  return_address?: string
  return_express_no?: string
  return_received_at?: string
  // Refund execution info
  refund_transaction_id?: string
  refunded_at?: string
  // Commission rollback
  commission_rolled_back?: boolean
  // Items
  items?: RefundItem[]
  // Timestamps
  created_at: string
  updated_at: string
}

export interface RefundFilter {
  status?: RefundStatus
  type?: RefundType
  order_id?: string
  order_no?: string
  member_id?: string
  refund_no?: string
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface RefundListResponse {
  total: number
  page: number
  per_page: number
  data: Refund[]
}

export interface RefundStatistics {
  total_count: number
  total_amount: number
  pending_count: number
  approved_count: number
  completed_count: number
  rejected_count: number
}

export interface ReviewRefundRequest {
  approved: boolean
  reject_reason?: string
  return_address?: string
  adjusted_amount?: number  // Adjusted refund amount (0 or undefined means no adjustment)
}

export interface ConfirmReturnRequest {
  received: boolean
  remark?: string
}

// API functions

/**
 * Get refund list with pagination and filters
 * GET /api/v1/operator/refunds
 */
export function getRefundList(params: RefundFilter): Promise<RefundListResponse> {
  return request.get(REFUND_BASE, { params })
}

/**
 * Get refund by ID
 * GET /api/v1/operator/refunds/:id
 */
export function getRefund(id: string): Promise<Refund> {
  return request.get(`${REFUND_BASE}/${id}`)
}

/**
 * Get refund statistics
 * GET /api/v1/operator/refunds/statistics
 */
export function getRefundStatistics(): Promise<RefundStatistics> {
  return request.get(`${REFUND_BASE}/statistics`)
}

/**
 * Review a refund (approve or reject)
 * POST /api/v1/operator/refunds/:id/review
 */
export function reviewRefund(id: string, data: ReviewRefundRequest): Promise<Refund> {
  return request.post(`${REFUND_BASE}/${id}/review`, data)
}

/**
 * Confirm return received
 * POST /api/v1/operator/refunds/:id/confirm-return
 */
export function confirmReturn(id: string, data: ConfirmReturnRequest): Promise<Refund> {
  return request.post(`${REFUND_BASE}/${id}/confirm-return`, data)
}

/**
 * Get refunds for a specific order
 * GET /api/v1/operator/orders/:orderId/refunds
 */
export function getOrderRefunds(orderId: string): Promise<Refund[]> {
  return request.get(`/operator/orders/${orderId}/refunds`)
}

// Status display helpers
export const REFUND_STATUS_MAP: Record<RefundStatus, { label: string; type: string }> = {
  pending: { label: '待审核', type: 'warning' },
  approved: { label: '已通过', type: 'primary' },
  rejected: { label: '已拒绝', type: 'danger' },
  completed: { label: '已完成', type: 'success' },
  cancelled: { label: '已取消', type: 'info' }
}

export const REFUND_TYPE_MAP: Record<RefundType, string> = {
  refund_only: '仅退款',
  return: '退货退款'
}

export function getRefundStatusLabel(status: RefundStatus): string {
  return REFUND_STATUS_MAP[status]?.label || status
}

export function getRefundStatusType(status: RefundStatus): string {
  return REFUND_STATUS_MAP[status]?.type || 'info'
}

export function getRefundTypeLabel(type: RefundType): string {
  return REFUND_TYPE_MAP[type] || type
}
