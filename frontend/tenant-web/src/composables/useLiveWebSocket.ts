import { ref, onUnmounted, computed } from 'vue'
import { useUserStore } from '@/store/user'
import {
  WebSocketError,
  ErrorCode,
  showWebSocketError,
  logError,
} from '@/utils/error'

// WebSocket message types (matching backend constants)
export const WS_MSG_TYPES = {
  // Data push types (from server)
  REALTIME_DATA: 'realtime_data',
  STATISTICS: 'statistics',
  DANMAKU: 'danmaku',
  ANNOUNCEMENT: 'announcement',
  PRODUCT_UPDATE: 'product_update',
  USER_JOIN: 'user_join',
  USER_LEAVE: 'user_leave',
  STREAM_STATUS: 'stream_status',
  ORDER_CREATED: 'order_created',
  SALES_UPDATE: 'sales_update',
  INTERACTION: 'interaction',
  ROBOT_MESSAGE: 'robot_message',
  RED_PACKET: 'red_packet',
  ERROR: 'error',
  // Control types (from client)
  SUBSCRIBE: 'subscribe',
  UNSUBSCRIBE: 'unsubscribe',
  PING: 'ping',
  PONG: 'pong',
  // RTC message types (Requirements 3.1, 4.4)
  RTC_NEW_REQUEST: 'rtc_new_request',
  RTC_USER_JOINED: 'rtc_user_joined',
  RTC_USER_LEFT: 'rtc_user_left',
  RTC_STATUS_CHANGE: 'rtc_status_change',
  RTC_REQUEST_EXPIRED: 'rtc_request_expired',
} as const

export type WSMessageType = typeof WS_MSG_TYPES[keyof typeof WS_MSG_TYPES]

// WebSocket message structure (matching backend Message struct)
export interface WSMessage<T = unknown> {
  type: WSMessageType
  room_id: string
  data: T
  timestamp: string
}

// Real-time statistics data
export interface RealtimeStats {
  online_count: number
  total_views: number
  sales_amount: number
  order_count: number
  like_count: number
  share_count: number
  danmaku_count: number
}

// Danmaku message data
export interface DanmakuData {
  id: string
  user_id: string
  user_no: string
  nickname: string
  avatar: string
  content: string
  message_type: string
  created_at: string
}

// Product update data
export interface ProductUpdateData {
  product_id: string
  action: 'add' | 'remove' | 'explain' | 'close_explain' | 'update' | 'external_link' | 'close_external_link'
  product?: {
    id: string
    room_id: string
    product_id?: string
    product_type?: 'internal' | 'external'
    product_name: string
    product_image: string
    product_price: number
    external_url?: string
    external_title?: string
    external_image?: string
    external_price?: string
    sort: number
    is_online: boolean
    is_explaining: boolean
    sales_count: number
    created_at: string
  }
  // 外链商品字段
  external_url?: string
  external_title?: string
  external_image?: string
  external_price?: string
}

// Stream status data
export interface StreamStatusData {
  is_streaming: boolean
  stream_name?: string
  start_time?: string
  duration?: number
  error?: string
}

// Order created data
export interface OrderCreatedData {
  order_id: string
  order_no: string
  user_nickname: string
  user_avatar: string
  product_name: string
  quantity: number
  amount: number
  created_at: string
}

// User join/leave data
export interface UserEventData {
  user_id: string
  nickname: string
  avatar: string
  timestamp: string
}

// RTC New Request data (Requirements 3.1)
export interface RTCNewRequestData {
  request_id: string
  user_id: string
  nickname?: string
  avatar?: string
  room_id: string
  expires_at: number
}

// RTC User Joined data (Requirements 4.4)
export interface RTCUserJoinedData {
  user_id: string
  nickname?: string
  avatar?: string
  session_id: string
  video_enabled: boolean
  audio_enabled: boolean
  joined_by?: string // "apply", "invite_code"
}

// RTC User Left data (Requirements 4.4)
export interface RTCUserLeftData {
  user_id: string
  session_id: string
  reason: string // "user_left", "kicked", "disconnected"
}

// RTC Status Change data (Requirements 4.4)
export interface RTCStatusChangeData {
  user_id?: string
  session_id?: string
  enabled?: boolean
  status?: string
  session_type?: string
  video_enabled?: boolean
  audio_enabled?: boolean
  changed_by?: string // "self", "anchor"
}

// RTC Request Expired data
export interface RTCRequestExpiredData {
  request_id: string
  user_id: string
  room_id: string
}

// Connection state
export type ConnectionState = 'disconnected' | 'connecting' | 'connected' | 'reconnecting'

