import request from './request'

// Types
export type CombinationStatus = 'draft' | 'pending' | 'active' | 'paused' | 'ended'
export type CombinationGroupStatus = 'pending' | 'success' | 'failed' | 'cancelled'

export interface Combination {
  id: string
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
  status_name: string
  view_count: number
  group_count: number
  success_group_count: number
  sort_order: number
  is_active: boolean
  time_remaining: number
  created_at: string
  updated_at: string
}

export interface CombinationFilter {
  title?: string
  product_id?: string
  status?: CombinationStatus
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface CombinationStatistics {
  total_combinations: number
  active_combinations: number
  pending_combinations: number
  total_groups: number
  success_groups: number
  total_sold: number
  total_sales: number
}

export interface CombinationListResponse {
  list: Combination[]
  total: number
  stats: CombinationStatistics
}

export interface CreateCombinationRequest {
  title: string
  description?: string
  cover_image?: string
  product_id: string
  product_name: string
  product_image?: string
  original_price: number
  combination_price: number
  people_count: number
  effective_hours: number
  total_stock: number
  limit_per_user: number
  virtual_count?: number
  start_time: string
  end_time: string
  sort_order?: number
}

export interface UpdateCombinationRequest {
  title?: string
  description?: string
  cover_image?: string
  product_id?: string
  product_name?: string
  product_image?: string
  original_price?: number
  combination_price?: number
  people_count?: number
  effective_hours?: number
  total_stock?: number
  limit_per_user?: number
  virtual_count?: number
  start_time?: string
  end_time?: string
  sort_order?: number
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
  status_name: string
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
  status_name: string
  is_leader: boolean
  created_at: string
  paid_at: string | null
}

// Helper functions
export function getCombinationStatusLabel(status: CombinationStatus): string {
  const labels: Record<CombinationStatus, string> = {
    draft: '草稿',
    pending: '待开始',
    active: '进行中',
    paused: '已暂停',
    ended: '已结束'
  }
  return labels[status] || status
}

export function getCombinationStatusType(status: CombinationStatus): 'info' | 'success' | 'warning' | 'danger' {
  const types: Record<CombinationStatus, 'info' | 'success' | 'warning' | 'danger'> = {
    draft: 'info',
    pending: 'warning',
    active: 'success',
    paused: 'warning',
    ended: 'info'
  }
  return types[status] || 'info'
}

export function getGroupStatusLabel(status: CombinationGroupStatus): string {
  const labels: Record<CombinationGroupStatus, string> = {
    pending: '拼团中',
    success: '拼团成功',
    failed: '拼团失败',
    cancelled: '已取消'
  }
  return labels[status] || status
}

export function getGroupStatusType(status: CombinationGroupStatus): 'info' | 'success' | 'warning' | 'danger' {
  const types: Record<CombinationGroupStatus, 'info' | 'success' | 'warning' | 'danger'> = {
    pending: 'warning',
    success: 'success',
    failed: 'danger',
    cancelled: 'info'
  }
  return types[status] || 'info'
}

export function formatDiscount(originalPrice: number, combinationPrice: number): string {
  if (originalPrice <= 0) return '0%'
  const discount = ((originalPrice - combinationPrice) / originalPrice * 100).toFixed(0)
  return `${discount}%`
}

// API functions

/**
 * Get combination list
 * GET /api/v1/operator/combinations
 */
export function getCombinationList(params: CombinationFilter): Promise<CombinationListResponse> {
  return request.get('/operator/combinations', { params })
}

/**
 * Get combination by ID
 * GET /api/v1/operator/combinations/:id
 */
export function getCombinationById(id: string): Promise<Combination> {
  return request.get(`/operator/combinations/${id}`)
}

/**
 * Create combination
 * POST /api/v1/operator/combinations
 */
export function createCombination(data: CreateCombinationRequest): Promise<Combination> {
  return request.post('/operator/combinations', data)
}

/**
 * Update combination
 * PUT /api/v1/operator/combinations/:id
 */
export function updateCombination(id: string, data: UpdateCombinationRequest): Promise<Combination> {
  return request.put(`/operator/combinations/${id}`, data)
}

/**
 * Delete combination
 * DELETE /api/v1/operator/combinations/:id
 */
export function deleteCombination(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/combinations/${id}`)
}

/**
 * Update combination status
 * PUT /api/v1/operator/combinations/:id/status
 */
export function updateCombinationStatus(id: string, status: CombinationStatus): Promise<{ message: string }> {
  return request.put(`/operator/combinations/${id}/status`, { status })
}

/**
 * Get combination statistics
 * GET /api/v1/operator/combinations/statistics
 */
export function getCombinationStatistics(): Promise<CombinationStatistics> {
  return request.get('/operator/combinations/statistics')
}

/**
 * Get combination groups
 * GET /api/v1/operator/combinations/:id/groups
 */
export function getCombinationGroups(
  id: string,
  status?: string,
  page: number = 1,
  pageSize: number = 20
): Promise<{ list: CombinationGroup[], total: number }> {
  return request.get(`/operator/combinations/${id}/groups`, {
    params: { status, page, page_size: pageSize }
  })
}

/**
 * Get group detail
 * GET /api/v1/operator/combinations/:id/groups/:groupId
 */
export function getGroupDetail(combinationId: string, groupId: string): Promise<CombinationGroup> {
  return request.get(`/operator/combinations/${combinationId}/groups/${groupId}`)
}
