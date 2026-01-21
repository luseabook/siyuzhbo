import request from './request'

// API base path for operator after-sale endpoints
const AFTER_SALE_BASE = '/operator/after-sales'

// Types
export type AfterSaleStatus = 'pending' | 'processing' | 'wait_return' | 'returned' | 'completed' | 'rejected' | 'cancelled'
export type AfterSaleType = 'refund' | 'return' | 'exchange'

export interface AfterSale {
  id: string
  after_sale_no: string
  order_id: string
  order_no?: string
  order_item_id?: string
  member_id: string
  member_name?: string
  type: AfterSaleType
  status: AfterSaleStatus
  
  // Request info
  reason: string
  description?: string
  images?: string[]
  refund_amount: number
  
  // Product info
  product_id: string
  product_name: string
  product_img?: string
  sku_spec?: string
  price: number
  quantity: number
  
  // Processing info
  processed_by?: string
  processed_at?: string
  process_remark?: string
  reject_reason?: string
  
  // Return info
  return_address?: string
  return_contact?: string
  return_phone?: string
  return_express_company?: string
  return_express_no?: string
  return_shipped_at?: string
  return_received_at?: string
  
  // Exchange info
  exchange_product_id?: string
  exchange_sku_id?: string
  exchange_express_company?: string
  exchange_express_no?: string
  exchange_shipped_at?: string
  
  // Refund info
  refund_id?: string
  refunded_at?: string
  
  // Timeout handling
  timeout_at?: string
  auto_approved?: boolean
  
  created_at: string
  updated_at: string
}

export interface AfterSaleLog {
  id: string
  after_sale_id: string
  action: string
  operator: string
  remark?: string
  created_at: string
}

