import request from './request'

// Types
export type FeedbackType = 'suggestion' | 'bug' | 'complaint' | 'other'
export type FeedbackStatus = 'pending' | 'processing' | 'replied' | 'closed'

export interface UserFeedback {
  id: string
  tenant_id: string
  user_id: string
  user_name: string
  user_phone: string
  user_avatar: string
  type: FeedbackType
  title: string
  content: string
  images: string[]
  contact: string
  status: FeedbackStatus
  reply_content?: string
  reply_admin_id?: string
  reply_admin_name?: string
  replied_at?: string
  created_at: string
  updated_at: string
}

export interface FeedbackFilter {
  user_id?: string
  type?: FeedbackType
  status?: FeedbackStatus
  keyword?: string
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface FeedbackListResponse {
  total: number
  page: number
  per_page: number
  data: UserFeedback[]
}

export interface FeedbackStatistics {
  total_feedbacks: number
  pending_feedbacks: number
  processing_feedbacks: number
  replied_feedbacks: number
  closed_feedbacks: number
  today_feedbacks: number
  suggestion_count: number
  bug_count: number
  complaint_count: number
  other_count: number
}

export interface ReplyFeedbackRequest {
  reply_content: string
}

export interface UpdateFeedbackStatusRequest {
  status: FeedbackStatus
}

// Helper functions
export function getFeedbackTypeLabel(type: FeedbackType): string {
  const labels: Record<FeedbackType, string> = {
    suggestion: '建议',
    bug: 'Bug反馈',
    complaint: '投诉',
    other: '其他'
  }
  return labels[type] || type
}

export function getFeedbackTypeColor(type: FeedbackType): string {
  const colors: Record<FeedbackType, string> = {
    suggestion: '#67c23a',
    bug: '#f56c6c',
    complaint: '#e6a23c',
    other: '#909399'
  }
  return colors[type] || '#909399'
}

export function getFeedbackStatusLabel(status: FeedbackStatus): string {
  const labels: Record<FeedbackStatus, string> = {
    pending: '待处理',
    processing: '处理中',
    replied: '已回复',
    closed: '已关闭'
  }
  return labels[status] || status
}

export function getFeedbackStatusType(status: FeedbackStatus): 'info' | 'warning' | 'success' | 'danger' {
  const types: Record<FeedbackStatus, 'info' | 'warning' | 'success' | 'danger'> = {
    pending: 'warning',
    processing: 'info',
    replied: 'success',
    closed: 'danger'
  }
  return types[status] || 'info'
}

// API functions

/**
 * Get feedback list
 * GET /api/v1/operator/feedbacks
 */
export function getFeedbackList(params: FeedbackFilter): Promise<FeedbackListResponse> {
  return request.get('/operator/feedbacks', { params })
}

/**
 * Get feedback by ID
 * GET /api/v1/operator/feedbacks/:id
 */
export function getFeedbackById(id: string): Promise<UserFeedback> {
  return request.get(`/operator/feedbacks/${id}`)
}

/**
 * Reply to feedback
 * POST /api/v1/operator/feedbacks/:id/reply
 */
export function replyFeedback(id: string, data: ReplyFeedbackRequest): Promise<UserFeedback> {
  return request.post(`/operator/feedbacks/${id}/reply`, data)
}

/**
 * Update feedback status
 * PUT /api/v1/operator/feedbacks/:id/status
 */
export function updateFeedbackStatus(id: string, data: UpdateFeedbackStatusRequest): Promise<UserFeedback> {
  return request.put(`/operator/feedbacks/${id}/status`, data)
}

/**
 * Delete feedback
 * DELETE /api/v1/operator/feedbacks/:id
 */
export function deleteFeedback(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/feedbacks/${id}`)
}

/**
 * Get feedback statistics
 * GET /api/v1/operator/feedbacks/statistics
 */
export function getFeedbackStatistics(): Promise<FeedbackStatistics> {
  return request.get('/operator/feedbacks/statistics')
}