// WebSocket options
export interface LiveWebSocketOptions {
  roomId: string
  autoConnect?: boolean
  reconnect?: boolean
  reconnectInterval?: number
  maxReconnectAttempts?: number
  heartbeatInterval?: number
  onMessage?: (message: WSMessage) => void
  onConnect?: () => void
  onDisconnect?: (event: CloseEvent) => void
  onError?: (error: Event) => void
  onReconnecting?: (attempt: number) => void
}


/**
 * Live WebSocket composable for real-time communication with the live control panel
 * 
 * Features:
 * - WebSocket connection management
 * - Auto-reconnection with exponential backoff
 * - Heartbeat/ping-pong mechanism
 * - Type-safe message handling
 * - Event-based message dispatching
 */
export function useLiveWebSocket(options: LiveWebSocketOptions) {
  const {
    roomId,
    autoConnect = true,
    reconnect = true,
    reconnectInterval = 3000,
    maxReconnectAttempts = 10,
    heartbeatInterval = 30000,
    onMessage,
    onConnect,
    onDisconnect,
    onError,
    onReconnecting,
  } = options

  // State
  const connectionState = ref<ConnectionState>('disconnected')
  const reconnectAttempts = ref(0)
  const lastMessage = ref<WSMessage | null>(null)
  const error = ref<string | null>(null)

  // Internal refs
  let socket: WebSocket | null = null
  let heartbeatTimer: ReturnType<typeof setInterval> | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let isManualClose = false

  // Message handlers registry
  const messageHandlers = new Map<WSMessageType, Set<(data: unknown) => void>>()

  // Computed
  const isConnected = computed(() => connectionState.value === 'connected')
  const isConnecting = computed(() => connectionState.value === 'connecting' || connectionState.value === 'reconnecting')

  // Get WebSocket URL
  function getWebSocketURL(): string {
    const userStore = useUserStore()
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const host = window.location.host
    const token = userStore.token
    
    // WebSocket endpoint with authentication
    // 统一使用 /ws/danmaku/:roomId 路由（已合并中控台和小程序的 WebSocket）
    return `${protocol}//${host}/ws/danmaku/${roomId}?token=${token}`
  }

  // Start heartbeat
  function startHeartbeat() {
    stopHeartbeat()
    heartbeatTimer = setInterval(() => {
      if (socket && socket.readyState === WebSocket.OPEN) {
        send({ type: WS_MSG_TYPES.PING, room_id: roomId, data: null, timestamp: new Date().toISOString() })
      }
    }, heartbeatInterval)
  }

  // Stop heartbeat
  function stopHeartbeat() {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
  }

  // Clear reconnect timer
  function clearReconnectTimer() {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  // Connect to WebSocket
  function connect() {
    if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) {
      return
    }

    isManualClose = false
    error.value = null
    connectionState.value = reconnectAttempts.value > 0 ? 'reconnecting' : 'connecting'

    try {
      const url = getWebSocketURL()
      socket = new WebSocket(url)

      socket.onopen = handleOpen
      socket.onmessage = handleMessage
      socket.onclose = handleClose
      socket.onerror = handleError
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to create WebSocket connection'
      connectionState.value = 'disconnected'
      scheduleReconnect()
    }
  }

  // Disconnect from WebSocket
  function disconnect() {
    isManualClose = true
    clearReconnectTimer()
    stopHeartbeat()
    reconnectAttempts.value = 0

    if (socket) {
      socket.close(1000, 'Manual disconnect')
      socket = null
    }

    connectionState.value = 'disconnected'
  }

  // Handle WebSocket open
  function handleOpen() {
    connectionState.value = 'connected'
    reconnectAttempts.value = 0
    error.value = null

    // Start heartbeat
    startHeartbeat()

    // Subscribe to room updates
    send({
      type: WS_MSG_TYPES.SUBSCRIBE,
      room_id: roomId,
      data: { room_id: roomId },
      timestamp: new Date().toISOString(),
    })

    onConnect?.()
  }

  // Handle WebSocket message
  function handleMessage(event: MessageEvent) {
    try {
      // 尝试解析消息，如果不是有效 JSON 则忽略
      if (!event.data || typeof event.data !== 'string') {
        console.warn('[WebSocket] Received non-string message:', typeof event.data, event.data)
        return
      }
      
      const message: WSMessage = JSON.parse(event.data)
      
      // 验证消息格式
      if (!message || typeof message !== 'object') {
        console.warn('[WebSocket] Invalid message format:', message)
        return
      }
      
      lastMessage.value = message

      // Handle pong (heartbeat response)
      if (message.type === WS_MSG_TYPES.PONG) {
        return
      }

      // Handle error messages
      if (message.type === WS_MSG_TYPES.ERROR) {
        const errorData = message.data as { message?: string; code?: string }
        const wsError = new WebSocketError(
          ErrorCode.WS_MESSAGE_ERROR,
          errorData?.message || 'Unknown error',
          roomId
        )
        error.value = wsError.message
        logError(wsError, 'error', { roomId, type: message.type })
      }

      // Call global message handler
      onMessage?.(message)

      // Call type-specific handlers
      const handlers = messageHandlers.get(message.type)
      if (handlers) {
        handlers.forEach(handler => handler(message.data))
      }
    } catch (err) {
      // 输出详细的错误信息用于调试
      console.error('[WebSocket] Failed to parse message:', {
        rawData: event.data,
        dataType: typeof event.data,
        error: err
      })
    }
  }

  // Handle WebSocket close
  function handleClose(event: CloseEvent) {
    stopHeartbeat()
    socket = null
    connectionState.value = 'disconnected'

    // Log close event
    const closeReason = event.reason || getCloseReason(event.code)
    logError(
      new WebSocketError(ErrorCode.WS_CONNECTION_FAILED, closeReason, roomId),
      event.wasClean ? 'info' : 'warn',
      { code: event.code, wasClean: event.wasClean }
    )

    onDisconnect?.(event)

    // Attempt reconnection if not manual close
    if (!isManualClose && reconnect) {
      scheduleReconnect()
    }
  }

  // Handle WebSocket error
  function handleError(event: Event) {
    const wsError = new WebSocketError(
      ErrorCode.WS_CONNECTION_FAILED,
      'WebSocket connection error',
      roomId,
      event
    )
    error.value = wsError.message
    logError(wsError, 'error', { roomId })
    onError?.(event)
  }

  // Get close reason from code
  function getCloseReason(code: number): string {
    const reasons: Record<number, string> = {
      1000: '正常关闭',
      1001: '端点离开',
      1002: '协议错误',
      1003: '数据类型错误',
      1006: '连接异常关闭',
      1007: '数据格式错误',
      1008: '策略违规',
      1009: '消息过大',
      1010: '扩展协商失败',
      1011: '服务器错误',
      1015: 'TLS握手失败',
    }
    return reasons[code] || `未知关闭码: ${code}`
  }

  // Schedule reconnection with exponential backoff
  function scheduleReconnect() {
    if (isManualClose || !reconnect) {
      return
    }

    if (reconnectAttempts.value >= maxReconnectAttempts) {
      const wsError = new WebSocketError(
        ErrorCode.WS_RECONNECT_FAILED,
        `重连失败，已尝试 ${maxReconnectAttempts} 次`,
        roomId
      )
      error.value = wsError.message
      showWebSocketError(wsError)
      return
    }

    clearReconnectTimer()

    // Exponential backoff: base * 2^attempt, capped at 30 seconds
    const delay = Math.min(reconnectInterval * Math.pow(2, reconnectAttempts.value), 30000)
    reconnectAttempts.value++

    onReconnecting?.(reconnectAttempts.value)

    reconnectTimer = setTimeout(() => {
      connect()
    }, delay)
  }

  // Send message
  function send(message: WSMessage): boolean {
    if (!socket || socket.readyState !== WebSocket.OPEN) {
      console.warn('[WebSocket] Cannot send message: not connected')
      return false
    }

    try {
      socket.send(JSON.stringify(message))
      return true
    } catch (err) {
      console.error('[WebSocket] Failed to send message:', err)
      return false
    }
  }

  // Send typed message helper
  function sendMessage<T>(type: WSMessageType, data: T): boolean {
    return send({
      type,
      room_id: roomId,
      data,
      timestamp: new Date().toISOString(),
    })
  }

  // Register message handler for specific type
  function on<T>(type: WSMessageType, handler: (data: T) => void): () => void {
    if (!messageHandlers.has(type)) {
      messageHandlers.set(type, new Set())
    }
    messageHandlers.get(type)!.add(handler as (data: unknown) => void)

    // Return unsubscribe function
    return () => {
      messageHandlers.get(type)?.delete(handler as (data: unknown) => void)
    }
  }

  // Remove message handler
  function off(type: WSMessageType, handler?: (data: unknown) => void) {
    if (handler) {
      messageHandlers.get(type)?.delete(handler)
    } else {
      messageHandlers.delete(type)
    }
  }

  // Auto-connect on mount
  if (autoConnect) {
    connect()
  }

  // Cleanup on unmount
  onUnmounted(() => {
    disconnect()
    messageHandlers.clear()
  })

  return {
    // State
    connectionState,
    isConnected,
    isConnecting,
    reconnectAttempts,
    lastMessage,
    error,

    // Methods
    connect,
    disconnect,
    send,
    sendMessage,
    on,
    off,
  }
}

export default useLiveWebSocket
