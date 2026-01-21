import request from './request'

// Types
export type SeckillStatus = 'draft' | 'pending' | 'active' | 'paused' | 'ended' | 'sold_out'

export interface Seckill {
  id: string
  title: string
  description: string
  cover_image: string
  product_id: string
  product_name: string
  product_image: string
  original_price: number
  seckill_price: number
  total_stock: number
  sold_count: number
  remaining_stock: number
  limit_per_user: number
  start_time: string
  end_time: string
  status: SeckillStatus
  status_name: string
  view_count: number
  order_count: number
  sort_order: number
  is_active: boolean
  time_remaining: number
  created_at: string
  updated_at: string
}

export interface SeckillFilter {
  title?: string
  product_id?: string
  status?: SeckillStatus
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface SeckillStatistics {
  total_seckills: number
  active_seckills: number
  pending_seckills: number
  total_sold: number
  total_sales: number
}

export interface SeckillListResponse {
  list: Seckill[]
  total: number
  stats: SeckillStatistics
}

export interface CreateSeckillRequest {
  title: string
  description?: string
  cover_image?: string
  product_id: string
  product_name: string
  product_image?: string
  original_price: number
  seckill_price: number
  total_stock: number
  limit_per_user: number
  start_time: string
  end_time: string
  sort_order?: number
}

export interface UpdateSeckillRequest {
  title?: string
  description?: string
  cover_image?: string
  product_id?: string
  product_name?: string
  product_image?: string
  original_price?: number
  seckill_price?: number
  total_stock?: number
  limit_per_user?: number
  start_time?: string
  end_time?: string
  sort_order?: number
}

export interface SeckillOrder {
  id: string
  seckill_id: string
  member_id: string
  order_id: string
  quantity: number
  price: number
  status: string
  created_at: string
  paid_at: string
}

// Helper functions
export function getSeckillStatusLabel(status: SeckillStatus): string {
  const labels: Record<SeckillStatus, string> = {
    draft: '草稿',
    pending: '待开始',
    active: '进行中',
    paused: '已暂停',
    ended: '已结束',
    sold_out: '已售罄'
  }
  return labels[status] || status
}

export function getSeckillStatusType(status: SeckillStatus): 'info' | 'success' | 'warning' | 'danger' {
  const types: Record<SeckillStatus, 'info' | 'success' | 'warning' | 'danger'> = {
    draft: 'info',
    pending: 'warning',
    active: 'success',
    paused: 'warning',
    ended: 'info',
    sold_out: 'danger'
  }
  return types[status] || 'info'
}

export function formatDiscount(originalPrice: number, seckillPrice: number): string {
  if (originalPrice <= 0) return '0%'
  const discount = ((originalPrice - seckillPrice) / originalPrice * 100).toFixed(0)
  return `${discount}%`
}

// API functions

/**
 * Get seckill list
 * GET /api/v1/operator/seckills
 */
export function getSeckillList(params: SeckillFilter): Promise<SeckillListResponse> {
  return request.get('/operator/seckills', { params })
}

/**
 * Get seckill by ID
 * GET /api/v1/operator/seckills/:id
 */
export function getSeckillById(id: string): Promise<Seckill> {
  return request.get(`/operator/seckills/${id}`)
}

/**
 * Create seckill
 * POST /api/v1/operator/seckills
 */
export function createSeckill(data: CreateSeckillRequest): Promise<Seckill> {
  return request.post('/operator/seckills', data)
}

/**
 * Update seckill
 * PUT /api/v1/operator/seckills/:id
 */
export function updateSeckill(id: string, data: UpdateSeckillRequest): Promise<Seckill> {
  return request.put(`/operator/seckills/${id}`, data)
}

/**
 * Delete seckill
 * DELETE /api/v1/operator/seckills/:id
 */
export function deleteSeckill(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/seckills/${id}`)
}

/**
 * Update seckill status
 * PUT /api/v1/operator/seckills/:id/status
 */
export function updateSeckillStatus(id: string, status: SeckillStatus): Promise<{ message: string }> {
  return request.put(`/operator/seckills/${id}/status`, { status })
}

/**
 * Get seckill statistics
 * GET /api/v1/operator/seckills/statistics
 */
export function getSeckillStatistics(): Promise<SeckillStatistics> {
  return request.get('/operator/seckills/statistics')
}

/**
 * Get seckill orders
 * GET /api/v1/operator/seckills/:id/orders
 */
export function getSeckillOrders(id: string, page: number = 1, pageSize: number = 20): Promise<{ list: SeckillOrder[], total: number }> {
  return request.get(`/operator/seckills/${id}/orders`, { params: { page, page_size: pageSize } })
}
