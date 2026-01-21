<template>
  <view class="live-reward" v-if="visible">
    <!-- 奖励入口按钮 -->
    <view class="reward-entry" @click="showRewardPanel = true" v-if="!showRewardPanel">
      <view class="reward-icon">🎁</view>
      <view class="reward-badge" v-if="claimableCount > 0">{{ claimableCount }}</view>
      <view class="reward-progress" v-if="currentReward">
        <view class="progress-bar" :style="{ width: progressPercent + '%' }"></view>
      </view>
    </view>

    <!-- 奖励面板弹窗 -->
    <view class="reward-modal" v-if="showRewardPanel" @click="showRewardPanel = false">
      <view class="reward-panel" @click.stop>
        <view class="panel-header">
          <text class="panel-title">观看奖励</text>
          <view class="panel-close" @click="showRewardPanel = false">✕</view>
        </view>

        <view class="panel-content">
          <!-- 当前观看时长 -->
          <view class="watch-time-info">
            <view class="watch-icon">⏱️</view>
            <view class="watch-text">
              <text class="watch-label">已观看</text>
              <text class="watch-duration">{{ formatDuration(watchDuration) }}</text>
            </view>
          </view>

          <!-- 奖励列表 -->
          <view class="reward-list" v-if="rewardList.length > 0">
            <view 
              class="reward-item" 
              v-for="reward in rewardList" 
              :key="reward.id"
              :class="{ 
                'is-claimed': reward.status === 'claimed',
                'is-claimable': reward.status === 'eligible'
              }"
            >
              <view class="reward-left">
                <view class="reward-type-icon">
                  {{ getRewardIcon(reward.type) }}
                </view>
                <view class="reward-info">
                  <text class="reward-name">{{ reward.name }}</text>
                  <text class="reward-condition">观看{{ formatDuration(reward.watch_duration) }}</text>
                </view>
              </view>
              <view class="reward-right">
                <view class="reward-value">
                  <text class="value-num">{{ formatRewardValue(reward) }}</text>
                  <text class="value-unit">{{ getRewardUnit(reward.type) }}</text>
                </view>
                <view 
                  class="claim-btn"
                  :class="{ 
                    'is-disabled': reward.status === 'pending',
                    'is-claimed': reward.status === 'claimed'
                  }"
                  @click="handleClaim(reward)"
                >
                  {{ getClaimBtnText(reward.status) }}
                </view>
              </view>
              <!-- 进度条 -->
              <view class="reward-progress-bar" v-if="reward.status === 'pending'">
                <view 
                  class="progress-fill" 
                  :style="{ width: getRewardProgress(reward) + '%' }"
                ></view>
              </view>
            </view>
          </view>

          <!-- 空状态 -->
          <view class="empty-state" v-else>
            <text class="empty-icon">🎁</text>
            <text class="empty-text">暂无观看奖励活动</text>
          </view>
        </view>

        <!-- 底部提示 -->
        <view class="panel-footer" v-if="rewardList.length > 0">
          <text class="footer-tip">💡 持续观看直播可获得更多奖励</text>
        </view>
      </view>
    </view>

    <!-- 领取成功动画 -->
    <view class="claim-success-toast" v-if="showClaimSuccess">
      <view class="success-icon">🎉</view>
      <text class="success-text">{{ claimSuccessText }}</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { getWatchRewardInfo, claimWatchReward, getWatchRewardProgress } from '../../api'

interface WatchReward {
  id: string
  name: string
  type: 'cash' | 'points' | 'coupon'
  watch_duration: number
  amount: number
  status: 'pending' | 'eligible' | 'claimed' | 'expired'
}

const props = defineProps<{
  roomId: string
  visible?: boolean
}>()

const emit = defineEmits<{
  (e: 'claim-success', reward: WatchReward): void
}>()

// State
const showRewardPanel = ref(false)
const rewardList = ref<WatchReward[]>([])
const watchDuration = ref(0)
const loading = ref(false)
const showClaimSuccess = ref(false)
const claimSuccessText = ref('')

// Watch duration timer
let durationTimer: ReturnType<typeof setInterval> | null = null

// Computed
const claimableCount = computed(() => {
  return rewardList.value.filter(r => r.status === 'eligible').length
})

const currentReward = computed(() => {
  return rewardList.value.find(r => r.status === 'pending')
})

