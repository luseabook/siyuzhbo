/**
 * 微信客诉管理 API 模块
 * 
 * 功能：
 * - 投诉列表查询
 * - 投诉详情查看
 * - 协商历史查看
 * - 回复投诉
 * - 标记完成
 * - 投诉分配
 * - 批量操作
 * - 统计数据
 * - 数据导出
 * - 订单退款
 * - 图片下载
 * 
 * Requirements: 1.1, 2.1, 3.1, 4.1, 5.1
 */

import request from './request'

// API base path for operator complaint endpoints
const COMPLAINT_BASE = '/operator/complaints'

// ============ 类型定义 ============

/**
 * 投诉状态
 * - PENDING: 待处理
 * - PROCESSING: 处理中
 * - PROCESSED: 已处理
 */
export type ComplaintState = 'PENDING' | 'PROCESSING' | 'PROCESSED'

/**
 * 操作类型
 */
export type OperationType = 'response' | 'complete' | 'assign' | 'refund' | 'sync' | 'read'

/**
 * 操作结果
 */
export type OperationResult = 'success' | 'failed'

/**
 * 投诉筛选条件
 */
export interface ComplaintFilter {
  begin_date?: string           // 开始日期 (YYYY-MM-DD)
  end_date?: string             // 结束日期 (YYYY-MM-DD)
  status?: ComplaintState       // 状态筛选
  assigned_operator_id?: string // 操作员筛选
  keyword?: string              // 投诉单号或订单号搜索
  page?: number
  per_page?: number
}

/**
 * 投诉关联订单
 */
export interface ComplaintOrder {
  id: string
  complaint_id: string
  transaction_id: string        // 微信支付单号
  out_trade_no: string          // 商户订单号
  order_id?: string             // 本地订单ID
  order_amount?: number         // 订单金额
  order_status?: string         // 订单状态
  refund_status?: string        // 退款状态
  refund_id?: string            // 退款单ID
  created_at: string
  updated_at: string
}

/**
 * 投诉图片/媒体
 */
export interface ComplaintMedia {
  id: string
  complaint_id: string
  media_url: string             // 原始媒体URL
  media_type?: string           // 媒体类型: image/video
  local_path?: string           // 本地存储路径
  downloaded_at?: string        // 下载时间
  download_error?: string       // 下载错误信息
  created_at: string
}

/**
 * 操作日志
 */
export interface ComplaintOperationLog {
  id: string
  complaint_id: string
  operator_id: string
  operator_name: string
  operation_type: OperationType
  operation_content: string
  operation_result: OperationResult
  error_message?: string
  request_data?: string
  response_data?: string
  ip_address?: string
  user_agent?: string
  created_at: string
}

/**
 * 投诉记录
 */
export interface Complaint {
  id: string
  complaint_id: string              // 微信投诉单号
  complaint_time: string            // 投诉时间
  complaint_detail: string          // 投诉内容
  complaint_state: ComplaintState   // 状态
  payer_phone?: string              // 用户电话(掩码)
  payer_openid?: string             // 用户OpenID
  problem_description: string       // 投诉类型描述
  complainted_mchid?: string        // 被诉商户号
  assigned_operator_id?: string     // 分配的操作员ID
  assigned_operator_name?: string   // 分配的操作员名称
  assigned_at?: string              // 分配时间
  first_response_at?: string        // 首次响应时间
  sla_deadline?: string             // SLA截止时间
  sla_breached: boolean             // 是否超时
  sla_warning_sent?: boolean        // 是否已发送预警通知
  completed_at?: string             // 完成时间
  completed_by?: string             // 完成操作员ID
  completed_by_name?: string        // 完成操作员名称
  last_synced_at?: string           // 最后同步时间
  is_read?: boolean                 // 是否已读
  read_at?: string                  // 已读时间
  created_at: string
  updated_at: string
}

/**
 * 投诉详情（包含关联数据）
 */
export interface ComplaintDetail extends Complaint {
  orders?: ComplaintOrder[]
  media_list?: ComplaintMedia[]
  operation_logs?: ComplaintOperationLog[]
  sla_remaining_ms?: number         // SLA剩余时间(毫秒)
}

/**
 * 协商记录
 */
export interface NegotiationRecord {
  log_id: string
  operate_time: string              // 操作时间
  operator: string                  // 操作方: 用户/商户/平台客服
  operate_type: string              // 操作类型
  operate_details: string           // 操作内容
  image_list?: string[]             // 图片列表
}

/**
 * 投诉列表响应
 */
