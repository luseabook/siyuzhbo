<template>
  <view class="rtc-apply-popup" v-if="visible" @click="handleClose">
    <view class="popup-content" @click.stop>
      <view class="popup-header">
        <text class="popup-title">申请连麦</text>
        <view class="popup-close" @click="handleClose">✕</view>
      </view>

      <view class="popup-body">
        <!-- 本地预览 -->
        <view class="preview-section">
          <view class="preview-container" :class="{ 'no-video': !videoEnabled }">
            <video
              v-if="localStream && videoEnabled"
              :src="localStream"
              class="preview-video"
              autoplay
              muted
              object-fit="cover"
            />
            <view v-else class="preview-placeholder">
              <text class="placeholder-icon">📷</text>
              <text class="placeholder-text">{{ videoEnabled ? '加载中...' : '摄像头已关闭' }}</text>
            </view>
          </view>
          
          <!-- 媒体控制按钮 -->
          <view class="media-controls">
            <view 
              class="control-btn" 
              :class="{ 'is-off': !videoEnabled }"
              @click="toggleVideo"
            >
              <text class="control-icon">{{ videoEnabled ? '📹' : '🚫' }}</text>
              <text class="control-label">{{ videoEnabled ? '关闭摄像头' : '开启摄像头' }}</text>
            </view>
            <view 
              class="control-btn" 
              :class="{ 'is-off': !audioEnabled }"
              @click="toggleAudio"
            >
              <text class="control-icon">{{ audioEnabled ? '🎤' : '🔇' }}</text>
              <text class="control-label">{{ audioEnabled ? '关闭麦克风' : '开启麦克风' }}</text>
            </view>
          </view>
        </view>

        <!-- 申请方式选择 -->
        <view class="apply-mode-section">
          <view class="mode-tabs">
            <view 
              class="mode-tab" 
              :class="{ active: applyMode === 'apply' }"
              @click="applyMode = 'apply'"
            >
              <text>申请连麦</text>
            </view>
            <view 
              class="mode-tab" 
              :class="{ active: applyMode === 'code' }"
              @click="applyMode = 'code'"
            >
              <text>邀请码</text>
            </view>
          </view>

          <!-- 申请连麦模式 -->
          <view v-if="applyMode === 'apply'" class="apply-mode-content">
            <text class="mode-tip">点击下方按钮向主播发起连麦申请，等待主播同意后即可开始连麦</text>
          </view>

          <!-- 邀请码模式 -->
          <view v-else class="code-mode-content">
            <text class="mode-tip">输入主播分享的邀请码，直接加入连麦</text>
            <view class="code-input-wrap">
              <input
                v-model="inviteCode"
                class="code-input"
                type="text"
                maxlength="6"
                placeholder="请输入6位邀请码"
                @input="handleCodeInput"
              />
            </view>
          </view>
        </view>

        <!-- 权限提示 -->
        <view v-if="permissionError" class="permission-error">
          <text class="error-icon">⚠️</text>
          <text class="error-text">{{ permissionError }}</text>
          <view class="retry-btn" @click="requestPermissions">重新授权</view>
        </view>
      </view>

      <view class="popup-footer">
        <view class="cancel-btn" @click="handleClose">取消</view>
        <view 
          class="confirm-btn" 
          :class="{ disabled: !canSubmit }"
          @click="handleSubmit"
        >
          <text v-if="loading" class="loading-icon">⏳</text>
          <text v-else>{{ applyMode === 'apply' ? '发起申请' : '加入连麦' }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { applyRTC, joinRTCByCode } from '../../../api/rtc'

const props = defineProps<{
  visible: boolean
  roomId: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'apply-success', requestId: string): void
  (e: 'join-success', tokenInfo: any): void
}>()

// State
const applyMode = ref<'apply' | 'code'>('apply')
const inviteCode = ref('')
const videoEnabled = ref(true)
const audioEnabled = ref(true)
const loading = ref(false)
const localStream = ref<string | null>(null)
const permissionError = ref('')

let mediaStream: MediaStream | null = null

// Computed
const canSubmit = computed(() => {
  if (loading.value) return false
  if (permissionError.value) return false
  if (applyMode.value === 'code') {
    return inviteCode.value.length === 6
  }
  return true
})

// Methods
function handleClose() {
  stopLocalStream()
  emit('close')
}

function handleCodeInput(e: any) {
  // Only allow alphanumeric characters
  inviteCode.value = e.detail.value.replace(/[^a-zA-Z0-9]/g, '').toUpperCase()
}

function toggleVideo() {
  videoEnabled.value = !videoEnabled.value
  if (mediaStream) {
    const videoTrack = mediaStream.getVideoTracks()[0]
    if (videoTrack) {
      videoTrack.enabled = videoEnabled.value
    }
  }
}

function toggleAudio() {
  audioEnabled.value = !audioEnabled.value
  if (mediaStream) {
    const audioTrack = mediaStream.getAudioTracks()[0]
    if (audioTrack) {
      audioTrack.enabled = audioEnabled.value
    }
  }
}

async function requestPermissions() {
  permissionError.value = ''
  try {
    // Request camera and microphone permissions
    const stream = await navigator.mediaDevices.getUserMedia({
      video: true,
      audio: true
    })
    mediaStream = stream
    
    // Create a video element to display the stream
    // In uni-app, we need to handle this differently
    // For now, we'll just track that we have permission
    localStream.value = 'local-stream-active'
    
  } catch (err: any) {
    console.error('Permission error:', err)
    if (err.name === 'NotAllowedError' || err.name === 'PermissionDeniedError') {
      permissionError.value = '请允许访问摄像头和麦克风以使用连麦功能'
    } else if (err.name === 'NotFoundError') {
      permissionError.value = '未检测到摄像头或麦克风设备'
    } else {
      permissionError.value = '获取设备权限失败，请检查设备设置'
    }
  }
}

