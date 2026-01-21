/**
 * Combination (Group Buy) API for H5/Mini Program
 * Requirements: Task 8.4.3 - H5拼团功能
 */
import { get, post } from '../utils/request'

// Types
export type CombinationStatus = 'draft' | 'pending' | 'active' | 'paused' | 'ended'
export type CombinationGroupStatus = 'pending' | 'success' | 'failed' | 'cancelled'

export interface Combination {
  id: string
  tenant_id: string
  title: string
  description: string
  cover_image: string
  product_id: string
  product_name: string
  product_image: string
  original_price: number
  combination_price: number
  people_count: number
  effective_hours: number
  total_stock: number
  sold_count: number
  remaining_stock: number
  limit_per_user: number
  virtual_count: number
  start_time: string
  end_time: string
  status: CombinationStatus
  view_count: number
  group_count: number
  success_group_count: number
  sort_order: number
  created_at: string
  updated_at: string
}

export interface CombinationGroup {
  id: string
  combination_id: string
  leader_id: string
  leader_name: string
  leader_avatar: string
  people_count: number
  current_count: number
  remaining_count: number
  combination_price: number
  expire_time: string
  time_remaining: number
  status: CombinationGroupStatus
  created_at: string
  success_at: string | null
  members?: CombinationGroupMember[]
}

export interface CombinationGroupMember {
  id: string
  member_id: string
  member_name: string
  member_avatar: string
  quantity: number
  price: number
  status: string
  is_leader: boolean
  created_at: string
  paid_at: string | null
}

export interface JoinGroupResult {
  success: boolean
  message: string
  order_id?: string
  group_id?: string
}

export interface CreateGroupResult {
  success: boolean
  message: string
  order_id?: string
  group_id?: string
}

// Helper functions

/**
 * Get combination status label
 */
export function getCombinationStatusLabel(status: CombinationStatus): string {
  const labels: Record<CombinationStatus, string> = {
    draft: '草稿',
    pending: '即将开始',
    active: '拼团中',
    paused: '已暂停',
    ended: '已结束'
  }
  return labels[status] || status
}

/**
 * Get combination status color
 */
export function getCombinationStatusColor(status: CombinationStatus): string {
  const colors: Record<CombinationStatus, string> = {
    draft: '#999',
    pending: '#ff7a45',
    active: '#52c41a',
    paused: '#faad14',
    ended: '#999'
  }
  return colors[status] || '#999'
}

/**
 * Get group status label
 */
export function getGroupStatusLabel(status: CombinationGroupStatus): string {
  const labels: Record<CombinationGroupStatus, string> = {
    pending: '拼团中',
    success: '拼团成功',
    failed: '拼团失败',
    cancelled: '已取消'
  }
  return labels[status] || status
}

/**
 * Get group status color
 */
export function getGroupStatusColor(status: CombinationGroupStatus): string {
  const colors: Record<CombinationGroupStatus, string> = {
    pending: '#ff7a45',
    success: '#52c41a',
    failed: '#ff4d4f',
    cancelled: '#999'
  }
  return colors[status] || '#999'
}

/**
 * Calculate remaining stock
 */
export function getRemainingStock(combination: Combination): number {
  return Math.max(0, combination.total_stock - combination.sold_count)
}

/**
 * Check if combination is joinable
 */
export function isCombinationJoinable(combination: Combination): boolean {
  const now = new Date()
  const startTime = new Date(combination.start_time)
  const endTime = new Date(combination.end_time)
  
  return combination.status === 'active' &&
    now >= startTime &&
    now <= endTime &&
    getRemainingStock(combination) > 0
}

/**
 * Get combination time status
 */
export function getCombinationTimeStatus(combination: Combination): 'not_started' | 'ongoing' | 'ended' {
  const now = new Date()
  const startTime = new Date(combination.start_time)
  const endTime = new Date(combination.end_time)
  
  if (now < startTime) return 'not_started'
  if (now > endTime) return 'ended'
  return 'ongoing'
}

/**
 * Calculate discount percentage
 */
export function getDiscountPercent(combination: Combination): number {
  if (!combination.original_price || combination.original_price <= 0) return 0
  const discount = ((combination.original_price - combination.combination_price) / combination.original_price) * 100
  return Math.round(discount)
}

/**
 * Calculate savings amount
 */
export function getSavingsAmount(combination: Combination): number {
  return Math.max(0, combination.original_price - combination.combination_price)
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

/**
 * Check if group is joinable
 */
export function isGroupJoinable(group: CombinationGroup): boolean {
  const now = new Date()
  const expireTime = new Date(group.expire_time)
  
  return group.status === 'pending' &&
    now < expireTime &&
    group.current_count < group.people_count
}

// API functions

/**
 * Get active combinations
 * GET /api/v1/user/combinations/active
 */
export function getActiveCombinations(): Promise<Combination[]> {
  return get('/combinations/active')
}

/**
 * Get combination detail
 * GET /api/v1/user/combinations/:id
 */
export function getCombinationDetail(id: string): Promise<Combination> {
  return get(`/combinations/${id}`)
}

/**
 * Get combination groups (ongoing groups that can be joined)
 * GET /api/v1/user/combinations/:id/groups
 */
export function getCombinationGroups(id: string): Promise<CombinationGroup[]> {
  return get(`/combinations/${id}/groups`)
}

/**
 * Get group detail
 * GET /api/v1/user/combinations/:combinationId/groups/:groupId
 */
export function getGroupDetail(combinationId: string, groupId: string): Promise<CombinationGroup> {
  return get(`/combinations/${combinationId}/groups/${groupId}`)
}

/**
 * Create a new group (开团)
 * POST /api/v1/user/combinations/:id/create-group
 */
export function createGroup(id: string, quantity: number = 1): Promise<CreateGroupResult> {
  return post(`/combinations/${id}/create-group`, { quantity })
}

/**
 * Join an existing group (参团)
 * POST /api/v1/user/combinations/:combinationId/groups/:groupId/join
 */
export function joinGroup(combinationId: string, groupId: string, quantity: number = 1): Promise<JoinGroupResult> {
  return post(`/combinations/${combinationId}/groups/${groupId}/join`, { quantity })
}

/**
 * Get my combination orders
 * GET /api/v1/user/combinations/my-orders
 */
export function getMyCombinationOrders(): Promise<CombinationGroup[]> {
  return get('/combinations/my-orders')
}