export interface ComplaintListResponse {
  total: number
  page: number
  per_page: number
  data: Complaint[]
}

/**
 * 趋势数据点
 */
export interface TrendDataPoint {
  date: string
  count: number
}

/**
 * 类型分布
 */
export interface TypeDistribution {
  type: string
  count: number
  percentage: number
}

/**
 * 投诉统计数据
 */
export interface ComplaintStatistics {
  total_count: number
  pending_count: number
  processing_count: number
  processed_count: number
  sla_at_risk_count: number         // SLA预警数量 (剩余<4小时)
  sla_breached_count: number        // SLA超时数量
  avg_response_time_h: number       // 平均响应时间(小时)
  sla_compliance_rate: number       // SLA合规率
  trend_data?: TrendDataPoint[]     // 趋势数据
  type_distribution?: TypeDistribution[] // 类型分布
}

/**
 * 统计筛选条件
 */
export interface StatisticsFilter {
  begin_date?: string
  end_date?: string
  days?: number                     // 最近N天
}

/**
 * 批量操作失败项
 */
export interface BatchFailedItem {
  id: string
  error: string
}

/**
 * 批量操作结果
 */
export interface BatchResult {
  success_count: number
  failed_count: number
  failed_items: BatchFailedItem[]
}

/**
 * 回复投诉请求
 */
export interface ResponseRequest {
  response_content: string
}

/**
 * 批量回复请求
 */
export interface BatchResponseRequest {
  complaint_ids: string[]
  response_content: string
}

/**
 * 批量完成请求
 */
export interface BatchCompleteRequest {
  complaint_ids: string[]
}

/**
 * 分配投诉请求
 */
export interface AssignRequest {
  operator_id: string
}

/**
 * 发起退款请求
 */
export interface RefundRequest {
  order_id: string
}

/**
 * 导出数据响应
 */
export interface ExportResponse {
  headers: string[]
  data: Record<string, unknown>[]
  total: number
  record_count: number
}

/**
 * 快捷回复模板
 */
export interface QuickReply {
  id: string
  title: string
  content: string
  category?: string
  sort_order: number
  is_active: boolean
  use_count?: number
  created_by?: string
  created_at: string
  updated_at: string
}

// ============ API 函数 ============

/**
 * 获取投诉列表
 * GET /api/v1/operator/complaints
 * Requirements: 1.1, 1.2, 1.3, 1.6
 */
export function getComplaintList(params: ComplaintFilter): Promise<ComplaintListResponse> {
  return request.get(COMPLAINT_BASE, { params })
}

/**
 * 获取投诉详情
 * GET /api/v1/operator/complaints/:id
 * Requirements: 2.1
 */
export function getComplaintDetail(id: string): Promise<ComplaintDetail> {
  return request.get(`${COMPLAINT_BASE}/${id}`)
}

/**
 * 获取协商历史
 * GET /api/v1/operator/complaints/:id/history
 * Requirements: 3.1, 3.2, 3.3
 */
export function getNegotiationHistory(id: string): Promise<{ data: NegotiationRecord[] }> {
  return request.get(`${COMPLAINT_BASE}/${id}/history`)
}

/**
 * 回复投诉
 * POST /api/v1/operator/complaints/:id/response
 * Requirements: 4.1, 4.2, 4.3, 4.4
 */
export function responseToComplaint(id: string, data: ResponseRequest): Promise<{ message: string }> {
  return request.post(`${COMPLAINT_BASE}/${id}/response`, data)
}

/**
 * 标记投诉完成
 * POST /api/v1/operator/complaints/:id/complete
 * Requirements: 5.1, 5.2, 5.3
 */
export function completeComplaint(id: string): Promise<{ message: string }> {
  return request.post(`${COMPLAINT_BASE}/${id}/complete`)
}

/**
 * 分配投诉给操作员
 * POST /api/v1/operator/complaints/:id/assign
 * Requirements: 8.4
 */
export function assignComplaint(id: string, data: AssignRequest): Promise<{ message: string }> {
  return request.post(`${COMPLAINT_BASE}/${id}/assign`, data)
}

/**
 * 批量回复投诉
 * POST /api/v1/operator/complaints/batch/response
 * Requirements: 10.1, 10.2, 10.4, 10.5
 */
export function batchResponse(data: BatchResponseRequest): Promise<BatchResult> {
  return request.post(`${COMPLAINT_BASE}/batch/response`, data)
}

/**
 * 批量标记完成
 * POST /api/v1/operator/complaints/batch/complete
 * Requirements: 10.3
 */
