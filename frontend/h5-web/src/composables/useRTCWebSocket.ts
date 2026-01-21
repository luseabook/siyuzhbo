/**
 * RTC WebSocket Composable - 观众端
 * 
 * 功能：
 * - 监听 rtc_approve 消息
 * - 监听 rtc_reject 消息
 * - 监听 rtc_kick 消息
 * - 监听 rtc_mute 消息
 * - 监听 rtc_end 消息
 * - 监听 rtc_user_joined 消息
 * - 监听 rtc_user_left 消息
 * - 监听 rtc_status_change 消息
 * 
 * Requirements: 3.2, 3.3, 4.2
 */

import { ref, onUnmounted } from 'vue'
import {
  useWebSocket,
  WS_MSG_TYPES,
  type RTCApproveData,
  type RTCRejectData,
  type RTCKickData,
  type RTCMuteData,
  type RTCEndData,
  type RTCUserJoinedData,
  type RTCUserLeftData,
  type RTCStatusChangeData,
  type RTCRequestExpiredData,
} from './useWebSocket'

// ============ 类型定义 ============

export interface RTCWebSocketOptions {
  /** 直播间ID */
  roomId: string
  /** 是否自动连接 */
  autoConnect?: boolean
  /** 申请被批准回调 (Requirements 3.2) */
  onApproved?: (data: RTCApproveData) => void
  /** 申请被拒绝回调 (Requirements 3.3) */
  onRejected?: (data: RTCRejectData) => void
  /** 被踢出回调 (Requirements 4.2) */
  onKicked?: (data: RTCKickData) => void
  /** 被静音回调 */
  onMuted?: (data: RTCMuteData) => void
  /** 连麦结束回调 */
  onEnded?: (data: RTCEndData) => void
  /** 用户加入连麦回调 */
  onUserJoined?: (data: RTCUserJoinedData) => void
  /** 用户离开连麦回调 */
  onUserLeft?: (data: RTCUserLeftData) => void
  /** 连麦状态变化回调 */
  onStatusChange?: (data: RTCStatusChangeData) => void
  /** 申请过期回调 */
  onRequestExpired?: (data: RTCRequestExpiredData) => void
}

// ============ RTC WebSocket Composable ============

/**
 * RTC WebSocket Composable for viewer side
 * 
 * Handles RTC-specific WebSocket messages:
 * - rtc_approve: RTC request approved (Requirements 3.2)
 * - rtc_reject: RTC request rejected (Requirements 3.3)
 * - rtc_kick: Kicked from RTC (Requirements 4.2)
 * - rtc_mute: Muted by anchor
 * - rtc_end: RTC session ended
 * - rtc_user_joined: User joined RTC session
 * - rtc_user_left: User left RTC session
 * - rtc_status_change: RTC status changed
 */
