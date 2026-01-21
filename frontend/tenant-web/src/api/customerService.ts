import request from './request'

// Types
export type SessionStatus = 'waiting' | 'active' | 'closed'
export type StaffStatus = 'online' | 'busy' | 'offline'
export type MessageType = 'text' | 'image' | 'product' | 'order' | 'file' | 'system'
export type SenderType = 'user' | 'staff' | 'system'

export interface ServiceSession {
  id: string
  tenant_id: string
  user_id: string
  user_name: string
  user_phone: string
  user_avatar: string
  staff_id?: string
  staff_name?: string
  staff_avatar?: string
  status: SessionStatus
  source: string
  last_message?: string
  last_message_at?: string
  unread_count: number
  user_unread_count: number
  started_at?: string
  ended_at?: string
  rating?: number
  rating_comment?: string
  created_at: string
  updated_at: string
}

export interface ChatMessage {
  id: string
  tenant_id: string
  session_id: string
  sender_type: SenderType
  sender_id: string
  sender_name: string
  sender_avatar: string
  message_type: MessageType
  content: string
  extra_data?: ProductCardData | OrderCardData | null
  is_read: boolean
  read_at?: string
  created_at: string
}

export interface ProductCardData {
  product_id: string
  product_name: string
  product_image: string
  product_price: number
  product_url?: string
}

export interface OrderCardData {
  order_id: string
  order_no: string
  order_status: string
  order_amount: number
  product_name: string
  product_image: string
}

export interface ServiceStaff {
  id: string
  tenant_id: string
  admin_id: string
  name: string
  avatar: string
  status: StaffStatus
  max_sessions: number
  current_sessions: number
  total_sessions: number
  avg_rating: number
  total_ratings: number
  is_enabled: boolean
  last_online_at?: string
  created_at: string
  updated_at: string
}

export interface QuickReply {
  id: string
  tenant_id: string
  category: string
  title: string
  content: string
  sort_order: number
  is_enabled: boolean
  created_at: string
  updated_at: string
}

export interface ServiceStatistics {
  total_sessions: number
  waiting_sessions: number
  active_sessions: number
  closed_sessions: number
  today_sessions: number
  total_messages: number
  today_messages: number
  online_staff: number
  total_staff: number
  avg_response_time: number
  avg_session_rating: number
  total_rated_sessions: number
}

