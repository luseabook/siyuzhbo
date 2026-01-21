import request from './request'

// ============ 流量分配管理类型 (原有) ============

// Traffic Types
export interface TrafficOverview {
  total_traffic: number      // GB
  allocated_traffic: number  // GB
  unallocated_traffic: number // GB
  used_traffic: number       // GB
}

export interface TrafficAllocation {
  id: string
  tenant_id: string
  tenant_name?: string
  amount: number             // GB
  used: number               // GB
  allocated_at: string
  expires_at?: string
}

export interface TrafficConsumption {
  id: string
  tenant_id: string
  room_id: string
  amount: number             // GB
  duration: number           // seconds
  created_at: string
}

export interface TrafficPurchaseLog {
  id: string
  amount: number             // GB
  note: string
  created_at: string
}

export interface PurchaseTrafficRequest {
  amount: number             // GB
  note?: string
}

export interface AllocateTrafficRequest {
  tenant_id: string
  amount: number             // GB
}

export interface AdjustTrafficRequest {
  tenant_id: string
  delta: number              // GB, can be negative
  reason: string
}

export interface TrafficAlert {
  tenant_id: string
  level: string              // warning, critical
  remaining: number          // GB
  threshold: number          // GB
  message: string
}

// ============ 流量统计类型 (新增) ============
// Requirements: 7.1, 7.2, 7.3, 7.4, 8.1

/**
 * 流量仪表盘数据
 * Requirements: 7.1 - 展示流量概览卡片
 */
export interface TrafficDashboard {
  today_push_traffic: number      // 今日推流流量 (bytes)
  today_play_traffic: number      // 今日播放流量 (bytes)
  today_total_traffic: number     // 今日总流量 (bytes)
  month_total_traffic: number     // 本月累计流量 (bytes)
  yesterday_total: number         // 昨日总流量 (bytes)
  day_over_day_change: number     // 日环比 (%)
  month_over_month_change: number // 月环比 (%)
}

/**
 * 流量趋势数据点
 * Requirements: 7.2 - 展示可切换时间粒度的流量趋势折线图
 */
export interface TrafficTrendPoint {
  time_stamp: string              // ISO 8601 时间戳
  push_traffic_bytes: number      // 推流流量 (bytes)
  play_traffic_bytes: number      // 播放流量 (bytes)
  total_traffic_bytes: number     // 总流量 (bytes)
}

/**
 * 流量趋势响应
 */
export interface TrafficTrendResponse {
  data: TrafficTrendPoint[]
  start_time: string
  end_time: string
  granularity: 'hour' | 'day' | 'week' | 'month'
}

/**
 * 流量分布数据
 * Requirements: 7.3 - 展示按区域和按协议的流量饼图
 */
export interface TrafficDistribution {
  name: string                    // 分类名称 (CN/OverSeas 或 RTMP/FLV/HLS)
  value: number                   // 流量值 (bytes)
  percentage: number              // 占比 (%)
}

/**
 * 流量分布响应
 */
export interface TrafficDistributionResponse {
  data: TrafficDistribution[]
  type: 'region' | 'protocol'
  start_time: string
  end_time: string
}

/**
 * 租户流量排行
 * Requirements: 7.4 - 展示流量消耗 TOP10 租户列表
 */
export interface TenantTrafficRank {
  tenant_id: string
  tenant_name: string
  total_traffic_bytes: number     // 总流量 (bytes)
  percentage: number              // 占比 (%)
}

/**
 * 租户流量排行响应
 */
export interface TenantTrafficRankingResponse {
  data: TenantTrafficRank[]
  limit: number
}

/**
 * 通知渠道配置
 */
export interface NotifyChannel {
  type: 'email' | 'sms' | 'webhook' | 'dingtalk'
  target: string                  // 邮箱/手机号/webhook URL
  enabled: boolean
}

/**
 * 流量告警规则
 * Requirements: 8.1 - 展示当前告警规则列表
 */