export function useRTCWebSocket(options: RTCWebSocketOptions) {
  const {
    roomId,
    autoConnect = true,
    onApproved,
    onRejected,
    onKicked,
    onMuted,
    onEnded,
    onUserJoined,
    onUserLeft,
    onStatusChange,
    onRequestExpired,
  } = options

  // State
  const isApproved = ref(false)
  const isRejected = ref(false)
  const isKicked = ref(false)
  const isMuted = ref(false)
  const isSessionEnded = ref(false)
  const participants = ref<RTCUserJoinedData[]>([])
  const approvalData = ref<RTCApproveData | null>(null)
  const rejectionReason = ref<string>('')
  const kickReason = ref<string>('')

  // Unsubscribe functions
  const unsubscribers: (() => void)[] = []

  // Initialize WebSocket connection
  const ws = useWebSocket({
    roomId,
    autoConnect,
  })

  // ============ Message Handlers ============

  /**
   * Handle RTC approval (Requirements 3.2)
   */
  function handleApproved(data: RTCApproveData) {
    console.log('[RTC WS] Approved:', data)
    
    isApproved.value = true
    isRejected.value = false
    approvalData.value = data
    
    // Call callback
    onApproved?.(data)
  }

  /**
   * Handle RTC rejection (Requirements 3.3)
   */
  function handleRejected(data: RTCRejectData) {
    console.log('[RTC WS] Rejected:', data)
    
    isRejected.value = true
    isApproved.value = false
    rejectionReason.value = data.reject_reason || '申请被拒绝'
    
    // Call callback
    onRejected?.(data)
  }

  /**
   * Handle kicked from RTC (Requirements 4.2)
   */
  function handleKicked(data: RTCKickData) {
    console.log('[RTC WS] Kicked:', data)
    
    isKicked.value = true
    kickReason.value = data.reason || '您已被主播移出连麦'
    
    // Call callback
    onKicked?.(data)
  }

  /**
   * Handle muted by anchor
   */
  function handleMuted(data: RTCMuteData) {
    console.log('[RTC WS] Muted:', data)
    
    isMuted.value = data.muted
    
    // Call callback
    onMuted?.(data)
  }

  /**
   * Handle RTC session ended
   */
  function handleEnded(data: RTCEndData) {
    console.log('[RTC WS] Session ended:', data)
    
    isSessionEnded.value = true
    
    // Clear participants
    participants.value = []
    
    // Call callback
    onEnded?.(data)
  }

  /**
   * Handle user joined RTC
   */
  function handleUserJoined(data: RTCUserJoinedData) {
    console.log('[RTC WS] User joined:', data)
    
    // Add to participants list
    const existingIndex = participants.value.findIndex(
      p => p.user_id === data.user_id
    )
    if (existingIndex === -1) {
      participants.value.push(data)
    } else {
      // Update existing participant
      participants.value[existingIndex] = data
    }
    
    // Call callback
    onUserJoined?.(data)
  }

  /**
   * Handle user left RTC
   */
  function handleUserLeft(data: RTCUserLeftData) {
    console.log('[RTC WS] User left:', data)
    
    // Remove from participants list
    const index = participants.value.findIndex(
      p => p.user_id === data.user_id
    )
    if (index !== -1) {
      participants.value.splice(index, 1)
    }
    
    // Call callback
    onUserLeft?.(data)
  }

  /**
   * Handle RTC status change
   */
  function handleStatusChange(data: RTCStatusChangeData) {
    console.log('[RTC WS] Status change:', data)
    
    // Update participant media state if user_id is provided
    if (data.user_id) {
      const participant = participants.value.find(
        p => p.user_id === data.user_id
      )
      if (participant) {
        if (data.video_enabled !== undefined) {
          participant.video_enabled = data.video_enabled
        }
        if (data.audio_enabled !== undefined) {
          participant.audio_enabled = data.audio_enabled
        }
      }
    }
    
    // Call callback
    onStatusChange?.(data)
  }

  /**
   * Handle request expired
   */
  function handleRequestExpired(data: RTCRequestExpiredData) {
    console.log('[RTC WS] Request expired:', data)
    
    // Call callback
    onRequestExpired?.(data)
  }

  // ============ Register Message Handlers ============

  function registerHandlers() {
    // Register handler for approval
    unsubscribers.push(
      ws.on<RTCApproveData>(WS_MSG_TYPES.RTC_APPROVE, handleApproved)
    )

    // Register handler for rejection
    unsubscribers.push(
      ws.on<RTCRejectData>(WS_MSG_TYPES.RTC_REJECT, handleRejected)
    )

    // Register handler for kick
    unsubscribers.push(
      ws.on<RTCKickData>(WS_MSG_TYPES.RTC_KICK, handleKicked)
    )

    // Register handler for mute
    unsubscribers.push(
      ws.on<RTCMuteData>(WS_MSG_TYPES.RTC_MUTE, handleMuted)
    )

    // Register handler for session end
    unsubscribers.push(
      ws.on<RTCEndData>(WS_MSG_TYPES.RTC_END, handleEnded)
    )

    // Register handler for user joined
    unsubscribers.push(
      ws.on<RTCUserJoinedData>(WS_MSG_TYPES.RTC_USER_JOINED, handleUserJoined)
    )

    // Register handler for user left
    unsubscribers.push(
      ws.on<RTCUserLeftData>(WS_MSG_TYPES.RTC_USER_LEFT, handleUserLeft)
    )

    // Register handler for status change
    unsubscribers.push(
      ws.on<RTCStatusChangeData>(WS_MSG_TYPES.RTC_STATUS_CHANGE, handleStatusChange)
    )

    // Register handler for request expired
    unsubscribers.push(
      ws.on<RTCRequestExpiredData>(WS_MSG_TYPES.RTC_REQUEST_EXPIRED, handleRequestExpired)
    )
  }

  // ============ Public Methods ============

  /**
   * Reset approval state
   */
  function resetApprovalState() {
    isApproved.value = false
    isRejected.value = false
    approvalData.value = null
    rejectionReason.value = ''
  }

  /**
   * Reset kick state
   */
  function resetKickState() {
    isKicked.value = false
    kickReason.value = ''
  }

  /**
   * Reset mute state
   */
  function resetMuteState() {
    isMuted.value = false
  }

  /**
   * Reset session ended state
   */
  function resetSessionEndedState() {
    isSessionEnded.value = false
  }

  /**
   * Clear all participants
   */
  function clearParticipants() {
    participants.value = []
  }

  /**
   * Reset all state
   */
  function reset() {
    resetApprovalState()
    resetKickState()
    resetMuteState()
    resetSessionEndedState()
    clearParticipants()
  }

  // Register handlers on initialization
  registerHandlers()

  // Cleanup on unmount
  onUnmounted(() => {
    unsubscribers.forEach(unsub => unsub())
    ws.disconnect()
  })

  return {
    // WebSocket state
    connectionState: ws.connectionState,
    isConnected: ws.isConnected,
    isConnecting: ws.isConnecting,
    
    // RTC state
    isApproved,
    isRejected,
    isKicked,
    isMuted,
    isSessionEnded,
    participants,
    approvalData,
    rejectionReason,
    kickReason,
    
    // WebSocket methods
    connect: ws.connect,
    disconnect: ws.disconnect,
    
    // RTC methods
    resetApprovalState,
    resetKickState,
    resetMuteState,
    resetSessionEndedState,
    clearParticipants,
    reset,
  }
}

export default useRTCWebSocket
