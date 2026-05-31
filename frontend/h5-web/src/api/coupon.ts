/**
 * H5 Coupon API
 * Implements Requirements 17.1-17.3: Coupon management for users
 */
import { get, post } from '../utils/request'

// Types
export type CouponType = 'full_reduce' | 'discount' | 'product'
export type CouponStatus = 'draft' | 'active' | 'paused' | 'expired' | 'finished'
export type CouponScope = 'all' | 'category' | 'product'
export type UserCouponStatus = 'unused' | 'used' | 'expired'

// Coupon available for claiming
export interface AvailableCoupon {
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
  description: string
  received: boolean  // Whether current user has received this coupon
}

// User's coupon
export interface UserCoupon {
  id: string
  coupon_id: string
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
  received_at: string
}

// Coupon for order selection
export interface OrderCoupon {
  id: string
  coupon_id: string
  name: string
  type: CouponType
  value: number
  min_price: number
  use_start_time: string
  use_end_time: string
  available: boolean  // Whether can be used for current order
  discount_amount: number  // Calculated discount amount
}

// API Response types
export interface CouponListResponse {
  list: AvailableCoupon[]
  total: number
}

export interface UserCouponListResponse {
  list: UserCoupon[]
  total: number
}

interface PageParams {
  page?: number
  page_size?: number
}

interface BackendUserCoupon {
  id: string
  user_id?: string
  coupon_id: string
  status: UserCouponStatus
  used_at?: string
  used_order_id?: string
  created_at?: string
  name?: string
  coupon_name?: string
  type?: string
  coupon_type?: string
  amount?: number | string
  value?: number | string
  coupon_value?: number | string
  minAmount?: number | string
  min_amount?: number | string
  min_price?: number | string
  startTime?: string
  start_time?: string
  use_start_time?: string
  endTime?: string
  end_time?: string
  use_end_time?: string
}

interface BackendCenterCoupon {
  id: string
  name: string
  type?: string
  amount?: number | string
  value?: number | string
  minAmount?: number | string
  min_amount?: number | string
  min_price?: number | string
  startTime?: string
  start_time?: string
  use_start_time?: string
  endTime?: string
  end_time?: string
  use_end_time?: string
  totalCount?: number
  total_count?: number
  total?: number
  usedCount?: number
  used_count?: number
  receive_count?: number
  remain?: number
  perLimit?: number
  per_limit?: number
  scope?: CouponScope
  description?: string
  received?: boolean
}

interface BackendListResponse<T> {
  list?: T[]
  total?: number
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
    full_reduce: '#ff6b35',
    discount: '#e6a23c',
    product: '#67c23a'
  }
  return colors[type] || '#909399'
}

export function getUserCouponStatusLabel(status: UserCouponStatus): string {
  const labels: Record<UserCouponStatus, string> = {
    unused: '未使用',
    used: '已使用',
    expired: '已过期'
  }
  return labels[status] || status
}

function normalizePageParams(params?: PageParams) {
  if (!params) return undefined
  return {
    ...(params.page ? { page: params.page } : {}),
    ...(params.page_size ? { pageSize: params.page_size } : {})
  }
}

function toNumber(value: number | string | undefined): number {
  if (value === undefined || value === null || value === '') return 0
  const parsed = typeof value === 'number' ? value : Number.parseFloat(value)
  return Number.isFinite(parsed) ? parsed : 0
}

function normalizeCouponType(type?: string): CouponType {
  switch (type) {
    case 'discount':
    case 'percent':
      return 'discount'
    case 'product':
      return 'product'
    default:
      return 'full_reduce'
  }
}

function normalizeTime(...values: Array<string | undefined>): string {
  return values.find(Boolean) || ''
}

function normalizeUserCoupon(raw: BackendUserCoupon): UserCoupon {
  const couponType = normalizeCouponType(raw.coupon_type || raw.type)
  return {
    id: raw.id,
    coupon_id: raw.coupon_id,
    coupon_name: raw.coupon_name || raw.name || '',
    coupon_type: couponType,
    type_name: getCouponTypeLabel(couponType),
    coupon_value: toNumber(raw.coupon_value ?? raw.value ?? raw.amount),
    min_price: toNumber(raw.min_price ?? raw.minAmount ?? raw.min_amount),
    use_start_time: normalizeTime(raw.use_start_time, raw.startTime, raw.start_time),
    use_end_time: normalizeTime(raw.use_end_time, raw.endTime, raw.end_time),
    status: raw.status,
    status_name: getUserCouponStatusLabel(raw.status),
    order_id: raw.used_order_id,
    used_at: raw.used_at,
    received_at: raw.created_at || ''
  }
}

