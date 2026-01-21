import { get, post } from '../utils/request'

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

export interface CreateFeedbackRequest {
  type: FeedbackType
  title?: string
  content: string
  images?: string[]
  contact?: string
}

export interface FeedbackListResponse {
  total: number
  page: number
  per_page: number
  data: UserFeedback[]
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

export function getFeedbackStatusLabel(status: FeedbackStatus): string {
  const labels: Record<FeedbackStatus, string> = {
    pending: '待处理',
    processing: '处理中',
    replied: '已回复',
    closed: '已关闭'
  }
  return labels[status] || status
}

// API functions

/**
 * Submit feedback (user side)
 * POST /api/v1/user/feedbacks
 */
export function submitFeedback(data: CreateFeedbackRequest): Promise<UserFeedback> {
  return post('/feedbacks', data)
}

/**
 * Get user's feedback list
 * GET /api/v1/user/feedbacks
 */
export function getMyFeedbackList(params?: { page?: number; per_page?: number }): Promise<FeedbackListResponse> {
  return get('/feedbacks', params)
}

/**
 * Get feedback detail by ID
 * GET /api/v1/user/feedbacks/:id
 */
export function getFeedbackDetail(id: string): Promise<UserFeedback> {
  return get(`/feedbacks/${id}`)
}
