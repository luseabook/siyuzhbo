<template>
  <view class="rtc-apply-button" v-if="visible">
    <!-- 申请连麦按钮 - 默认状态 -->
    <view 
      v-if="rtcState === 'idle'" 
      class="apply-btn"
      @click="handleApplyClick"
    >
      <view class="btn-icon">📹</view>
      <text class="btn-text">连麦</text>
    </view>

    <!-- 申请中状态 -->
    <view 
      v-else-if="rtcState === 'applying'" 
      class="apply-btn applying"
      @click="showWaitingPopup = true"
    >
      <view class="btn-icon loading">⏳</view>
      <text class="btn-text">申请中</text>
    </view>

    <!-- 连麦中状态 -->
    <view 
      v-else-if="rtcState === 'connected'" 
      class="apply-btn connected"
      @click="showControlPanel = true"
    >
      <view class="btn-icon pulse">🎥</view>
      <text class="btn-text">连麦中</text>
    </view>

    <!-- 申请连麦弹窗 -->
    <RTCApplyPopup
      :visible="showApplyPopup"
      :room-id="roomId"
      @close="showApplyPopup = false"
      @apply-success="handleApplySuccess"
      @join-success="handleJoinSuccess"
    />

    <!-- 等待审核弹窗 -->
    <RTCWaitingPopup
      :visible="showWaitingPopup"
      :request-id="currentRequestId"
      :room-id="roomId"
      @close="showWaitingPopup = false"
      @cancel="handleCancelApply"
      @approved="handleApproved"
      @rejected="handleRejected"
    />

    <!-- 连麦控制面板 -->
    <RTCControlPopup
      :visible="showControlPanel"
      :room-id="roomId"
      :video-enabled="videoEnabled"
      :audio-enabled="audioEnabled"
      @close="showControlPanel = false"
      @toggle-video="handleToggleVideo"
      @toggle-audio="handleToggleAudio"
      @leave="handleLeave"
    />
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { 
  applyRTC, 
  cancelRTCApply, 
  leaveRTC, 
  updateRTCMedia,
  getRTCStatus,
  type RTCStatusResponse 
} from '../../../api/rtc'
import { useRTCWebSocket } from '../../../composables/useRTCWebSocket'
import RTCApplyPopup from './RTCApplyPopup.vue'
import RTCWaitingPopup from './RTCWaitingPopup.vue'
import RTCControlPopup from './RTCControlPopup.vue'

type RTCState = 'idle' | 'applying' | 'connected'

const props = defineProps<{
  roomId: string
  visible?: boolean
  rtcEnabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'state-change', state: RTCState): void
  (e: 'join-success', tokenInfo: any): void
  (e: 'leave'): void
  (e: 'kicked', reason?: string): void
  (e: 'muted', muted: boolean): void
  (e: 'session-ended'): void
}>()

// State
const rtcState = ref<RTCState>('idle')
const showApplyPopup = ref(false)
const showWaitingPopup = ref(false)
const showControlPanel = ref(false)
const currentRequestId = ref('')
const videoEnabled = ref(true)
const audioEnabled = ref(true)

let statusTimer: ReturnType<typeof setInterval> | null = null

// Initialize RTC WebSocket for real-time updates (Requirements 3.2, 3.3, 4.2)
const rtcWs = useRTCWebSocket({
  roomId: props.roomId,
  autoConnect: true,
  onApproved: (data) => {
    // Handle approval via WebSocket
    console.log('[RTC] Approved via WebSocket:', data)
    showWaitingPopup.value = false
    rtcState.value = 'connected'
    emit('state-change', 'connected')
    emit('join-success', {
      token: data.token,
      channel_id: data.channel_id,
      app_id: data.app_id,
      expires_at: data.expires_at,
    })
    uni.showToast({ title: '连麦申请已通过', icon: 'success' })
  },
  onRejected: (data) => {
    // Handle rejection via WebSocket
    console.log('[RTC] Rejected via WebSocket:', data)
    showWaitingPopup.value = false
    rtcState.value = 'idle'
    currentRequestId.value = ''
    emit('state-change', 'idle')
    uni.showToast({ title: data.reject_reason || '申请被拒绝', icon: 'none' })
  },
  onKicked: (data) => {
    // Handle kicked via WebSocket (Requirements 4.2)
    console.log('[RTC] Kicked via WebSocket:', data)
    showControlPanel.value = false
    rtcState.value = 'idle'
    videoEnabled.value = true
    audioEnabled.value = true
    emit('state-change', 'idle')
    emit('kicked', data.reason)
    emit('leave')
    uni.showToast({ title: data.reason || '您已被主播移出连麦', icon: 'none' })
  },
  onMuted: (data) => {
    // Handle muted via WebSocket
    console.log('[RTC] Muted via WebSocket:', data)
    audioEnabled.value = !data.muted
    emit('muted', data.muted)
    uni.showToast({ 
      title: data.muted ? '主播已将您静音' : '主播已取消静音', 
      icon: 'none' 
    })
  },
  onEnded: (data) => {
    // Handle session ended via WebSocket
    console.log('[RTC] Session ended via WebSocket:', data)
    showControlPanel.value = false
    rtcState.value = 'idle'
    videoEnabled.value = true
    audioEnabled.value = true
    emit('state-change', 'idle')
    emit('session-ended')
    emit('leave')
    uni.showToast({ title: '主播已结束连麦', icon: 'none' })
  },
  onRequestExpired: (data) => {
    // Handle request expired via WebSocket
    if (data.request_id === currentRequestId.value) {
      console.log('[RTC] Request expired via WebSocket:', data)
      showWaitingPopup.value = false
      rtcState.value = 'idle'
      currentRequestId.value = ''
      emit('state-change', 'idle')
      uni.showToast({ title: '连麦申请已过期', icon: 'none' })
    }
  },
})

