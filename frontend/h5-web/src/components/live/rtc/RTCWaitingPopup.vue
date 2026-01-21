<template>
  <view class="rtc-waiting-popup" v-if="visible" @click.stop>
    <view class="popup-content">
      <view class="popup-header">
        <text class="popup-title">等待主播同意</text>
      </view>

      <view class="popup-body">
        <!-- 等待动画 -->
        <view class="waiting-animation">
          <view class="waiting-circle">
            <view class="circle-ring"></view>
            <view class="circle-icon">📹</view>
          </view>
          <text class="waiting-text">正在等待主播审核...</text>
          <text class="waiting-tip">请保持页面打开，主播同意后将自动连接</text>
        </view>

        <!-- 倒计时 -->
        <view class="countdown-section" v-if="countdown > 0">
          <text class="countdown-label">申请将在</text>
          <text class="countdown-value">{{ countdown }}</text>
          <text class="countdown-label">秒后自动取消</text>
        </view>
      </view>

      <view class="popup-footer">
        <view class="cancel-btn" @click="handleCancel" :class="{ loading: cancelling }">
          <text v-if="cancelling" class="loading-icon">⏳</text>
          <text v-else>取消申请</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue'
import { getRTCToken } from '../../../api/rtc'

const props = defineProps<{
  visible: boolean
  requestId: string
  roomId: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'cancel'): void
  (e: 'approved', tokenInfo: any): void
  (e: 'rejected', reason?: string): void
}>()

// State
const countdown = ref(60)
const cancelling = ref(false)

let countdownTimer: ReturnType<typeof setInterval> | null = null
let statusCheckTimer: ReturnType<typeof setInterval> | null = null

// Methods
function startCountdown() {
  countdown.value = 60
  countdownTimer = setInterval(() => {
    countdown.value--
    if (countdown.value <= 0) {
      stopTimers()
      emit('rejected', '申请已超时')
    }
  }, 1000)
}

function stopTimers() {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
  if (statusCheckTimer) {
    clearInterval(statusCheckTimer)
    statusCheckTimer = null
  }
}

async function checkApprovalStatus() {
  // This would typically be handled via WebSocket
  // But we can also poll the status as a fallback
  try {
    const tokenInfo = await getRTCToken(props.roomId)
    if (tokenInfo && tokenInfo.token) {
      // Request was approved
      stopTimers()
      emit('approved', tokenInfo)
    }
  } catch (err: any) {
    // If we get a specific error indicating rejection, handle it
    if (err.code === 'REQUEST_REJECTED' || err.code === 'RTC_NOT_ENABLED') {
      stopTimers()
      emit('rejected', err.message)
    }
    // Otherwise, keep waiting
  }
}

function startStatusCheck() {
  // Check status every 2 seconds
  statusCheckTimer = setInterval(checkApprovalStatus, 2000)
}

function handleCancel() {
  if (cancelling.value) return
  cancelling.value = true
  emit('cancel')
}

// Watch visibility
watch(() => props.visible, (visible) => {
  if (visible) {
    startCountdown()
    startStatusCheck()
    cancelling.value = false
  } else {
    stopTimers()
  }
})

// Cleanup
onUnmounted(() => {
  stopTimers()
})

// Expose for WebSocket message handling
defineExpose({
  handleApproved: (tokenInfo: any) => {
    stopTimers()
    emit('approved', tokenInfo)
  },
  handleRejected: (reason?: string) => {
    stopTimers()
    emit('rejected', reason)
  },
})
</script>

<style scoped>
.rtc-waiting-popup {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.7);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.popup-content {
  width: 80%;
  max-width: 600rpx;
  background: #fff;
  border-radius: 24rpx;
  overflow: hidden;
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from { 
    opacity: 0; 
    transform: scale(0.9); 
  }
  to { 
    opacity: 1; 
    transform: scale(1); 
  }
}

.popup-header {
  padding: 24rpx 30rpx;
  text-align: center;
  border-bottom: 1rpx solid #f0f0f0;
}

.popup-title {
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
}

.popup-body {
  padding: 40rpx 30rpx;
}

/* Waiting Animation */
.waiting-animation {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.waiting-circle {
  position: relative;
  width: 160rpx;
  height: 160rpx;
  margin-bottom: 24rpx;
}

.circle-ring {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  border: 6rpx solid #f0f0f0;
  border-top-color: #ff4d4f;
  border-radius: 50%;
  animation: spin 1.5s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.circle-icon {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 56rpx;
}

.waiting-text {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 12rpx;
}

.waiting-tip {
  font-size: 24rpx;
  color: #999;
  text-align: center;
}

/* Countdown */
.countdown-section {
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: 32rpx;
  padding: 16rpx 24rpx;
  background: #fff8e1;
  border-radius: 12rpx;
}

.countdown-label {
  font-size: 24rpx;
  color: #f57c00;
}

.countdown-value {
  font-size: 36rpx;
  font-weight: 700;
  color: #ff5722;
  margin: 0 8rpx;
}

/* Footer */
.popup-footer {
  padding: 20rpx 30rpx 30rpx;
}

.cancel-btn {
  width: 100%;
  height: 88rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  border-radius: 44rpx;
  font-size: 30rpx;
  color: #666;
  transition: all 0.3s ease;
}

.cancel-btn:active {
  background: #e0e0e0;
}

.cancel-btn.loading {
  opacity: 0.7;
}

.loading-icon {
  animation: rotate 1s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
</style>
