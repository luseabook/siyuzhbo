/**
 * 系统配置 API 封装
 * 
 * 功能：
 * - 系统配置 CRUD 操作
 * - 配置分类管理
 * - 配置历史与回滚
 * - 配置导入导出
 * - 配置验证与初始化
 * 
 * Requirements: 9.1
 */

import request from './request'

// ============================================================================
// 常量定义
// ============================================================================

/**
 * 配置分类常量
 */
export const ConfigCategory = {
  PLATFORM: 'PLATFORM',           // 平台配置
  SECURITY: 'SECURITY',           // 安全配置
  DATABASE: 'DATABASE',           // 数据库配置
  REDIS: 'REDIS',                 // Redis配置
  JWT: 'JWT',                     // JWT配置
  OSS: 'OSS',                     // OSS配置
  SMS: 'SMS',                     // 短信配置
  LIVE: 'LIVE',                   // 直播配置
  PRICING: 'PRICING',             // 资源定价
  RATE_LIMIT: 'RATE_LIMIT',       // 限流配置
  MONITORING: 'MONITORING',       // 监控配置
  FEATURE_FLAGS: 'FEATURE_FLAGS', // 功能开关
} as const

export type ConfigCategoryType = typeof ConfigCategory[keyof typeof ConfigCategory]

/**
 * 配置值类型常量
 */
export const ConfigValueType = {
  STRING: 'STRING',
  INTEGER: 'INTEGER',
  FLOAT: 'FLOAT',
  BOOLEAN: 'BOOLEAN',
  JSON: 'JSON',
  ARRAY: 'ARRAY',
} as const

export type ConfigValueTypeType = typeof ConfigValueType[keyof typeof ConfigValueType]

/**
 * 分类标签映射
 */
export const CategoryLabels: Record<string, string> = {
  PLATFORM: '平台配置',
  SECURITY: '安全配置',
  DATABASE: '数据库配置',
  REDIS: 'Redis配置',
  JWT: 'JWT配置',
  OSS: 'OSS配置',
  SMS: '短信配置',
  LIVE: '直播配置',
  PRICING: '资源定价',
  RATE_LIMIT: '限流配置',
  MONITORING: '监控配置',
  FEATURE_FLAGS: '功能开关',
}

// ============================================================================
// 类型定义
// ============================================================================

/**
 * 配置验证规则
 */
export interface ConfigValidationRule {
  required?: boolean
  minValue?: number
  maxValue?: number
  minLength?: number
  maxLength?: number
  pattern?: string
  enum?: string[]
  format?: 'email' | 'url' | 'ip'
}

/**
 * 系统配置项
 */
export interface SystemConfig {
  id: string
  category: string
  key: string
  value: string
  valueType: ConfigValueTypeType
  description: string
  isEncrypted: boolean
  isRequired: boolean
  isReadonly: boolean
  defaultValue: string
  validation: string // JSON string of ConfigValidationRule
  createdAt: string
  updatedAt: string
  createdBy: string
  updatedBy: string
}

/**
 * 配置变更历史
 */
export interface SystemConfigHistory {
  id: string
  configId: string
  oldValue: string
  newValue: string
  changeReason: string
  changedBy: string
  changedAt: string
  ipAddress: string
  userAgent: string
}

/**
 * 配置分类信息
 */
export interface ConfigCategoryInfo {
  name: string
  label: string
  count: number
  lastUpdated: string
}

// ============================================================================
// 请求类型定义
// ============================================================================

/**
 * 创建配置请求
 */
export interface CreateSystemConfigRequest {
  category: string
  key: string
  value?: string
  valueType: ConfigValueTypeType
  description?: string
  isEncrypted?: boolean
  isRequired?: boolean
  isReadonly?: boolean
  defaultValue?: string
  validation?: ConfigValidationRule
}

/**
 * 更新配置请求
 */
export interface UpdateSystemConfigRequest {
  value?: string
  description?: string
  isEncrypted?: boolean
  isRequired?: boolean
  isReadonly?: boolean
  defaultValue?: string
  validation?: ConfigValidationRule
  changeReason: string
}

