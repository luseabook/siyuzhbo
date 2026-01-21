import request from './request'

// Types
export type PromotionType = 'full_reduce' | 'full_discount' | 'full_gift'
export type PromotionStatus = 'draft' | 'active' | 'paused' | 'expired' | 'finished'
export type PromotionScope = 'all' | 'category' | 'product'
export type ConditionType = 'amount' | 'quantity'
export type DiscountType = 'fixed' | 'percent' | 'gift'

export interface PromotionRule {
  id?: string
  condition_type: ConditionType
  condition_name?: string
  condition_value: number
  discount_type: DiscountType
  discount_name?: string
  discount_value: number
  gift_product_id?: string
  gift_product_name?: string
  gift_quantity?: number
  max_discount?: number
  sort_order: number
  rule_description?: string
}

export interface Promotion {
  id: string
  name: string
  type: PromotionType
  type_name: string
  start_time: string
  end_time: string
  scope: PromotionScope
  scope_name: string
  scope_ids: string[]
  stackable: boolean
  priority: number
  status: PromotionStatus
  status_name: string
  use_count: number
  total_discount: number
  description: string
  rules: PromotionRule[]
  created_at: string
  updated_at: string
}

export interface PromotionFilter {
  name?: string
  type?: PromotionType
  status?: PromotionStatus
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

export interface PromotionStatistics {
  total_promotions: number
  active_promotions: number
  total_use_count: number
  total_discount: number
}

export interface PromotionListResponse {
  list: Promotion[]
  total: number
  stats: PromotionStatistics
}

export interface CreatePromotionRuleRequest {
  condition_type: ConditionType
  condition_value: number
  discount_type: DiscountType
  discount_value: number
  gift_product_id?: string
  gift_product_name?: string
  gift_quantity?: number
  max_discount?: number
  sort_order: number
}

export interface CreatePromotionRequest {
  name: string
  type: PromotionType
  start_time: string
  end_time: string
  scope: PromotionScope
  scope_ids?: string[]
  stackable: boolean
  priority: number
  description?: string
  rules: CreatePromotionRuleRequest[]
}

export interface UpdatePromotionRequest {
  name?: string
  type?: PromotionType
  start_time?: string
  end_time?: string
  scope?: PromotionScope
  scope_ids?: string[]
  stackable?: boolean
  priority?: number
  description?: string
  rules?: CreatePromotionRuleRequest[]
}

// Helper functions
export function getPromotionTypeLabel(type: PromotionType): string {
  const labels: Record<PromotionType, string> = {
    full_reduce: '满减',
    full_discount: '满折',
    full_gift: '满赠'
  }
  return labels[type] || type
}

export function getPromotionTypeColor(type: PromotionType): string {
  const colors: Record<PromotionType, string> = {
    full_reduce: '#f56c6c',
    full_discount: '#e6a23c',
    full_gift: '#67c23a'
  }
  return colors[type] || '#909399'
}

export function getPromotionStatusLabel(status: PromotionStatus): string {
  const labels: Record<PromotionStatus, string> = {
    draft: '草稿',
    active: '进行中',
    paused: '已暂停',
    expired: '已过期',
    finished: '已结束'
  }
  return labels[status] || status
}

export function getPromotionStatusType(status: PromotionStatus): 'info' | 'success' | 'warning' | 'danger' {
  const types: Record<PromotionStatus, 'info' | 'success' | 'warning' | 'danger'> = {
    draft: 'info',
    active: 'success',
    paused: 'warning',
    expired: 'danger',
    finished: 'info'
  }
  return types[status] || 'info'
}

export function getPromotionScopeLabel(scope: PromotionScope): string {
  const labels: Record<PromotionScope, string> = {
    all: '全场通用',
    category: '指定分类',
    product: '指定商品'
  }
  return labels[scope] || scope
}

export function getConditionTypeLabel(type: ConditionType): string {
  const labels: Record<ConditionType, string> = {
    amount: '按金额',
    quantity: '按数量'
  }
  return labels[type] || type
}

export function getDiscountTypeLabel(type: DiscountType): string {
  const labels: Record<DiscountType, string> = {
    fixed: '固定金额',
    percent: '折扣比例',
    gift: '赠品'
  }
  return labels[type] || type
}

// Format rule description
export function formatRuleDescription(rule: PromotionRule): string {
  const conditionStr = rule.condition_type === 'amount'
    ? `满${rule.condition_value}元`
    : `满${rule.condition_value}件`

  switch (rule.discount_type) {
    case 'fixed':
      return `${conditionStr}减${rule.discount_value}元`
    case 'percent': {
      const discountPercent = (rule.discount_value * 10).toFixed(1)
      let desc = `${conditionStr}打${discountPercent}折`
      if (rule.max_discount) {
        desc += `（最高减${rule.max_discount}元）`
      }
      return desc
    }
    case 'gift':
      return `${conditionStr}赠${rule.gift_product_name || '赠品'}×${rule.gift_quantity || 1}`
    default:
      return ''
  }
}

// API functions

/**
 * Get promotion list
 * GET /api/v1/operator/promotions
 */
export function getPromotionList(params: PromotionFilter): Promise<PromotionListResponse> {
  return request.get('/operator/promotions', { params })
}

/**
 * Get promotion by ID
 * GET /api/v1/operator/promotions/:id
 */
export function getPromotionById(id: string): Promise<Promotion> {
  return request.get(`/operator/promotions/${id}`)
}

/**
 * Create promotion
 * POST /api/v1/operator/promotions
 */
export function createPromotion(data: CreatePromotionRequest): Promise<Promotion> {
  return request.post('/operator/promotions', data)
}

/**
 * Update promotion
 * PUT /api/v1/operator/promotions/:id
 */
export function updatePromotion(id: string, data: UpdatePromotionRequest): Promise<Promotion> {
  return request.put(`/operator/promotions/${id}`, data)
}

/**
 * Delete promotion
 * DELETE /api/v1/operator/promotions/:id
 */
export function deletePromotion(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/promotions/${id}`)
}

/**
 * Update promotion status
 * PUT /api/v1/operator/promotions/:id/status
 */
export function updatePromotionStatus(id: string, status: PromotionStatus): Promise<{ message: string }> {
  return request.put(`/operator/promotions/${id}/status`, { status })
}

/**
 * Get promotion statistics
 * GET /api/v1/operator/promotions/statistics
 */
export function getPromotionStatistics(): Promise<PromotionStatistics> {
  return request.get('/operator/promotions/statistics')
}
