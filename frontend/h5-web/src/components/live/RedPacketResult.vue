<template>
  <view class="red-packet-result" v-if="visible">
    <!-- 成功动画 -->
    <view class="result-animation" :class="{ 'is-success': result?.success }">
      <!-- 金币/积分飞入动画 -->
      <view class="coins-container" v-if="result?.success">
        <view 
          v-for="i in 8" 
          :key="i" 
          class="flying-coin"
          :style="{ 
            '--delay': (i * 0.1) + 's',
            '--angle': (i * 45) + 'deg'
          }"
        >
          {{ result?.reward_type === 'points' ? '⭐' : '💰' }}
        </view>
      </view>

      <!-- 结果图标 -->
      <view class="result-icon" :class="{ 'is-success': result?.success }">
        <text v-if="result?.success">🎉</text>
        <text v-else-if="result?.empty">😢</text>
        <text v-else>❌</text>
      </view>

      <!-- 结果文本 -->
      <view class="result-text">
        <text class="main-text" v-if="result?.success">
          恭喜获得 <text class="highlight">{{ result.amount }}</text> {{ getUnit() }}
        </text>
        <text class="main-text" v-else-if="result?.empty">
          手慢了，红包已被抢完
        </text>
        <text class="main-text" v-else-if="result?.already_claimed">
          您已领取过该红包
        </text>
        <text class="main-text" v-else>
          {{ result?.message || '领取失败' }}
        </text>
      </view>

      <!-- 副文本 -->
      <view class="sub-text" v-if="result?.success">
        <text>已存入{{ result?.reward_type === 'points' ? '积分账户' : '余额账户' }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { watch, onMounted } from 'vue'

interface ClaimResult {
  success: boolean
  amount?: number
  reward_type?: 'cash' | 'points'
  empty?: boolean
  already_claimed?: boolean
  message?: string
}

const props = defineProps<{
  visible: boolean
  result?: ClaimResult | null
  duration?: number // 显示时长(毫秒)
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

function getUnit(): string {
  return props.result?.reward_type === 'points' ? '积分' : '元'
}

// 自动关闭
watch(() => props.visible, (val) => {
  if (val) {
    const duration = props.duration || 3000
    setTimeout(() => {
      emit('close')
    }, duration)
  }
})
</script>

<style scoped>
.red-packet-result {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1001;
  pointer-events: none;
}

.result-animation {
  display: flex;
  flex-direction: column;
  align-items: center;
  animation: resultAppear 0.5s ease;
}

@keyframes resultAppear {
  0% {
    transform: scale(0.5);
    opacity: 0;
  }
  50% {
    transform: scale(1.1);
  }
  100% {
    transform: scale(1);
    opacity: 1;
  }
}

/* 金币飞入动画 */
.coins-container {
  position: absolute;
  width: 200rpx;
  height: 200rpx;
}

.flying-coin {
  position: absolute;
  top: 50%;
  left: 50%;
  font-size: 48rpx;
  animation: flyIn 0.8s ease var(--delay) forwards;
  opacity: 0;
}

@keyframes flyIn {
  0% {
    transform: translate(-50%, -50%) rotate(var(--angle)) translateY(-200rpx) scale(0);
    opacity: 0;
  }
  50% {
    opacity: 1;
  }
  100% {
    transform: translate(-50%, -50%) rotate(0deg) translateY(0) scale(1);
    opacity: 0;
  }
}

.result-icon {
  width: 160rpx;
  height: 160rpx;
  background: rgba(0, 0, 0, 0.8);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 24rpx;
}

.result-icon.is-success {
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  animation: iconPulse 0.5s ease;
}

@keyframes iconPulse {
  0%, 100% {
    transform: scale(1);
  }
  50% {
    transform: scale(1.2);
  }
}

.result-icon text {
  font-size: 80rpx;
}

.result-text {
  background: rgba(0, 0, 0, 0.8);
  padding: 20rpx 40rpx;
  border-radius: 40rpx;
  margin-bottom: 12rpx;
}

.main-text {
  font-size: 32rpx;
  color: #fff;
}

.highlight {
  color: #ffd700;
  font-weight: bold;
  font-size: 40rpx;
}

.sub-text {
  background: rgba(0, 0, 0, 0.6);
  padding: 12rpx 24rpx;
  border-radius: 24rpx;
}

.sub-text text {
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.8);
}
</style>