/**
 * 配置列表查询参数
 */
export interface SystemConfigListParams {
  category?: string
  key?: string
  page?: number
  per_page?: number
}

/**
 * 配置历史查询参数
 */
export interface SystemConfigHistoryParams {
  page?: number
  per_page?: number
}

/**
 * 所有历史记录查询参数
 */
export interface AllHistoriesParams {
  category?: string
  changed_by?: string
  start_time?: string
  end_time?: string
  page?: number
  per_page?: number
}

/**
 * 带配置信息的历史记录
 */
export interface HistoryWithConfig {
  id: string
  configId: string
  oldValue: string
  newValue: string
  changeReason: string
  changedBy: string
  changedAt: string
  ipAddress: string
  userAgent: string
  category: string
  configKey: string
}

/**
 * 所有历史记录列表响应
 */
export interface AllHistoriesListResponse {
  total: number
  page: number
  per_page: number
  data: HistoryWithConfig[]
}

/**
 * 回滚配置请求
 */
export interface RollbackConfigRequest {
  historyId?: string
  changeReason: string
}

/**
 * 导入配置请求
 */
export interface ImportConfigsRequest {
  configs: SystemConfig[]
  overwrite?: boolean
}

/**
 * 验证配置请求
 */
export interface ValidateConfigRequest {
  valueType: ConfigValueTypeType
  value: string
  validation?: ConfigValidationRule
}

// ============================================================================
// 响应类型定义
// ============================================================================

/**
 * 配置列表响应
 */
export interface SystemConfigListResponse {
  total: number
  page: number
  per_page: number
  data: SystemConfig[]
}

/**
 * 配置历史列表响应
 */
export interface SystemConfigHistoryListResponse {
  total: number
  page: number
  per_page: number
  data: SystemConfigHistory[]
}

/**
 * 分类配置响应
 */
export interface CategoryConfigsResponse {
  category: string
  label: string
  data: SystemConfig[]
}

/**
 * 分类列表响应
 */
export interface CategoriesResponse {
  data: ConfigCategoryInfo[]
}

/**
 * 导出配置响应
 */
export interface ExportConfigsResponse {
  configs: SystemConfig[]
  count: number
}

/**
 * 导入配置响应
 */
export interface ImportConfigsResponse {
  created: number
  updated: number
  skipped: number
  errors: number
}

/**
 * 初始化配置响应
 */
export interface InitializeConfigsResponse {
  created: number
  skipped: number
}

/**
 * 验证配置响应
 */
export interface ValidateConfigResponse {
  valid: boolean
  message?: string
}

// ============================================================================
// API 封装
// ============================================================================

/**
 * 系统配置 API
 */
