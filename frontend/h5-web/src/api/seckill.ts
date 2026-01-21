/**
 * Seckill API for H5/Mini Program
 * Requirements: Task 8.3.3 - H5秒杀功能
 */
import { get, post } from '../utils/request'

// Types
export type SeckillStatus = 'draft' | 'pending' | 'active' | 'paused' | 'ended' | 'sold_out'

export interface Seckill {
  id: string
  tenant_id: string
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
  limit_per_user: number
  start_time: string
  end_time: string
  status: SeckillStatus
  view_count: number
  order_count: number
  sort_order: number
  created_at: string
  updated_at: string
}

export interface PurchaseResult {
  success: boolean
  message: string
  order_id?: string
  seckill_order_id?: string
}

// Helper functions

/**
 * Get seckill status label
 */
export function getSeckillStatusLabel(status: SeckillStatus): string {
  const labels: Record<SeckillStatus, string> = {
    draft: '草稿',
    pending: '即将开始',
    active: '抢购中',
    paused: '已暂停',
    ended: '已结束',
    sold_out: '已售罄'
  }
  return labels[status] || status
}

/**
 * Get seckill status color
 */
export function getSeckillStatusColor(status: SeckillStatus): string {
  const colors: Record<SeckillStatus, string> = {
    draft: '#999',
    pending: '#ff7a45',
    active: '#ff4d4f',
    paused: '#faad14',
    ended: '#999',
    sold_out: '#999'
  }
  return colors[status] || '#999'
}

/**
 * Calculate remaining stock
 */
export function getRemainingStock(seckill: Seckill): number {
  return Math.max(0, seckill.total_stock - seckill.sold_count)
}

/**
 * Check if seckill is purchasable
 */
export function isSeckillPurchasable(seckill: Seckill): boolean {
  const now = new Date()
  const startTime = new Date(seckill.start_time)
  const endTime = new Date(seckill.end_time)
  
  return seckill.status === 'active' &&
    now >= startTime &&
    now <= endTime &&
    getRemainingStock(seckill) > 0
}

/**
 * Get seckill time status
 */
export function getSeckillTimeStatus(seckill: Seckill): 'not_started' | 'ongoing' | 'ended' {
  const now = new Date()
  const startTime = new Date(seckill.start_time)
  const endTime = new Date(seckill.end_time)
  
  if (now < startTime) return 'not_started'
  if (now > endTime) return 'ended'
  return 'ongoing'
}

/**
 * Calculate discount percentage
 */
export function getDiscountPercent(seckill: Seckill): number {
  if (!seckill.original_price || seckill.original_price <= 0) return 0
  const discount = ((seckill.original_price - seckill.seckill_price) / seckill.original_price) * 100
  return Math.round(discount)
}

/**
 * Format countdown time
 */
export function formatCountdown(seconds: number): { hours: string; minutes: string; seconds: string } {
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  
  return {
    hours: h.toString().padStart(2, '0'),
    minutes: m.toString().padStart(2, '0'),
    seconds: s.toString().padStart(2, '0')
  }
}

/**
 * Calculate seconds until target time
 */
export function getSecondsUntil(targetTime: string): number {
  const target = new Date(targetTime).getTime()
  const now = Date.now()
  return Math.max(0, Math.floor((target - now) / 1000))
}

// API functions

/**
 * Get active seckills
 * GET /api/v1/user/seckills/active
 */
export function getActiveSeckills(): Promise<Seckill[]> {
  return get('/seckills/active')
}

/**
 * Get seckill detail
 * GET /api/v1/user/seckills/:id
 */
export function getSeckillDetail(id: string): Promise<Seckill> {
  return get(`/seckills/${id}`)
}

/**
 * Purchase seckill item
 * POST /api/v1/user/seckills/:id/purchase
 */
export function purchaseSeckill(id: string, quantity: number = 1): Promise<PurchaseResult> {
  return post(`/seckills/${id}/purchase`, { quantity })
}
