/**
 * WebSocket composable - H5/小程序端
 * 
 * 功能：
 * - WebSocket连接管理
 * - 自动重连机制
 * - 心跳保活
 * - 统一错误处理
 */

import { ref, onUnmounted, computed } from 'vue'
import { useUserStore } from '@/store/user'
import {
  WebSocketError,
  ErrorCode,
  showError,
  logError,
  WS_RETRYABLE_CODES,
} from '@/utils/error'

// ============ 类型定义 ============

/**
 * WebSocket消息类型
 */
export const WS_MSG_TYPES = {
  // 数据推送类型
  REALTIME_DATA: 'realtime_data',
  DANMAKU: 'danmaku',
  ANNOUNCEMENT: 'announcement',
  PRODUCT_UPDATE: 'product_update',
  USER_JOIN: 'user_join',
  USER_LEAVE: 'user_leave',
  RED_PACKET: 'red_packet',
  REWARD: 'reward',
  ERROR: 'error',
  // 控制类型
  SUBSCRIBE: 'subscribe',
  UNSUBSCRIBE: 'unsubscribe',
  PING: 'ping',
  PONG: 'pong',
  // RTC 消息类型 (Requirements 3.2, 3.3, 4.2)
  RTC_APPROVE: 'rtc_approve',
  RTC_REJECT: 'rtc_reject',
  RTC_KICK: 'rtc_kick',
  RTC_MUTE: 'rtc_mute',
  RTC_END: 'rtc_end',
  RTC_USER_JOINED: 'rtc_user_joined',
  RTC_USER_LEFT: 'rtc_user_left',
  RTC_STATUS_CHANGE: 'rtc_status_change',
  RTC_REQUEST_EXPIRED: 'rtc_request_expired',
} as const

export type WSMessageType = typeof WS_MSG_TYPES[keyof typeof WS_MSG_TYPES]

/**
 * WebSocket消息结构
 */
export interface WSMessage<T = unknown> {
  type: WSMessageType
  room_id?: string
  data: T
  timestamp?: string
}

// RTC Approve data (Requirements 3.2)
export interface RTCApproveData {
  request_id: string
  room_id: string
  session_id: string
  token?: string
  channel_id?: string
  app_id?: string
  expires_at?: number
}

// RTC Reject data (Requirements 3.3)
export interface RTCRejectData {
  request_id: string
  room_id: string
  reject_reason?: string
}

// RTC Kick data (Requirements 4.2)
export interface RTCKickData {
  room_id: string
  session_id: string
  reason: string
}

// RTC Mute data (Requirements 4.1)
export interface RTCMuteData {
  room_id: string
  session_id: string
  user_id: string
  muted: boolean
}

// RTC End data (Requirements 4.3)
export interface RTCEndData {
  session_id: string
  reason: string
}

// RTC User Joined data
export interface RTCUserJoinedData {
  user_id: string
  nickname?: string
  avatar?: string
  session_id: string
  video_enabled: boolean
  audio_enabled: boolean
  joined_by?: string
}

// RTC User Left data
export interface RTCUserLeftData {
  user_id: string
  session_id: string
  reason: string
}

// RTC Status Change data
export interface RTCStatusChangeData {
  user_id?: string
  session_id?: string
  enabled?: boolean
  status?: string
  session_type?: string
  video_enabled?: boolean
  audio_enabled?: boolean
  changed_by?: string
}

// RTC Request Expired data
export interface RTCRequestExpiredData {
  request_id: string
  user_id: string
  room_id: string
}

/**
 * 连接状态
 */
export type ConnectionState = 'disconnected' | 'connecting' | 'connected' | 'reconnecting'

/**
 * WebSocket配置选项
 */
export interface WebSocketOptions {
  /** 直播间ID */
  roomId: string
  /** 是否自动连接 */
  autoConnect?: boolean
  /** 是否自动重连 */
  reconnect?: boolean
  /** 重连间隔(ms) */
  reconnectInterval?: number
  /** 最大重连次数 */
  maxReconnectAttempts?: number
  /** 心跳间隔(ms) */
  heartbeatInterval?: number
  /** 消息回调 */
  onMessage?: (message: WSMessage) => void
  /** 连接成功回调 */
  onConnect?: () => void
  /** 断开连接回调 */
  onDisconnect?: (code: number, reason: string) => void
  /** 错误回调 */
  onError?: (error: WebSocketError) => void
  /** 重连中回调 */
  onReconnecting?: (attempt: number) => void
}