export function batchComplete(data: BatchCompleteRequest): Promise<BatchResult> {
  return request.post(`${COMPLAINT_BASE}/batch/complete`, data)
}

/**
 * 获取投诉统计数据
 * GET /api/v1/operator/complaints/statistics
 * Requirements: 6.1, 6.2, 6.4, 6.5
 */
export function getStatistics(params?: StatisticsFilter): Promise<ComplaintStatistics> {
  return request.get(`${COMPLAINT_BASE}/statistics`, { params })
}

/**
 * 导出投诉数据
 * POST /api/v1/operator/complaints/export
 * Requirements: 11.1, 11.2, 11.3, 11.4
 */
export function exportComplaints(filter: ComplaintFilter): Promise<ExportResponse> {
  return request.post(`${COMPLAINT_BASE}/export`, filter)
}

/**
 * 发起退款
 * POST /api/v1/operator/complaints/:id/refund
 * Requirements: 12.1, 12.2, 12.3, 12.4, 12.5
 */
export function initiateRefund(complaintId: string, data: RefundRequest): Promise<{ message: string }> {
  return request.post(`${COMPLAINT_BASE}/${complaintId}/refund`, data)
}

/**
 * 下载投诉图片
 * GET /api/v1/operator/complaints/image
 * Requirements: 2.2, 2.3
 */
export function downloadImage(mediaUrl: string): Promise<Blob> {
  return request.get(`${COMPLAINT_BASE}/image`, {
    params: { media_url: mediaUrl },
    responseType: 'blob'
  })
}

/**
 * 获取未读投诉数量
 * GET /api/v1/operator/complaints/unread-count
 * Requirements: 7.4
 */
export function getUnreadCount(): Promise<{ unread_count: number }> {
  return request.get(`${COMPLAINT_BASE}/unread-count`)
}

/**
 * 标记投诉为已读
 * POST /api/v1/operator/complaints/:id/read
 */
export function markAsRead(id: string): Promise<{ message: string }> {
  return request.post(`${COMPLAINT_BASE}/${id}/read`)
}

// ============ 通知相关类型和API ============

/**
 * 通知类型
 */
export type NotificationType = 'new_complaint' | 'sla_warning' | 'sla_breach'

/**
 * 通知项
 */
export interface ComplaintNotification {
  id: string
  type: NotificationType
  complaint_id: string
  complaint_no: string           // 投诉单号
  title: string
  content: string
  is_read: boolean
  created_at: string
}

/**
 * 通知列表响应
 */
export interface NotificationListResponse {
  total: number
  unread_count: number
  data: ComplaintNotification[]
}

/**
 * 获取通知列表
 * GET /api/v1/operator/complaints/notifications
 * Requirements: 7.1, 7.2, 7.3
 */
export function getNotifications(params?: { page?: number; per_page?: number }): Promise<NotificationListResponse> {
  return request.get(`${COMPLAINT_BASE}/notifications`, { params })
}

/**
 * 标记通知为已读
 * POST /api/v1/operator/complaints/notifications/:id/read
 */
export function markNotificationAsRead(id: string): Promise<{ message: string }> {
  return request.post(`${COMPLAINT_BASE}/notifications/${id}/read`)
}

/**
 * 标记所有通知为已读
 * POST /api/v1/operator/complaints/notifications/read-all
 */
export function markAllNotificationsAsRead(): Promise<{ message: string }> {
  return request.post(`${COMPLAINT_BASE}/notifications/read-all`)
}

/**
 * 通知类型映射
 */
export const NOTIFICATION_TYPE_MAP: Record<NotificationType, { label: string; icon: string; color: string }> = {
  new_complaint: { label: '新投诉', icon: 'Bell', color: '#409eff' },
  sla_warning: { label: 'SLA预警', icon: 'Warning', color: '#e6a23c' },
  sla_breach: { label: 'SLA超时', icon: 'CircleClose', color: '#f56c6c' }
}

/**
 * 获取通知类型标签
 */
export function getNotificationTypeLabel(type: NotificationType): string {
  return NOTIFICATION_TYPE_MAP[type]?.label || type
}

/**
 * 获取通知类型图标
 */
export function getNotificationTypeIcon(type: NotificationType): string {
  return NOTIFICATION_TYPE_MAP[type]?.icon || 'Bell'
}

/**
 * 获取通知类型颜色
 */
export function getNotificationTypeColor(type: NotificationType): string {
  return NOTIFICATION_TYPE_MAP[type]?.color || '#909399'
}

// ============ 状态显示辅助函数 ============

/**
 * 投诉状态映射
 */