const progressPercent = computed(() => {
  if (!currentReward.value) return 0
  return Math.min(100, (watchDuration.value / currentReward.value.watch_duration) * 100)
})

// Methods
function formatDuration(seconds: number): string {
  if (seconds < 60) return `${seconds}秒`
  const minutes = Math.floor(seconds / 60)
  const remainingSeconds = seconds % 60
  if (remainingSeconds === 0) return `${minutes}分钟`
  return `${minutes}分${remainingSeconds}秒`
}

function getRewardIcon(type: string): string {
  const icons: Record<string, string> = {
    cash: '💰',
    points: '⭐',
    coupon: '🎫'
  }
  return icons[type] || '🎁'
}

function getRewardUnit(type: string): string {
  const units: Record<string, string> = {
    cash: '元',
    points: '积分',
    coupon: ''
  }
  return units[type] || ''
}

function formatRewardValue(reward: WatchReward): string {
  if (reward.type === 'coupon') return '优惠券'
  return reward.amount.toString()
}

function getClaimBtnText(status: string): string {
  const texts: Record<string, string> = {
    pending: '未达标',
    eligible: '领取',
    claimed: '已领取',
    expired: '已过期'
  }
  return texts[status] || '领取'
}

function getRewardProgress(reward: WatchReward): number {
  return Math.min(100, (watchDuration.value / reward.watch_duration) * 100)
}

async function loadRewardInfo() {
  if (!props.roomId) return
  try {
    const res = await getWatchRewardInfo(props.roomId)
    rewardList.value = res?.rewards || []
    watchDuration.value = res?.watch_duration || 0
  } catch (err) {
    console.error('Failed to load reward info:', err)
  }
}

async function loadProgress() {
  if (!props.roomId) return
  try {
    const res = await getWatchRewardProgress(props.roomId)
    watchDuration.value = res?.watch_duration || watchDuration.value
    // Update reward statuses
    if (res?.rewards) {
      res.rewards.forEach((r: WatchReward) => {
        const existing = rewardList.value.find(e => e.id === r.id)
        if (existing) {
          existing.status = r.status
        }
      })
    }
  } catch (err) {
    console.error('Failed to load progress:', err)
  }
}