export const systemConfigApi = {
  // ========================================================================
  // CRUD 操作
  // ========================================================================

  /**
   * 获取配置列表
   * GET /api/v1/admin/system-config
   */
  list(params?: SystemConfigListParams) {
    return request.get<any, SystemConfigListResponse>('/admin/system-config', { params })
  },

  /**
   * 获取单个配置
   * GET /api/v1/admin/system-config/:id
   */
  getById(id: string) {
    return request.get<any, SystemConfig>(`/admin/system-config/${id}`)
  },

  /**
   * 创建配置
   * POST /api/v1/admin/system-config
   */
  create(data: CreateSystemConfigRequest) {
    return request.post<any, SystemConfig>('/admin/system-config', data)
  },

  /**
   * 更新配置
   * PUT /api/v1/admin/system-config/:id
   */
  update(id: string, data: UpdateSystemConfigRequest) {
    return request.put<any, SystemConfig>(`/admin/system-config/${id}`, data)
  },

  /**
   * 删除配置
   * DELETE /api/v1/admin/system-config/:id
   */
  delete(id: string, reason: string) {
    return request.delete(`/admin/system-config/${id}`, {
      params: { reason },
    })
  },

  // ========================================================================
  // 分类操作
  // ========================================================================

  /**
   * 获取所有分类信息
   * GET /api/v1/admin/system-config/categories
   */
  getCategories() {
    return request.get<any, CategoriesResponse>('/admin/system-config/categories')
  },

  /**
   * 获取指定分类的配置
   * GET /api/v1/admin/system-config/category/:category
   */
  getByCategory(category: string) {
    return request.get<any, CategoryConfigsResponse>(`/admin/system-config/category/${category}`)
  },

  // ========================================================================
  // 历史与回滚
  // ========================================================================

  /**
   * 获取配置变更历史
   * GET /api/v1/admin/system-config/:id/history
   */
  getHistory(configId: string, params?: SystemConfigHistoryParams) {
    return request.get<any, SystemConfigHistoryListResponse>(
      `/admin/system-config/${configId}/history`,
      { params }
    )
  },

  /**
   * 获取所有配置变更历史
   * GET /api/v1/admin/system-config/histories
   */
  getAllHistories(params?: AllHistoriesParams) {
    return request.get<any, AllHistoriesListResponse>(
      '/admin/system-config/histories',
      { params }
    )
  },

  /**
   * 回滚配置到历史版本
   * POST /api/v1/admin/system-config/:id/rollback/:historyId
   */
  rollback(configId: string, historyId: string, data: RollbackConfigRequest) {
    return request.post<any, SystemConfig>(
      `/admin/system-config/${configId}/rollback/${historyId}`,
      data
    )
  },

  // ========================================================================
  // 导入导出
  // ========================================================================

  /**
   * 导出配置
   * GET /api/v1/admin/system-config/export
   */
  export(category?: string) {
    return request.get<any, ExportConfigsResponse>('/admin/system-config/export', {
      params: category ? { category } : undefined,
    })
  },

  /**
   * 导入配置
   * POST /api/v1/admin/system-config/import
   */
  import(data: ImportConfigsRequest) {
    return request.post<any, ImportConfigsResponse>('/admin/system-config/import', data)
  },

  // ========================================================================
  // 验证与初始化
  // ========================================================================

  /**
   * 验证配置值
   * POST /api/v1/admin/system-config/validate
   */
  validate(data: ValidateConfigRequest) {
    return request.post<any, ValidateConfigResponse>('/admin/system-config/validate', data)
  },

  /**
   * 初始化默认配置
   * POST /api/v1/admin/system-config/initialize
   */
  initialize() {
    return request.post<any, InitializeConfigsResponse>('/admin/system-config/initialize')
  },
}

// ============================================================================
// 辅助函数
// ============================================================================

/**
 * 获取分类标签
 */
export function getCategoryLabel(category: string): string {
  return CategoryLabels[category] || category
}

/**
 * 解析验证规则 JSON
 */
export function parseValidationRules(validation: string): ConfigValidationRule | null {
  if (!validation) return null
  try {
    return JSON.parse(validation) as ConfigValidationRule
  } catch {
    return null
  }
}

/**
 * 序列化验证规则为 JSON
 */
export function stringifyValidationRules(rules: ConfigValidationRule): string {
  return JSON.stringify(rules)
}

/**
 * 格式化配置值用于显示
 */
export function formatConfigValue(config: SystemConfig): string {
  if (config.isEncrypted) {
    return '********'
  }

  switch (config.valueType) {
    case ConfigValueType.BOOLEAN:
      return config.value === 'true' ? '是' : '否'
    case ConfigValueType.JSON:
    case ConfigValueType.ARRAY:
      try {
        const parsed = JSON.parse(config.value)
        return JSON.stringify(parsed, null, 2)
      } catch {
        return config.value
      }
    default:
      return config.value
  }
}

/**
 * 检查分类是否有效
 */
export function isValidCategory(category: string): boolean {
  return Object.values(ConfigCategory).includes(category as ConfigCategoryType)
}

/**
 * 检查值类型是否有效
 */
export function isValidValueType(valueType: string): boolean {
  return Object.values(ConfigValueType).includes(valueType as ConfigValueTypeType)
}

export default systemConfigApi
