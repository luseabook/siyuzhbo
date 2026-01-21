<template>
  <view class="live-sign-in" v-if="visible && signInEnabled">
    <!-- 签到入口按钮 -->
    <view 
      class="sign-in-entry" 
      @click="handleSignIn"
      :class="{ 'is-signed': isSigned, 'is-available': canSignIn }"
    >
      <view class="sign-in-icon">{{ isSigned ? '✅' : '📝' }}</view>
      <text class="sign-in-text">{{ signInBtnText }}</text>
      <view class="countdown" v-if="!canSignIn && !isSigned && nextSignInTime > 0">
        {{ formatCountdown(nextSignInTime) }}
      </view>
    </view>

    <!-- 签到成功弹窗 -->
    <view class="sign-in-modal" v-if="showSuccessModal" @click="showSuccessModal = false">
      <view class="success-panel" @click.stop>
        <view class="success-animation">
          <view class="success-circle">
            <view class="success-check">✓</view>
          </view>
          <view class="success-particles">
            <view class="particle" v-for="i in 8" :key="i" :style="getParticleStyle(i)"></view>
          </view>
        </view>
        <text class="success-title">签到成功</text>
        <view class="reward-info">
          <text class="reward-label">获得奖励</text>
          <view class="reward-amount">
            <text class="amount-num">+{{ signInReward }}</text>
            <text class="amount-unit">积分</text>
          </view>
        </view>
        <view class="sign-in-stats">
          <view class="stat-item">
            <text class="stat-value">{{ totalSignInCount }}</text>
            <text class="stat-label">累计签到</text>
          </view>
          <view class="stat-divider"></view>
          <view class="stat-item">
            <text class="stat-value">{{ continuousCount }}</text>
            <text class="stat-label">连续签到</text>
          </view>
        </view>
        <view class="close-btn" @click="showSuccessModal = false">知道了</view>
      </view>
    </view>

    <!-- 签到详情弹窗 -->
    <view class="sign-in-modal" v-if="showDetailModal" @click="showDetailModal = false">
      <view class="detail-panel" @click.stop>
        <view class="panel-header">
          <text class="panel-title">签到详情</text>
          <view class="panel-close" @click="showDetailModal = false">✕</view>
        </view>
        <view class="panel-content">
          <!-- 签到规则 -->
          <view class="rule-section">
            <text class="section-title">📋 签到规则</text>
            <view class="rule-list">
              <view class="rule-item">
                <text class="rule-dot">•</text>
                <text class="rule-text">每{{ formatDuration(signInInterval) }}可签到一次</text>
              </view>
              <view class="rule-item">
                <text class="rule-dot">•</text>
                <text class="rule-text">每次签到可获得{{ signInReward }}积分</text>
              </view>
              <view class="rule-item">
                <text class="rule-dot">•</text>
                <text class="rule-text">连续签到可获得额外奖励</text>
              </view>
            </view>
          </view>

          <!-- 签到记录 -->
          <view class="record-section">
            <text class="section-title">📅 今日签到记录</text>
            <view class="record-list" v-if="signInRecords.length > 0">
              <view class="record-item" v-for="(record, index) in signInRecords" :key="index">
                <text class="record-time">{{ formatTime(record.time) }}</text>
                <text class="record-reward">+{{ record.reward }}积分</text>
              </view>
            </view>
            <view class="empty-records" v-else>
              <text>今日暂无签到记录</text>
            </view>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { getSignInInfo, doSignIn } from '../../api'

interface SignInRecord {
  time: string
  reward: number
}

const props = defineProps<{
  roomId: string
  visible?: boolean
}>()

const emit = defineEmits<{
  (e: 'sign-in-success', reward: number): void
}>()

// State
const signInEnabled = ref(false)
const signInReward = ref(10)
const signInInterval = ref(1800) // 30 minutes in seconds
const isSigned = ref(false)
const canSignIn = ref(false)
const nextSignInTime = ref(0)
const totalSignInCount = ref(0)
const continuousCount = ref(0)
const signInRecords = ref<SignInRecord[]>([])
const showSuccessModal = ref(false)
const showDetailModal = ref(false)
const loading = ref(false)

// Countdown timer
let countdownTimer: ReturnType<typeof setInterval> | null = null

// Computed
const signInBtnText = computed(() => {
  if (isSigned.value) return '已签到'
  if (canSignIn.value) return '签到'
  return '签到'
})

