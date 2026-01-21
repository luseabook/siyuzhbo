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
 * GET /api/v1/user/coupons/available
 */
export function getAvailableCoupons(params?: { page?: number; page_size?: number }): Promise<CouponListResponse> {
  return get('/coupons/available', params)
}

/**
 * Claim a coupon
 * POST /api/v1/user/coupons/{id}/claim
 */
export function claimCoupon(couponId: string): Promise<UserCoupon> {
  return post(`/coupons/${couponId}/claim`)
}

/**
 * Get user's coupons (我的优惠券)
 * GET /api/v1/user/coupons
 */
export function getMyCoupons(params?: { status?: UserCouponStatus; page?: number; page_size?: number }): Promise<UserCouponListResponse> {
  return get('/coupons', params)
}

/**
 * Alias for getMyCoupons - for backward compatibility
 */
export const getCouponList = getMyCoupons

/**
 * Get available coupons for order
 * GET /api/v1/user/coupons/for-order
 */
export function getCouponsForOrder(orderAmount: number): Promise<OrderCoupon[]> {
  return get('/coupons/for-order', { order_amount: orderAmount })
}

/**
 * Get user coupon by ID
 * GET /api/v1/user/coupons/{id}
 */
export function getUserCouponById(id: string): Promise<UserCoupon> {
  return get(`/coupons/${id}`)
}
