/**
 * RTC Engine Composable - 主播端
 * 
 * 功能：
 * - 封装 WebRTC 或阿里云 RTC SDK
 * - 本地流管理（摄像头/麦克风）
 * - 远端流订阅
 * - 连麦状态管理
 * 
 * Requirements: 5.4, 8.1
 */

import { ref, computed, onUnmounted, shallowRef } from 'vue'

// ============ 类型定义 ============

/**
 * RTC 连接状态
 */
export type RTCConnectionState = 
  | 'disconnected'
  | 'connecting'
  | 'connected'
  | 'reconnecting'
  | 'failed'

/**
 * 媒体流类型
 */
export interface MediaStreamInfo {
  userId: string
  streamId: string
  stream: MediaStream | null
  videoEnabled: boolean
  audioEnabled: boolean
  nickname?: string
  avatar?: string
}

/**
 * RTC Token 信息
 */
export interface RTCTokenInfo {
  token: string
  channel_id: string
  user_id: string
  app_id: string
  expires_at: number
}

/**
 * RTC 引擎配置
 */
export interface RTCEngineOptions {
  /** 直播间ID */
  roomId: string
  /** 用户ID */
  userId: string
  /** 是否为主播 */
  isAnchor?: boolean
  /** 视频配置 */
  videoConfig?: {
    width?: number
    height?: number
    frameRate?: number
    bitrate?: number
  }
  /** 音频配置 */
  audioConfig?: {
    sampleRate?: number
    channelCount?: number
    echoCancellation?: boolean
    noiseSuppression?: boolean
  }
  /** 事件回调 */
  onUserJoined?: (userId: string, streamInfo: MediaStreamInfo) => void
  onUserLeft?: (userId: string) => void
  onConnectionStateChange?: (state: RTCConnectionState) => void
  onError?: (error: RTCError) => void
  onLocalStreamReady?: (stream: MediaStream) => void
  onRemoteStreamReady?: (userId: string, stream: MediaStream) => void
}

/**
 * RTC 错误
 */
export class RTCError extends Error {
  code: string
  
  constructor(code: string, message: string) {
    super(message)
    this.code = code
    this.name = 'RTCError'
  }
}

// ============ 错误码 ============

export const RTC_ERROR_CODES = {
  PERMISSION_DENIED: 'PERMISSION_DENIED',
  DEVICE_NOT_FOUND: 'DEVICE_NOT_FOUND',
  CONNECTION_FAILED: 'CONNECTION_FAILED',
  TOKEN_EXPIRED: 'TOKEN_EXPIRED',
  CHANNEL_FULL: 'CHANNEL_FULL',
  UNKNOWN: 'UNKNOWN',
} as const

// ============ RTC Engine Composable ============

/**
 * RTC 引擎 Composable
 * 
 * 封装 WebRTC 连接管理，支持：
 * - 本地媒体流获取和管理
 * - 远端流订阅
 * - 连接状态管理
 * - 媒体控制（静音、关闭摄像头）
 */