export interface TrafficAlertRule {
  id: number
  name: string
  rule_type: 'threshold' | 'rate_change'
  threshold_bytes?: number        // 流量阈值 (bytes)
  threshold_percentage?: number   // 变化率阈值 (%)
  time_window_minutes: number     // 时间窗口 (分钟)
  alert_level: 'info' | 'warning' | 'critical'
  notify_channels?: NotifyChannel[]
  is_enabled: boolean
  created_at?: string
  updated_at?: string
}

/**
 * 创建/更新告警规则请求
 * Requirements: 8.2 - 支持设置流量阈值、告警级别和通知方式
 */
export interface CreateAlertRuleRequest {
  name: string
  rule_type: 'threshold' | 'rate_change'
  threshold_bytes?: number
  threshold_percentage?: number
  time_window_minutes: number
  alert_level: 'info' | 'warning' | 'critical'
  notify_channels?: NotifyChannel[]
  is_enabled: boolean
}

/**
 * 告警规则列表响应
 */
export interface AlertRulesResponse {
  data: TrafficAlertRule[]
}

/**
 * 流量告警记录
 */
export interface TrafficAlertRecord {
  id: number
  rule_id?: number
  alert_level: 'info' | 'warning' | 'critical'
  message: string
  current_value: number           // 当前值 (bytes)
  threshold_value: number         // 阈值 (bytes)
  is_resolved: boolean
  resolved_at?: string
  created_at: string
}

/**
 * 告警记录列表响应
 */
export interface AlertsResponse {
  data: TrafficAlertRecord[]
}

/**
 * 手动同步请求
 */
export interface ManualSyncRequest {
  start_time?: string             // YYYY-MM-DD
  end_time?: string               // YYYY-MM-DD
}

/**
 * 手动同步响应
 */
export interface ManualSyncResponse {
  message: string
  total_records: number
  synced_records: number
  failed_records: number
  duration: string
  start_time: string
  end_time: string
  errors?: string[]
}

/**
 * 流量趋势查询参数
 */
export interface TrafficTrendParams {
  start_time?: string             // YYYY-MM-DD 或 RFC3339
  end_time?: string               // YYYY-MM-DD 或 RFC3339
  granularity?: 'hour' | 'day' | 'week' | 'month'
}

/**
 * 流量分布查询参数
 */
export interface TrafficDistributionParams {
  type?: 'region' | 'protocol'
  start_time?: string             // YYYY-MM-DD
  end_time?: string               // YYYY-MM-DD
}

// Traffic API
export const trafficApi = {
  // Get traffic overview
  getOverview() {
    return request.get<any, TrafficOverview>('/admin/traffic/overview')
  },

  // Purchase traffic
  purchase(data: PurchaseTrafficRequest) {
    return request.post<any, TrafficOverview>('/admin/traffic/purchase', data)
  },

  // Allocate traffic to tenant
  allocate(data: AllocateTrafficRequest) {
    return request.post<any, TrafficAllocation>('/admin/traffic/allocate', data)
  },

  // Adjust tenant traffic
  adjust(data: AdjustTrafficRequest) {
    return request.post<any, TrafficAllocation>('/admin/traffic/adjust', data)
  },

  // Get tenant traffic
  getTenantTraffic(tenantId: string) {
    return request.get<any, TrafficAllocation>(`/admin/traffic/tenant/${tenantId}`)
  },

  // Check tenant traffic alert
  async checkAlert(tenantId: string): Promise<TrafficAlert | null> {
    const res = await request.get<any, { has_alert: boolean; alert?: TrafficAlert }>(`/admin/traffic/tenant/${tenantId}/alert`)
    return res.has_alert ? (res.alert || null) : null
  },

  // List tenant consumptions
  async listConsumptions(tenantId: string, params?: { limit?: number }): Promise<TrafficConsumption[]> {
    const res = await request.get<any, { data: TrafficConsumption[] }>(`/admin/traffic/tenant/${tenantId}/consumptions`, { params })
    return res.data || []
  },

  // List purchase logs
  listPurchaseLogs(params?: { page?: number; per_page?: number }) {
    return request.get<any, { data: TrafficPurchaseLog[]; total: number }>('/admin/traffic/purchase-logs', { params })
  },

  // Delete purchase log
  deletePurchaseLog(id: string) {
    return request.delete(`/admin/traffic/purchase-logs/${id}`)
  }
}