function stopLocalStream() {
  if (mediaStream) {
    mediaStream.getTracks().forEach(track => track.stop())
    mediaStream = null
  }
  localStream.value = null
}

async function handleSubmit() {
  if (!canSubmit.value) return
  
  loading.value = true
  try {
    if (applyMode.value === 'apply') {
      // Submit apply request
      const res = await applyRTC(props.roomId)
      emit('apply-success', res.request_id)
    } else {
      // Join by invite code
      const res = await joinRTCByCode(props.roomId, { invite_code: inviteCode.value })
      emit('join-success', res.token_info)
    }
  } catch (err: any) {
    uni.showToast({ 
      title: err.message || (applyMode.value === 'apply' ? '申请失败' : '加入失败'), 
      icon: 'none' 
    })
  } finally {
    loading.value = false
  }
}

// Watch visibility
watch(() => props.visible, (visible) => {
  if (visible) {
    requestPermissions()
  } else {
    stopLocalStream()
    inviteCode.value = ''
    applyMode.value = 'apply'
    permissionError.value = ''
  }
})

// Lifecycle
onUnmounted(() => {
  stopLocalStream()
})
</script>

<style scoped>
.rtc-apply-popup {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: flex-end;
  z-index: 1000;
}

.popup-content {
  width: 100%;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  display: flex;
  flex-direction: column;
  animation: slideUp 0.3s ease;
}

@keyframes slideUp {
  from { transform: translateY(100%); }
  to { transform: translateY(0); }
}

.popup-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx 30rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.popup-title {
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
}

.popup-close {
  font-size: 36rpx;
  color: #999;
  padding: 10rpx;
}

.popup-body {
  padding: 24rpx 30rpx;
  max-height: 60vh;
  overflow-y: auto;
}

/* Preview Section */
.preview-section {
  margin-bottom: 24rpx;
}

.preview-container {
  width: 100%;
  height: 300rpx;
  background: #000;
  border-radius: 16rpx;
  overflow: hidden;
  position: relative;
}

.preview-container.no-video {
  background: #1a1a1a;
}

.preview-video {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.preview-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.placeholder-icon {
  font-size: 64rpx;
  margin-bottom: 16rpx;
}

.placeholder-text {
  font-size: 24rpx;
  color: #999;
}

/* Media Controls */
.media-controls {
  display: flex;
  justify-content: center;
  gap: 40rpx;
  margin-top: 20rpx;
}

.control-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16rpx 24rpx;
  background: #f5f5f5;
  border-radius: 12rpx;
  transition: all 0.3s ease;
}

.control-btn.is-off {
  background: #ffebee;
}

.control-btn:active {
  transform: scale(0.95);
}

.control-icon {
  font-size: 36rpx;
  margin-bottom: 8rpx;
}

.control-label {
  font-size: 22rpx;
  color: #666;
}

/* Apply Mode Section */
.apply-mode-section {
  margin-bottom: 24rpx;
}

.mode-tabs {
  display: flex;
  background: #f5f5f5;
  border-radius: 12rpx;
  padding: 6rpx;
  margin-bottom: 20rpx;
}

.mode-tab {
  flex: 1;
  text-align: center;
  padding: 16rpx 0;
  font-size: 26rpx;
  color: #666;
  border-radius: 10rpx;
  transition: all 0.3s ease;
}

.mode-tab.active {
  background: #fff;
  color: #ff4d4f;
  font-weight: 500;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.1);
}

.mode-tip {
  font-size: 24rpx;
  color: #999;
  line-height: 1.6;
  display: block;
  margin-bottom: 16rpx;
}

/* Code Input */
.code-input-wrap {
  margin-top: 16rpx;
}

.code-input {
  width: 100%;
  height: 88rpx;
  background: #f5f5f5;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 36rpx;
  font-weight: 600;
  letter-spacing: 8rpx;
  text-align: center;
  color: #333;
}

/* Permission Error */
.permission-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24rpx;
  background: #fff8e1;
  border-radius: 12rpx;
  margin-top: 16rpx;
}

.error-icon {
  font-size: 48rpx;
  margin-bottom: 12rpx;
}

.error-text {
  font-size: 24rpx;
  color: #f57c00;
  text-align: center;
  margin-bottom: 16rpx;
}

.retry-btn {
  padding: 12rpx 32rpx;
  background: #ff9800;
  color: #fff;
  font-size: 24rpx;
  border-radius: 24rpx;
}

/* Footer */
.popup-footer {
  display: flex;
  gap: 20rpx;
  padding: 20rpx 30rpx;
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
  border-top: 1rpx solid #f0f0f0;
}

.cancel-btn {
  flex: 1;
  height: 88rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  border-radius: 44rpx;
  font-size: 30rpx;
  color: #666;
}

.confirm-btn {
  flex: 2;
  height: 88rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  border-radius: 44rpx;
  font-size: 30rpx;
  color: #fff;
  font-weight: 500;
}

.confirm-btn.disabled {
  background: #e0e0e0;
  color: #999;
}

.loading-icon {
  animation: rotate 1s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