// Methods
function formatDuration(seconds: number): string {
  if (seconds < 60) return `${seconds}秒`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes}分钟`
  const hours = Math.floor(minutes / 60)
  const remainingMinutes = minutes % 60
  if (remainingMinutes === 0) return `${hours}小时`
  return `${hours}小时${remainingMinutes}分钟`
}

function formatCountdown(seconds: number): string {
  const minutes = Math.floor(seconds / 60)
  const secs = seconds % 60
  return `${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
}

function formatTime(timeStr: string): string {
  const date = new Date(timeStr)
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

function getParticleStyle(index: number): Record<string, string> {
  const angle = (index - 1) * 45
  const delay = index * 0.1
  return {
    transform: `rotate(${angle}deg)`,
    animationDelay: `${delay}s`
  }
}

async function loadSignInInfo() {
  if (!props.roomId) return
  try {
    const res = await getSignInInfo(props.roomId)
    signInEnabled.value = res?.enabled ?? false
    signInReward.value = res?.reward_points ?? 10
    signInInterval.value = res?.interval ?? 1800
    isSigned.value = res?.is_signed ?? false
    canSignIn.value = res?.can_sign_in ?? false
    nextSignInTime.value = res?.next_sign_in_seconds ?? 0
    totalSignInCount.value = res?.total_count ?? 0
    continuousCount.value = res?.continuous_count ?? 0
    signInRecords.value = res?.today_records ?? []
    
    // Start countdown if needed
    if (nextSignInTime.value > 0 && !canSignIn.value) {
      startCountdown()
    }
  } catch (err) {
    console.error('Failed to load sign-in info:', err)
  }
}

async function handleSignIn() {
  if (isSigned.value && !canSignIn.value) {
    // Show detail modal if already signed
    showDetailModal.value = true
    return
  }
  
  if (!canSignIn.value || loading.value) return
  
  loading.value = true
  try {
    const res = await doSignIn(props.roomId)
    isSigned.value = true
    canSignIn.value = false
    totalSignInCount.value = res?.total_count ?? totalSignInCount.value + 1
    continuousCount.value = res?.continuous_count ?? continuousCount.value + 1
    nextSignInTime.value = signInInterval.value
    
    // Add to records
    signInRecords.value.unshift({
      time: new Date().toISOString(),
      reward: signInReward.value
    })
    
    // Show success modal
    showSuccessModal.value = true
    
    // Start countdown for next sign-in
    startCountdown()
    
    emit('sign-in-success', signInReward.value)
  } catch (err) {
    console.error('Failed to sign in:', err)
    uni.showToast({ title: '签到失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

function startCountdown() {
  stopCountdown()
  countdownTimer = setInterval(() => {
    if (nextSignInTime.value > 0) {
      nextSignInTime.value--
    } else {
      canSignIn.value = true
      isSigned.value = false
      stopCountdown()
    }
  }, 1000)
}

function stopCountdown() {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
}

// Lifecycle
onMounted(() => {
  loadSignInInfo()
})

onUnmounted(() => {
  stopCountdown()
})

watch(() => props.visible, (val) => {
  if (val) {
    loadSignInInfo()
  }
})

// Expose for parent component
defineExpose({
  refresh: loadSignInInfo,
  showDetail: () => { showDetailModal.value = true }
})
</script>


<style scoped>
.live-sign-in {
  position: relative;
}

/* Entry Button */
.sign-in-entry {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 100rpx;
  min-height: 80rpx;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 40rpx;
  padding: 12rpx 8rpx;
}

.sign-in-entry.is-available {
  background: linear-gradient(135deg, rgba(255, 193, 7, 0.8), rgba(255, 152, 0, 0.8));
  animation: glow 2s infinite;
}

@keyframes glow {
  0%, 100% {
    box-shadow: 0 0 10rpx rgba(255, 193, 7, 0.5);
  }
  50% {
    box-shadow: 0 0 20rpx rgba(255, 193, 7, 0.8);
  }
}

.sign-in-entry.is-signed {
  background: rgba(76, 175, 80, 0.3);
}

.sign-in-icon {
  font-size: 32rpx;
}

.sign-in-text {
  font-size: 20rpx;
  color: #fff;
  margin-top: 4rpx;
}

.countdown {
  font-size: 18rpx;
  color: rgba(255, 255, 255, 0.8);
  margin-top: 4rpx;
}

/* Modal */
.sign-in-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

/* Success Panel */
.success-panel {
  width: 560rpx;
  background: #fff;
  border-radius: 24rpx;
  padding: 40rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  animation: popIn 0.3s ease;
}

@keyframes popIn {
  from {
    opacity: 0;
    transform: scale(0.8);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}

.success-animation {
  position: relative;
  width: 120rpx;
  height: 120rpx;
  margin-bottom: 24rpx;
}

.success-circle {
  width: 100%;
  height: 100%;
  background: linear-gradient(135deg, #4caf50, #8bc34a);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  animation: scaleIn 0.5s ease;
}

@keyframes scaleIn {
  0% {
    transform: scale(0);
  }
  50% {
    transform: scale(1.2);
  }
  100% {
    transform: scale(1);
  }
}

.success-check {
  font-size: 60rpx;
  color: #fff;
  font-weight: bold;
}

.success-particles {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 0;
  height: 0;
}

.particle {
  position: absolute;
  width: 12rpx;
  height: 12rpx;
  background: #ffc107;
  border-radius: 50%;
  animation: particleOut 0.6s ease forwards;
}

@keyframes particleOut {
  0% {
    transform: translateY(0);
    opacity: 1;
  }
  100% {
    transform: translateY(-80rpx);
    opacity: 0;
  }
}

.success-title {
  font-size: 36rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 24rpx;
}

.reward-info {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24rpx 40rpx;
  background: linear-gradient(135deg, #fff8e1, #ffecb3);
  border-radius: 16rpx;
  margin-bottom: 24rpx;
}

.reward-label {
  font-size: 24rpx;
  color: #666;
}

.reward-amount {
  display: flex;
  align-items: baseline;
  margin-top: 8rpx;
}

.amount-num {
  font-size: 48rpx;
  font-weight: 600;
  color: #ff9800;
}

.amount-unit {
  font-size: 24rpx;
  color: #ff9800;
  margin-left: 8rpx;
}

.sign-in-stats {
  display: flex;
  align-items: center;
  width: 100%;
  margin-bottom: 24rpx;
}

.stat-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stat-value {
  font-size: 36rpx;
  font-weight: 600;
  color: #333;
}

.stat-label {
  font-size: 24rpx;
  color: #999;
  margin-top: 4rpx;
}

.stat-divider {
  width: 1rpx;
  height: 60rpx;
  background: #e0e0e0;
}

.close-btn {
  width: 100%;
  height: 80rpx;
  line-height: 80rpx;
  text-align: center;
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  color: #fff;
  font-size: 30rpx;
  border-radius: 40rpx;
}

/* Detail Panel */
.detail-panel {
  width: 620rpx;
  max-height: 80vh;
  background: #fff;
  border-radius: 24rpx;
  display: flex;
  flex-direction: column;
  animation: slideUp 0.3s ease;
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(50rpx);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx 30rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.panel-title {
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
}

.panel-close {
  font-size: 36rpx;
  color: #999;
  padding: 10rpx;
}

.panel-content {
  flex: 1;
  overflow-y: auto;
  padding: 24rpx 30rpx;
}

/* Rule Section */
.rule-section {
  margin-bottom: 32rpx;
}

.section-title {
  font-size: 28rpx;
  font-weight: 500;
  color: #333;
  margin-bottom: 16rpx;
  display: block;
}

.rule-list {
  background: #f9f9f9;
  border-radius: 12rpx;
  padding: 16rpx 20rpx;
}

.rule-item {
  display: flex;
  align-items: flex-start;
  padding: 8rpx 0;
}

.rule-dot {
  color: #ff9800;
  margin-right: 12rpx;
  font-weight: bold;
}

.rule-text {
  font-size: 26rpx;
  color: #666;
  flex: 1;
}

/* Record Section */
.record-section {
  margin-bottom: 16rpx;
}

.record-list {
  background: #f9f9f9;
  border-radius: 12rpx;
  padding: 8rpx 20rpx;
}

.record-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
}

.record-item:last-child {
  border-bottom: none;
}

.record-time {
  font-size: 26rpx;
  color: #666;
}

.record-reward {
  font-size: 26rpx;
  color: #4caf50;
  font-weight: 500;
}

.empty-records {
  padding: 40rpx;
  text-align: center;
  color: #999;
  font-size: 26rpx;
  background: #f9f9f9;
  border-radius: 12rpx;
}
</style>
