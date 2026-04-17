<template>
  <view class="red-packet-float" v-if="activePacket">
    <!-- 大图标入场动画 -->
    <view 
      class="packet-entrance" 
      v-if="showEntrance"
      @click="handleEntranceClick"
    >
      <view class="entrance-icon">
        <view class="red-packet-3d">
          <view class="packet-front">
            <view class="packet-gold-circle">
              <text class="gold-text">福</text>
            </view>
            <view class="packet-shine"></view>
          </view>
        </view>
        <text class="entrance-text">红包来啦！</text>
        <text class="entrance-sub">点击领取</text>
      </view>
    </view>

    <!-- 缩小后的悬浮图标 -->
    <view 
      class="packet-mini" 
      v-else
      :class="{ 'is-expanded': showDetail }"
      @click="toggleDetail"
    >
      <view class="mini-packet">
        <view class="mini-packet-inner">
          <view class="mini-gold-dot"></view>
        </view>
        <view class="mini-shine"></view>
      </view>
      <view class="mini-countdown">
        <text>{{ formatCountdown }}</text>
      </view>
    </view>

    <!-- 展开的详情面板 -->
    <view class="packet-detail-panel" v-if="showDetail" @click.stop>
      <view class="detail-header">
        <view class="header-decoration"></view>
        <text class="detail-title">🧧 红包</text>
        <text class="detail-participants">{{ activePacket.claimed_count || 0 }}人已参加</text>
        <view class="close-btn" @click="showDetail = false">
          <text>✕</text>
        </view>
      </view>

      <view class="detail-body">
        <view class="countdown-section">
          <view class="countdown-display">
            <text class="countdown-time">{{ formatCountdown }}</text>
            <text class="countdown-label">倒计时</text>
          </view>
          <view class="divider"></view>
          <view class="amount-display">
            <text class="amount-value">¥{{ activePacket.total_amount }}</text>
            <text class="amount-label">{{ activePacket.total_num }}个红包</text>
          </view>
        </view>

        <view class="packet-info">
          <text class="packet-name">{{ activePacket.name }}</text>
          <view class="packet-type">
            <text>{{ activePacket.type === 'random' ? '🎲 拼手气红包' : '💰 普通红包' }}</text>
          </view>
        </view>

        <view class="action-section">
          <view 
            class="claim-btn" 
            :class="{ 'is-disabled': !canClaim }"
            @click="handleClaim"
          >
            <text v-if="canClaim">🎁 立即领取</text>
            <text v-else-if="hasClaimed">✅ 已领取</text>
            <text v-else>⏳ 等待开抢</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 领取弹窗 -->
    <RedPacketPopup
      :visible="showClaimPopup"
      :red-packet="activePacket"
      :room-id="roomId"
      @close="handleClaimClose"
      @claim-success="handleClaimSuccess"
      @claim-fail="handleClaimFail"
    />
  </view>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import RedPacketPopup from './RedPacketPopup.vue'

interface RedPacket {
  id: string
  name: string
  type: 'random' | 'fixed'
  reward_type?: 'cash' | 'points'
  total_count?: number
  cashout_type: 'balance' | 'wechat'
  total_amount: number
  total_num: number
  remain_num: number
  status: 'pending' | 'sent' | 'finished' | 'expired'
  scheduled_at?: string
  sent_at?: string
  claimed_count?: number
}

interface ActiveRedPacket extends RedPacket {
  reward_type: 'cash' | 'points'
  total_count: number
}

const props = defineProps<{
  roomId: string
  redPackets?: RedPacket[]
}>()

const emit = defineEmits<{
  (e: 'claim-success', result: any): void
  (e: 'claim-fail', result: any): void
}>()

// 状态
const showEntrance = ref(false)
const showDetail = ref(false)
const showClaimPopup = ref(false)
const countdown = ref(0)
const hasClaimed = ref(false)

let countdownTimer: ReturnType<typeof setInterval> | null = null
let entranceTimer: ReturnType<typeof setTimeout> | null = null

// 当前活跃的红包（已发送且未领完）
const activePacket = computed<ActiveRedPacket | null>(() => {
  if (!props.redPackets || props.redPackets.length === 0) return null
  const packet = props.redPackets.find(p => p.status === 'sent' && p.remain_num > 0)
  if (!packet) return null
  return {
    ...packet,
    reward_type: packet.reward_type || (packet.cashout_type === 'wechat' ? 'cash' : 'points') as 'cash' | 'points',
    total_count: packet.total_count || packet.total_num,
  }
})

