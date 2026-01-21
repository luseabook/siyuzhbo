import request from './request'

// Types
export type RedPacketType = 'random' | 'fixed'
export type RedPacketStatus = 'pending' | 'sent' | 'finished' | 'expired'
export type CashoutType = 'balance' | 'wechat'

export interface RedPacket {
  id: string
  tenant_id?: string
  name: string
  type: RedPacketType
  cashout_type: CashoutType
  total_amount: number
  total_num: number
  remain_num: number
  remain_amount: number
  min_amount?: number
  max_amount?: number
  fixed_amount?: number
  expire_minutes: number
  status: RedPacketStatus
  room_id?: string
  room_name?: string
  sent_at?: string
  scheduled_at?: string
  created_at: string
  updated_at: string
}

export interface RedPacketRecord {
  id: string
  red_packet_id: string
  red_packet_name: string
  user_id: string
  user_name: string
  user_avatar?: string
  amount: number
  room_id: string
  room_name?: string
  claimed_at: string
  created_at: string
}

export interface CreateRedPacketRequest {
  name: string
  type: RedPacketType
  cashout_type?: CashoutType
  total_amount: number
  total_num: number
  min_amount?: number
  max_amount?: number
  fixed_amount?: number
  expire_minutes: number
}

export interface UpdateRedPacketRequest {
  name?: string
  total_amount?: number
  total_num?: number
  min_amount?: number
  max_amount?: number
  fixed_amount?: number
  expire_minutes?: number
}

export interface RedPacketFilter {
  status?: RedPacketStatus
  room_id?: string
  start_date?: string
  end_date?: string
  page?: number
  per_page?: number
}

export interface RedPacketListResponse {
  total: number
  page: number
  per_page: number
  data: RedPacket[]
}

export interface RedPacketRecordFilter {
  red_packet_id?: string
  room_id?: string
  user_id?: string
  page?: number
  per_page?: number
}

export interface RedPacketRecordListResponse {
  total: number
  page: number
  per_page: number
  data: RedPacketRecord[]
}

export interface RedPacketStatistics {
  total_red_packets: number
  total_amount: number
  total_claimed: number
  total_claimed_amount: number
  pending_count: number
  sent_count: number
  finished_count: number
  expired_count: number
}

// API functions

/**
 * Get red packets list
 * GET /api/v1/operator/red-packets
 */
export function getRedPackets(filter?: RedPacketFilter): Promise<RedPacketListResponse> {
  return request.get('/operator/red-packets', { params: filter })
}

/**
 * Get red packet by ID
 * GET /api/v1/operator/red-packets/:id
 */
export function getRedPacket(id: string): Promise<RedPacket> {
  return request.get(`/operator/red-packets/${id}`)
}

/**
 * Create a new red packet
 * POST /api/v1/operator/red-packets
 */
export function createRedPacket(data: CreateRedPacketRequest): Promise<RedPacket> {
  return request.post('/operator/red-packets', data)
}

/**
 * Update a red packet
 * PUT /api/v1/operator/red-packets/:id
 */
export function updateRedPacket(id: string, data: UpdateRedPacketRequest): Promise<RedPacket> {
  return request.put(`/operator/red-packets/${id}`, data)
}

/**
 * Delete a red packet
 * DELETE /api/v1/operator/red-packets/:id
 */
export function deleteRedPacket(id: string): Promise<void> {
  return request.delete(`/operator/red-packets/${id}`)
}

/**
 * Send red packet to a room
 * POST /api/v1/operator/rooms/:roomId/red-packets/:id/send
 */
export function sendRedPacket(roomId: string, redPacketId: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/red-packets/${redPacketId}/send`)
}

/**
 * Schedule red packet sending
 * POST /api/v1/operator/rooms/:roomId/red-packets/:id/schedule
 */
export function scheduleRedPacket(roomId: string, redPacketId: string, scheduledAt: string): Promise<void> {
  return request.post(`/operator/rooms/${roomId}/red-packets/${redPacketId}/schedule`, { scheduled_at: scheduledAt })
}

/**
 * Get red packet claim records
 * GET /api/v1/operator/red-packets/:id/records
 */
export function getRedPacketRecords(id: string, filter?: RedPacketRecordFilter): Promise<RedPacketRecordListResponse> {
  return request.get(`/operator/red-packets/${id}/records`, { params: filter })
}

/**
 * Get red packet statistics
 * GET /api/v1/operator/red-packets/statistics
 */
export function getRedPacketStatistics(): Promise<RedPacketStatistics> {
  return request.get('/operator/red-packets/statistics')
}
