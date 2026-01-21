// utils/websocket.js - WebSocket封装
// Requirements: 11.1, 11.6 - WebSocket连接管理、心跳保活、自动重连

const apiConfig = require('../config/api')

/**
 * WebSocket客户端类
 * 支持心跳保活、自动重连、消息处理
 */
class WebSocketClient {
  constructor(options = {}) {
    this.url = options.url || ''
    this.socketTask = null
    this.isConnected = false
    this.isConnecting = false
    this.isClosed = false
    
    // 重连配置
    this.reconnectTimer = null
    this.reconnectAttempts = 0
    this.maxReconnectAttempts = options.maxReconnectAttempts || 10
    this.reconnectInterval = options.reconnectInterval || 3000
    
    // 心跳配置
    this.heartbeatTimer = null
    this.heartbeatInterval = options.heartbeatInterval || 30000
    this.lastPongTime = 0
    this.heartbeatTimeout = options.heartbeatTimeout || 10000
    
    // 消息监听器
    this.listeners = new Map()
    
    // 连接参数
    this.connectParams = {}
  }

  /**
   * 连接WebSocket
   * @param {Object} params - 连接参数
   * @param {string} params.token - 认证token
   * @param {string} params.roomId - 直播间ID
   */
  connect(params = {}) {
    if (this.isConnected || this.isConnecting) {
      console.log('[WebSocket] Already connected or connecting')
      return
    }
    
    this.connectParams = params
    this.isClosed = false
    this.isConnecting = true
    
    // 构建连接URL
    const { token, roomId } = params
    let wsUrl = this.url || `${apiConfig.wsURL}/live/${roomId}`
    if (token) {
      wsUrl += `?token=${token}`
    }
    
    console.log('[WebSocket] Connecting to:', wsUrl.replace(/token=.*/, 'token=***'))
    
    this.socketTask = wx.connectSocket({
      url: wsUrl,
      success: () => {
        console.log('[WebSocket] Connection initiated')
      },
      fail: (err) => {
        console.error('[WebSocket] Connection failed:', err)
        this.isConnecting = false
        this.emit('error', { type: 'connect_failed', error: err })
        this.scheduleReconnect()
      }
    })
    
    this.bindSocketEvents()
  }

  /**
   * 绑定Socket事件
   */
  bindSocketEvents() {
    if (!this.socketTask) return
    
    this.socketTask.onOpen(() => {
      console.log('[WebSocket] Connected')
      this.isConnected = true
      this.isConnecting = false
      this.reconnectAttempts = 0
      this.lastPongTime = Date.now()
      
      this.startHeartbeat()
      this.emit('open', {})
    })
    
    this.socketTask.onMessage((res) => {
      this.handleMessage(res.data)
    })
    
    this.socketTask.onClose((res) => {
      console.log('[WebSocket] Closed:', res.code, res.reason)
      this.isConnected = false
      this.isConnecting = false
      this.stopHeartbeat()
      
      this.emit('close', { code: res.code, reason: res.reason })
      
      // 非主动关闭时尝试重连
      if (!this.isClosed) {
        this.scheduleReconnect()
      }
    })
    
    this.socketTask.onError((err) => {
      console.error('[WebSocket] Error:', err)
      this.emit('error', { type: 'socket_error', error: err })
    })
  }

  /**
   * 处理接收到的消息
   * @param {string} data - 消息数据
   */
  handleMessage(data) {
    try {
      const message = typeof data === 'string' ? JSON.parse(data) : data
      
      // 处理心跳响应
      if (message.type === 'pong') {
        this.lastPongTime = Date.now()
        return
      }
      
      // 解包消息数据：如果消息有 data 字段，将 data 内容与顶层字段合并
      // 这样可以兼容新格式 {type, room_id, data: {...}, timestamp} 
      // 和旧格式 {type, room_id, content, ...}
      let payload = message
      if (message.data && typeof message.data === 'object') {
        payload = {
          ...message.data,
          type: message.type,
          room_id: message.room_id,
          timestamp: message.timestamp
        }
      }
      
      // 触发对应类型的监听器
      this.emit(message.type, payload)
      
      // 触发通用消息监听器
      this.emit('message', payload)
      
    } catch (e) {
      console.error('[WebSocket] Parse message error:', e)
      this.emit('error', { type: 'parse_error', error: e, data })
    }
  }

