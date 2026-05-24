import request from './request'

// Types
export type DistributionMode = 'one_level' | 'two_level'
export type BindingRule = 'first_order' | 'first_click'
export type PromoterStatus = 'pending' | 'active' | 'disabled'

export interface QRCodePosition {
  x: number
  y: number
}

export interface DistributionConfig {
  id: string
  tenant_id: string
  enabled: boolean
  mode: DistributionMode
  self_purchase: boolean
  binding_rule: BindingRule
  need_audit: boolean
  poster_image?: string
  qrcode_position?: QRCodePosition
  personal_commission_rate: number  // 个人销售提成比例(%)
  team_commission_rate: number      // 团队提成比例(%)
  created_at: string
  updated_at: string
}

export interface UpdateDistributionConfigRequest {
  enabled?: boolean
  mode?: DistributionMode
  self_purchase?: boolean
  binding_rule?: BindingRule
  need_audit?: boolean
  poster_image?: string
  qrcode_position?: QRCodePosition
  personal_commission_rate?: number
  team_commission_rate?: number
}

export interface DistributionConfigResponse {
  config: DistributionConfig
}

// Promoter Types
export interface Promoter {
  id: string
  member_id: string
  member_name?: string
  member_phone?: string
  member_avatar?: string
  name: string
  phone: string
  level: string
  level_name?: string
  parent_id?: string
  parent_name?: string
  total_commission: number
  pending_commission: number
  withdrawn_commission: number
  available_commission: number
  customer_count: number
  sub_promoter_count: number
  total_sales: number
  order_count: number
  status: PromoterStatus
  audit_remark?: string
  disable_reason?: string
  created_at: string
  updated_at: string
}

export interface PromoterListRequest {
  page?: number
  page_size?: number
  keyword?: string
  status?: PromoterStatus
  level?: string
  parent_id?: string
  start_date?: string
  end_date?: string
}

