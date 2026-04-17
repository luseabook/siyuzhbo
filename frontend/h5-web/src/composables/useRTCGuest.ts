/**
 * RTC Guest Composable - 观众端
 * 
 * 功能：
 * - 封装观众端 RTC 逻辑
 * - 本地媒体流管理（摄像头/麦克风）
 * - 连麦状态管理
 * - 媒体控制
 * 
 * Requirements: 5.4, 7.1, 7.2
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
 * 连麦申请状态
 */
export type RTCApplyState = 
  | 'idle'
  | 'applying'
  | 'approved'
  | 'rejected'
  | 'connected'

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
 * 远端流信息
 */
export interface RemoteStreamInfo {
  userId: string
  streamId: string
  stream: MediaStream | null
  videoEnabled: boolean
  audioEnabled: boolean
  nickname?: string
  avatar?: string
  role?: 'anchor' | 'guest'
}

/**
 * RTC Guest 配置
 */
export interface RTCGuestOptions {
  /** 直播间ID */
  roomId: string
  /** 用户ID */
  userId: string
  /** 视频配置 */
  videoConfig?: {
    width?: number
    height?: number
    frameRate?: number
  }
  /** 音频配置 */
  audioConfig?: {
    echoCancellation?: boolean
    noiseSuppression?: boolean
  }
  /** 事件回调 */
  onConnectionStateChange?: (state: RTCConnectionState) => void
  onApplyStateChange?: (state: RTCApplyState) => void
  onError?: (error: RTCGuestError) => void
  onLocalStreamReady?: (stream: MediaStream) => void
  onKicked?: (reason?: string) => void
  onMuted?: (muted: boolean) => void
  onSessionEnded?: () => void
}

/**
 * RTC Guest 错误
 */
export class RTCGuestError extends Error {
  code: string
  
  constructor(code: string, message: string) {
    super(message)
    this.code = code
    this.name = 'RTCGuestError'
  }
}

// ============ 错误码 ============

export const RTC_GUEST_ERROR_CODES = {
  PERMISSION_DENIED: 'PERMISSION_DENIED',
  DEVICE_NOT_FOUND: 'DEVICE_NOT_FOUND',
  CONNECTION_FAILED: 'CONNECTION_FAILED',
  TOKEN_EXPIRED: 'TOKEN_EXPIRED',
  SESSION_FULL: 'SESSION_FULL',
  INVALID_CODE: 'INVALID_CODE',
  KICKED: 'KICKED',
  SESSION_ENDED: 'SESSION_ENDED',
  UNKNOWN: 'UNKNOWN',
} as const

// ============ RTC Guest Composable ============

/**
 * RTC Guest Composable
 * 
 * 封装观众端连麦逻辑，支持：
 * - 本地媒体流获取和预览
 * - 连麦申请状态管理
 * - 媒体控制（开关摄像头/麦克风）
 * - 连麦会话管理
 */
