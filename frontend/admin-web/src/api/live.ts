/**
 * 直播管理 API
 */
import request from './request'

// 推流日志
export interface PushURLLog {
  id: string
  tenant_id: string
  room_id: string
  push_url: string
  stream_name: string
  expire_time: string
  used_at?: string
  status: 'generated' | 'used' | 'expired' | 'invalidated'
  traffic_consumed?: number
  created_at: string
}

// 推流日志查询参数
export interface PushURLLogFilter {
  tenant_id?: string
  room_id?: string
  status?: string
  start_time?: string
  end_time?: string
  page?: number
  per_page?: number
}

// 推流日志列表响应
export interface PushURLLogListResponse {
  total: number
  page: number
  per_page: number
  data: PushURLLog[]
}

// 租户推流权限
export interface TenantPushPermission {
  tenant_id: string
  is_enabled: boolean
  disabled_at?: string
  disabled_by?: string
  reason?: string
}

// 直播 API
export const liveApi = {
  // 获取推流日志列表
  getPushURLLogs(params?: PushURLLogFilter) {
    return request.get<any, PushURLLogListResponse>('/admin/push-url-logs', { params })
  },

  // 获取租户推流权限
  getTenantPushPermission(tenantId: string) {
    return request.get<any, TenantPushPermission>(`/admin/tenants/${tenantId}/push-permission`)
  },

  // 禁用租户推流
  disableTenantPush(tenantId: string, reason: string) {
    return request.post(`/admin/tenants/${tenantId}/disable-push`, { reason })
  },

  // 启用租户推流
  enableTenantPush(tenantId: string) {
    return request.post(`/admin/tenants/${tenantId}/enable-push`)
  },

  // 停止直播流
  forbidStream(tenantId: string, roomId: string) {
    return request.post('/live/forbid', { tenant_id: tenantId, room_id: roomId })
  }
}

export default liveApi