export function useRTCEngine(options: RTCEngineOptions) {
  const {
    roomId: _roomId,
    userId: _userId,
    isAnchor: _isAnchor = false,
    videoConfig = { width: 640, height: 480, frameRate: 15 },
    audioConfig = { echoCancellation: true, noiseSuppression: true },
    onUserJoined,
    onUserLeft,
    onConnectionStateChange,
    onError,
    onLocalStreamReady,
    onRemoteStreamReady,
  } = options

  // ============ 状态 ============
  
  const connectionState = ref<RTCConnectionState>('disconnected')
  const localStream = shallowRef<MediaStream | null>(null)
  const localVideoEnabled = ref(true)
  const localAudioEnabled = ref(true)
  const remoteStreams = ref<Map<string, MediaStreamInfo>>(new Map())
  const error = ref<RTCError | null>(null)
  const channelId = ref<string>('')
  
  // 内部状态
  const peerConnections: Map<string, RTCPeerConnection> = new Map()
  let _tokenInfo: RTCTokenInfo | null = null
  let _reconnectAttempts = 0
  const _maxReconnectAttempts = 3

  // ============ 计算属性 ============
  
  const isConnected = computed(() => connectionState.value === 'connected')
  const isConnecting = computed(() => 
    connectionState.value === 'connecting' || connectionState.value === 'reconnecting'
  )
  const remoteStreamList = computed(() => Array.from(remoteStreams.value.values()))
  const participantCount = computed(() => remoteStreams.value.size + (localStream.value ? 1 : 0))

  // ============ 私有方法 ============

  /**
   * 更新连接状态
   */
  function updateConnectionState(state: RTCConnectionState) {
    connectionState.value = state
    onConnectionStateChange?.(state)
  }

  /**
   * 处理错误
   */
  function handleError(code: string, message: string) {
    const rtcError = new RTCError(code, message)
    error.value = rtcError
    onError?.(rtcError)
    console.error(`[RTC] Error: ${code} - ${message}`)
  }

  /**
   * 获取媒体约束
   */
  function getMediaConstraints(): MediaStreamConstraints {
    return {
      video: localVideoEnabled.value ? {
        width: { ideal: videoConfig.width },
        height: { ideal: videoConfig.height },
        frameRate: { ideal: videoConfig.frameRate },
      } : false,
      audio: localAudioEnabled.value ? {
        echoCancellation: audioConfig.echoCancellation,
        noiseSuppression: audioConfig.noiseSuppression,
        sampleRate: audioConfig.sampleRate,
        channelCount: audioConfig.channelCount,
      } : false,
    }
  }

  /**
   * 创建 RTCPeerConnection
   */
  function createPeerConnection(remoteUserId: string): RTCPeerConnection {
    const config: RTCConfiguration = {
      iceServers: [
        { urls: 'stun:stun.l.google.com:19302' },
        { urls: 'stun:stun1.l.google.com:19302' },
      ],
    }

    const pc = new RTCPeerConnection(config)

    // 添加本地流
    if (localStream.value) {
      localStream.value.getTracks().forEach(track => {
        pc.addTrack(track, localStream.value!)
      })
    }

    // 监听远端流
    pc.ontrack = (event) => {
      const [stream] = event.streams
      if (stream) {
        const streamInfo: MediaStreamInfo = {
          userId: remoteUserId,
          streamId: stream.id,
          stream,
          videoEnabled: true,
          audioEnabled: true,
        }
        remoteStreams.value.set(remoteUserId, streamInfo)
        onRemoteStreamReady?.(remoteUserId, stream)
        onUserJoined?.(remoteUserId, streamInfo)
      }
    }

    // 监听连接状态
    pc.onconnectionstatechange = () => {
      console.log(`[RTC] Connection state for ${remoteUserId}: ${pc.connectionState}`)
      if (pc.connectionState === 'failed') {
        handlePeerConnectionFailed(remoteUserId)
      }
    }

    // 监听 ICE 连接状态
    pc.oniceconnectionstatechange = () => {
      console.log(`[RTC] ICE state for ${remoteUserId}: ${pc.iceConnectionState}`)
    }

    peerConnections.set(remoteUserId, pc)
    return pc
  }

  /**
   * 处理 PeerConnection 失败
   */
  function handlePeerConnectionFailed(remoteUserId: string) {
    const pc = peerConnections.get(remoteUserId)
    if (pc) {
      pc.close()
      peerConnections.delete(remoteUserId)
    }
    remoteStreams.value.delete(remoteUserId)
    onUserLeft?.(remoteUserId)
  }

  // ============ 公共方法 ============

  /**
   * 初始化本地媒体流
   */
  async function initLocalStream(): Promise<MediaStream> {
    try {
      const constraints = getMediaConstraints()
      const stream = await navigator.mediaDevices.getUserMedia(constraints)
      localStream.value = stream
      onLocalStreamReady?.(stream)
      return stream
    } catch (err: any) {
      if (err.name === 'NotAllowedError' || err.name === 'PermissionDeniedError') {
        handleError(RTC_ERROR_CODES.PERMISSION_DENIED, '摄像头/麦克风权限被拒绝')
      } else if (err.name === 'NotFoundError' || err.name === 'DevicesNotFoundError') {
        handleError(RTC_ERROR_CODES.DEVICE_NOT_FOUND, '未找到摄像头或麦克风设备')
      } else {
        handleError(RTC_ERROR_CODES.UNKNOWN, err.message || '获取媒体流失败')
      }
      throw err
    }
  }

  /**
   * 加入 RTC 频道
   */
  async function join(token: RTCTokenInfo): Promise<void> {
    if (connectionState.value === 'connected') {
      console.warn('[RTC] Already connected')
      return
    }

    _tokenInfo = token
    channelId.value = token.channel_id
    updateConnectionState('connecting')
    error.value = null
    _reconnectAttempts = 0

    try {
      // 确保本地流已初始化
      if (!localStream.value) {
        await initLocalStream()
      }

      // 这里是简化的 WebRTC 连接逻辑
      // 实际项目中应该通过信令服务器交换 SDP 和 ICE candidates
      // 或者使用阿里云 RTC SDK
      
      updateConnectionState('connected')
      console.log(`[RTC] Joined channel: ${token.channel_id}`)
    } catch (err: any) {
      updateConnectionState('failed')
      handleError(RTC_ERROR_CODES.CONNECTION_FAILED, err.message || '加入频道失败')
      throw err
    }
  }

  /**
   * 离开 RTC 频道
   */
  async function leave(): Promise<void> {
    // 关闭所有 PeerConnection
    peerConnections.forEach((pc) => {
      pc.close()
    })
    peerConnections.clear()

    // 清理远端流
    remoteStreams.value.clear()

    // 停止本地流
    if (localStream.value) {
      localStream.value.getTracks().forEach(track => track.stop())
      localStream.value = null
    }

    _tokenInfo = null
    channelId.value = ''
    updateConnectionState('disconnected')
    console.log('[RTC] Left channel')
  }

  /**
   * 切换本地视频
   */
  function toggleLocalVideo(enabled?: boolean): boolean {
    const newState = enabled ?? !localVideoEnabled.value
    localVideoEnabled.value = newState

    if (localStream.value) {
      localStream.value.getVideoTracks().forEach(track => {
        track.enabled = newState
      })
    }

    return newState
  }

  /**
   * 切换本地音频
   */
  function toggleLocalAudio(enabled?: boolean): boolean {
    const newState = enabled ?? !localAudioEnabled.value
    localAudioEnabled.value = newState

    if (localStream.value) {
      localStream.value.getAudioTracks().forEach(track => {
        track.enabled = newState
      })
    }

    return newState
  }

  /**
   * 添加远端用户（用于信令通知）
   */
  async function addRemoteUser(
    remoteUserId: string, 
    userInfo?: { nickname?: string; avatar?: string }
  ): Promise<void> {
    if (peerConnections.has(remoteUserId)) {
      console.warn(`[RTC] User ${remoteUserId} already exists`)
      return
    }

    createPeerConnection(remoteUserId)
    
    // 创建初始的 StreamInfo（流会在 ontrack 事件中更新）
    const streamInfo: MediaStreamInfo = {
      userId: remoteUserId,
      streamId: '',
      stream: null,
      videoEnabled: true,
      audioEnabled: true,
      nickname: userInfo?.nickname,
      avatar: userInfo?.avatar,
    }
    remoteStreams.value.set(remoteUserId, streamInfo)
  }

  /**
   * 移除远端用户
   */
  function removeRemoteUser(remoteUserId: string): void {
    const pc = peerConnections.get(remoteUserId)
    if (pc) {
      pc.close()
      peerConnections.delete(remoteUserId)
    }
    remoteStreams.value.delete(remoteUserId)
    onUserLeft?.(remoteUserId)
  }

  /**
   * 更新远端用户媒体状态
   */
  function updateRemoteUserMedia(
    remoteUserId: string, 
    media: { videoEnabled?: boolean; audioEnabled?: boolean }
  ): void {
    const streamInfo = remoteStreams.value.get(remoteUserId)
    if (streamInfo) {
      if (media.videoEnabled !== undefined) {
        streamInfo.videoEnabled = media.videoEnabled
      }
      if (media.audioEnabled !== undefined) {
        streamInfo.audioEnabled = media.audioEnabled
      }
      remoteStreams.value.set(remoteUserId, { ...streamInfo })
    }
  }

  /**
   * 获取可用的媒体设备
   */
  async function getMediaDevices(): Promise<{
    videoDevices: MediaDeviceInfo[]
    audioDevices: MediaDeviceInfo[]
  }> {
    const devices = await navigator.mediaDevices.enumerateDevices()
    return {
      videoDevices: devices.filter(d => d.kind === 'videoinput'),
      audioDevices: devices.filter(d => d.kind === 'audioinput'),
    }
  }

  /**
   * 切换摄像头设备
   */
  async function switchCamera(deviceId: string): Promise<void> {
    if (!localStream.value) return

    // 停止当前视频轨道
    localStream.value.getVideoTracks().forEach(track => track.stop())

    // 获取新的视频流
    const newStream = await navigator.mediaDevices.getUserMedia({
      video: { deviceId: { exact: deviceId } },
    })

    const newVideoTrack = newStream.getVideoTracks()[0]
    
    // 替换本地流中的视频轨道
    const oldVideoTrack = localStream.value.getVideoTracks()[0]
    if (oldVideoTrack) {
      localStream.value.removeTrack(oldVideoTrack)
    }
    localStream.value.addTrack(newVideoTrack)

    // 更新所有 PeerConnection 中的视频轨道
    peerConnections.forEach(pc => {
      const sender = pc.getSenders().find(s => s.track?.kind === 'video')
      if (sender) {
        sender.replaceTrack(newVideoTrack)
      }
    })
  }

  /**
   * 切换麦克风设备
   */
  async function switchMicrophone(deviceId: string): Promise<void> {
    if (!localStream.value) return

    // 停止当前音频轨道
    localStream.value.getAudioTracks().forEach(track => track.stop())

    // 获取新的音频流
    const newStream = await navigator.mediaDevices.getUserMedia({
      audio: { deviceId: { exact: deviceId } },
    })

    const newAudioTrack = newStream.getAudioTracks()[0]
    
    // 替换本地流中的音频轨道
    const oldAudioTrack = localStream.value.getAudioTracks()[0]
    if (oldAudioTrack) {
      localStream.value.removeTrack(oldAudioTrack)
    }
    localStream.value.addTrack(newAudioTrack)

    // 更新所有 PeerConnection 中的音频轨道
    peerConnections.forEach(pc => {
      const sender = pc.getSenders().find(s => s.track?.kind === 'audio')
      if (sender) {
        sender.replaceTrack(newAudioTrack)
      }
    })
  }

  // ============ 清理 ============

  onUnmounted(() => {
    leave()
  })

  // ============ 返回 ============

  return {
    // 状态
    connectionState,
    isConnected,
    isConnecting,
    localStream,
    localVideoEnabled,
    localAudioEnabled,
    remoteStreams,
    remoteStreamList,
    participantCount,
    channelId,
    error,

    // 方法
    initLocalStream,
    join,
    leave,
    toggleLocalVideo,
    toggleLocalAudio,
    addRemoteUser,
    removeRemoteUser,
    updateRemoteUserMedia,
    getMediaDevices,
    switchCamera,
    switchMicrophone,
  }
}

export default useRTCEngine