  /**
   * 发送消息
   * @param {string} type - 消息类型
   * @param {Object} data - 消息数据
   * @returns {boolean} 是否发送成功
   */
  send(type, data = {}) {
    if (!this.isConnected || !this.socketTask) {
      console.warn('[WebSocket] Not connected, cannot send message')
      return false
    }
    
    const message = JSON.stringify({ type, ...data, timestamp: Date.now() })
    
    this.socketTask.send({
      data: message,
      success: () => {
        // 发送成功
      },
      fail: (err) => {
        console.error('[WebSocket] Send failed:', err)
        this.emit('error', { type: 'send_failed', error: err })
      }
    })
    
    return true
  }

  /**
   * 添加事件监听器
   * @param {string} event - 事件名称
   * @param {Function} callback - 回调函数
   */
  on(event, callback) {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, [])
    }
    this.listeners.get(event).push(callback)
  }

  /**
   * 移除事件监听器
   * @param {string} event - 事件名称
   * @param {Function} callback - 回调函数
   */
  off(event, callback) {
    if (!this.listeners.has(event)) return
    
    if (callback) {
      const callbacks = this.listeners.get(event)
      const index = callbacks.indexOf(callback)
      if (index > -1) {
        callbacks.splice(index, 1)
      }
    } else {
      this.listeners.delete(event)
    }
  }

  /**
   * 触发事件
   * @param {string} event - 事件名称
   * @param {Object} data - 事件数据
   */
  emit(event, data) {
    const callbacks = this.listeners.get(event) || []
    callbacks.forEach(cb => {
      try {
        cb(data)
      } catch (e) {
        console.error('[WebSocket] Callback error:', e)
      }
    })
  }

  /**
   * 启动心跳
   */
  startHeartbeat() {
    this.stopHeartbeat()
    
    this.heartbeatTimer = setInterval(() => {
      if (!this.isConnected) {
        this.stopHeartbeat()
        return
      }
      
      // 检查上次心跳响应时间
      const now = Date.now()
      if (now - this.lastPongTime > this.heartbeatInterval + this.heartbeatTimeout) {
        console.warn('[WebSocket] Heartbeat timeout, reconnecting...')
        this.reconnect()
        return
      }
      
      // 发送心跳
      this.send('ping')
    }, this.heartbeatInterval)
  }

  /**
   * 停止心跳
   */
  stopHeartbeat() {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer)
      this.heartbeatTimer = null
    }
  }

  /**
   * 安排重连
   */
  scheduleReconnect() {
    if (this.isClosed || this.reconnectTimer) return
    
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('[WebSocket] Max reconnect attempts reached')
      this.emit('max_reconnect', { attempts: this.reconnectAttempts })
      return
    }
    
    this.reconnectAttempts++
    
    // 指数退避，最大30秒
    const delay = Math.min(
      this.reconnectInterval * Math.pow(1.5, this.reconnectAttempts - 1),
      30000
    )
    
    console.log(`[WebSocket] Reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`)
    
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null
      this.connect(this.connectParams)
    }, delay)
  }

  /**
   * 立即重连
   */
  reconnect() {
    this.close(false)
    this.connect(this.connectParams)
  }

  /**
   * 关闭连接
   * @param {boolean} permanent - 是否永久关闭（不再重连）
   */
  close(permanent = true) {
    console.log('[WebSocket] Closing connection, permanent:', permanent)
    
    this.isClosed = permanent
    this.isConnected = false
    this.isConnecting = false
    
    this.stopHeartbeat()
    
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    
    if (this.socketTask) {
      try {
        this.socketTask.close()
      } catch (e) {
        console.error('[WebSocket] Close error:', e)
      }
      this.socketTask = null
    }
  }

  /**
   * 销毁实例
   */
  destroy() {
    this.close(true)
    this.listeners.clear()
  }
}

/**
 * 创建直播间WebSocket客户端
 * @param {string} roomId - 直播间ID
 * @param {Object} options - 配置选项
 * @returns {WebSocketClient}
 */
function createLiveWebSocket(roomId, options = {}) {
  // 使用 /ws/danmaku 路由，这是后端支持的弹幕 WebSocket 路由
  const wsUrl = `${apiConfig.wsURL}/danmaku/${roomId}`
  return new WebSocketClient({
    url: wsUrl,
    ...options
  })
}

module.exports = {
  WebSocketClient,
  createLiveWebSocket
}
