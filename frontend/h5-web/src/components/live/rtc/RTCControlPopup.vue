<template>
  <view class="rtc-control-popup" v-if="visible" @click="$emit('close')">
    <view class="popup-content" @click.stop>
      <view class="popup-header">
        <text class="popup-title">连麦控制</text>
        <view class="popup-close" @click="$emit('close')">✕</view>
      </view>

      <view class="popup-body">
        <!-- 连麦状态指示 -->
        <view class="status-indicator">
          <view class="status-dot"></view>
          <text class="status-text">连麦中</text>
        </view>

        <!-- 媒体控制 -->
        <view class="control-grid">
          <view 
            class="control-item" 
            :class="{ 'is-off': !videoEnabled }"
            @click="$emit('toggle-video', !videoEnabled)"
          >
            <view class="control-icon-wrap">
              <text class="control-icon">{{ videoEnabled ? '📹' : '🚫' }}</text>
            </view>
            <text class="control-label">{{ videoEnabled ? '关闭摄像头' : '开启摄像头' }}</text>
          </view>

          <view 
            class="control-item" 
            :class="{ 'is-off': !audioEnabled }"
            @click="$emit('toggle-audio', !audioEnabled)"
          >
            <view class="control-icon-wrap">
              <text class="control-icon">{{ audioEnabled ? '🎤' : '🔇' }}</text>
            </view>
            <text class="control-label">{{ audioEnabled ? '关闭麦克风' : '开启麦克风' }}</text>
          </view>

          <view 
            class="control-item switch-camera"
            @click="handleSwitchCamera"
          >
            <view class="control-icon-wrap">
              <text class="control-icon">🔄</text>
            </view>
            <text class="control-label">切换摄像头</text>
          </view>
        </view>
      </view>

      <view class="popup-footer">
        <view class="leave-btn" @click="handleLeave">
          <text class="leave-icon">📴</text>
          <text>退出连麦</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  visible: boolean
  roomId: string
  videoEnabled: boolean
  audioEnabled: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'toggle-video', enabled: boolean): void
  (e: 'toggle-audio', enabled: boolean): void
  (e: 'leave'): void
}>()

// State
const leaving = ref(false)

// Methods
function handleSwitchCamera() {
  // This would be implemented with the actual RTC SDK
  uni.showToast({ title: '切换摄像头', icon: 'none' })
}

function handleLeave() {
  if (leaving.value) return
  
  uni.showModal({
    title: '退出连麦',
    content: '确定要退出连麦吗？',
    success: (res) => {
      if (res.confirm) {
        leaving.value = true
        emit('leave')
      }
    }
  })
}
</script>

<style scoped>
.rtc-control-popup {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: flex-end;
  z-index: 1000;
}

.popup-content {
  width: 100%;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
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
}

/* Status Indicator */
.status-indicator {
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 24rpx;
}

.status-dot {
  width: 16rpx;
  height: 16rpx;
  background: #4caf50;
  border-radius: 50%;
  margin-right: 12rpx;
  animation: pulse 1.5s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.6; transform: scale(1.2); }
}

.status-text {
  font-size: 28rpx;
  color: #4caf50;
  font-weight: 500;
}

/* Control Grid */
.control-grid {
  display: flex;
  justify-content: space-around;
  padding: 20rpx 0;
}

.control-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16rpx;
  transition: all 0.3s ease;
}

.control-item:active {
  transform: scale(0.95);
}

.control-icon-wrap {
  width: 100rpx;
  height: 100rpx;
  background: #f5f5f5;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 12rpx;
  transition: all 0.3s ease;
}

.control-item.is-off .control-icon-wrap {
  background: #ffebee;
}

.control-icon {
  font-size: 40rpx;
}

.control-label {
  font-size: 24rpx;
  color: #666;
}

/* Footer */
.popup-footer {
  padding: 20rpx 30rpx;
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
  border-top: 1rpx solid #f0f0f0;
}

.leave-btn {
  width: 100%;
  height: 88rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #ffebee;
  border-radius: 44rpx;
  font-size: 30rpx;
  color: #f44336;
  font-weight: 500;
  transition: all 0.3s ease;
}

.leave-btn:active {
  background: #ffcdd2;
}

.leave-icon {
  margin-right: 12rpx;
  font-size: 32rpx;
}
</style>