export interface AfterSaleFilter {
  status?: AfterSaleStatus
  type?: AfterSaleType
  order_id?: string
  order_no?: string
  member_id?: string
  after_sale_no?: string
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface AfterSaleListResponse {
  total: number
  page: number
  per_page: number
  data: AfterSale[]
}

export interface AfterSaleStatistics {
  total_count: number
  total_amount: number
  pending_count: number
  processing_count: number
  completed_count: number
  rejected_count: number
}

export interface ProcessAfterSaleRequest {
  action: 'approve' | 'reject'
  remark?: string
  reject_reason?: string
  return_address?: string
  return_contact?: string
  return_phone?: string
}

export interface ConfirmReturnReceivedRequest {
  received: boolean
  remark?: string
}

export interface ShipExchangeRequest {
  express_company: string
  express_no: string
}

// API functions

/**
 * Get after-sale list with pagination and filters
 * GET /api/v1/operator/after-sales
 */
export function getAfterSaleList(params: AfterSaleFilter): Promise<AfterSaleListResponse> {
  return request.get(AFTER_SALE_BASE, { params })
}

/**
 * Get after-sale by ID
 * GET /api/v1/operator/after-sales/:id
 */
export function getAfterSale(id: string): Promise<AfterSale> {
  return request.get(`${AFTER_SALE_BASE}/${id}`)
}

/**
 * Get after-sale statistics
 * GET /api/v1/operator/after-sales/statistics
 */
export function getAfterSaleStatistics(): Promise<AfterSaleStatistics> {
  return request.get(`${AFTER_SALE_BASE}/statistics`)
}

/**
 * Get after-sale logs
 * GET /api/v1/operator/after-sales/:id/logs
 */
export function getAfterSaleLogs(id: string): Promise<AfterSaleLog[]> {
  return request.get(`${AFTER_SALE_BASE}/${id}/logs`)
}

/**
 * Process an after-sale (approve or reject)
 * POST /api/v1/operator/after-sales/:id/process
 */
export function processAfterSale(id: string, data: ProcessAfterSaleRequest): Promise<AfterSale> {
  return request.post(`${AFTER_SALE_BASE}/${id}/process`, data)
}

/**
 * Confirm return received
 * POST /api/v1/operator/after-sales/:id/confirm-return
 */
export function confirmReturnReceived(id: string, data: ConfirmReturnReceivedRequest): Promise<AfterSale> {
  return request.post(`${AFTER_SALE_BASE}/${id}/confirm-return`, data)
}

/**
 * Ship exchange product
 * POST /api/v1/operator/after-sales/:id/ship-exchange
 */
export function shipExchange(id: string, data: ShipExchangeRequest): Promise<AfterSale> {
  return request.post(`${AFTER_SALE_BASE}/${id}/ship-exchange`, data)
}

/**
 * Execute refund for after-sale
 * POST /api/v1/operator/after-sales/:id/execute-refund
 */
export function executeRefund(id: string): Promise<AfterSale> {
  return request.post(`${AFTER_SALE_BASE}/${id}/execute-refund`)
}

// Status display helpers
export const AFTER_SALE_STATUS_MAP: Record<AfterSaleStatus, { label: string; type: string; description: string }> = {
  pending: { label: '待处理', type: 'warning', description: '等待商家处理' },
  processing: { label: '处理中', type: 'primary', description: '商家正在处理' },
  wait_return: { label: '待退货', type: 'info', description: '等待用户寄回商品' },
  returned: { label: '已退货', type: 'primary', description: '商品已寄回，等待确认' },
  completed: { label: '已完成', type: 'success', description: '售后已完成' },
  rejected: { label: '已拒绝', type: 'danger', description: '售后申请被拒绝' },
  cancelled: { label: '已取消', type: 'info', description: '用户已取消申请' }
}

export const AFTER_SALE_TYPE_MAP: Record<AfterSaleType, { label: string; type: string }> = {
  refund: { label: '仅退款', type: 'info' },
  return: { label: '退货退款', type: 'warning' },
  exchange: { label: '换货', type: 'primary' }
}

// Status flow definition
export const AFTER_SALE_STATUS_FLOW: Record<AfterSaleStatus, AfterSaleStatus[]> = {
  pending: ['processing', 'rejected', 'cancelled', 'completed'],
  processing: ['wait_return', 'completed', 'rejected'],
  wait_return: ['returned', 'cancelled'],
  returned: ['completed'],
  completed: [],
  rejected: [],
  cancelled: []
}

export function getAfterSaleStatusLabel(status: AfterSaleStatus): string {
  return AFTER_SALE_STATUS_MAP[status]?.label || status
}

export function getAfterSaleStatusType(status: AfterSaleStatus): string {
  return AFTER_SALE_STATUS_MAP[status]?.type || 'info'
}

export function getAfterSaleStatusDescription(status: AfterSaleStatus): string {
  return AFTER_SALE_STATUS_MAP[status]?.description || ''
}

export function getAfterSaleTypeLabel(type: AfterSaleType): string {
  return AFTER_SALE_TYPE_MAP[type]?.label || type
}

export function getAfterSaleTypeTagType(type: AfterSaleType): string {
  return AFTER_SALE_TYPE_MAP[type]?.type || 'info'
}

export function canTransitionTo(currentStatus: AfterSaleStatus, targetStatus: AfterSaleStatus): boolean {
  const validTargets = AFTER_SALE_STATUS_FLOW[currentStatus] || []
  return validTargets.includes(targetStatus)
}

// Get available actions based on current status and type
export function getAvailableActions(afterSale: AfterSale): string[] {
  const actions: string[] = []
  const { status, type } = afterSale
  
  switch (status) {
    case 'pending':
      actions.push('approve', 'reject')
      break
    case 'processing':
      if (type === 'refund') {
        actions.push('execute_refund')
      } else if (type === 'return' || type === 'exchange') {
        actions.push('wait_return')
      }
      break
    case 'wait_return':
      // User needs to submit return shipment info
      break
    case 'returned':
      actions.push('confirm_return')
      if (type === 'exchange') {
        actions.push('ship_exchange')
      }
      break
  }
  
  return actions
}
