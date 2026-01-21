import request from './request'

// API base path for express company endpoints
const EXPRESS_BASE = '/operator/freight/express'

// Types
export interface ExpressCompany {
  id: string
  name: string
  code: string
  logo?: string
  is_enabled: boolean
  is_default: boolean
  sort: number
  created_at: string
  updated_at: string
}

export interface CreateExpressCompanyRequest {
  name: string
  code: string
  logo?: string
  is_enabled?: boolean
  is_default?: boolean
  sort?: number
}

export interface UpdateExpressCompanyRequest {
  name?: string
  code?: string
  logo?: string
  is_enabled?: boolean
  is_default?: boolean
  sort?: number
}

export interface ExpressCompanyFilter {
  name?: string
  is_enabled?: boolean
  page?: number
  per_page?: number
}

export interface ExpressCompanyListResponse {
  total: number
  page: number
  per_page: number
  data: ExpressCompany[]
}

// API functions

/**
 * Get express company list with pagination and filters
 * GET /api/v1/operator/freight/express
 */
export function getExpressCompanyList(params: ExpressCompanyFilter): Promise<ExpressCompanyListResponse> {
  return request.get(EXPRESS_BASE, { params })
}

/**
 * Get express company by ID
 * GET /api/v1/operator/freight/express/:id
 */
export function getExpressCompany(id: string): Promise<ExpressCompany> {
  return request.get(`${EXPRESS_BASE}/${id}`)
}

/**
 * Get all enabled express companies (for dropdowns)
 * GET /api/v1/operator/freight/express/enabled
 */
export function getEnabledExpressCompanies(): Promise<ExpressCompany[]> {
  return request.get(`${EXPRESS_BASE}/enabled`)
}

/**
 * Create a new express company
 * POST /api/v1/operator/freight/express
 */
export function createExpressCompany(data: CreateExpressCompanyRequest): Promise<ExpressCompany> {
  return request.post(EXPRESS_BASE, data)
}

/**
 * Update an express company
 * PUT /api/v1/operator/freight/express/:id
 */
export function updateExpressCompany(id: string, data: UpdateExpressCompanyRequest): Promise<ExpressCompany> {
  return request.put(`${EXPRESS_BASE}/${id}`, data)
}

/**
 * Delete an express company
 * DELETE /api/v1/operator/freight/express/:id
 */
export function deleteExpressCompany(id: string): Promise<void> {
  return request.delete(`${EXPRESS_BASE}/${id}`)
}

/**
 * Enable an express company
 * POST /api/v1/operator/freight/express/:id/enable
 */
export function enableExpressCompany(id: string): Promise<void> {
  return request.post(`${EXPRESS_BASE}/${id}/enable`)
}

/**
 * Disable an express company
 * POST /api/v1/operator/freight/express/:id/disable
 */
export function disableExpressCompany(id: string): Promise<void> {
  return request.post(`${EXPRESS_BASE}/${id}/disable`)
}

/**
 * Set an express company as default
 * POST /api/v1/operator/freight/express/:id/default
 */
export function setExpressCompanyDefault(id: string): Promise<void> {
  return request.post(`${EXPRESS_BASE}/${id}/default`)
}