// ============ 流量统计 API (新增) ============
// Requirements: 7.1, 7.2, 7.3, 7.4, 8.1

/**
 * 流量统计 API
 * 用于管理端流量仪表盘和告警配置
 */
export const trafficStatsApi = {
  /**
   * 获取流量仪表盘数据
   * GET /api/v1/admin/traffic-stats/dashboard
   * Requirements: 7.1 - 展示流量概览卡片包含今日推流流量、今日播放流量、本月累计流量
   */
  getDashboard() {
    return request.get<any, TrafficDashboard>('/admin/traffic-stats/dashboard')
  },

  /**
   * 获取流量趋势数据
   * GET /api/v1/admin/traffic-stats/trend
   * Requirements: 7.2 - 展示可切换时间粒度（小时/天/周/月）的流量趋势折线图
   * @param params 查询参数
   */
  getTrend(params?: TrafficTrendParams) {
    return request.get<any, TrafficTrendResponse>('/admin/traffic-stats/trend', { params })
  },

  /**
   * 获取流量分布数据
   * GET /api/v1/admin/traffic-stats/distribution
   * Requirements: 7.3 - 展示按区域和按协议的流量饼图
   * @param params 查询参数
   */
  getDistribution(params?: TrafficDistributionParams) {
    return request.get<any, TrafficDistributionResponse>('/admin/traffic-stats/distribution', { params })
  },

  /**
   * 获取租户流量排行
   * GET /api/v1/admin/traffic-stats/tenant-ranking
   * Requirements: 7.4 - 展示流量消耗 TOP10 租户列表
   * @param limit 返回数量限制，默认10，最大100
   */
  getTenantRanking(limit: number = 10) {
    return request.get<any, TenantTrafficRankingResponse>('/admin/traffic-stats/tenant-ranking', {
      params: { limit }
    })
  },

  // ============ 告警规则 CRUD API ============
  // Requirements: 8.1 - 展示当前告警规则列表

  /**
   * 获取告警规则列表
   * GET /api/v1/admin/traffic-stats/alert-rules
   * Requirements: 8.1 - 展示当前告警规则列表
   */
  getAlertRules() {
    return request.get<any, AlertRulesResponse>('/admin/traffic-stats/alert-rules')
  },

  /**
   * 获取单个告警规则
   * GET /api/v1/admin/traffic-stats/alert-rules/:id
   * @param id 规则ID
   */
  getAlertRuleById(id: number) {
    return request.get<any, TrafficAlertRule>(`/admin/traffic-stats/alert-rules/${id}`)
  },

  /**
   * 创建告警规则
   * POST /api/v1/admin/traffic-stats/alert-rules
   * Requirements: 8.2 - 支持设置流量阈值、告警级别和通知方式
   * @param data 告警规则数据
   */
  createAlertRule(data: CreateAlertRuleRequest) {
    return request.post<any, TrafficAlertRule>('/admin/traffic-stats/alert-rules', data)
  },

  /**
   * 更新告警规则
   * PUT /api/v1/admin/traffic-stats/alert-rules/:id
   * Requirements: 8.3 - 保存修改并立即生效
   * @param id 规则ID
   * @param data 告警规则数据
   */
  updateAlertRule(id: number, data: CreateAlertRuleRequest) {
    return request.put<any, TrafficAlertRule>(`/admin/traffic-stats/alert-rules/${id}`, data)
  },

  /**
   * 删除告警规则
   * DELETE /api/v1/admin/traffic-stats/alert-rules/:id
   * @param id 规则ID
   */
  deleteAlertRule(id: number) {
    return request.delete<any, { message: string }>(`/admin/traffic-stats/alert-rules/${id}`)
  },

  // ============ 告警记录 API ============

  /**
   * 获取告警记录列表
   * GET /api/v1/admin/traffic-stats/alerts
   * @param params 查询参数
   */
  getAlerts(params?: { resolved?: boolean; limit?: number }) {
    return request.get<any, AlertsResponse>('/admin/traffic-stats/alerts', { params })
  },

  /**
   * 解决告警
   * POST /api/v1/admin/traffic-stats/alerts/:id/resolve
   * @param id 告警ID
   */
  resolveAlert(id: number) {
    return request.post<any, { message: string }>(`/admin/traffic-stats/alerts/${id}/resolve`)
  },

  /**
   * 获取未解决告警数量
   * GET /api/v1/admin/traffic-stats/alerts/unresolved-count
   */
  getUnresolvedAlertCount() {
    return request.get<any, { count: number }>('/admin/traffic-stats/alerts/unresolved-count')
  },

  // ============ 手动同步 API ============

  /**
   * 手动触发流量数据同步
   * POST /api/v1/admin/traffic-stats/sync
   * @param data 同步请求参数
   */
  manualSync(data?: ManualSyncRequest) {
    return request.post<any, ManualSyncResponse>('/admin/traffic-stats/sync', data || {})
  }
}

