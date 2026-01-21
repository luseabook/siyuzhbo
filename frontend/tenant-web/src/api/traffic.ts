import request from './request'

/**
 * Traffic info response
 */
export interface TrafficInfo {
  total: number       // 总流量 (bytes)
  used: number        // 已使用流量 (bytes)
  remaining: number   // 剩余流量 (bytes)
  percentage: number  // 使用百分比
}

/**
 * Traffic log item
 */
export interface TrafficLogItem {
  id: number
  type: string        // 1: 推流消耗, 2: 观看消耗, 3: 系统扣减, 4: 充值
  traffic: number     // 流量变化 (bytes)
  before: number      // 变化前流量
  after: number       // 变化后流量
  memo: string        // 备注
  created_at: string
}

/**
 * Traffic list response
 */
export interface TrafficListResponse {
  list: TrafficLogItem[]
  total: number
  total_used: number
}

/**
 * Traffic filter
 */
export interface TrafficFilter {
  type?: string
  start_date?: string
  end_date?: string
  page?: number
  page_size?: number
}

/**
 * API response wrapper
 */
interface ApiResponse<T> {
  code: number
  msg: string
  data: T
}

const BASE_PATH = '/operator/live'

/**
 * Get traffic info (overview)
 * GET /api/v1/operator/live/traffic/info
 */
export function getTrafficInfo(): Promise<TrafficInfo> {
  return request.get<ApiResponse<TrafficInfo>>(`${BASE_PATH}/traffic/info`).then(res => res.data)
}

/**
 * Get traffic logs list
 * GET /api/v1/operator/live/traffic
 */
export function getTrafficList(filter?: TrafficFilter): Promise<TrafficListResponse> {
  return request.get<ApiResponse<TrafficListResponse>>(`${BASE_PATH}/traffic`, { params: filter }).then(res => res.data)
}

/**
 * Format bytes to human readable string
 */
export function formatBytes(bytes: number, decimals = 2): string {
  if (bytes === 0) return '0 B'
  
  const k = 1024
  const dm = decimals < 0 ? 0 : decimals
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  
  const i = Math.floor(Math.log(Math.abs(bytes)) / Math.log(k))
  
  return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i]
}

/**
 * Format bytes to GB
 */
export function bytesToGB(bytes: number, decimals = 2): number {
  return parseFloat((bytes / (1024 * 1024 * 1024)).toFixed(decimals))
}
