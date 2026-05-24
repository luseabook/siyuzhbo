import request from './request'

// Types
export type CouponType = 'full_reduce' | 'discount' | 'product'
export type CouponStatus = 'draft' | 'active' | 'paused' | 'expired' | 'finished'
export type CouponScope = 'all' | 'category' | 'product'
export type CouponReceiveType = 'manual' | 'auto' | 'admin'
export type UserCouponStatus = 'unused' | 'used' | 'expired'
export type UserCouponSource = 'claim' | 'admin' | 'activity' | 'system'

export interface Coupon {
  id: string
  name: string
  type: CouponType
  type_name: string
  value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  total: number
  remain: number
  per_limit: number
  scope: CouponScope
  scope_name: string
  scope_ids: string
  receive_type: CouponReceiveType
  status: CouponStatus
  status_name: string
  receive_count: number
  use_count: number
  description: string
  created_at: string
  updated_at: string
}

export interface UserCoupon {
  id: string
  coupon_id: string
  user_id: string
  user_name: string
  coupon_name: string
  coupon_type: CouponType
  type_name: string
  coupon_value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  status: UserCouponStatus
  status_name: string
  order_id?: string
  order_no?: string
  used_at?: string
  source: UserCouponSource
  source_name: string
  received_at: string
  created_at: string
}

export interface CouponFilter {
  name?: string
  type?: CouponType
  status?: CouponStatus
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface UserCouponFilter {
  coupon_id?: string
  user_id?: string
  status?: UserCouponStatus | ''
  page?: number
  page_size?: number
}

export interface CouponStatistics {
  total_coupons: number
  active_coupons: number
  total_issued: number
  total_used: number
  total_value: number
}

export interface CouponListResponse {
  list: Coupon[]
  total: number
  stats: CouponStatistics
}

export interface UserCouponListResponse {
  list: UserCoupon[]
  total: number
}

export interface CreateCouponRequest {
  name: string
  type: CouponType
  value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  total: number
  per_limit: number
  scope: CouponScope
  scope_ids?: string
  receive_type: CouponReceiveType
  description?: string
}

export interface UpdateCouponRequest {
  name?: string
  type?: CouponType
  value?: number
  min_price?: number
  use_start_time?: string
  use_end_time?: string
  total?: number
  per_limit?: number
  scope?: CouponScope
  scope_ids?: string
  receive_type?: CouponReceiveType
  description?: string
}

export interface DistributeCouponRequest {
  coupon_id: string
  user_ids: string[]
}

export interface DistributeCouponResult {
  success_count: number
  failed_count: number
  failed_users: string[]
}

// Helper functions
export function getCouponTypeLabel(type: CouponType): string {
  const labels: Record<CouponType, string> = {
    full_reduce: '满减券',
    discount: '折扣券',
    product: '商品券'
  }
  return labels[type] || type
}

export function getCouponTypeColor(type: CouponType): string {
  const colors: Record<CouponType, string> = {
    full_reduce: '#f56c6c',
    discount: '#e6a23c',
    product: '#67c23a'
  }
  return colors[type] || '#909399'
}

export function getCouponStatusLabel(status: CouponStatus): string {
  const labels: Record<CouponStatus, string> = {
    draft: '草稿',
    active: '进行中',
    paused: '已暂停',
    expired: '已过期',
    finished: '已领完'
  }
  return labels[status] || status
}

export function getCouponStatusType(status: CouponStatus): 'info' | 'success' | 'warning' | 'danger' {
  const types: Record<CouponStatus, 'info' | 'success' | 'warning' | 'danger'> = {
    draft: 'info',
    active: 'success',
    paused: 'warning',
    expired: 'danger',
    finished: 'info'
  }
  return types[status] || 'info'
}

export function getUserCouponStatusLabel(status: UserCouponStatus): string {
  const labels: Record<UserCouponStatus, string> = {
    unused: '未使用',
    used: '已使用',
    expired: '已过期'
  }
  return labels[status] || status
}

export function getUserCouponStatusType(status: UserCouponStatus): 'success' | 'info' | 'danger' {
  const types: Record<UserCouponStatus, 'success' | 'info' | 'danger'> = {
    unused: 'success',
    used: 'info',
    expired: 'danger'
  }
  return types[status] || 'info'
}

export function getUserCouponSourceLabel(source: UserCouponSource): string {
  const labels: Record<UserCouponSource, string> = {
    claim: '用户领取',
    admin: '管理员发放',
    activity: '活动发放',
    system: '系统发放'
  }
  return labels[source] || source
}

export function getCouponScopeLabel(scope: CouponScope): string {
  const labels: Record<CouponScope, string> = {
    all: '全场通用',
    category: '指定分类',
    product: '指定商品'
  }
  return labels[scope] || scope
}

export function getReceiveTypeLabel(type: CouponReceiveType): string {
  const labels: Record<CouponReceiveType, string> = {
    manual: '用户领取',
    auto: '自动发放',
    admin: '管理员发放'
  }
  return labels[type] || type
}

// Format coupon value display
export function formatCouponValue(coupon: Coupon): string {
  if (coupon.type === 'discount') {
    return `${(coupon.value * 10).toFixed(1)}折`
  }
  return `¥${coupon.value}`
}

// API functions

/**
 * Get coupon list
 * GET /api/v1/operator/coupons
 */
export function getCouponList(params: CouponFilter): Promise<CouponListResponse> {
  return request.get('/operator/coupons', { params })
}

/**
 * Get coupon by ID
 * GET /api/v1/operator/coupons/:id
 */
export function getCouponById(id: string): Promise<Coupon> {
  return request.get(`/operator/coupons/${id}`)
}

/**
 * Create coupon
 * POST /api/v1/operator/coupons
 */
export function createCoupon(data: CreateCouponRequest): Promise<Coupon> {
  return request.post('/operator/coupons', data)
}

/**
 * Update coupon
 * PUT /api/v1/operator/coupons/:id
 */
export function updateCoupon(id: string, data: UpdateCouponRequest): Promise<Coupon> {
  return request.put(`/operator/coupons/${id}`, data)
}

/**
 * Delete coupon
 * DELETE /api/v1/operator/coupons/:id
 */
export function deleteCoupon(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/coupons/${id}`)
}

/**
 * Update coupon status
 * PUT /api/v1/operator/coupons/:id/status
 */
export function updateCouponStatus(id: string, status: CouponStatus): Promise<{ message: string }> {
  return request.put(`/operator/coupons/${id}/status`, { status })
}

/**
 * Distribute coupons to users
 * POST /api/v1/operator/coupons/distribute
 */
export function distributeCoupons(data: DistributeCouponRequest): Promise<DistributeCouponResult> {
  return request.post('/operator/coupons/distribute', data)
}

/**
 * Get coupon records (receive/use records)
 * GET /api/v1/operator/coupons/:id/records
 */
export function getCouponRecords(id: string, params: UserCouponFilter): Promise<UserCouponListResponse> {
  return request.get(`/operator/coupons/${id}/records`, { params })
}

/**
 * Get coupon statistics
 * GET /api/v1/operator/coupons/statistics
 */
export function getCouponStatistics(): Promise<CouponStatistics> {
  return request.get('/operator/coupons/statistics')
}