function normalizeCenterCoupon(raw: BackendCenterCoupon): AvailableCoupon {
  const couponType = normalizeCouponType(raw.type)
  const total = raw.total ?? raw.totalCount ?? raw.total_count ?? 0
  const used = raw.receive_count ?? raw.usedCount ?? raw.used_count ?? 0
  return {
    id: raw.id,
    name: raw.name,
    type: couponType,
    type_name: getCouponTypeLabel(couponType),
    value: toNumber(raw.value ?? raw.amount),
    min_price: toNumber(raw.min_price ?? raw.minAmount ?? raw.min_amount),
    use_start_time: normalizeTime(raw.use_start_time, raw.startTime, raw.start_time),
    use_end_time: normalizeTime(raw.use_end_time, raw.endTime, raw.end_time),
    total,
    remain: raw.remain ?? (total > 0 ? Math.max(total - used, 0) : 0),
    per_limit: raw.perLimit ?? raw.per_limit ?? 1,
    scope: raw.scope || 'all',
    scope_name: '全场通用',
    description: raw.description || '',
    received: !!raw.received
  }
}

function normalizeOrderCoupon(raw: BackendUserCoupon): OrderCoupon {
  const couponType = normalizeCouponType(raw.coupon_type || raw.type)
  const value = toNumber(raw.coupon_value ?? raw.value ?? raw.amount)
  return {
    id: raw.id,
    coupon_id: raw.coupon_id,
    name: raw.coupon_name || raw.name || '',
    type: couponType,
    value,
    min_price: toNumber(raw.min_price ?? raw.minAmount ?? raw.min_amount),
    use_start_time: normalizeTime(raw.use_start_time, raw.startTime, raw.start_time),
    use_end_time: normalizeTime(raw.use_end_time, raw.endTime, raw.end_time),
    available: true,
    discount_amount: value
  }
}

function normalizeListResponse<TInput, TOutput>(
  response: BackendListResponse<TInput> | TInput[],
  mapper: (item: TInput) => TOutput
): { list: TOutput[]; total: number } {
  const list = Array.isArray(response) ? response : response?.list || []
  return {
    list: list.map(mapper),
    total: Array.isArray(response) ? list.length : response?.total || list.length
  }
}

// Format coupon value display
export function formatCouponValue(type: CouponType, value: number): string {
  if (type === 'discount') {
    return `${(value * 10).toFixed(1)}折`
  }
  return `¥${value}`
}

// Format coupon condition
export function formatCouponCondition(minPrice: number): string {
  if (minPrice <= 0) {
    return '无门槛'
  }
  return `满${minPrice}可用`
}

// Format coupon time range
export function formatCouponTime(startTime: string, endTime: string): string {
  const formatDate = (dateStr: string) => {
    if (!dateStr) return ''
    const date = new Date(dateStr)
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    return `${month}.${day}`
  }
  return `${formatDate(startTime)} - ${formatDate(endTime)}`
}

// Check if coupon is expiring soon (within 3 days)
export function isExpiringSoon(endTime: string): boolean {
  const end = new Date(endTime).getTime()
  const now = Date.now()
  const threeDays = 3 * 24 * 60 * 60 * 1000
  return end - now > 0 && end - now < threeDays
}

// ========== API Functions ==========

/**
 * Get available coupons for claiming (领券中心)
 * GET /api/v1/user/coupons/center
 */
export async function getAvailableCoupons(params?: PageParams): Promise<CouponListResponse> {
  const res = await get<BackendListResponse<BackendCenterCoupon>>('/coupons/center', normalizePageParams(params))
  return normalizeListResponse(res, normalizeCenterCoupon)
}

/**
 * Claim a coupon
 * POST /api/v1/user/coupons/{id}/receive
 */
export async function claimCoupon(couponId: string): Promise<UserCoupon> {
  const res = await post<BackendUserCoupon>(`/coupons/${couponId}/receive`)
  return normalizeUserCoupon(res)
}

/**
 * Get user's coupons (我的优惠券)
 * GET /api/v1/user/coupons
 */
export async function getMyCoupons(params?: { status?: UserCouponStatus } & PageParams): Promise<UserCouponListResponse> {
  const res = await get<BackendListResponse<BackendUserCoupon>>('/coupons', {
    ...(params?.status ? { status: params.status } : {}),
    ...normalizePageParams(params)
  })
  return normalizeListResponse(res, normalizeUserCoupon)
}

/**
 * Alias for getMyCoupons - for backward compatibility
 */
export const getCouponList = getMyCoupons

/**
 * Get available coupons for order
 * GET /api/v1/user/coupons/available
 */
export async function getCouponsForOrder(orderAmount: number): Promise<OrderCoupon[]> {
  const res = await get<BackendUserCoupon[]>('/coupons/available', { amount: orderAmount })
  return (res || []).map(normalizeOrderCoupon)
}

/**
 * Get user coupon by ID
 * GET /api/v1/user/coupons/{id}
 */
export async function getUserCouponById(id: string): Promise<UserCoupon> {
  const res = await get<BackendUserCoupon>(`/coupons/${id}`)
  return normalizeUserCoupon(res)
}
