import request from './request'

// ============ Types ============

/**
 * 微信商户号账户
 */
export interface MerchantAccount {
  id: string
  name: string
  app_id: string
  mch_id: string
  api_key?: string
  api_key_v3?: string
  serial_no?: string
  private_key?: string
  certificate?: string
  notify_url?: string
  weight: number
  enabled: boolean
  is_deleted: boolean
  created_at: string
  updated_at: string
  deleted_at?: string
  // Flags for UI
  has_private_key?: boolean
  has_certificate?: boolean
}

/**
 * 汇付天下商户号账户
 */
export interface HuifuMerchantAccount {
  id: string
  name: string
  sys_id: string
  product_id: string
  huifu_id: string
  sub_appid: string
  notify_url?: string
  weight: number
  enabled: boolean
  is_deleted: boolean
  created_at: string
  updated_at: string
  // Expose sensitive data for editing
  private_key?: string
  public_key?: string
  // Flags for UI
  has_private_key?: boolean
  has_public_key?: boolean
}

/**
 * 商户支付统计
 */
export interface MerchantPaymentStats {
  id: string
  merchant_id: string
  date: string
  total_count: number
  success_count: number
  failure_count: number
  total_amount: number
  success_amount: number
  success_rate: number
  daily_limit_usage: number
  last_fail_reason?: string
  risk_score: number
  created_at: string
  updated_at: string
}

/**
 * 商户统计汇总
 */
export interface MerchantStatsSummary {
  merchant_id: string
  total_days: number
  total_count: number
  success_count: number
  failure_count: number
  total_amount: number
  avg_success_rate: number
  avg_risk_score: number
  is_healthy: boolean
}

/**
 * 支付路由配置
 */
export interface PaymentRouterConfig {
  id: string
  // 商户号选择策略
  selection_strategy: 'random' | 'weighted' | 'round_robin' | 'smart'
  // 随机金额配置
  random_amount_enabled: boolean
  random_amount_min: number
  random_amount_max: number
  random_amount_mode: 'reduce' | 'add' | 'both'
  // 自动禁用配置
  auto_disable_enabled: boolean
  auto_disable_threshold: number
  // 频率控制配置
  cooldown_enabled: boolean
  cooldown_seconds: number
  daily_limit_per_user: number
  // 新号养护配置
  new_merchant_protection: boolean
  new_merchant_days: number
  new_merchant_max_amount: number
  new_merchant_daily_limit: number
  // 时间控制配置
  night_mode_enabled: boolean
  night_mode_start: string
  night_mode_end: string
  night_mode_max_amount: number
  // 通道启用状态
  huifu_multi_enabled: boolean
  wechat_multi_enabled: boolean
  // 其他
  max_retry_count: number
  created_at: string
  updated_at: string
}

// ============ Request Types ============

export interface CreateMerchantAccountRequest {
  name: string
  app_id: string
  mch_id: string
  api_key: string
  api_key_v3?: string
  serial_no?: string
  private_key?: string
  certificate?: string
  notify_url?: string
  weight?: number
  enabled?: boolean
}

export interface UpdateMerchantAccountRequest {
  name?: string
  app_id?: string
  mch_id?: string
  api_key?: string
  api_key_v3?: string
  serial_no?: string
  private_key?: string
  certificate?: string
  notify_url?: string
  weight?: number
}

export interface UpdateRouterConfigRequest {
  selection_strategy?: 'random' | 'weighted' | 'round_robin' | 'smart'
  random_amount_enabled?: boolean
  random_amount_min?: number
  random_amount_max?: number
  random_amount_mode?: 'reduce' | 'add' | 'both'
  auto_disable_enabled?: boolean
  auto_disable_threshold?: number
  cooldown_enabled?: boolean
  cooldown_seconds?: number
  daily_limit_per_user?: number
  new_merchant_protection?: boolean
  new_merchant_days?: number
  new_merchant_max_amount?: number
  new_merchant_daily_limit?: number
  night_mode_enabled?: boolean
  night_mode_start?: string
  night_mode_end?: string
  night_mode_max_amount?: number
  huifu_multi_enabled?: boolean
  wechat_multi_enabled?: boolean
  max_retry_count?: number
}

export interface CreateHuifuMerchantRequest {
  name: string
  sys_id: string
  product_id: string
  huifu_id: string
  sub_appid: string
  private_key: string
  public_key: string
  notify_url?: string
  weight?: number
  enabled?: boolean
}

export interface UpdateHuifuMerchantRequest {
  name?: string
  sys_id?: string
  product_id?: string
  huifu_id?: string
  sub_appid?: string
  private_key?: string
  public_key?: string
  notify_url?: string
  weight?: number
}

// ============ Response Types ============

export interface MerchantListResponse {
  data: MerchantAccount[]
  total: number
}