// Filter types
export interface SessionFilter {
  user_id?: string
  staff_id?: string
  status?: SessionStatus
  source?: string
  keyword?: string
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface MessageFilter {
  session_id?: string
  sender_type?: SenderType
  message_type?: MessageType
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface StaffFilter {
  status?: StaffStatus
  is_enabled?: boolean
  keyword?: string
  page?: number
  per_page?: number
}

// Response types
export interface SessionListResponse {
  total: number
  page: number
  per_page: number
  data: ServiceSession[]
}

export interface MessageListResponse {
  total: number
  page: number
  per_page: number
  data: ChatMessage[]
}

export interface StaffListResponse {
  total: number
  page: number
  per_page: number
  data: ServiceStaff[]
}

export interface QuickReplyListResponse {
  total: number
  page: number
  per_page: number
  data: QuickReply[]
}

// Request types
export interface SendMessageRequest {
  message_type: MessageType
  content: string
  extra_data?: ProductCardData | OrderCardData | null
}

export interface CreateStaffRequest {
  admin_id: string
  name: string
  avatar?: string
  max_sessions?: number
}

export interface UpdateStaffRequest {
  name?: string
  avatar?: string
  max_sessions?: number
  is_enabled?: boolean
}

export interface UpdateStaffStatusRequest {
  status: StaffStatus
}

export interface CreateQuickReplyRequest {
  category?: string
  title: string
  content: string
  sort_order?: number
}

export interface UpdateQuickReplyRequest {
  category?: string
  title?: string
  content?: string
  sort_order?: number
  is_enabled?: boolean
}

export interface TransferSessionRequest {
  to_staff_id: string
  reason?: string
}

// Helper functions
export function getSessionStatusLabel(status: SessionStatus): string {
  const labels: Record<SessionStatus, string> = {
    waiting: '等待接入',
    active: '进行中',
    closed: '已结束'
  }
  return labels[status] || status
}

export function getSessionStatusType(status: SessionStatus): 'warning' | 'success' | 'info' {
  const types: Record<SessionStatus, 'warning' | 'success' | 'info'> = {
    waiting: 'warning',
    active: 'success',
    closed: 'info'
  }
  return types[status] || 'info'
}

export function getStaffStatusLabel(status: StaffStatus): string {
  const labels: Record<StaffStatus, string> = {
    online: '在线',
    busy: '忙碌',
    offline: '离线'
  }
  return labels[status] || status
}

export function getStaffStatusType(status: StaffStatus): 'success' | 'warning' | 'info' {
  const types: Record<StaffStatus, 'success' | 'warning' | 'info'> = {
    online: 'success',
    busy: 'warning',
    offline: 'info'
  }
  return types[status] || 'info'
}

export function getMessageTypeLabel(type: MessageType): string {
  const labels: Record<MessageType, string> = {
    text: '文本',
    image: '图片',
    product: '商品',
    order: '订单',
    file: '文件',
    system: '系统消息'
  }
  return labels[type] || type
}

// ==================== Session APIs ====================

/**
 * Get session list
 * GET /api/v1/operator/customer-service/sessions
 */
export function getSessionList(params: SessionFilter): Promise<SessionListResponse> {
  return request.get('/operator/customer-service/sessions', { params })
}

/**
 * Get session by ID
 * GET /api/v1/operator/customer-service/sessions/:id
 */
export function getSessionById(id: string): Promise<ServiceSession> {
  return request.get(`/operator/customer-service/sessions/${id}`)
}

/**
 * Accept a session
 * POST /api/v1/operator/customer-service/sessions/:id/accept
 */
export function acceptSession(id: string): Promise<ServiceSession> {
  return request.post(`/operator/customer-service/sessions/${id}/accept`)
}

/**
 * Close a session
 * POST /api/v1/operator/customer-service/sessions/:id/close
 */
export function closeSession(id: string): Promise<ServiceSession> {
  return request.post(`/operator/customer-service/sessions/${id}/close`)
}

/**
 * Transfer a session
 * POST /api/v1/operator/customer-service/sessions/:id/transfer
 */
export function transferSession(id: string, data: TransferSessionRequest): Promise<ServiceSession> {
  return request.post(`/operator/customer-service/sessions/${id}/transfer`, data)
}

// ==================== Message APIs ====================

/**
 * Get messages for a session
 * GET /api/v1/operator/customer-service/sessions/:id/messages
 */
export function getSessionMessages(sessionId: string, params?: MessageFilter): Promise<MessageListResponse> {
  return request.get(`/operator/customer-service/sessions/${sessionId}/messages`, { params })
}

/**
 * Send a message
 * POST /api/v1/operator/customer-service/sessions/:id/messages
 */
export function sendMessage(sessionId: string, data: SendMessageRequest): Promise<ChatMessage> {
  return request.post(`/operator/customer-service/sessions/${sessionId}/messages`, data)
}

/**
 * Mark messages as read
 * POST /api/v1/operator/customer-service/sessions/:id/read
 */
export function markMessagesAsRead(sessionId: string): Promise<{ message: string }> {
  return request.post(`/operator/customer-service/sessions/${sessionId}/read`)
}

// ==================== Staff APIs ====================

/**
 * Get staff list
 * GET /api/v1/operator/customer-service/staff
 */
export function getStaffList(params?: StaffFilter): Promise<StaffListResponse> {
  return request.get('/operator/customer-service/staff', { params })
}

/**
 * Get online staff list
 * GET /api/v1/operator/customer-service/staff/online
 */
export function getOnlineStaffList(): Promise<StaffListResponse> {
  return request.get('/operator/customer-service/staff/online')
}

/**
 * Get my staff info
 * GET /api/v1/operator/customer-service/staff/me
 */
export function getMyStaffInfo(): Promise<ServiceStaff> {
  return request.get('/operator/customer-service/staff/me')
}

/**
 * Get staff by ID
 * GET /api/v1/operator/customer-service/staff/:id
 */
export function getStaffById(id: string): Promise<ServiceStaff> {
  return request.get(`/operator/customer-service/staff/${id}`)
}

/**
 * Create staff
 * POST /api/v1/operator/customer-service/staff
 */
export function createStaff(data: CreateStaffRequest): Promise<ServiceStaff> {
  return request.post('/operator/customer-service/staff', data)
}

/**
 * Update staff
 * PUT /api/v1/operator/customer-service/staff/:id
 */
export function updateStaff(id: string, data: UpdateStaffRequest): Promise<ServiceStaff> {
  return request.put(`/operator/customer-service/staff/${id}`, data)
}

/**
 * Update staff status
 * PUT /api/v1/operator/customer-service/staff/:id/status
 */
export function updateStaffStatus(id: string, data: UpdateStaffStatusRequest): Promise<ServiceStaff> {
  return request.put(`/operator/customer-service/staff/${id}/status`, data)
}

/**
 * Delete staff
 * DELETE /api/v1/operator/customer-service/staff/:id
 */
export function deleteStaff(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/customer-service/staff/${id}`)
}

// ==================== Quick Reply APIs ====================

/**
 * Get quick reply list
 * GET /api/v1/operator/customer-service/quick-replies
 */
export function getQuickReplyList(params?: { category?: string; enabled_only?: boolean; page?: number; per_page?: number }): Promise<QuickReplyListResponse> {
  return request.get('/operator/customer-service/quick-replies', { params })
}

/**
 * Get quick reply by ID
 * GET /api/v1/operator/customer-service/quick-replies/:id
 */
export function getQuickReplyById(id: string): Promise<QuickReply> {
  return request.get(`/operator/customer-service/quick-replies/${id}`)
}

/**
 * Create quick reply
 * POST /api/v1/operator/customer-service/quick-replies
 */
export function createQuickReply(data: CreateQuickReplyRequest): Promise<QuickReply> {
  return request.post('/operator/customer-service/quick-replies', data)
}

/**
 * Update quick reply
 * PUT /api/v1/operator/customer-service/quick-replies/:id
 */
export function updateQuickReply(id: string, data: UpdateQuickReplyRequest): Promise<QuickReply> {
  return request.put(`/operator/customer-service/quick-replies/${id}`, data)
}

/**
 * Delete quick reply
 * DELETE /api/v1/operator/customer-service/quick-replies/:id
 */
export function deleteQuickReply(id: string): Promise<{ message: string }> {
  return request.delete(`/operator/customer-service/quick-replies/${id}`)
}

// ==================== Statistics APIs ====================

/**
 * Get customer service statistics
 * GET /api/v1/operator/customer-service/statistics
 */
export function getServiceStatistics(): Promise<ServiceStatistics> {
  return request.get('/operator/customer-service/statistics')
}