export function useRTCGuest(options: RTCGuestOptions) {
  const {
    roomId,
    userId,
    videoConfig = { width: 480, height: 640, frameRate: 15 },
    audioConfig = { echoCancellation: true, noiseSuppression: true },
    onConnectionStateChange,
    onApplyStateChange,
    onError,
    onLocalStreamReady,
    onKicked,
    onMuted,
    onSessionEnded,
  } = options

  // ============ 状态 ============
  
  const connectionState = ref<RTCConnectionState>('disconnected')
  const applyState = ref<RTCApplyState>('idle')
  const localStream = shallowRef<MediaStream | null>(null)
  const localVideoEnabled = ref(true)
  const localAudioEnabled = ref(true)
  const error = ref<RTCGuestError | null>(null)
  const channelId = ref<string>('')
  const requestId = ref<string>('')
  const isMutedByAnchor = ref(false)
  
  // 内部状态
  let tokenInfo: RTCTokenInfo | null = null
  let peerConnection: RTCPeerConnection | null = null

  // ============ 计算属性 ============
  
  const isConnected = computed(() => connectionState.value === 'connected')
  const isConnecting = computed(() => 
    connectionState.value === 'connecting' || connectionState.value === 'reconnecting'
  )
  const isApplying = computed(() => applyState.value === 'applying')
  const isInRTC = computed(() => applyState.value === 'connected')
  const canToggleAudio = computed(() => !isMutedByAnchor.value)

  // ============ 私有方法 ============

  /**
   * 更新连接状态
   */
  function updateConnectionState(state: RTCConnectionState) {
    connectionState.value = state
    onConnectionStateChange?.(state)
  }

  /**
   * 更新申请状态
   */
  function updateApplyState(state: RTCApplyState) {
    applyState.value = state
    onApplyStateChange?.(state)
  }

  /**
   * 处理错误
   */
  function handleError(code: string, message: string) {
    const rtcError = new RTCGuestError(code, message)
    error.value = rtcError
    onError?.(rtcError)
    console.error(`[RTC Guest] Error: ${code} - ${message}`)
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
        facingMode: 'user', // 前置摄像头
      } : false,
      audio: localAudioEnabled.value ? {
        echoCancellation: audioConfig.echoCancellation,
        noiseSuppression: audioConfig.noiseSuppression,
      } : false,
    }
  }

  // ============ 公共方法 ============

  /**
   * 初始化本地媒体流（用于预览）
   */
  async function initLocalStream(): Promise<MediaStream> {
    try {
      const constraints = getMediaConstraints()
      
      // 使用 uni-app API 获取媒体流
      // 在 H5 环境下使用标准 WebRTC API
      // @ts-expect-error uni-app exposes createLivePusherContext at runtime
      if (typeof uni !== 'undefined' && uni.createLivePusherContext) {
        // 小程序环境 - 使用 live-pusher 组件
        // 这里返回一个模拟的 MediaStream
        console.log('[RTC Guest] Using uni-app live-pusher')
        return new MediaStream()
      }
      
      // H5 环境 - 使用标准 WebRTC
      const stream = await navigator.mediaDevices.getUserMedia(constraints)
      localStream.value = stream
      onLocalStreamReady?.(stream)
      return stream
    } catch (err: any) {
      if (err.name === 'NotAllowedError' || err.name === 'PermissionDeniedError') {
        handleError(RTC_GUEST_ERROR_CODES.PERMISSION_DENIED, '摄像头/麦克风权限被拒绝')
      } else if (err.name === 'NotFoundError' || err.name === 'DevicesNotFoundError') {
        handleError(RTC_GUEST_ERROR_CODES.DEVICE_NOT_FOUND, '未找到摄像头或麦克风设备')
      } else {
        handleError(RTC_GUEST_ERROR_CODES.UNKNOWN, err.message || '获取媒体流失败')
      }
      throw err
    }
  }

  /**
   * 停止本地媒体流
   */
  function stopLocalStream(): void {
    if (localStream.value) {
      localStream.value.getTracks().forEach(track => track.stop())
      localStream.value = null
    }
  }

  /**
   * 开始申请连麦
   */
  function startApply(reqId: string): void {
    requestId.value = reqId
    updateApplyState('applying')
  }

  /**
   * 取消申请
   */
  function cancelApply(): void {
    requestId.value = ''
    updateApplyState('idle')
  }

  /**
   * 处理申请被批准
   */
  async function handleApproved(token: RTCTokenInfo): Promise<void> {
    tokenInfo = token
    channelId.value = token.channel_id
    updateApplyState('approved')
    
    try {
      await join(token)
    } catch (err) {
      updateApplyState('idle')
      throw err
    }
  }

  /**
   * 处理申请被拒绝
   */
  function handleRejected(reason?: string): void {
    requestId.value = ''
    updateApplyState('rejected')
    // 短暂显示拒绝状态后恢复
    setTimeout(() => {
      if (applyState.value === 'rejected') {
        updateApplyState('idle')
      }
    }, 2000)
  }

  /**
   * 加入 RTC 频道
   */
  async function join(token: RTCTokenInfo): Promise<void> {
    if (connectionState.value === 'connected') {
      console.warn('[RTC Guest] Already connected')
      return
    }

    tokenInfo = token
    channelId.value = token.channel_id
    updateConnectionState('connecting')
    error.value = null

    try {
      // 确保本地流已初始化
      if (!localStream.value) {
        await initLocalStream()
      }

      // 简化的 WebRTC 连接逻辑
      // 实际项目中应该通过信令服务器交换 SDP 和 ICE candidates
      // 或者使用阿里云 RTC SDK
      
      updateConnectionState('connected')
      updateApplyState('connected')
      console.log(`[RTC Guest] Joined channel: ${token.channel_id}`)
    } catch (err: any) {
      updateConnectionState('failed')
      handleError(RTC_GUEST_ERROR_CODES.CONNECTION_FAILED, err.message || '加入频道失败')
      throw err
    }
  }

  /**
   * 离开 RTC 频道
   */
  async function leave(): Promise<void> {
    // 关闭 PeerConnection
    if (peerConnection) {
      peerConnection.close()
      peerConnection = null
    }

    // 停止本地流
    stopLocalStream()

    tokenInfo = null
    channelId.value = ''
    requestId.value = ''
    isMutedByAnchor.value = false
    updateConnectionState('disconnected')
    updateApplyState('idle')
    console.log('[RTC Guest] Left channel')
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
    // 如果被主播静音，不允许开启
    if (isMutedByAnchor.value && enabled) {
      console.warn('[RTC Guest] Cannot enable audio: muted by anchor')
      return false
    }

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
   * 处理被主播静音
   */
  function handleMutedByAnchor(muted: boolean): void {
    isMutedByAnchor.value = muted
    if (muted) {
      // 强制关闭音频
      localAudioEnabled.value = false
      if (localStream.value) {
        localStream.value.getAudioTracks().forEach(track => {
          track.enabled = false
        })
      }
    }
    onMuted?.(muted)
  }

  /**
   * 处理被踢出
   */
  function handleKicked(reason?: string): void {
    leave()
    handleError(RTC_GUEST_ERROR_CODES.KICKED, reason || '您已被主播移出连麦')
    onKicked?.(reason)
  }

  /**
   * 处理连麦会话结束
   */
  function handleSessionEnded(): void {
    leave()
    handleError(RTC_GUEST_ERROR_CODES.SESSION_ENDED, '主播已结束连麦')
    onSessionEnded?.()
  }

  /**
   * 切换摄像头（前后置）
   */
  async function switchCamera(): Promise<void> {
    if (!localStream.value) return

    // 获取当前视频轨道
    const videoTrack = localStream.value.getVideoTracks()[0]
    if (!videoTrack) return

    // 获取当前 facingMode
    const settings = videoTrack.getSettings()
    const currentFacing = settings.facingMode || 'user'
    const newFacing = currentFacing === 'user' ? 'environment' : 'user'

    // 停止当前视频轨道
    videoTrack.stop()

    try {
      // 获取新的视频流
      const newStream = await navigator.mediaDevices.getUserMedia({
        video: {
          facingMode: newFacing,
          width: { ideal: videoConfig.width },
          height: { ideal: videoConfig.height },
          frameRate: { ideal: videoConfig.frameRate },
        },
      })

      const newVideoTrack = newStream.getVideoTracks()[0]
      
      // 替换本地流中的视频轨道
      localStream.value.removeTrack(videoTrack)
      localStream.value.addTrack(newVideoTrack)

      // 更新 PeerConnection 中的视频轨道
      if (peerConnection) {
        const sender = peerConnection.getSenders().find(s => s.track?.kind === 'video')
        if (sender) {
          await sender.replaceTrack(newVideoTrack)
        }
      }
    } catch (err: any) {
      handleError(RTC_GUEST_ERROR_CODES.UNKNOWN, '切换摄像头失败')
      throw err
    }
  }

  /**
   * 检查媒体权限
   */
  async function checkPermissions(): Promise<{ camera: boolean; microphone: boolean }> {
    const result = { camera: false, microphone: false }

    try {
      // 检查摄像头权限
      const cameraPermission = await navigator.permissions.query({ name: 'camera' as PermissionName })
      result.camera = cameraPermission.state === 'granted'
    } catch {
      // 某些浏览器不支持 permissions API
    }

    try {
      // 检查麦克风权限
      const micPermission = await navigator.permissions.query({ name: 'microphone' as PermissionName })
      result.microphone = micPermission.state === 'granted'
    } catch {
      // 某些浏览器不支持 permissions API
    }

    return result
  }

  // ============ 清理 ============

  onUnmounted(() => {
    leave()
  })

  // ============ 返回 ============

  return {
    // 状态
    connectionState,
    applyState,
    isConnected,
    isConnecting,
    isApplying,
    isInRTC,
    localStream,
    localVideoEnabled,
    localAudioEnabled,
    canToggleAudio,
    isMutedByAnchor,
    channelId,
    requestId,
    error,

    // 方法
    initLocalStream,
    stopLocalStream,
    startApply,
    cancelApply,
    handleApproved,
    handleRejected,
    join,
    leave,
    toggleLocalVideo,
    toggleLocalAudio,
    handleMutedByAnchor,
    handleKicked,
    handleSessionEnded,
    switchCamera,
    checkPermissions,
  }
}

export default useRTCGuest
