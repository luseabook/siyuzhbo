/**
 * API请求/响应通用类型定义
 */

// ============ 通用分页类型 ============

/**
 * 分页请求参数
 */
export interface PaginationParams {
  page?: number
  per_page?: number
  page_size?: number
}

/**
 * 分页响应基础结构
 */
export interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  per_page: number
}

/**
 * 列表响应（items格式）
 */
export interface ListResponse<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

// ============ 通用API响应类型 ============

/**
 * 基础API响应
 */
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

/**
 * 成功消息响应
 */
export interface MessageResponse {
  message: string
}

/**
 * 批量操作响应
 */
export interface BatchOperationResponse {
  message: string
  affected: number
  success?: number
  failed?: number
  failed_items?: Array<{
    id?: string
    reason: string
  }>
}

/**
 * 导出响应
 */
export interface ExportResponse {
  file_name: string
  file_url: string
  total?: number
}

// ============ 时间范围筛选 ============

/**
 * 时间范围筛选参数
 */
export interface DateRangeFilter {
  start_date?: string
  end_date?: string
}

// ============ 上传相关类型 ============

/**
 * 上传响应
 */
export interface UploadResponse {
  url: string
  file_name?: string
  file_size?: number
}

/**
 * 上传进度
 */
export interface UploadProgress {
  loaded: number
  total: number
  percent: number
}

// ============ 错误类型 ============

/**
 * API错误响应
 */
export interface ApiError {
  code: number
  message: string
  details?: Record<string, string[]>
}

/**
 * 验证错误
 */
export interface ValidationError {
  field: string
  message: string
}

// ============ WebSocket消息类型 ============

/**
 * WebSocket消息基础结构
 */
export interface WSMessage<T = unknown> {
  type: string
  room_id?: string
  data: T
  timestamp?: string
}

/**
 * WebSocket连接状态
 */
export type WSConnectionState = 'disconnected' | 'connecting' | 'connected' | 'reconnecting'

// ============ 统计数据类型 ============

/**
 * 趋势数据项
 */
export interface TrendItem {
  date: string
  value: number
  count?: number
}

/**
 * 分布数据项
 */
export interface DistributionItem {
  name: string
  value: number
  percentage: number
}

/**
 * 排行数据项
 */
export interface RankItem {
  rank: number
  id: string
  name: string
  avatar?: string
  value: number
}
