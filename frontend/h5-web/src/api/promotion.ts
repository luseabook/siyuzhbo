/**
 * Promotion API for H5/Mini Program
 * Requirements: Task 8.2.3 - H5促销展示
 */
import { get, post } from '../utils/request'

// Types
export type PromotionType = 'full_reduce' | 'full_discount' | 'full_gift'
export type ConditionType = 'amount' | 'quantity'
export type DiscountType = 'fixed' | 'percent' | 'gift'

export interface PromotionRule {
  id: string
  condition_type: ConditionType
  condition_name: string
  condition_value: number
  discount_type: DiscountType
  discount_name: string
  discount_value: number
  gift_product_id?: string
  gift_product_name?: string
  gift_quantity?: number
  max_discount?: number
  sort_order: number
  rule_description: string
}

export interface Promotion {
  id: string
  name: string
  type: PromotionType
  type_name: string
  start_time: string
  end_time: string
  scope: 'all' | 'category' | 'product'
  scope_name: string
  scope_ids: string[]
  stackable: boolean
  priority: number
  status: string
  status_name: string
  description: string
  rules: PromotionRule[]
}

export interface CalculateDiscountRequest {
  order_amount: number
  item_count: number
  product_ids: string[]
  category_ids: string[]
}

export interface CalculateDiscountResult {
  promotion_id: string
  promotion_name: string
  promotion_type: PromotionType
  rule_id: string
  discount_amount: number
  gift_product_id?: string
  gift_product_name?: string
  gift_quantity?: number
  description: string
}

export interface CalculateDiscountResponse {
  promotions: CalculateDiscountResult[]
  total_discount: number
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
    full_reduce: '#ff4d4f',
    full_discount: '#ff7a45',
    full_gift: '#52c41a'
  }
  return colors[type] || '#999'
}

/**
 * Format promotion rule to display text
 */
export function formatPromotionRule(rule: PromotionRule): string {
  return rule.rule_description || ''
}

/**
 * Format promotion to short tag text
 */
export function formatPromotionTag(promotion: Promotion): string {
  if (!promotion.rules || promotion.rules.length === 0) return ''
  
  const rule = promotion.rules[0]
  switch (promotion.type) {
    case 'full_reduce':
      return `满${rule.condition_value}减${rule.discount_value}`
    case 'full_discount':
      return `满${rule.condition_value}打${(rule.discount_value * 10).toFixed(1)}折`
    case 'full_gift':
      return `满${rule.condition_value}赠`
    default:
      return promotion.name
  }
}

/**
 * Get promotion tip text for cart
 */
export function getPromotionTip(promotion: Promotion, currentAmount: number): string {
  if (!promotion.rules || promotion.rules.length === 0) return ''
  
  // Find the next tier that user hasn't reached
  const sortedRules = [...promotion.rules].sort((a, b) => a.condition_value - b.condition_value)
  
  for (const rule of sortedRules) {
    if (currentAmount < rule.condition_value) {
      const diff = rule.condition_value - currentAmount
      switch (promotion.type) {
        case 'full_reduce':
          return `再买${diff.toFixed(2)}元可减${rule.discount_value}元`
        case 'full_discount':
          return `再买${diff.toFixed(2)}元可享${(rule.discount_value * 10).toFixed(1)}折`
        case 'full_gift':
          return `再买${diff.toFixed(2)}元可获赠品`
        default:
          return `再买${diff.toFixed(2)}元可享优惠`
      }
    }
  }
  
  // User has reached the highest tier
  const highestRule = sortedRules[sortedRules.length - 1]
  switch (promotion.type) {
    case 'full_reduce':
      return `已满${highestRule.condition_value}元，可减${highestRule.discount_value}元`
    case 'full_discount':
      return `已满${highestRule.condition_value}元，享${(highestRule.discount_value * 10).toFixed(1)}折`
    case 'full_gift':
      return `已满${highestRule.condition_value}元，可获赠品`
    default:
      return `已享受优惠`
  }
}

// API functions

/**
 * Get active promotions
 * GET /api/v1/user/promotions/active
 */
export function getActivePromotions(): Promise<Promotion[]> {
  return get('/user/promotions/active')
}

/**
 * Calculate discount for order
 * POST /api/v1/user/promotions/calculate
 */
export function calculateDiscount(data: CalculateDiscountRequest): Promise<CalculateDiscountResponse> {
  return post('/user/promotions/calculate', data)
}

/**
 * Get promotions applicable to specific products
 */
export async function getPromotionsForProducts(productIds: string[], categoryIds: string[]): Promise<Promotion[]> {
  try {
    const promotions = await getActivePromotions()
    if (!Array.isArray(promotions)) return []
    
    return promotions.filter(p => {
      if (p.scope === 'all') return true
      if (p.scope === 'product' && p.scope_ids?.some(id => productIds.includes(id))) return true
      if (p.scope === 'category' && p.scope_ids?.some(id => categoryIds.includes(id))) return true
      return false
    })
  } catch (e) {
    console.error('Failed to get promotions for products:', e)
    return []
  }
}