// ============ 工具函数 ============

/**
 * 格式化流量字节数为可读字符串
 * @param bytes 字节数
 * @returns 格式化后的字符串 (如 "1.5 GB")
 */
export function formatTrafficBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const k = 1024
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  
  return `${(bytes / Math.pow(k, i)).toFixed(2)} ${units[i]}`
}

/**
 * 将字节转换为 GB
 * @param bytes 字节数
 * @returns GB 数值
 */
export function bytesToGB(bytes: number): number {
  return bytes / (1024 * 1024 * 1024)
}

/**
 * 将 GB 转换为字节
 * @param gb GB 数值
 * @returns 字节数
 */
export function gbToBytes(gb: number): number {
  return gb * 1024 * 1024 * 1024
}

/**
 * 格式化百分比
 * @param value 百分比值
 * @param decimals 小数位数
 * @returns 格式化后的字符串
 */
export function formatPercentage(value: number, decimals: number = 2): string {
  return `${value.toFixed(decimals)}%`
}

/**
 * 获取告警级别对应的颜色
 * @param level 告警级别
 * @returns 颜色值
 */
export function getAlertLevelColor(level: 'info' | 'warning' | 'critical'): string {
  const colors = {
    info: '#909399',
    warning: '#E6A23C',
    critical: '#F56C6C'
  }
  return colors[level] || colors.info
}

/**
 * 获取告警级别对应的标签类型 (Element Plus)
 * @param level 告警级别
 * @returns Element Plus tag type
 */
export function getAlertLevelTagType(level: 'info' | 'warning' | 'critical'): 'info' | 'warning' | 'danger' {
  const types = {
    info: 'info' as const,
    warning: 'warning' as const,
    critical: 'danger' as const
  }
  return types[level] || 'info'
}

/**
 * 获取同步状态对应的标签类型
 * @param status 同步状态 (0-待同步 1-同步中 2-已同步 3-同步失败)
 * @returns Element Plus tag type
 */
export function getSyncStatusTagType(status: number): 'info' | 'warning' | 'success' | 'danger' {
  const types: Record<number, 'info' | 'warning' | 'success' | 'danger'> = {
    0: 'info',
    1: 'warning',
    2: 'success',
    3: 'danger'
  }
  return types[status] || 'info'
}

/**
 * 获取同步状态对应的文本
 * @param status 同步状态
 * @returns 状态文本
 */
export function getSyncStatusText(status: number): string {
  const texts: Record<number, string> = {
    0: '待同步',
    1: '同步中',
    2: '已同步',
    3: '同步失败'
  }
  return texts[status] || '未知'
}