export interface PromoterListResponse {
  items: Promoter[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface CommissionStats {
  total_commission: number
  pending_commission: number
  settled_commission: number
  withdrawn_commission: number
  rolled_back_commission: number
}

export interface TeamStats {
  level1_count: number
  level2_count: number
  total_count: number
}

export interface PromotionOrder {
  id: string
  order_no: string
  order_amount: number
  promoter_id: string
  promoter_name: string
  commission_level: number
  commission_amount: number
  commission_status: string
  buyer_name: string
  created_at: string
}

export interface PromoterDetailResponse {
  promoter: Promoter
  commission_stats?: CommissionStats
  team_stats?: TeamStats
  recent_orders?: PromotionOrder[]
}

export interface PromoterAuditRequest {
  approved: boolean
  remark?: string
}

export interface PromoterLevelUpdateRequest {
  level: string
  remark?: string
}

export interface PromoterDisableRequest {
  reason: string
}

export interface PromoterExportRequest {
  keyword?: string
  status?: PromoterStatus
  level?: string
  start_date?: string
  end_date?: string
}

export interface PromoterLevel {
  id: string
  name: string
  icon?: string
  sort_order: number
  commission_rate_1: number
  commission_rate_2: number
  upgrade_type: string
  upgrade_sales: number
  upgrade_orders: number
  upgrade_sub_count: number
  promoter_count: number
  created_at: string
  updated_at: string
}

export interface PromoterLevelListResponse {
  items: PromoterLevel[]
}

// Helper functions
export function getPromoterStatusLabel(status: PromoterStatus): string {
  const labels: Record<PromoterStatus, string> = {
    pending: '待审核',
    active: '已激活',
    disabled: '已清退'
  }
  return labels[status] || status
}

export function getPromoterStatusType(status: PromoterStatus): 'warning' | 'success' | 'danger' | 'info' {
  const types: Record<PromoterStatus, 'warning' | 'success' | 'danger' | 'info'> = {
    pending: 'warning',
    active: 'success',
    disabled: 'danger'
  }
  return types[status] || 'info'
}

// API functions

/**
 * Get distribution config
 * GET /api/v1/operator/distribution/config
 */
export function getDistributionConfig(): Promise<DistributionConfigResponse> {
  return request.get('/operator/distribution/config').then(res => {
    // 兼容新API返回格式
    if (res.settings || res.config) {
      const settings = res.settings || {}
      const config = res.config || {}
      return {
        config: {
          id: '',
          tenant_id: '',
          enabled: config.enabled ?? settings.enabled,
          mode: config.mode ?? (settings.brokerage_level === 2 ? 'two_level' : 'one_level'),
          self_purchase: config.self_purchase ?? settings.self_brokerage,
          binding_rule: config.binding_rule ?? (settings.binding_type === 1 ? 'first_click' : 'first_order'),
          need_audit: config.need_audit ?? settings.need_audit,
          poster_image: config.poster_image ?? settings.poster_image ?? '',
          qrcode_position: config.qrcode_position ?? settings.qrcode_position ?? undefined,
          personal_commission_rate: config.personal_commission_rate ?? settings.one_brokerage_rate,
          team_commission_rate: config.team_commission_rate ?? settings.two_brokerage_rate,
          created_at: '',
          updated_at: ''
        }
      }
    }
    return res
  })
}

/**
 * Update distribution config
 * PUT /api/v1/operator/distribution/config
 */
export function updateDistributionConfig(data: UpdateDistributionConfigRequest): Promise<DistributionConfigResponse> {
  // 转换为新API格式
  const newData: Record<string, any> = {
    enabled: data.enabled,
    brokerage_level: data.mode === 'two_level' ? 2 : 1,
    one_brokerage_rate: data.personal_commission_rate,
    two_brokerage_rate: data.team_commission_rate,
    self_brokerage: data.self_purchase,
    binding_type: data.binding_rule === 'first_click' ? 1 : 3,
    need_audit: data.need_audit,
    poster_image: data.poster_image,
    qrcode_position: data.qrcode_position
  }
  return request.put('/operator/distribution/config', newData)
}

// Promoter API functions

/**
 * Get promoter list
 * GET /api/v1/operator/distribution/promoters
 */
export function getPromoterList(params: PromoterListRequest): Promise<PromoterListResponse> {
  return request.get('/operator/distribution/promoters', { params })
}

/**
 * Get promoter detail
 * GET /api/v1/operator/distribution/promoters/:id
 */
export function getPromoterDetail(id: string): Promise<PromoterDetailResponse> {
  return request.get(`/operator/distribution/promoters/${id}`)
}

/**
 * Audit promoter
 * POST /api/v1/operator/distribution/promoters/:id/audit
 */
export function auditPromoter(id: string, data: PromoterAuditRequest): Promise<{ message: string }> {
  return request.post(`/operator/distribution/promoters/${id}/audit`, data)
}

/**
 * Update promoter level
 * PUT /api/v1/operator/distribution/promoters/:id/level
 */
export function updatePromoterLevel(id: string, data: PromoterLevelUpdateRequest): Promise<{ message: string }> {
  return request.put(`/operator/distribution/promoters/${id}/level`, data)
}

/**
 * Disable promoter
 * POST /api/v1/operator/distribution/promoters/:id/disable
 */
export function disablePromoter(id: string, data: PromoterDisableRequest): Promise<{ message: string }> {
  return request.post(`/operator/distribution/promoters/${id}/disable`, data)
}

/**
 * Export promoters
 * POST /api/v1/operator/distribution/promoters/export
 */
export function exportPromoters(data: PromoterExportRequest): Promise<Blob> {
  return request.post('/operator/distribution/promoters/export', data, {
    responseType: 'blob'
  })
}

/**
 * Get promoter levels
 * GET /api/v1/operator/distribution/promoters/levels
 */
export function getPromoterLevels(): Promise<PromoterLevelListResponse> {
  return request.get('/operator/distribution/promoters/levels').then(res => {
    // 转换新API返回格式
    if (res.list) {
      return {
        items: res.list.map((item: any) => ({
          id: item.id,
          name: item.name,
          icon: item.icon,
          sort_order: item.sort_order ?? item.grade ?? 0,
          commission_rate_1: item.commission_rate_1 ?? (parseFloat(item.one_brokerage) || 0),
          commission_rate_2: item.commission_rate_2 ?? (parseFloat(item.two_brokerage) || 0),
          upgrade_type: item.upgrade_type || 'manual',
          upgrade_sales: item.upgrade_sales || 0,
          upgrade_orders: item.upgrade_orders || 0,
          upgrade_sub_count: item.upgrade_sub_count || 0,
          promoter_count: item.promoter_count || item.task_count || 0,
          created_at: item.created_at,
          updated_at: item.updated_at
        }))
      }
    }
    return res
  })
}

// Promoter Level CRUD API functions

export interface CreatePromoterLevelRequest {
  name: string
  icon?: string
  sort_order: number
  commission_rate_1: number
  commission_rate_2: number
  upgrade_type: string
  upgrade_sales: number
  upgrade_orders: number
  upgrade_sub_count: number
}

export interface UpdatePromoterLevelRequest {
  name?: string
  icon?: string
  sort_order?: number
  commission_rate_1?: number
  commission_rate_2?: number
  upgrade_type?: string
  upgrade_sales?: number
  upgrade_orders?: number
  upgrade_sub_count?: number
}

/**
 * Create promoter level
 * POST /api/v1/operator/distribution/promoters/levels
 */
export function createPromoterLevel(data: CreatePromoterLevelRequest): Promise<{ id: string; message: string }> {
  return request.post('/operator/distribution/promoters/levels', data)
}

/**
 * Get promoter level by ID
 * GET /api/v1/operator/distribution/promoters/levels/:id
 */
export function getPromoterLevelById(id: string): Promise<PromoterLevel> {
  return request.get(`/operator/distribution/promoters/levels/${id}`)
}

/**
 * Update promoter level configuration
 * PUT /api/v1/operator/distribution/promoters/levels/:id
 */
export function updatePromoterLevelConfig(id: string, data: UpdatePromoterLevelRequest): Promise<{ message: string }> {
  return request.put(`/operator/distribution/promoters/levels/${id}`, data)
}

/**
 * Delete promoter level
 * DELETE /api/v1/operator/distribution/promoters/levels/:id
 */
export function deletePromoterLevel(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/distribution/promoters/levels/${id}`)
}

// Helper functions for upgrade type
export function getUpgradeTypeLabel(type: string): string {
  const labels: Record<string, string> = {
    sales: '按销售额',
    orders: '按订单数',
    sub_count: '按下级人数',
    manual: '手动升级'
  }
  return labels[type] || type
}

// Promotion Order Types
export interface PromotionOrderListRequest {
  page?: number
  page_size?: number
  promoter_id?: string
  promoter_keyword?: string
  order_no?: string
  commission_status?: string
  commission_level?: number
  start_date?: string
  end_date?: string
}

export interface PromotionOrderListResponse {
  list?: PromotionOrder[]
  items: PromotionOrder[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface PromotionOrderExportRequest {
  promoter_id?: string
  promoter_keyword?: string
  order_no?: string
  commission_status?: string
  commission_level?: number
  start_date?: string
  end_date?: string
}

// Helper functions for commission status
export function getCommissionStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    pending: '待结算',
    settled: '已结算',
    withdrawn: '已提现',
    rolled_back: '已回滚'
  }
  return labels[status] || status
}

export function getCommissionStatusType(status: string): 'warning' | 'success' | 'info' | 'danger' {
  const types: Record<string, 'warning' | 'success' | 'info' | 'danger'> = {
    pending: 'warning',
    settled: 'success',
    withdrawn: 'info',
    rolled_back: 'danger'
  }
  return types[status] || 'info'
}

export function getCommissionLevelLabel(level: number): string {
  return level === 1 ? '一级佣金' : level === 2 ? '二级佣金' : '-'
}

// Promotion Order API functions

/**
 * Get promotion order list
 * GET /api/v1/operator/distribution/orders
 */
export function getPromotionOrderList(params: PromotionOrderListRequest): Promise<PromotionOrderListResponse> {
  return request.get('/operator/distribution/orders', { params })
}

/**
 * Export promotion orders
 * POST /api/v1/operator/distribution/orders/export
 */
export function exportPromotionOrders(data: PromotionOrderExportRequest): Promise<Blob> {
  return request.post('/operator/distribution/orders/export', data, {
    responseType: 'blob'
  })
}

// Distribution Statistics Types
// Requirements 8.17-8.19: Distribution statistics

export interface DistributionOverview {
  total_promoters: number
  today_new_promoters: number
  active_promoters: number
  pending_promoters: number
  total_commission: number
  pending_commission: number
  settled_commission: number
  withdrawn_commission: number
  total_promotion_orders: number
  today_promotion_orders: number
  total_promotion_amount: number
  today_promotion_amount: number
}

export interface DistributionOverviewResponse {
  overview: DistributionOverview
}

export type DistributionRankType = 'commission' | 'orders' | 'sales' | 'team'

export interface DistributionRankItem {
  rank: number
  promoter_id: string
  promoter_name: string
  promoter_avatar: string
  level_name: string
  value: number
}

export interface DistributionRankRequest {
  type?: DistributionRankType
  limit?: number
  start_date?: string
  end_date?: string
}

export interface DistributionRankResponse {
  type: DistributionRankType
  items: DistributionRankItem[]
}

export type DistributionTrendPeriod = 'day' | 'week' | 'month'

export interface DistributionTrendItem {
  date: string
  new_promoters: number
  new_commission: number
  new_orders: number
  new_order_amount: number
}

export interface DistributionTrendRequest {
  period?: DistributionTrendPeriod
  start_date?: string
  end_date?: string
}

export interface DistributionTrendResponse {
  period: DistributionTrendPeriod
  items: DistributionTrendItem[]
}

// Helper functions for rank type
export function getRankTypeLabel(type: DistributionRankType): string {
  const labels: Record<DistributionRankType, string> = {
    commission: '佣金排行',
    orders: '订单排行',
    sales: '销售额排行',
    team: '团队排行'
  }
  return labels[type] || type
}

// Helper functions for trend period
export function getTrendPeriodLabel(period: DistributionTrendPeriod): string {
  const labels: Record<DistributionTrendPeriod, string> = {
    day: '按天',
    week: '按周',
    month: '按月'
  }
  return labels[period] || period
}

// Distribution Statistics API functions

/**
 * Get distribution overview
 * GET /api/v1/operator/distribution/stats/overview
 * Requirements 8.17: Distribution overview
 */
export function getDistributionOverview(): Promise<DistributionOverviewResponse> {
  return request.get('/operator/distribution/stats/overview')
}

/**
 * Get distribution rank
 * GET /api/v1/operator/distribution/stats/rank
 * Requirements 8.18: Distribution rank
 */
export function getDistributionRank(params: DistributionRankRequest): Promise<DistributionRankResponse> {
  return request.get('/operator/distribution/stats/rank', { params })
}

/**
 * Get distribution trend
 * GET /api/v1/operator/distribution/stats/trend
 * Requirements 8.19: Distribution trend
 */
export function getDistributionTrend(params: DistributionTrendRequest): Promise<DistributionTrendResponse> {
  return request.get('/operator/distribution/stats/trend', { params })
}

// ==================== 推广客户换绑 API (Requirements 1.1-1.4) ====================

// Spread Customer Types
export interface SpreadCustomer {
  id: string
  nickname: string
  avatar: string
  phone: string
  promoter_id: string
  promoter_name: string
  promoter_phone: string
  bind_time: string
  total_consume: number
  order_count: number
}

export interface SpreadCustomerListRequest {
  page?: number
  page_size?: number
  keyword?: string
  promoter_id?: string
  start_time?: string
  end_time?: string
}

export interface SpreadCustomerListResponse {
  list: SpreadCustomer[]
  total: number
}

export interface RebindCustomerRequest {
  new_promoter_id: string
  remark?: string
}

export interface BatchRebindCustomersRequest {
  customer_ids: string[]
  new_promoter_id: string
  remark?: string
}

export interface ClearCustomerBindingRequest {
  remark?: string
}

export interface BatchClearCustomerBindingsRequest {
  customer_ids: string[]
  remark?: string
}

/**
 * Get spread customers list
 * GET /api/v1/operator/distribution/spread-customers
 * Requirements 1.1: List customers with spread relationship
 */
export function getSpreadCustomers(params: SpreadCustomerListRequest): Promise<SpreadCustomerListResponse> {
  return request.get('/operator/distribution/spread-customers', { params }).then(res => {
    return {
      list: res.data?.list || [],
      total: res.data?.total || 0
    }
  })
}

/**
 * Rebind single customer to new promoter
 * POST /api/v1/operator/distribution/customers/:id/rebind
 * Requirements 1.1: Single customer rebind
 */
export function rebindCustomer(customerId: string, data: RebindCustomerRequest): Promise<{ message: string }> {
  return request.post(`/operator/distribution/customers/${customerId}/rebind`, data)
}

/**
 * Batch rebind customers to new promoter
 * POST /api/v1/operator/distribution/customers/batch-rebind
 * Requirements 1.2: Batch customer rebind
 */
export function batchRebindCustomers(data: BatchRebindCustomersRequest): Promise<{ message: string; data: { affected_count: number } }> {
  return request.post('/operator/distribution/customers/batch-rebind', data)
}

/**
 * Clear single customer binding
 * POST /api/v1/operator/distribution/customers/:id/clear
 * Requirements 1.3: Clear single customer binding
 */
export function clearCustomerBinding(customerId: string, data?: ClearCustomerBindingRequest): Promise<{ message: string }> {
  return request.post(`/operator/distribution/customers/${customerId}/clear`, data || {})
}

/**
 * Batch clear customer bindings
 * POST /api/v1/operator/distribution/customers/batch-clear
 * Requirements 1.4: Batch clear customer bindings
 */
export function batchClearCustomerBindings(data: BatchClearCustomerBindingsRequest): Promise<{ message: string; data: { affected_count: number } }> {
  return request.post('/operator/distribution/customers/batch-clear', data)
}

// ==================== 推广员层级管理 API (Requirements 2.1, 2.2, 4.2, 4.3) ====================

// Promoter Hierarchy Types
export interface PromoterHierarchy {
  id: string
  name: string
  phone: string
  avatar: string
  level_name: string
  parent_id?: string
  parent_name?: string
  subordinates?: PromoterHierarchy[]
  team_count: number
  total_commission: number
}

export interface PromoterDetailExtended extends Promoter {
  parent?: {
    id: string
    name: string
    phone: string
    avatar: string
    level_name: string
  }
  subordinates?: PromoterHierarchy[]
  policy?: CommissionPolicy
}

export interface RebindPromoterParentRequest {
  new_parent_id: string
  remark?: string
}

export interface ClearPromoterParentRequest {
  remark?: string
}

export interface AddSubordinateRequest {
  member_id: string
  remark?: string
}

/**
 * Get promoter detail with hierarchy
 * GET /api/v1/operator/distribution/promoters/:id
 * Requirements 4.5: View promoter detail with hierarchy
 */
export function getPromoterDetailExtended(id: string): Promise<{ promoter: PromoterDetailExtended }> {
  return request.get(`/operator/distribution/promoters/${id}`)
}

/**
 * Rebind promoter parent
 * PUT /api/v1/operator/distribution/promoters/:id/parent
 * Requirements 2.1: Rebind promoter to new parent
 */
export function rebindPromoterParent(promoterId: string, data: RebindPromoterParentRequest): Promise<{ message: string }> {
  return request.put(`/operator/distribution/promoters/${promoterId}/parent`, data)
}

/**
 * Clear promoter parent
 * DELETE /api/v1/operator/distribution/promoters/:id/parent
 * Requirements 2.2: Clear promoter parent relationship
 */
export function clearPromoterParent(promoterId: string, data?: ClearPromoterParentRequest): Promise<{ message: string }> {
  return request.delete(`/operator/distribution/promoters/${promoterId}/parent`, { data: data || {} })
}

/**
 * Add subordinate to promoter
 * POST /api/v1/operator/distribution/promoters/:id/subordinate
 * Requirements 4.3: Add subordinate to promoter
 */
export function addSubordinate(promoterId: string, data: AddSubordinateRequest): Promise<{ message: string }> {
  return request.post(`/operator/distribution/promoters/${promoterId}/subordinate`, data)
}

// ==================== 分佣政策 API (Requirements 5.1, 5.2) ====================

// Commission Policy Types
export interface CommissionPolicy {
  id: string
  tenant_id: string
  name: string
  description: string
  level1_rate: number
  level2_rate: number
  team_rate: number
  director_rate: number
  is_default: boolean
  status: number
  created_at: string
  updated_at: string
}

export interface CommissionPolicyListRequest {
  page?: number
  page_size?: number
}

export interface CommissionPolicyListResponse {
  list: CommissionPolicy[]
  total: number
}

export interface CreateCommissionPolicyRequest {
  name: string
  description?: string
  level1_rate: number
  level2_rate: number
  team_rate: number
  director_rate: number
  is_default?: boolean
}

export interface UpdateCommissionPolicyRequest {
  name?: string
  description?: string
  level1_rate?: number
  level2_rate?: number
  team_rate?: number
  director_rate?: number
  is_default?: boolean
  status?: number
}

export interface AssociatePromoterPolicyRequest {
  policy_id: string
}

/**
 * Get commission policies list
 * GET /api/v1/operator/distribution/commission-policies
 * Requirements 5.1: List commission policies
 */
export function getPolicies(params?: CommissionPolicyListRequest): Promise<CommissionPolicyListResponse> {
  return request.get('/operator/distribution/commission-policies', { params }).then(res => {
    return {
      list: res.data?.list || [],
      total: res.data?.total || 0
    }
  })
}

/**
 * Get all commission policies (for dropdown)
 * GET /api/v1/operator/distribution/commission-policies/all
 * Requirements 5.1: Get all policies for selection
 */
export function getAllPolicies(): Promise<CommissionPolicy[]> {
  return request.get('/operator/distribution/commission-policies/all').then(res => {
    return res.data || []
  })
}

/**
 * Get commission policy by ID
 * GET /api/v1/operator/distribution/commission-policies/:id
 * Requirements 5.1: Get policy detail
 */
export function getPolicyById(id: string): Promise<CommissionPolicy> {
  return request.get(`/operator/distribution/commission-policies/${id}`).then(res => {
    return res.data
  })
}

/**
 * Create commission policy
 * POST /api/v1/operator/distribution/commission-policies
 * Requirements 5.1: Create commission policy
 */
export function createPolicy(data: CreateCommissionPolicyRequest): Promise<{ message: string; data: CommissionPolicy }> {
  return request.post('/operator/distribution/commission-policies', data)
}

/**
 * Update commission policy
 * PUT /api/v1/operator/distribution/commission-policies/:id
 * Requirements 5.5: Update commission policy
 */
export function updatePolicy(id: string, data: UpdateCommissionPolicyRequest): Promise<{ message: string }> {
  return request.put(`/operator/distribution/commission-policies/${id}`, data)
}

/**
 * Delete commission policy
 * DELETE /api/v1/operator/distribution/commission-policies/:id
 * Requirements 5.1: Delete commission policy
 */
export function deletePolicy(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/distribution/commission-policies/${id}`)
}

/**
 * Set default commission policy
 * POST /api/v1/operator/distribution/commission-policies/:id/default
 * Requirements 5.3: Set default policy
 */
export function setDefaultPolicy(id: string): Promise<{ message: string }> {
  return request.post(`/operator/distribution/commission-policies/${id}/default`)
}

/**
 * Associate promoter with policy
 * POST /api/v1/operator/distribution/promoters/:id/policy
 * Requirements 5.2: Associate promoter with commission policy
 */
export function associatePromoterPolicy(promoterId: string, data: AssociatePromoterPolicyRequest): Promise<{ message: string }> {
  return request.post(`/operator/distribution/promoters/${promoterId}/policy`, data)
}

/**
 * Get promoter's commission policy
 * GET /api/v1/operator/distribution/promoters/:id/policy
 * Requirements 5.3: Get promoter's current policy
 */
export function getPromoterPolicy(promoterId: string): Promise<CommissionPolicy> {
  return request.get(`/operator/distribution/promoters/${promoterId}/policy`).then(res => {
    return res.data
  })
}

// ==================== 换绑日志 API (Requirements 6.2, 6.3) ====================

// Rebind Log Types
export type RebindOperationType = 'rebind_customer' | 'clear_customer' | 'rebind_promoter' | 'clear_promoter'

export interface RebindLog {
  id: string
  tenant_id: string
  operation_type: RebindOperationType
  operator_id: string
  operator_name: string
  target_ids: string[]
  old_value: string
  old_promoter_name?: string
  new_value: string
  new_promoter_name?: string
  affected_count: number
  remark: string
  created_at: string
}

export interface RebindLogListRequest {
  page?: number
  page_size?: number
  operation_type?: RebindOperationType
  operator_id?: string
  start_time?: string
  end_time?: string
}

export interface RebindLogListResponse {
  list: RebindLog[]
  total: number
}

export interface ExportRebindLogsRequest {
  operation_type?: RebindOperationType
  operator_id?: string
  start_time?: string
  end_time?: string
}

export interface ExportRebindLogsResponse {
  total: number
  rows: string[][]
  columns: string[]
}

// Helper function for operation type
export function getOperationTypeLabel(type: RebindOperationType): string {
  const labels: Record<RebindOperationType, string> = {
    rebind_customer: '客户换绑',
    clear_customer: '清除客户绑定',
    rebind_promoter: '推广员换绑上级',
    clear_promoter: '清除推广员上级'
  }
  return labels[type] || type
}

export function getOperationTypeType(type: RebindOperationType): 'primary' | 'success' | 'warning' | 'danger' | 'info' {
  const types: Record<RebindOperationType, 'primary' | 'success' | 'warning' | 'danger' | 'info'> = {
    rebind_customer: 'primary',
    clear_customer: 'warning',
    rebind_promoter: 'success',
    clear_promoter: 'danger'
  }
  return types[type] || 'info'
}

/**
 * Get rebind logs list
 * GET /api/v1/operator/distribution/rebind-logs
 * Requirements 6.2: Query rebind logs with filters
 */
export function getRebindLogs(params: RebindLogListRequest): Promise<RebindLogListResponse> {
  return request.get('/operator/distribution/rebind-logs', { params }).then(res => {
    return {
      list: res.data?.list || [],
      total: res.data?.total || 0
    }
  })
}

/**
 * Export rebind logs
 * POST /api/v1/operator/distribution/rebind-logs/export
 * Requirements 6.3: Export rebind logs to Excel
 */
export function exportRebindLogs(data: ExportRebindLogsRequest): Promise<ExportRebindLogsResponse> {
  return request.post('/operator/distribution/rebind-logs/export', data).then(res => {
    return res.data
  })
}