async function handleClaim(reward: WatchReward) {
  if (reward.status !== 'eligible' || loading.value) return
  
  loading.value = true
  try {
    await claimWatchReward(props.roomId, reward.id)
    reward.status = 'claimed'
    
    // Show success toast
    claimSuccessText.value = `成功领取 ${formatRewardValue(reward)}${getRewardUnit(reward.type)}`
    showClaimSuccess.value = true
    setTimeout(() => {
      showClaimSuccess.value = false
    }, 2000)
    
    emit('claim-success', reward)
  } catch (err) {
    console.error('Failed to claim reward:', err)
    uni.showToast({ title: '领取失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

function startDurationTimer() {
  if (durationTimer) return
  durationTimer = setInterval(() => {
    watchDuration.value++
    // Check if any reward becomes claimable
    rewardList.value.forEach(reward => {
      if (reward.status === 'pending' && watchDuration.value >= reward.watch_duration) {
        reward.status = 'eligible'
      }
    })
  }, 1000)
}

function stopDurationTimer() {
  if (durationTimer) {
    clearInterval(durationTimer)
    durationTimer = null
  }
}

// Lifecycle
onMounted(() => {
  loadRewardInfo()
  startDurationTimer()
  // Periodically sync with server
  const syncTimer = setInterval(loadProgress, 60000)
  onUnmounted(() => {
    clearInterval(syncTimer)
  })
})

onUnmounted(() => {
  stopDurationTimer()
})

watch(() => props.visible, (val) => {
  if (val) {
    startDurationTimer()
  } else {
    stopDurationTimer()
  }
})

// Expose for parent component
defineExpose({
  refresh: loadRewardInfo,
  showPanel: () => { showRewardPanel.value = true }
})
</script>


<style scoped>
.live-reward {
  position: relative;
}

/* Entry Button */
.reward-entry {
  position: relative;
  width: 80rpx;
  height: 80rpx;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-direction: column;
}

.reward-icon {
  font-size: 36rpx;
}

.reward-badge {
  position: absolute;
  top: -8rpx;
  right: -8rpx;
  min-width: 32rpx;
  height: 32rpx;
  line-height: 32rpx;
  text-align: center;
  background: #ff4d4f;
  color: #fff;
  font-size: 20rpx;
  border-radius: 16rpx;
  padding: 0 8rpx;
}

.reward-progress {
  position: absolute;
  bottom: 4rpx;
  left: 8rpx;
  right: 8rpx;
  height: 4rpx;
  background: rgba(255, 255, 255, 0.3);
  border-radius: 2rpx;
  overflow: hidden;
}

.progress-bar {
  height: 100%;
  background: #ffc107;
  border-radius: 2rpx;
  transition: width 0.3s ease;
}

/* Modal */
.reward-modal {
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

.reward-panel {
  width: 100%;
  max-height: 70vh;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  display: flex;
  flex-direction: column;
  animation: slideUp 0.3s ease;
}

@keyframes slideUp {
  from {
    transform: translateY(100%);
  }
  to {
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
  padding: 20rpx 30rpx;
}

/* Watch Time Info */
.watch-time-info {
  display: flex;
  align-items: center;
  padding: 24rpx;
  background: linear-gradient(135deg, #fff8e1, #ffecb3);
  border-radius: 16rpx;
  margin-bottom: 24rpx;
}

.watch-icon {
  font-size: 48rpx;
  margin-right: 16rpx;
}

.watch-text {
  display: flex;
  flex-direction: column;
}

.watch-label {
  font-size: 24rpx;
  color: #666;
}

.watch-duration {
  font-size: 36rpx;
  font-weight: 600;
  color: #ff9800;
}

/* Reward List */
.reward-list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.reward-item {
  position: relative;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx;
  background: #f9f9f9;
  border-radius: 16rpx;
  overflow: hidden;
}

.reward-item.is-claimed {
  opacity: 0.6;
}

.reward-item.is-claimable {
  background: linear-gradient(135deg, #e8f5e9, #c8e6c9);
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0%, 100% {
    box-shadow: 0 0 0 0 rgba(76, 175, 80, 0.4);
  }
  50% {
    box-shadow: 0 0 0 10rpx rgba(76, 175, 80, 0);
  }
}

.reward-left {
  display: flex;
  align-items: center;
  flex: 1;
}

.reward-type-icon {
  width: 64rpx;
  height: 64rpx;
  background: #fff;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32rpx;
  margin-right: 16rpx;
}

.reward-info {
  display: flex;
  flex-direction: column;
}

.reward-name {
  font-size: 28rpx;
  font-weight: 500;
  color: #333;
}

.reward-condition {
  font-size: 24rpx;
  color: #999;
  margin-top: 4rpx;
}

.reward-right {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.reward-value {
  text-align: right;
}

.value-num {
  font-size: 32rpx;
  font-weight: 600;
  color: #ff4d4f;
}

.value-unit {
  font-size: 22rpx;
  color: #ff4d4f;
  margin-left: 4rpx;
}

.claim-btn {
  padding: 12rpx 28rpx;
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  color: #fff;
  font-size: 26rpx;
  border-radius: 28rpx;
}

.claim-btn.is-disabled {
  background: #e0e0e0;
  color: #999;
}

.claim-btn.is-claimed {
  background: #bdbdbd;
  color: #fff;
}

/* Progress Bar */
.reward-progress-bar {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 6rpx;
  background: rgba(0, 0, 0, 0.1);
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #ffc107, #ff9800);
  transition: width 0.3s ease;
}

/* Empty State */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60rpx 0;
}

.empty-icon {
  font-size: 80rpx;
  margin-bottom: 16rpx;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
}

/* Footer */
.panel-footer {
  padding: 20rpx 30rpx;
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
  border-top: 1rpx solid #f0f0f0;
  text-align: center;
}

.footer-tip {
  font-size: 24rpx;
  color: #999;
}

/* Success Toast */
.claim-success-toast {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 40rpx 60rpx;
  background: rgba(0, 0, 0, 0.8);
  border-radius: 16rpx;
  z-index: 2000;
  animation: fadeInOut 2s ease;
}

@keyframes fadeInOut {
  0% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.8);
  }
  20% {
    opacity: 1;
    transform: translate(-50%, -50%) scale(1);
  }
  80% {
    opacity: 1;
    transform: translate(-50%, -50%) scale(1);
  }
  100% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.8);
  }
}

.success-icon {
  font-size: 64rpx;
  margin-bottom: 16rpx;
}

.success-text {
  font-size: 28rpx;
  color: #fff;
  white-space: nowrap;
}
</style>
