import request from './request'

// API base path
const BASE_PATH = '/operator/site-messages'

// Types
export type SiteMessageType = 'system' | 'promotion' | 'order' | 'activity'
export type SiteMessageStatus = 'draft' | 'sent' | 'scheduled'
export type SiteMessageTargetType = 'all' | 'selected' | 'level' | 'tag'

export interface SiteMessage {
  id: string
  tenant_id: string
  title: string
  content: string
  type: SiteMessageType
  status: SiteMessageStatus
  target_type: SiteMessageTargetType
  target_ids?: string[]
  target_level?: string
  target_tag_id?: string
  cover_image?: string
  link_url?: string
  link_type?: string
  scheduled_at?: string
  sent_at?: string
  sent_count: number
  read_count: number
  created_by?: string
  created_at: string
  updated_at: string
}

export interface CreateSiteMessageRequest {
  title: string
  content: string
  type: SiteMessageType
  target_type: SiteMessageTargetType
  target_ids?: string[]
  target_level?: string
  target_tag_id?: string
  cover_image?: string
  link_url?: string
  link_type?: string
  scheduled_at?: string
  send_now?: boolean
}

export interface UpdateSiteMessageRequest {
  title?: string
  content?: string
  type?: SiteMessageType
  target_type?: SiteMessageTargetType
  target_ids?: string[]
  target_level?: string
  target_tag_id?: string
  cover_image?: string
  link_url?: string
  link_type?: string
  scheduled_at?: string
}

export interface SendSiteMessageRequest {
  scheduled_at?: string
}

export interface SiteMessageFilter {
  type?: SiteMessageType
  status?: SiteMessageStatus
  keyword?: string
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface SiteMessageListResponse {
  total: number
  page: number
  per_page: number
  data: SiteMessage[]
}

export interface SiteMessageRecord {
  id: string
  message_id: string
  member_id: string
  is_read: boolean
  read_at?: string
  created_at: string
  member_nickname?: string
  member_avatar?: string
  member_phone?: string
}

export interface SiteMessageRecordListResponse {
  total: number
  page: number
  per_page: number
  data: SiteMessageRecord[]
}

export interface SiteMessageStatistics {
  total_messages: number
  sent_messages: number
  draft_messages: number
  scheduled_messages: number
  total_sent_count: number
  total_read_count: number
}

// API functions

/**
 * Get site message list
 */
export function getSiteMessageList(params: SiteMessageFilter): Promise<SiteMessageListResponse> {
  return request.get(BASE_PATH, { params })
}

/**
 * Get site message by ID
 */
export function getSiteMessage(id: string): Promise<SiteMessage> {
  return request.get(`${BASE_PATH}/${id}`)
}

/**
 * Create site message
 */
export function createSiteMessage(data: CreateSiteMessageRequest): Promise<SiteMessage> {
  return request.post(BASE_PATH, data)
}

/**
 * Update site message
 */
export function updateSiteMessage(id: string, data: UpdateSiteMessageRequest): Promise<SiteMessage> {
  return request.put(`${BASE_PATH}/${id}`, data)
}

/**
 * Delete site message
 */
export function deleteSiteMessage(id: string): Promise<void> {
  return request.delete(`${BASE_PATH}/${id}`)
}

/**
 * Send site message
 */
export function sendSiteMessage(id: string, data?: SendSiteMessageRequest): Promise<SiteMessage> {
  return request.post(`${BASE_PATH}/${id}/send`, data || {})
}

/**
 * Get site message records
 */
export function getSiteMessageRecords(id: string, params?: { is_read?: boolean; page?: number; per_page?: number }): Promise<SiteMessageRecordListResponse> {
  return request.get(`${BASE_PATH}/${id}/records`, { params })
}

/**
 * Get site message statistics
 */
export function getSiteMessageStatistics(): Promise<SiteMessageStatistics> {
  return request.get(`${BASE_PATH}/statistics`)
}

// Display helpers
export const MESSAGE_TYPE_MAP: Record<SiteMessageType, { label: string; color: string }> = {
  system: { label: '系统通知', color: '#409EFF' },
  promotion: { label: '促销通知', color: '#E6A23C' },
  order: { label: '订单通知', color: '#67C23A' },
  activity: { label: '活动通知', color: '#F56C6C' }
}

export const MESSAGE_STATUS_MAP: Record<SiteMessageStatus, { label: string; type: string }> = {
  draft: { label: '草稿', type: 'info' },
  sent: { label: '已发送', type: 'success' },
  scheduled: { label: '定时发送', type: 'warning' }
}

export const TARGET_TYPE_MAP: Record<SiteMessageTargetType, string> = {
  all: '全部用户',
  selected: '指定用户',
  level: '按等级',
  tag: '按标签'
}

export function getTypeLabel(type: SiteMessageType): string {
  return MESSAGE_TYPE_MAP[type]?.label || type
}

export function getTypeColor(type: SiteMessageType): string {
  return MESSAGE_TYPE_MAP[type]?.color || '#909399'
}

export function getStatusLabel(status: SiteMessageStatus): string {
  return MESSAGE_STATUS_MAP[status]?.label || status
}

export function getStatusType(status: SiteMessageStatus): string {
  return MESSAGE_STATUS_MAP[status]?.type || 'info'
}

export function getTargetTypeLabel(targetType: SiteMessageTargetType): string {
  return TARGET_TYPE_MAP[targetType] || targetType
}
