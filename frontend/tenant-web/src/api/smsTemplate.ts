import request from './request'

// API base path
const BASE_PATH = '/operator/sms-templates'
const RECORDS_PATH = '/operator/sms-records'

// Types
export type SmsTemplateType = 'verification' | 'notification' | 'marketing' | 'order'
export type SmsTemplateStatus = 'enabled' | 'disabled' | 'pending'

export interface SmsTemplate {
  id: string
  tenant_id: string
  name: string
  code: string
  type: SmsTemplateType
  content: string
  variables: string[]
  status: SmsTemplateStatus
  sign_name: string
  description?: string
  send_count: number
  created_at: string
  updated_at: string
}

export interface CreateSmsTemplateRequest {
  name: string
  code: string
  type: SmsTemplateType
  content: string
  variables?: string[]
  sign_name: string
  description?: string
}

export interface UpdateSmsTemplateRequest {
  name?: string
  code?: string
  type?: SmsTemplateType
  content?: string
  variables?: string[]
  sign_name?: string
  description?: string
  status?: SmsTemplateStatus
}

export interface SmsTemplateFilter {
  type?: SmsTemplateType
  status?: SmsTemplateStatus
  keyword?: string
  page?: number
  per_page?: number
}

export interface SmsTemplateListResponse {
  total: number
  page: number
  per_page: number
  data: SmsTemplate[]
}


// SMS Send Record
export interface SmsSendRecord {
  id: string
  tenant_id: string
  template_id: string
  template_name: string
  template_code: string
  phone: string
  content: string
  variables: Record<string, string>
  status: 'pending' | 'success' | 'failed'
  error_message?: string
  sent_at?: string
  created_at: string
}

export interface SmsSendRecordFilter {
  template_id?: string
  phone?: string
  status?: string
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface SmsSendRecordListResponse {
  total: number
  page: number
  per_page: number
  data: SmsSendRecord[]
}

export interface SmsStatistics {
  total_templates: number
  enabled_templates: number
  total_sent: number
  success_sent: number
  failed_sent: number
  today_sent: number
}

// API functions

/**
 * Get SMS template list
 */
export function getSmsTemplateList(params: SmsTemplateFilter): Promise<SmsTemplateListResponse> {
  return request.get(BASE_PATH, { params })
}

/**
 * Get SMS template by ID
 */
export function getSmsTemplate(id: string): Promise<SmsTemplate> {
  return request.get(`${BASE_PATH}/${id}`)
}

/**
 * Create SMS template
 */
export function createSmsTemplate(data: CreateSmsTemplateRequest): Promise<SmsTemplate> {
  return request.post(BASE_PATH, data)
}

/**
 * Update SMS template
 */
export function updateSmsTemplate(id: string, data: UpdateSmsTemplateRequest): Promise<SmsTemplate> {
  return request.put(`${BASE_PATH}/${id}`, data)
}

/**
 * Delete SMS template
 */
export function deleteSmsTemplate(id: string): Promise<void> {
  return request.delete(`${BASE_PATH}/${id}`)
}

/**
 * Toggle SMS template status
 */
export function toggleSmsTemplateStatus(id: string): Promise<SmsTemplate> {
  return request.post(`${BASE_PATH}/${id}/toggle-status`)
}

/**
 * Get SMS send records
 */
export function getSmsSendRecords(params: SmsSendRecordFilter): Promise<SmsSendRecordListResponse> {
  return request.get(RECORDS_PATH, { params })
}

/**
 * Get SMS statistics
 */
export function getSmsStatistics(): Promise<SmsStatistics> {
  return request.get(`${BASE_PATH}/statistics`)
}

// Display helpers
export const SMS_TEMPLATE_TYPE_MAP: Record<SmsTemplateType, { label: string; color: string }> = {
  verification: { label: '验证码', color: '#409EFF' },
  notification: { label: '通知', color: '#67C23A' },
  marketing: { label: '营销', color: '#E6A23C' },
  order: { label: '订单', color: '#909399' }
}

export const SMS_TEMPLATE_STATUS_MAP: Record<SmsTemplateStatus, { label: string; type: string }> = {
  enabled: { label: '已启用', type: 'success' },
  disabled: { label: '已禁用', type: 'info' },
  pending: { label: '待审核', type: 'warning' }
}

export const SMS_RECORD_STATUS_MAP: Record<string, { label: string; type: string }> = {
  pending: { label: '发送中', type: 'warning' },
  success: { label: '发送成功', type: 'success' },
  failed: { label: '发送失败', type: 'danger' }
}

export function getTypeLabel(type: SmsTemplateType): string {
  return SMS_TEMPLATE_TYPE_MAP[type]?.label || type
}

export function getTypeColor(type: SmsTemplateType): string {
  return SMS_TEMPLATE_TYPE_MAP[type]?.color || '#909399'
}

export function getStatusLabel(status: SmsTemplateStatus): string {
  return SMS_TEMPLATE_STATUS_MAP[status]?.label || status
}

export function getStatusType(status: SmsTemplateStatus): string {
  return SMS_TEMPLATE_STATUS_MAP[status]?.type || 'info'
}

export function getRecordStatusLabel(status: string): string {
  return SMS_RECORD_STATUS_MAP[status]?.label || status
}

export function getRecordStatusType(status: string): string {
  return SMS_RECORD_STATUS_MAP[status]?.type || 'info'
}