// ============ WebSocket Composable ============

/**
 * WebSocket composable
 */
export function useWebSocket(options: WebSocketOptions) {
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

  // 状态
  const connectionState = ref<ConnectionState>('disconnected')
  const reconnectAttempts = ref(0)
  const lastMessage = ref<WSMessage | null>(null)
  const error = ref<string | null>(null)

  // 内部变量
  let socketTask: UniApp.SocketTask | null = null
  let heartbeatTimer: ReturnType<typeof setInterval> | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let isManualClose = false

  // 消息处理器注册表
  const messageHandlers = new Map<WSMessageType, Set<(data: unknown) => void>>()

  // 计算属性
  const isConnected = computed(() => connectionState.value === 'connected')
  const isConnecting = computed(() => 
    connectionState.value === 'connecting' || connectionState.value === 'reconnecting'
  )

  /**
   * 获取WebSocket URL
   */
  function getWebSocketURL(): string {
    const userStore = useUserStore()
    const baseUrl = import.meta.env.VITE_WS_BASE_URL || (
      typeof location !== 'undefined' && location.host
        ? `${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}`
        : 'wss://saas.1e1e.cn'
    )
    const token = userStore.token || ''
    
    return `${baseUrl}/ws/danmaku/${roomId}?token=${token}`
  }

  /**
   * 启动心跳
   */
  function startHeartbeat() {
    stopHeartbeat()
    heartbeatTimer = setInterval(() => {
      if (socketTask && connectionState.value === 'connected') {
        send({
          type: WS_MSG_TYPES.PING,
          room_id: roomId,
          data: null,
          timestamp: new Date().toISOString(),
        })
      }
    }, heartbeatInterval)
  }

  /**
   * 停止心跳
   */
  function stopHeartbeat() {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
  }

  /**
   * 清除重连定时器
   */
  function clearReconnectTimer() {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  /**
   * 连接WebSocket
   */
  function connect() {
    if (socketTask) {
      return
    }

    isManualClose = false
    error.value = null
    connectionState.value = reconnectAttempts.value > 0 ? 'reconnecting' : 'connecting'

    try {
      const url = getWebSocketURL()
      
      socketTask = uni.connectSocket({
        url,
        success: () => {
          console.info('[WebSocket] Connecting to:', url)
        },
        fail: (err) => {
          handleConnectionError(err)
        },
      })

      // 绑定事件
      socketTask.onOpen(() => handleOpen())
      socketTask.onMessage((res) => handleMessage(res))
      socketTask.onClose((res) => handleClose(res))
      socketTask.onError((err) => handleError(err))
      
    } catch (err) {
      handleConnectionError(err)
    }
  }

  /**
   * 断开连接
   */
  function disconnect() {
    isManualClose = true
    clearReconnectTimer()
    stopHeartbeat()
    reconnectAttempts.value = 0

    if (socketTask) {
      socketTask.close({
        code: 1000,
        reason: 'Manual disconnect',
      })
      socketTask = null
    }

    connectionState.value = 'disconnected'
  }

  /**
   * 处理连接成功
   */
  function handleOpen() {
    connectionState.value = 'connected'
    reconnectAttempts.value = 0
    error.value = null

    // 启动心跳
    startHeartbeat()

    // 订阅直播间
    send({
      type: WS_MSG_TYPES.SUBSCRIBE,
      room_id: roomId,
      data: { room_id: roomId },
      timestamp: new Date().toISOString(),
    })

    onConnect?.()
  }

  /**
   * 处理消息
   */
  function handleMessage(res: { data: string | ArrayBuffer }) {
    try {
      const data = typeof res.data === 'string' ? res.data : ''
      const message: WSMessage = JSON.parse(data)
      lastMessage.value = message

      // 处理心跳响应
      if (message.type === WS_MSG_TYPES.PONG) {
        return
      }

      // 处理错误消息
      if (message.type === WS_MSG_TYPES.ERROR) {
        const errorData = message.data as { message?: string }
        const wsError = new WebSocketError(
          ErrorCode.WS_MESSAGE_ERROR,
          errorData?.message || '未知错误',
          roomId
        )
        error.value = wsError.message
        logError(wsError, 'error', { roomId })
      }

      // 调用全局消息处理器
      onMessage?.(message)

      // 调用类型特定处理器
      const handlers = messageHandlers.get(message.type)
      if (handlers) {
        handlers.forEach(handler => handler(message.data))
      }
    } catch (err) {
      const wsError = new WebSocketError(
        ErrorCode.WS_MESSAGE_ERROR,
        '消息解析失败',
        err
      )
      logError(wsError, 'error', { roomId })
    }
  }

  /**
   * 处理连接关闭
   */
  function handleClose(res: { code: number; reason: string }) {
    stopHeartbeat()
    socketTask = null
    connectionState.value = 'disconnected'

    const closeReason = res.reason || getCloseReason(res.code)
    logError(
      new WebSocketError(ErrorCode.WS_CONNECTION_FAILED, closeReason, roomId),
      res.code === 1000 ? 'info' : 'warn',
      { code: res.code }
    )

    onDisconnect?.(res.code, closeReason)

    // 尝试重连
    if (!isManualClose && reconnect) {
      scheduleReconnect()
    }
  }

  /**
   * 处理错误
   */
  function handleError(err: { errMsg: string }) {
    const wsError = new WebSocketError(
      ErrorCode.WS_CONNECTION_FAILED,
      err.errMsg || '连接错误',
      err
    )
    error.value = wsError.message
    logError(wsError, 'error', { roomId })
    onError?.(wsError)
  }

  /**
   * 处理连接错误
   */
  function handleConnectionError(err: unknown) {
    const wsError = new WebSocketError(
      ErrorCode.WS_CONNECTION_FAILED,
      '连接失败',
      err
    )
    error.value = wsError.message
    connectionState.value = 'disconnected'
    logError(wsError, 'error', { roomId })
    
    // 尝试重连
    if (!isManualClose && reconnect) {
      scheduleReconnect()
    }
  }

  /**
   * 获取关闭原因
   */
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

  /**
   * 安排重连
   */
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
      showError(wsError, { type: 'modal' })
      return
    }

    clearReconnectTimer()

    // 指数退避
    const delay = Math.min(reconnectInterval * Math.pow(2, reconnectAttempts.value), 30000)
    reconnectAttempts.value++

    onReconnecting?.(reconnectAttempts.value)

    reconnectTimer = setTimeout(() => {
      connect()
    }, delay)
  }

  /**
   * 发送消息
   */
  function send(message: WSMessage): boolean {
    if (!socketTask || connectionState.value !== 'connected') {
      console.warn('[WebSocket] Cannot send: not connected')
      return false
    }

    try {
      socketTask.send({
        data: JSON.stringify(message),
        success: () => {},
        fail: (err) => {
          logError(
            new WebSocketError(ErrorCode.WS_MESSAGE_ERROR, '发送失败', err),
            'error'
          )
        },
      })
      return true
    } catch (err) {
      logError(
        new WebSocketError(ErrorCode.WS_MESSAGE_ERROR, '发送失败', err),
        'error'
      )
      return false
    }
  }

  /**
   * 发送类型化消息
   */
  function sendMessage<T>(type: WSMessageType, data: T): boolean {
    return send({
      type,
      room_id: roomId,
      data,
      timestamp: new Date().toISOString(),
    })
  }

  /**
   * 注册消息处理器
   */
  function on<T>(type: WSMessageType, handler: (data: T) => void): () => void {
    if (!messageHandlers.has(type)) {
      messageHandlers.set(type, new Set())
    }
    messageHandlers.get(type)!.add(handler as (data: unknown) => void)

    // 返回取消订阅函数
    return () => {
      messageHandlers.get(type)?.delete(handler as (data: unknown) => void)
    }
  }

  /**
   * 移除消息处理器
   */
  function off(type: WSMessageType, handler?: (data: unknown) => void) {
    if (handler) {
      messageHandlers.get(type)?.delete(handler)
    } else {
      messageHandlers.delete(type)
    }
  }

  // 自动连接
  if (autoConnect) {
    connect()
  }

  // 清理
  onUnmounted(() => {
    disconnect()
    messageHandlers.clear()
  })

  return {
    // 状态
    connectionState,
    isConnected,
    isConnecting,
    reconnectAttempts,
    lastMessage,
    error,

    // 方法
    connect,
    disconnect,
    send,
    sendMessage,
    on,
    off,
  }
}

export default useWebSocket