export interface MerchantResponse {
  merchant: MerchantAccount
}

export interface RouterConfigResponse {
  config: PaymentRouterConfig
}

export interface MerchantStatsResponse {
  stats: MerchantPaymentStats
}

export interface MerchantStatsSummaryResponse {
  summary: MerchantStatsSummary
}

export interface TestConnectionResponse {
  success: boolean
  message: string
}

export interface HuifuMerchantListResponse {
  data: HuifuMerchantAccount[]
}

export interface HuifuMerchantResponse {
  data: HuifuMerchantAccount
}

// ============ API Functions ============

/**
 * 获取商户号列表
 */
export function getMerchantAccounts(): Promise<MerchantListResponse> {
  return request.get('/operator/payment/merchants')
}

/**
 * 获取商户号详情
 */
export function getMerchantAccount(id: string): Promise<MerchantResponse> {
  return request.get(`/operator/payment/merchants/${id}`)
}

/**
 * 创建商户号
 */
export function createMerchantAccount(data: CreateMerchantAccountRequest): Promise<MerchantResponse> {
  return request.post('/operator/payment/merchants', data)
}

/**
 * 更新商户号
 */
export function updateMerchantAccount(id: string, data: UpdateMerchantAccountRequest): Promise<MerchantResponse> {
  return request.put(`/operator/payment/merchants/${id}`, data)
}

/**
 * 删除商户号
 */
export function deleteMerchantAccount(id: string): Promise<{ code: number; message: string }> {
  return request.delete(`/operator/payment/merchants/${id}`)
}

/**
 * 启用/禁用商户号
 */
export function setMerchantEnabled(id: string, enabled: boolean): Promise<MerchantResponse> {
  return request.put(`/operator/payment/merchants/${id}/enable`, { enabled })
}

/**
 * 测试商户号连接
 */
export function testMerchantConnection(id: string): Promise<TestConnectionResponse> {
  return request.post(`/operator/payment/merchants/${id}/test`)
}

/**
 * 获取路由配置
 */
export function getRouterConfig(): Promise<RouterConfigResponse> {
  return request.get('/operator/payment/router/config')
}

/**
 * 更新路由配置
 */
export function updateRouterConfig(data: UpdateRouterConfigRequest): Promise<RouterConfigResponse> {
  return request.put('/operator/payment/router/config', data)
}

/**
 * 获取商户号统计
 */
export function getMerchantStats(id: string, date?: string): Promise<MerchantStatsResponse> {
  const params = date ? { date } : {}
  return request.get(`/operator/payment/merchants/${id}/stats`, { params })
}

/**
 * 获取商户号统计汇总
 */
export function getMerchantStatsSummary(id: string, days?: number): Promise<MerchantStatsSummaryResponse> {
  const params = days ? { days } : {}
  return request.get(`/operator/payment/merchants/${id}/stats/summary`, { params })
}

/**
 * 获取所有商户号汇总统计
 */
export function getAllMerchantsStatsSummary(): Promise<{ summaries: MerchantStatsSummary[] }> {
  return request.get('/operator/payment/stats/summary')
}

// ============ Huifu API Functions ============

/**
 * 获取汇付商户号列表
 */
export function getHuifuMerchantAccounts(): Promise<HuifuMerchantListResponse> {
  return request.get('/operator/payment/huifu_merchants')
}

/**
 * 获取汇付商户号详情
 */
export function getHuifuMerchantAccount(id: string): Promise<HuifuMerchantResponse> {
  return request.get(`/operator/payment/huifu_merchants/${id}`)
}

/**
 * 创建汇付商户号
 */
export function createHuifuMerchantAccount(data: CreateHuifuMerchantRequest): Promise<HuifuMerchantResponse> {
  return request.post('/operator/payment/huifu_merchants', data)
}

/**
 * 更新汇付商户号
 */
export function updateHuifuMerchantAccount(id: string, data: UpdateHuifuMerchantRequest): Promise<HuifuMerchantResponse> {
  return request.put(`/operator/payment/huifu_merchants/${id}`, data)
}

/**
 * 删除汇付商户号
 */
export function deleteHuifuMerchantAccount(id: string): Promise<{ code: number; message: string }> {
  return request.delete(`/operator/payment/huifu_merchants/${id}`)
}

/**
 * 启用/禁用汇付商户号
 */
export function setHuifuMerchantEnabled(id: string, enabled: boolean): Promise<{ code: number; message: string }> {
  return request.put(`/operator/payment/huifu_merchants/${id}/enable`, { enabled })
}

/**
 * 测试汇付连接
 */
export function testHuifuMerchantConnection(id: string): Promise<TestConnectionResponse> {
  return request.post(`/operator/payment/huifu_merchants/${id}/test`)
}