export const COMPLAINT_STATUS_MAP: Record<ComplaintState, { label: string; type: string; description: string }> = {
  PENDING: { label: '待处理', type: 'danger', description: '等待商家处理' },
  PROCESSING: { label: '处理中', type: 'warning', description: '商家正在处理' },
  PROCESSED: { label: '已处理', type: 'success', description: '投诉已处理完成' }
}

/**
 * 操作类型映射
 */
export const OPERATION_TYPE_MAP: Record<OperationType, string> = {
  response: '回复投诉',
  complete: '标记完成',
  assign: '分配投诉',
  refund: '发起退款',
  sync: '同步数据',
  read: '标记已读'
}

/**
 * 获取投诉状态标签
 */
export function getComplaintStatusLabel(status: ComplaintState): string {
  return COMPLAINT_STATUS_MAP[status]?.label || status
}

/**
 * 获取投诉状态类型（用于Element Plus Tag组件）
 */
export function getComplaintStatusType(status: ComplaintState): string {
  return COMPLAINT_STATUS_MAP[status]?.type || 'info'
}

/**
 * 获取投诉状态描述
 */
export function getComplaintStatusDescription(status: ComplaintState): string {
  return COMPLAINT_STATUS_MAP[status]?.description || ''
}

/**
 * 获取操作类型标签
 */
export function getOperationTypeLabel(type: OperationType): string {
  return OPERATION_TYPE_MAP[type] || type
}

/**
 * 计算SLA剩余时间
 * @param slaDeadline SLA截止时间
 * @returns 剩余毫秒数，负数表示已超时
 */
export function calculateSLARemaining(slaDeadline: string | undefined): number {
  if (!slaDeadline) return 0
  const deadline = new Date(slaDeadline).getTime()
  const now = Date.now()
  return deadline - now
}

/**
 * 格式化SLA剩余时间
 * @param remainingMs 剩余毫秒数
 * @returns 格式化的时间字符串
 */
export function formatSLARemaining(remainingMs: number): string {
  if (remainingMs <= 0) {
    return '已超时'
  }
  
  const hours = Math.floor(remainingMs / (1000 * 60 * 60))
  const minutes = Math.floor((remainingMs % (1000 * 60 * 60)) / (1000 * 60))
  
  if (hours > 0) {
    return `${hours}小时${minutes}分钟`
  }
  return `${minutes}分钟`
}

/**
 * 获取SLA状态
 * @param slaDeadline SLA截止时间
 * @param slaBreached 是否已超时
 * @returns 状态: 'normal' | 'warning' | 'breached'
 */
export function getSLAStatus(slaDeadline: string | undefined, slaBreached: boolean): 'normal' | 'warning' | 'breached' {
  if (slaBreached) {
    return 'breached'
  }
  
  const remaining = calculateSLARemaining(slaDeadline)
  if (remaining <= 0) {
    return 'breached'
  }
  
  // 4小时 = 4 * 60 * 60 * 1000 = 14400000 毫秒
  if (remaining <= 14400000) {
    return 'warning'
  }
  
  return 'normal'
}

/**
 * 获取SLA状态颜色
 */
export function getSLAStatusColor(status: 'normal' | 'warning' | 'breached'): string {
  switch (status) {
    case 'normal':
      return '#67c23a' // 绿色
    case 'warning':
      return '#e6a23c' // 橙色
    case 'breached':
      return '#f56c6c' // 红色
    default:
      return '#909399' // 灰色
  }
}

/**
 * 检查订单是否可退款
 * @param order 投诉关联订单
 * @returns 是否可退款
 */
export function canRefund(order: ComplaintOrder): boolean {
  // 如果已有退款状态为 completed 或 processing，则不可退款
  if (order.refund_status === 'completed' || order.refund_status === 'processing') {
    return false
  }
  return true
}

/**
 * 获取退款状态标签
 */
export function getRefundStatusLabel(status: string | undefined): string {
  if (!status) return '未退款'
  
  const statusMap: Record<string, string> = {
    pending: '退款待处理',
    processing: '退款处理中',
    completed: '已退款',
    failed: '退款失败',
    cancelled: '退款已取消'
  }
  
  return statusMap[status] || status
}

/**
 * 验证回复内容长度
 * @param content 回复内容
 * @returns 是否有效
 */
export function validateResponseContent(content: string): { valid: boolean; message?: string } {
  if (!content || content.trim().length === 0) {
    return { valid: false, message: '回复内容不能为空' }
  }
  
  if (content.length > 200) {
    return { valid: false, message: '回复内容不能超过200字' }
  }
  
  return { valid: true }
}
