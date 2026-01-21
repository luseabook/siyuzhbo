/**
 * RTC (连麦) API - 观众端
 * 
 * 功能：
 * - 申请连麦
 * - 邀请码加入
 * - 媒体控制
 * - 离开连麦
 * 
 * Requirements: 5.1, 6.1, 7.1
 */

import { get, post } from '../utils/request'

// ========== Types ==========

export type RTCSessionType = 'one_to_one' | 'multi'
export type RTCSessionStatus = 'waiting' | 'active' | 'ended'
export type RTCParticipantRole = 'anchor' | 'guest'
export type RTCParticipantStatus = 'invited' | 'requesting' | 'connected' | 'disconnected'
export type RTCRequestStatus = 'pending' | 'approved' | 'rejected' | 'cancelled' | 'expired'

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

// ========== Request Types ==========

export interface JoinByCodeRequest {
  invite_code: string
}

export interface MediaControlRequest {
  video_enabled?: boolean
  audio_enabled?: boolean
}

// ========== Response Types ==========

export interface RTCApplyResponse {
  request_id: string
  status: string
  expires_at?: string
}

export interface RTCTokenResponse {
  token: string
  channel_id: string
  user_id: string
  app_id: string
  expires_at: number
}

export interface JoinByCodeResponse {
  message: string
  token_info: RTCTokenResponse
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

// ========== API Functions ==========

/**
 * 申请连麦
 * POST /api/v1/user/live/rooms/:id/rtc/apply
 * Requirements 5.1
 */
export function applyRTC(roomId: string): Promise<RTCApplyResponse> {
  return post(`/live/rooms/${roomId}/rtc/apply`)
}

/**
 * 使用邀请码加入连麦
 * POST /api/v1/user/live/rooms/:id/rtc/join-by-code
 * Requirements 6.1, 6.2, 6.3
 */
export function joinRTCByCode(roomId: string, data: JoinByCodeRequest): Promise<JoinByCodeResponse> {
  return post(`/live/rooms/${roomId}/rtc/join-by-code`, data)
}

/**
 * 取消连麦申请
 * POST /api/v1/user/live/rooms/:id/rtc/cancel
 * Requirements 5.3
 */
export function cancelRTCApply(roomId: string): Promise<{ message: string }> {
  return post(`/live/rooms/${roomId}/rtc/cancel`)
}

/**
 * 获取 RTC Token
 * GET /api/v1/user/live/rooms/:id/rtc/token
 * Requirements 3.2, 6.1
 */
export function getRTCToken(roomId: string): Promise<RTCTokenResponse> {
  return get(`/live/rooms/${roomId}/rtc/token`)
}

/**
 * 离开连麦
 * POST /api/v1/user/live/rooms/:id/rtc/leave
 * Requirements 7.3
 */
export function leaveRTC(roomId: string): Promise<{ message: string }> {
  return post(`/live/rooms/${roomId}/rtc/leave`)
}

/**
 * 更新媒体状态（摄像头/麦克风）
 * POST /api/v1/user/live/rooms/:id/rtc/media
 * Requirements 7.1, 7.2
 */
export function updateRTCMedia(roomId: string, data: MediaControlRequest): Promise<{ message: string }> {
  return post(`/live/rooms/${roomId}/rtc/media`, data)
}

/**
 * 获取连麦状态
 * GET /api/v1/user/live/rooms/:id/rtc/status
 */
export function getRTCStatus(roomId: string): Promise<RTCStatusResponse> {
  return get(`/live/rooms/${roomId}/rtc/status`)
}
