/**
 * RTC (连麦) API - 主播端
 * 
 * 功能：
 * - 连麦功能开关
 * - 邀请码管理
 * - 连麦申请处理
 * - 参与者管理
 * 
 * Requirements: 1.1, 2.1, 3.1, 4.1
 */

import request from './request'

// ========== Types ==========

export type RTCSessionType = 'one_to_one' | 'multi'
export type RTCSessionStatus = 'waiting' | 'active' | 'ended'
export type RTCParticipantRole = 'anchor' | 'guest'
export type RTCParticipantStatus = 'invited' | 'requesting' | 'connected' | 'disconnected'
export type RTCRequestStatus = 'pending' | 'approved' | 'rejected' | 'cancelled' | 'expired'

// RTC Session
export interface RTCSession {
  id: string
  tenant_id: string
  room_id: string
  session_type: RTCSessionType
  max_participants: number
  status: RTCSessionStatus
  anchor_user_id: string
  anchor_stream_id?: string
  invite_code?: string
  invite_code_expires_at?: string
  started_at?: string
  ended_at?: string
  created_at: string
  updated_at: string
}

// RTC Participant
export interface RTCParticipant {
  id: string
  session_id: string
  user_id: string
  role: RTCParticipantRole
  stream_id?: string
  status: RTCParticipantStatus
  video_enabled: boolean
  audio_enabled: boolean
  joined_at?: string
  left_at?: string
  nickname?: string
  avatar?: string
}

// RTC Request
export interface RTCRequest {
  id: string
  tenant_id: string
  room_id: string
  user_id: string
  request_type: 'apply' | 'invite'
  invite_code?: string
  status: RTCRequestStatus
  processed_by?: string
  processed_at?: string
  reject_reason?: string
  expires_at?: string
  created_at: string
  nickname?: string
  avatar?: string
}

// ========== Request Types ==========

export interface EnableRTCRequest {
  session_type: RTCSessionType
  max_participants?: number
}

export interface ProcessRequestRequest {
  action: 'approve' | 'reject'
  reject_reason?: string
}

export interface KickUserRequest {
  user_id: string
}

export interface MuteUserRequest {
  user_id: string
  mute: boolean
}

// ========== Response Types ==========

export interface EnableRTCResponse {
  message: string
  session: RTCSession
}

export interface InviteCodeResponse {
  invite_code: string
  expires_at: string
  qr_code_url?: string
}

export interface RTCStatusResponse {
  enabled: boolean
  session_id?: string
  session_type?: RTCSessionType
  status?: RTCSessionStatus
  participants?: RTCParticipant[]
  pending_count: number
  invite_code?: string
  expires_at?: string
}

export interface RTCRequestListResponse {
  total: number
  data: RTCRequest[]
}

export interface RTCTokenResponse {
  token: string
  channel_id: string
  user_id: string
  app_id: string
  expires_at: number
}

export interface ProcessRequestResponse {
  message: string
  action: string
  token_info?: RTCTokenResponse
}

// ========== API Functions ==========

/**
 * 开启连麦功能
 * POST /api/v1/operator/rooms/:id/rtc/enable
 * Requirements 1.1, 1.3, 1.4, 1.5
 */
export function enableRTC(roomId: string, data: EnableRTCRequest): Promise<EnableRTCResponse> {
  return request.post(`/operator/rooms/${roomId}/rtc/enable`, data)
}

/**
 * 关闭连麦功能
 * POST /api/v1/operator/rooms/:id/rtc/disable
 * Requirements 1.2
 */
export function disableRTC(roomId: string): Promise<{ message: string }> {
  return request.post(`/operator/rooms/${roomId}/rtc/disable`)
}

/**
 * 生成邀请码
 * POST /api/v1/operator/rooms/:id/rtc/invite-code
 * Requirements 2.1, 2.2, 2.4
 */
export function generateInviteCode(roomId: string): Promise<InviteCodeResponse> {
  return request.post(`/operator/rooms/${roomId}/rtc/invite-code`)
}

/**
 * 获取连麦申请列表
 * GET /api/v1/operator/rooms/:id/rtc/requests
 * Requirements 3.1
 */
export function getRTCRequests(roomId: string): Promise<RTCRequestListResponse> {
  return request.get(`/operator/rooms/${roomId}/rtc/requests`)
}

/**
 * 处理连麦申请
 * POST /api/v1/operator/rooms/:id/rtc/requests/:requestId/process
 * Requirements 3.2, 3.3
 */
export function processRTCRequest(
  roomId: string,
  requestId: string,
  data: ProcessRequestRequest
): Promise<ProcessRequestResponse> {
  return request.post(`/operator/rooms/${roomId}/rtc/requests/${requestId}/process`, data)
}

/**
 * 踢出连麦用户
 * POST /api/v1/operator/rooms/:id/rtc/kick
 * Requirements 4.2
 */
export function kickRTCUser(roomId: string, data: KickUserRequest): Promise<{ message: string }> {
  return request.post(`/operator/rooms/${roomId}/rtc/kick`, data)
}

/**
 * 静音/取消静音用户
 * POST /api/v1/operator/rooms/:id/rtc/mute
 * Requirements 4.1
 */
export function muteRTCUser(roomId: string, data: MuteUserRequest): Promise<{ message: string }> {
  return request.post(`/operator/rooms/${roomId}/rtc/mute`, data)
}

/**
 * 结束所有连麦
 * POST /api/v1/operator/rooms/:id/rtc/end
 * Requirements 4.3
 */
export function endRTC(roomId: string): Promise<{ message: string }> {
  return request.post(`/operator/rooms/${roomId}/rtc/end`)
}

/**
 * 获取连麦状态
 * GET /api/v1/operator/rooms/:id/rtc/status
 * Requirements 1.1, 3.1, 4.4
 */
export function getRTCStatus(roomId: string): Promise<RTCStatusResponse> {
  return request.get(`/operator/rooms/${roomId}/rtc/status`)
}