// 是否可以领取
const canClaim = computed(() => {
  return activePacket.value && activePacket.value.status === 'sent' && !hasClaimed.value
})

// 格式化倒计时
const formatCountdown = computed(() => {
  const minutes = Math.floor(countdown.value / 60)
  const seconds = countdown.value % 60
  return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
})

// 开始倒计时
function startCountdown() {
  if (countdownTimer) {
    clearInterval(countdownTimer)
  }
  
  // 默认5分钟倒计时，或者根据红包设置
  countdown.value = 300
  
  countdownTimer = setInterval(() => {
    if (countdown.value > 0) {
      countdown.value--
    } else {
      if (countdownTimer) {
        clearInterval(countdownTimer)
      }
    }
  }, 1000)
}

// 显示入场动画
function showEntranceAnimation() {
  showEntrance.value = true
  
  // 3秒后自动缩小
  entranceTimer = setTimeout(() => {
    showEntrance.value = false
  }, 3000)
}

// 点击入场动画
function handleEntranceClick() {
  if (entranceTimer) {
    clearTimeout(entranceTimer)
  }
  showEntrance.value = false
  showDetail.value = true
}

// 切换详情显示
function toggleDetail() {
  showDetail.value = !showDetail.value
}

// 领取红包
function handleClaim() {
  if (!canClaim.value) return
  showClaimPopup.value = true
}

// 关闭领取弹窗
function handleClaimClose() {
  showClaimPopup.value = false
}

// 领取成功
function handleClaimSuccess(result: any) {
  hasClaimed.value = true
  showClaimPopup.value = false
  showDetail.value = false
  emit('claim-success', result)
}

// 领取失败
function handleClaimFail(result: any) {
  emit('claim-fail', result)
}

// 监听红包变化
watch(activePacket, (newPacket, oldPacket) => {
  if (newPacket && (!oldPacket || newPacket.id !== oldPacket.id)) {
    // 新红包出现，显示入场动画
    showEntranceAnimation()
    startCountdown()
    hasClaimed.value = false
  }
}, { immediate: true })

onMounted(() => {
  if (activePacket.value) {
    showEntranceAnimation()
    startCountdown()
  }
})

onUnmounted(() => {
  if (countdownTimer) {
    clearInterval(countdownTimer)
  }
  if (entranceTimer) {
    clearTimeout(entranceTimer)
  }
})
</script>


<style scoped>
.red-packet-float {
  position: fixed;
  z-index: 999;
}

/* 入场动画 - 大图标 */
.packet-entrance {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  animation: entranceAppear 0.6s cubic-bezier(0.34, 1.56, 0.64, 1), entranceShrink 0.5s ease-in 2.5s forwards;
}

@keyframes entranceAppear {
  0% {
    transform: translate(-50%, -50%) scale(0) rotate(-10deg);
    opacity: 0;
  }
  60% {
    transform: translate(-50%, -50%) scale(1.1) rotate(5deg);
  }
  100% {
    transform: translate(-50%, -50%) scale(1) rotate(0deg);
    opacity: 1;
  }
}

@keyframes entranceShrink {
  0% {
    transform: translate(-50%, -50%) scale(1);
    opacity: 1;
  }
  100% {
    transform: translate(-50%, -50%) scale(0);
    opacity: 0;
  }
}

.entrance-icon {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 24rpx;
}

/* 3D红包样式 */
.red-packet-3d {
  width: 200rpx;
  height: 260rpx;
  perspective: 1000rpx;
}

