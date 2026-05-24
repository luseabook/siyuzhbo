/**
 * RTC WebSocket Composable - 主播端
 * 
 * 功能：
 * - 监听 rtc_new_request 消息
 * - 监听 rtc_user_joined 消息
 * - 监听 rtc_user_left 消息
 * - 监听 rtc_status_change 消息
 * - 监听 rtc_request_expired 消息
 * 
 * Requirements: 3.1, 4.4
 */

import { ref, onUnmounted } from 'vue'
import {
  useLiveWebSocket,
  WS_MSG_TYPES,
  type RTCNewRequestData,
  type RTCUserJoinedData,
  type RTCUserLeftData,
  type RTCStatusChangeData,
  type RTCRequestExpiredData,
} from './useLiveWebSocket'

export type {
  RTCNewRequestData,
  RTCUserJoinedData,
  RTCUserLeftData,
  RTCStatusChangeData,
  RTCRequestExpiredData,
} from './useLiveWebSocket'

// ============ 类型定义 ============

export interface RTCWebSocketOptions {
  /** 直播间ID */
  roomId: string
  /** 是否自动连接 */
  autoConnect?: boolean
  /** 新连麦申请回调 */
  onNewRequest?: (data: RTCNewRequestData) => void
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
 * RTC WebSocket Composable for anchor side
 * 
 * Handles RTC-specific WebSocket messages:
 * - rtc_new_request: New RTC request from viewer (Requirements 3.1)
 * - rtc_user_joined: User joined RTC session (Requirements 4.4)
 * - rtc_user_left: User left RTC session (Requirements 4.4)
 * - rtc_status_change: RTC status changed
 * - rtc_request_expired: RTC request expired
 */
export function useRTCWebSocket(options: RTCWebSocketOptions) {
  const {
    roomId,
    autoConnect = true,
    onNewRequest,
    onUserJoined,
    onUserLeft,
    onStatusChange,
    onRequestExpired,
  } = options

  // State
  const pendingRequests = ref<RTCNewRequestData[]>([])
  const participants = ref<RTCUserJoinedData[]>([])
  const isRTCEnabled = ref(false)

  // Unsubscribe functions
  const unsubscribers: (() => void)[] = []

  // Initialize WebSocket connection
  const ws = useLiveWebSocket({
    roomId,
    autoConnect,
  })

  // ============ Message Handlers ============

  /**
   * Handle new RTC request (Requirements 3.1)
   */
  function handleNewRequest(data: RTCNewRequestData) {
    console.log('[RTC WS] New request:', data)
    
    // Add to pending requests list
    const existingIndex = pendingRequests.value.findIndex(
      r => r.request_id === data.request_id
    )
    if (existingIndex === -1) {
      pendingRequests.value.push(data)
    }
    
    // Call callback
    onNewRequest?.(data)
  }

  /**
   * Handle user joined RTC (Requirements 4.4)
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
   * Handle user left RTC (Requirements 4.4)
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
    
    // Update RTC enabled state
    if (data.enabled !== undefined) {
      isRTCEnabled.value = data.enabled
    }
    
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
    
    // Remove from pending requests
    const index = pendingRequests.value.findIndex(
      r => r.request_id === data.request_id
    )
    if (index !== -1) {
      pendingRequests.value.splice(index, 1)
    }
    
    // Call callback
    onRequestExpired?.(data)
  }

  // ============ Register Message Handlers ============

  function registerHandlers() {
    // Register handler for new RTC request
    unsubscribers.push(
      ws.on<RTCNewRequestData>(WS_MSG_TYPES.RTC_NEW_REQUEST, handleNewRequest)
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
   * Remove a pending request (after approval/rejection)
   */
  function removePendingRequest(requestId: string) {
    const index = pendingRequests.value.findIndex(
      r => r.request_id === requestId
    )
    if (index !== -1) {
      pendingRequests.value.splice(index, 1)
    }
  }

  /**
   * Clear all pending requests
   */
  function clearPendingRequests() {
    pendingRequests.value = []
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
    clearPendingRequests()
    clearParticipants()
    isRTCEnabled.value = false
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
    pendingRequests,
    participants,
    isRTCEnabled,
    
    // WebSocket methods
    connect: ws.connect,
    disconnect: ws.disconnect,
    
    // RTC methods
    removePendingRequest,
    clearPendingRequests,
    clearParticipants,
    reset,
  }
}

export default useRTCWebSocket
