import { get, post } from '../utils/request'

// Types
export type SessionStatus = 'waiting' | 'active' | 'closed'
export type MessageType = 'text' | 'image' | 'product' | 'order' | 'system'
export type SenderType = 'user' | 'staff' | 'system'

export interface ServiceSession {
  id: string
  user_id: string
  staff_id?: string
  staff_name?: string
  staff_avatar?: string
  status: SessionStatus
  last_message?: string
  last_message_at?: string
  unread_count: number
  created_at: string
}

export interface ChatMessage {
  id: string
  session_id: string
  sender_type: SenderType
  sender_id: string
  sender_name: string
  sender_avatar: string
  message_type: MessageType
  content: string
  extra_data?: ProductCardData | OrderCardData | null
  is_read: boolean
  created_at: string
}

export interface ProductCardData {
  product_id: string
  product_name: string
  product_image: string
  product_price: number
}

export interface OrderCardData {
  order_id: string
  order_no: string
  order_status: string
  order_amount: number
  product_name: string
  product_image: string
}

export interface SendMessageRequest {
  message_type: MessageType
  content: string
  extra_data?: ProductCardData | OrderCardData | null
}

// API functions

/**
 * Create or get existing session
 * POST /customer-service/sessions
 */
export function createSession(source?: string): Promise<ServiceSession> {
  return post('/customer-service/sessions', { source: source || 'h5' })
}

/**
 * Get current active session
 * GET /customer-service/sessions/current
 */
export function getCurrentSession(): Promise<ServiceSession | null> {
  return get('/customer-service/sessions/current')
}

/**
 * Get session messages
 * GET /customer-service/sessions/:id/messages
 */
export function getSessionMessages(sessionId: string, params?: { page?: number; per_page?: number }): Promise<{
  total: number
  page: number
  per_page: number
  data: ChatMessage[]
}> {
  return get(`/customer-service/sessions/${sessionId}/messages`, params)
}

/**
 * Send a message
 * POST /customer-service/sessions/:id/messages
 */
export function sendMessage(sessionId: string, data: SendMessageRequest): Promise<ChatMessage> {
  return post(`/customer-service/sessions/${sessionId}/messages`, data)
}

/**
 * Mark messages as read
 * POST /customer-service/sessions/:id/read
 */
export function markMessagesAsRead(sessionId: string): Promise<{ message: string }> {
  return post(`/customer-service/sessions/${sessionId}/read`)
}

/**
 * Close session (end chat)
 * POST /customer-service/sessions/:id/close
 */
export function closeSession(sessionId: string): Promise<ServiceSession> {
  return post(`/customer-service/sessions/${sessionId}/close`)
}

/**
 * Rate session
 * POST /customer-service/sessions/:id/rate
 */
export function rateSession(sessionId: string, rating: number, comment?: string): Promise<ServiceSession> {
  return post(`/customer-service/sessions/${sessionId}/rate`, { rating, comment })
}

// Helper functions
export function getSessionStatusLabel(status: SessionStatus): string {
  const labels: Record<SessionStatus, string> = {
    waiting: '等待接入',
    active: '服务中',
    closed: '已结束'
  }
  return labels[status] || status
}

export function formatMessageTime(dateStr: string): string {
  const date = new Date(dateStr)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  
  // Today
  if (date.toDateString() === now.toDateString()) {
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }
  
  // Yesterday
  const yesterday = new Date(now)
  yesterday.setDate(yesterday.getDate() - 1)
  if (date.toDateString() === yesterday.toDateString()) {
    return '昨天 ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }
  
  // This year
  if (date.getFullYear() === now.getFullYear()) {
    return date.toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit' }) + ' ' +
           date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }
  
  // Other years
  return date.toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' }) + ' ' +
         date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}