.packet-front {
  width: 100%;
  height: 100%;
  background: linear-gradient(145deg, #ff5252 0%, #d32f2f 50%, #b71c1c 100%);
  border-radius: 16rpx 16rpx 24rpx 24rpx;
  position: relative;
  box-shadow: 
    0 8rpx 32rpx rgba(211, 47, 47, 0.5),
    inset 0 2rpx 0 rgba(255, 255, 255, 0.3),
    inset 0 -4rpx 0 rgba(0, 0, 0, 0.1);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.packet-front::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 60rpx;
  background: linear-gradient(180deg, #ff7043 0%, #ff5252 100%);
  border-radius: 16rpx 16rpx 0 0;
}

.packet-front::after {
  content: '';
  position: absolute;
  top: 50rpx;
  left: 50%;
  transform: translateX(-50%);
  width: 100rpx;
  height: 16rpx;
  background: linear-gradient(90deg, #ffd54f, #ffb300, #ffd54f);
  border-radius: 8rpx;
  box-shadow: 0 2rpx 8rpx rgba(255, 179, 0, 0.5);
}

.packet-gold-circle {
  width: 100rpx;
  height: 100rpx;
  background: linear-gradient(145deg, #ffd54f 0%, #ffb300 50%, #ff8f00 100%);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 
    0 4rpx 16rpx rgba(255, 143, 0, 0.5),
    inset 0 2rpx 4rpx rgba(255, 255, 255, 0.5);
  margin-top: 40rpx;
}

.gold-text {
  font-size: 56rpx;
  color: #b71c1c;
  font-weight: bold;
  text-shadow: 0 1rpx 2rpx rgba(255, 255, 255, 0.3);
}

.packet-shine {
  position: absolute;
  top: -50%;
  left: -50%;
  width: 200%;
  height: 200%;
  background: linear-gradient(
    45deg,
    transparent 40%,
    rgba(255, 255, 255, 0.3) 50%,
    transparent 60%
  );
  animation: shine 3s ease-in-out infinite;
}

@keyframes shine {
  0%, 100% {
    transform: translateX(-100%) rotate(45deg);
  }
  50% {
    transform: translateX(100%) rotate(45deg);
  }
}

.entrance-text {
  font-size: 40rpx;
  color: #fff;
  font-weight: bold;
  text-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.4);
}

.entrance-sub {
  font-size: 28rpx;
  color: rgba(255, 255, 255, 0.9);
  text-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.3);
}

/* 缩小后的悬浮图标 */
.packet-mini {
  position: fixed;
  left: 20rpx;
  top: 300rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  animation: miniAppear 0.3s ease-out;
}

@keyframes miniAppear {
  0% {
    transform: scale(0);
    opacity: 0;
  }
  100% {
    transform: scale(1);
    opacity: 1;
  }
}

.mini-packet {
  width: 88rpx;
  height: 108rpx;
  background: linear-gradient(145deg, #ff5252 0%, #d32f2f 50%, #b71c1c 100%);
  border-radius: 12rpx 12rpx 18rpx 18rpx;
  position: relative;
  box-shadow: 
    0 6rpx 20rpx rgba(211, 47, 47, 0.5),
    inset 0 1rpx 0 rgba(255, 255, 255, 0.3);
  animation: packetFloat 2s ease-in-out infinite;
  overflow: hidden;
}

.mini-packet::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 24rpx;
  background: linear-gradient(180deg, #ff7043 0%, #ff5252 100%);
  border-radius: 12rpx 12rpx 0 0;
}

.mini-packet::after {
  content: '';
  position: absolute;
  top: 20rpx;
  left: 50%;
  transform: translateX(-50%);
  width: 40rpx;
  height: 8rpx;
  background: linear-gradient(90deg, #ffd54f, #ffb300);
  border-radius: 4rpx;
}

.mini-packet-inner {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -30%);
}

.mini-gold-dot {
  width: 40rpx;
  height: 40rpx;
  background: linear-gradient(145deg, #ffd54f 0%, #ffb300 100%);
  border-radius: 50%;
  box-shadow: 0 2rpx 8rpx rgba(255, 143, 0, 0.5);
}

.mini-shine {
  position: absolute;
  top: 0;
  left: -100%;
  width: 50%;
  height: 100%;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(255, 255, 255, 0.4),
    transparent
  );
  animation: miniShine 2s ease-in-out infinite;
}

@keyframes miniShine {
  0%, 100% {
    left: -100%;
  }
  50% {
    left: 200%;
  }
}

@keyframes packetFloat {
  0%, 100% {
    transform: translateY(0) rotate(-2deg);
  }
  50% {
    transform: translateY(-8rpx) rotate(2deg);
  }
}

.mini-countdown {
  margin-top: 12rpx;
  background: linear-gradient(135deg, rgba(0, 0, 0, 0.8), rgba(0, 0, 0, 0.6));
  padding: 6rpx 16rpx;
  border-radius: 20rpx;
  border: 1rpx solid rgba(255, 255, 255, 0.1);
}

.mini-countdown text {
  font-size: 22rpx;
  color: #fff;
  font-weight: 600;
  font-family: 'SF Mono', monospace;
}

/* 展开的详情面板 */
.packet-detail-panel {
  position: fixed;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  width: 580rpx;
  background: #fff;
  border-radius: 28rpx;
  overflow: hidden;
  box-shadow: 0 20rpx 80rpx rgba(0, 0, 0, 0.25);
  animation: panelAppear 0.3s ease-out;
}

@keyframes panelAppear {
  0% {
    transform: translate(-50%, -50%) scale(0.8);
    opacity: 0;
  }
  100% {
    transform: translate(-50%, -50%) scale(1);
    opacity: 1;
  }
}

.detail-header {
  padding: 36rpx 30rpx 24rpx;
  text-align: center;
  position: relative;
  background: linear-gradient(145deg, #ff5252 0%, #d32f2f 100%);
}

.header-decoration {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 100%;
  background: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'%3E%3Ccircle cx='20' cy='20' r='2' fill='rgba(255,255,255,0.1)'/%3E%3Ccircle cx='80' cy='30' r='3' fill='rgba(255,255,255,0.1)'/%3E%3Ccircle cx='40' cy='70' r='2' fill='rgba(255,255,255,0.1)'/%3E%3C/svg%3E");
  opacity: 0.5;
}

.detail-title {
  font-size: 36rpx;
  font-weight: bold;
  color: #fff;
  position: relative;
}

.detail-participants {
  display: block;
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.85);
  margin-top: 8rpx;
  position: relative;
}

.close-btn {
  position: absolute;
  right: 20rpx;
  top: 20rpx;
  width: 52rpx;
  height: 52rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 50%;
}

.close-btn text {
  font-size: 28rpx;
  color: #fff;
}

.detail-body {
  padding: 32rpx;
}

.countdown-section {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 28rpx 20rpx;
  background: linear-gradient(135deg, #fff8f8 0%, #fff 100%);
  border-radius: 20rpx;
  margin-bottom: 28rpx;
  border: 1rpx solid #ffebee;
}

.countdown-display,
.amount-display {
  flex: 1;
  text-align: center;
}

.countdown-time {
  font-size: 52rpx;
  font-weight: bold;
  color: #d32f2f;
  font-family: 'SF Mono', monospace;
}

.countdown-label {
  display: block;
  font-size: 22rpx;
  color: #d32f2f;
  margin-top: 6rpx;
}

.divider {
  width: 1rpx;
  height: 70rpx;
  background: linear-gradient(180deg, transparent, #ffcdd2, transparent);
}

.amount-value {
  font-size: 44rpx;
  font-weight: bold;
  color: #333;
}

.amount-label {
  display: block;
  font-size: 22rpx;
  color: #999;
  margin-top: 6rpx;
}

.packet-info {
  text-align: center;
  margin-bottom: 28rpx;
}

.packet-name {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
}

.packet-type {
  margin-top: 12rpx;
}

.packet-type text {
  font-size: 24rpx;
  color: #d32f2f;
  background: linear-gradient(135deg, #ffebee 0%, #fff 100%);
  padding: 10rpx 24rpx;
  border-radius: 24rpx;
  border: 1rpx solid #ffcdd2;
}

.action-section {
  padding-top: 16rpx;
}

.claim-btn {
  background: linear-gradient(135deg, #ff5252 0%, #d32f2f 100%);
  padding: 28rpx;
  border-radius: 48rpx;
  text-align: center;
  box-shadow: 0 8rpx 24rpx rgba(211, 47, 47, 0.35);
  transition: all 0.2s;
}

.claim-btn text {
  font-size: 32rpx;
  color: #fff;
  font-weight: bold;
}

.claim-btn.is-disabled {
  background: linear-gradient(135deg, #bdbdbd 0%, #9e9e9e 100%);
  box-shadow: none;
}

.claim-btn:active:not(.is-disabled) {
  transform: scale(0.98);
  box-shadow: 0 4rpx 12rpx rgba(211, 47, 47, 0.35);
}
</style>