// Methods
function handleApplyClick() {
  if (!props.rtcEnabled) {
    uni.showToast({ title: '主播未开启连麦', icon: 'none' })
    return
  }
  showApplyPopup.value = true
}

function handleApplySuccess(requestId: string) {
  showApplyPopup.value = false
  currentRequestId.value = requestId
  rtcState.value = 'applying'
  showWaitingPopup.value = true
  emit('state-change', 'applying')
}

function handleJoinSuccess(tokenInfo: any) {
  showApplyPopup.value = false
  showWaitingPopup.value = false
  rtcState.value = 'connected'
  emit('state-change', 'connected')
  emit('join-success', tokenInfo)
}

async function handleCancelApply() {
  try {
    await cancelRTCApply(props.roomId)
    showWaitingPopup.value = false
    rtcState.value = 'idle'
    currentRequestId.value = ''
    emit('state-change', 'idle')
    uni.showToast({ title: '已取消申请', icon: 'none' })
  } catch (err: any) {
    uni.showToast({ title: err.message || '取消失败', icon: 'none' })
  }
}

function handleApproved(tokenInfo: any) {
  showWaitingPopup.value = false
  rtcState.value = 'connected'
  emit('state-change', 'connected')
  emit('join-success', tokenInfo)
}

function handleRejected(reason?: string) {
  showWaitingPopup.value = false
  rtcState.value = 'idle'
  currentRequestId.value = ''
  emit('state-change', 'idle')
  uni.showToast({ title: reason || '申请被拒绝', icon: 'none' })
}

async function handleToggleVideo(enabled: boolean) {
  try {
    await updateRTCMedia(props.roomId, { video_enabled: enabled })
    videoEnabled.value = enabled
  } catch (err: any) {
    uni.showToast({ title: err.message || '操作失败', icon: 'none' })
  }
}

async function handleToggleAudio(enabled: boolean) {
  try {
    await updateRTCMedia(props.roomId, { audio_enabled: enabled })
    audioEnabled.value = enabled
  } catch (err: any) {
    uni.showToast({ title: err.message || '操作失败', icon: 'none' })
  }
}

async function handleLeave() {
  try {
    await leaveRTC(props.roomId)
    showControlPanel.value = false
    rtcState.value = 'idle'
    videoEnabled.value = true
    audioEnabled.value = true
    emit('state-change', 'idle')
    emit('leave')
    uni.showToast({ title: '已退出连麦', icon: 'none' })
  } catch (err: any) {
    uni.showToast({ title: err.message || '退出失败', icon: 'none' })
  }
}

async function checkRTCStatus() {
  if (!props.roomId) return
  try {
    const status = await getRTCStatus(props.roomId)
    // Check if user is currently in RTC
    const currentUser = uni.getStorageSync('userInfo')
    if (currentUser && status.participants) {
      const participant = status.participants.find(
        p => p.user_id === currentUser.id && p.status === 'connected'
      )
      if (participant) {
        rtcState.value = 'connected'
        videoEnabled.value = participant.video_enabled
        audioEnabled.value = participant.audio_enabled
        emit('state-change', 'connected')
      }
    }
  } catch (err) {
    console.error('Failed to check RTC status:', err)
  }
}

// Watch rtcEnabled prop
watch(() => props.rtcEnabled, (enabled) => {
  if (!enabled && rtcState.value !== 'idle') {
    // RTC was disabled by anchor
    rtcState.value = 'idle'
    showApplyPopup.value = false
    showWaitingPopup.value = false
    showControlPanel.value = false
    emit('state-change', 'idle')
    emit('leave')
  }
})

// Lifecycle
onMounted(() => {
  checkRTCStatus()
  // Poll status every 10 seconds
  statusTimer = setInterval(checkRTCStatus, 10000)
})

onUnmounted(() => {
  if (statusTimer) {
    clearInterval(statusTimer)
    statusTimer = null
  }
})

// Expose for parent
defineExpose({
  refresh: checkRTCStatus,
  getState: () => rtcState.value,
})
</script>

<style scoped>
.rtc-apply-button {
  position: relative;
}

.apply-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 80rpx;
  height: 80rpx;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 50%;
  transition: all 0.3s ease;
}

.apply-btn:active {
  transform: scale(0.95);
  background: rgba(255, 255, 255, 0.3);
}

.apply-btn.applying {
  background: rgba(255, 193, 7, 0.3);
}

.apply-btn.connected {
  background: rgba(76, 175, 80, 0.3);
}

.btn-icon {
  font-size: 32rpx;
  line-height: 1;
}

.btn-icon.loading {
  animation: rotate 2s linear infinite;
}

.btn-icon.pulse {
  animation: pulse 1.5s ease-in-out infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

@keyframes pulse {
  0%, 100% { transform: scale(1); opacity: 1; }
  50% { transform: scale(1.1); opacity: 0.8; }
}

.btn-text {
  font-size: 18rpx;
  color: #fff;
  margin-top: 4rpx;
}
</style>
