import request from './request'

// API base path for freight template endpoints
const FREIGHT_BASE = '/operator/freight/templates'

// Types
export type ChargeType = 'piece' | 'weight'
export type FreeConditionType = 'none' | 'amount' | 'quantity'

export interface FreightRegion {
  id: string
  template_id: string
  regions: string[]
  first_unit: number
  first_price: number
  continue_unit: number
  continue_price: number
  created_at: string
}

export interface FreightFreeRule {
  id: string
  template_id: string
  regions: string[]
  free_type: 'amount' | 'quantity'
  free_value: number
  created_at: string
}

export interface FreightTemplate {
  id: string
  name: string
  charge_type: ChargeType
  is_default: boolean
  sort: number
  regions: FreightRegion[]
  free_rules: FreightFreeRule[]
  no_delivery: string[]
  created_at: string
  updated_at: string
}

export interface CreateFreightRegionItem {
  regions: string[]
  first_unit: number
  first_price: number
  continue_unit: number
  continue_price: number
}

export interface CreateFreightFreeRuleItem {
  regions: string[]
  free_type: 'amount' | 'quantity'
  free_value: number
}

export interface CreateFreightTemplateRequest {
  name: string
  charge_type: ChargeType
  is_default?: boolean
  sort?: number
  regions?: CreateFreightRegionItem[]
  free_rules?: CreateFreightFreeRuleItem[]
  no_delivery?: string[]
}

export interface UpdateFreightTemplateRequest {
  name?: string
  charge_type?: ChargeType
  is_default?: boolean
  sort?: number
  regions?: CreateFreightRegionItem[]
  free_rules?: CreateFreightFreeRuleItem[]
  no_delivery?: string[]
}

export interface FreightTemplateFilter {
  name?: string
  page?: number
  per_page?: number
}

export interface FreightTemplateListResponse {
  total: number
  page: number
  per_page: number
  data: FreightTemplate[]
}

// API functions

/**
 * Get freight template list with pagination and filters
 * GET /api/v1/operator/freight/templates
 */
export function getFreightTemplateList(params: FreightTemplateFilter): Promise<FreightTemplateListResponse> {
  return request.get(FREIGHT_BASE, { params })
}

/**
 * Get freight template by ID
 * GET /api/v1/operator/freight/templates/:id
 */
export function getFreightTemplate(id: string): Promise<FreightTemplate> {
  return request.get(`${FREIGHT_BASE}/${id}`)
}

/**
 * Get all freight templates (for dropdowns)
 * GET /api/v1/operator/freight/templates/all
 */
export function getAllFreightTemplates(): Promise<FreightTemplate[]> {
  return request.get(`${FREIGHT_BASE}/all`)
}

/**
 * Create a new freight template
 * POST /api/v1/operator/freight/templates
 */
export function createFreightTemplate(data: CreateFreightTemplateRequest): Promise<FreightTemplate> {
  return request.post(FREIGHT_BASE, data)
}

/**
 * Update a freight template
 * PUT /api/v1/operator/freight/templates/:id
 */
export function updateFreightTemplate(id: string, data: UpdateFreightTemplateRequest): Promise<FreightTemplate> {
  return request.put(`${FREIGHT_BASE}/${id}`, data)
}

/**
 * Delete a freight template
 * DELETE /api/v1/operator/freight/templates/:id
 */
export function deleteFreightTemplate(id: string): Promise<void> {
  return request.delete(`${FREIGHT_BASE}/${id}`)
}
