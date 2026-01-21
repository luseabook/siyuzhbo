<template>
  <view class="red-packet-popup" v-if="visible" @click="handleClose">
    <view class="popup-content" @click.stop>
      <!-- 红包封面 -->
      <view class="packet-cover" :class="{ 'is-opened': isOpened }">
        <!-- 未打开状态 -->
        <view class="cover-front" v-if="!isOpened">
          <view class="packet-top">
            <view class="gold-circle">
              <text class="gold-text">福</text>
            </view>
          </view>
          <view class="packet-body">
            <view class="sender-info">
              <text class="sender-name">{{ redPacket?.sender_name || '主播' }}</text>
              <text class="sender-label">发出的红包</text>
            </view>
            <view class="packet-message" v-if="redPacket?.message">
              <text>{{ redPacket.message }}</text>
            </view>
            <view class="open-btn" @click="handleOpen" :class="{ 'is-loading': opening }">
              <view class="open-btn-inner">
                <text v-if="!opening">開</text>
                <view v-else class="loading-spinner"></view>
              </view>
            </view>
          </view>
        </view>

        <!-- 已打开状态 -->
        <view class="cover-back" v-else>
          <view class="result-header">
            <view class="sender-avatar">
              <image v-if="redPacket?.sender_avatar" :src="redPacket.sender_avatar" mode="aspectFill" />
              <text v-else class="avatar-placeholder">🎁</text>
            </view>
            <text class="sender-name">{{ redPacket?.sender_name || '主播' }}的红包</text>
          </view>

          <view class="result-content">
            <!-- 领取成功 -->
            <view class="success-result" v-if="claimResult?.success">
              <text class="amount-value">{{ claimResult.amount }}</text>
              <text class="amount-unit">{{ getAmountUnit() }}</text>
              <text class="result-tip">已存入{{ getTargetText() }}</text>
            </view>

            <!-- 已抢完 -->
            <view class="empty-result" v-else-if="claimResult?.empty">
              <text class="empty-icon">😢</text>
              <text class="empty-text">手慢了，红包已被抢完</text>
            </view>

            <!-- 已领取过 -->
            <view class="claimed-result" v-else-if="claimResult?.already_claimed">
              <text class="claimed-icon">✅</text>
              <text class="claimed-text">您已领取过该红包</text>
              <text class="claimed-amount">领取金额: {{ claimResult.claimed_amount }}{{ getAmountUnit() }}</text>
            </view>

            <!-- 领取失败 -->
            <view class="error-result" v-else>
              <text class="error-icon">❌</text>
              <text class="error-text">{{ claimResult?.message || '领取失败' }}</text>
            </view>
          </view>

          <!-- 红包详情 -->
          <view class="packet-detail" v-if="redPacket">
            <view class="detail-row">
              <text class="detail-label">红包类型</text>
              <text class="detail-value">{{ getPacketTypeText() }}</text>
            </view>
            <view class="detail-row">
              <text class="detail-label">已领取</text>
              <text class="detail-value">{{ redPacket.claimed_count || 0 }}/{{ redPacket.total_count }}</text>
            </view>
          </view>

          <!-- 查看记录按钮 -->
          <view class="action-btns">
            <view class="view-records-btn" @click="goToRecords">
              <text>查看我的红包记录</text>
            </view>
          </view>
        </view>
      </view>

      <!-- 关闭按钮 -->
      <view class="close-btn" @click="handleClose">
        <text>✕</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { claimRedPacket } from '../../api'

interface RedPacket {
  id: string
  name: string
  type: 'random' | 'fixed'
  reward_type: 'cash' | 'points'
  total_amount: number
  total_count: number
  claimed_count?: number
  sender_name?: string
  sender_avatar?: string
  message?: string
}

interface ClaimResult {
  success: boolean
  amount?: number
  empty?: boolean
  already_claimed?: boolean
  claimed_amount?: number
  message?: string
}

const props = defineProps<{
  visible: boolean
  redPacket?: RedPacket | null
  roomId: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'claim-success', result: ClaimResult): void
  (e: 'claim-fail', result: ClaimResult): void
}>()

const isOpened = ref(false)
const opening = ref(false)
const claimResult = ref<ClaimResult | null>(null)

// 打开红包
async function handleOpen() {
  if (opening.value || !props.redPacket) return
  
  opening.value = true
  
  try {
    const result = await claimRedPacket(props.redPacket.id)
    claimResult.value = result
    isOpened.value = true
    
    if (result.success) {
      emit('claim-success', result)
    } else {
      emit('claim-fail', result)
    }
  } catch (err: any) {
    console.error('Claim red packet error:', err)
    claimResult.value = {
      success: false,
      message: err.message || '领取失败，请重试'
    }
    isOpened.value = true
    emit('claim-fail', claimResult.value)
  } finally {
    opening.value = false
  }
}

// 关闭弹窗
function handleClose() {
  emit('close')
}

// 跳转到红包记录
function goToRecords() {
  emit('close')
  uni.navigateTo({
    url: '/pages/users/red-packet/list'
  })
}

// 获取金额单位
function getAmountUnit(): string {
  return props.redPacket?.reward_type === 'points' ? '积分' : '元'
}

// 获取目标文本
function getTargetText(): string {
  return props.redPacket?.reward_type === 'points' ? '积分账户' : '余额账户'
}

// 获取红包类型文本
function getPacketTypeText(): string {
  return props.redPacket?.type === 'random' ? '拼手气红包' : '普通红包'
}

// 监听visible变化，重置状态
watch(() => props.visible, (val) => {
  if (val) {
    isOpened.value = false
    claimResult.value = null
    opening.value = false
  }
})
</script>

<style scoped>
.red-packet-popup {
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
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.packet-cover {
  width: 560rpx;
  min-height: 700rpx;
  perspective: 1000px;
  transform-style: preserve-3d;
}

.cover-front,
.cover-back {
  width: 100%;
  min-height: 700rpx;
  border-radius: 24rpx;
  overflow: hidden;
}

/* 未打开状态 */
.cover-front {
  background: linear-gradient(180deg, #ff4d4f 0%, #d32f2f 100%);
  display: flex;
  flex-direction: column;
  animation: packetAppear 0.5s ease;
}

@keyframes packetAppear {
  0% {
    transform: scale(0.5) rotateY(-30deg);
    opacity: 0;
  }
  100% {
    transform: scale(1) rotateY(0);
    opacity: 1;
  }
}

.packet-top {
  height: 200rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(180deg, #ff6b6b 0%, #ff4d4f 100%);
  position: relative;
}

.packet-top::after {
  content: '';
  position: absolute;
  bottom: -30rpx;
  left: 50%;
  transform: translateX(-50%);
  width: 0;
  height: 0;
  border-left: 60rpx solid transparent;
  border-right: 60rpx solid transparent;
  border-top: 30rpx solid #ff4d4f;
}

.gold-circle {
  width: 140rpx;
  height: 140rpx;
  background: linear-gradient(135deg, #ffd700, #ffb300);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4rpx 20rpx rgba(255, 193, 7, 0.5);
}

.gold-text {
  font-size: 72rpx;
  color: #d32f2f;
  font-weight: bold;
}

.packet-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 60rpx 40rpx 40rpx;
}

.sender-info {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 24rpx;
}

.sender-name {
  font-size: 36rpx;
  color: #ffd700;
  font-weight: 600;
}

.sender-label {
  font-size: 28rpx;
  color: rgba(255, 255, 255, 0.8);
  margin-top: 8rpx;
}

.packet-message {
  background: rgba(255, 255, 255, 0.1);
  padding: 16rpx 32rpx;
  border-radius: 24rpx;
  margin-bottom: 40rpx;
}

.packet-message text {
  font-size: 28rpx;
  color: #fff;
}

.open-btn {
  margin-top: auto;
}

.open-btn-inner {
  width: 140rpx;
  height: 140rpx;
  background: linear-gradient(135deg, #ffd700, #ffb300);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 8rpx 30rpx rgba(255, 193, 7, 0.5);
  transition: transform 0.2s ease;
}

.open-btn:active .open-btn-inner {
  transform: scale(0.95);
}

.open-btn-inner text {
  font-size: 56rpx;
  color: #d32f2f;
  font-weight: bold;
}

.open-btn.is-loading .open-btn-inner {
  background: linear-gradient(135deg, #e0e0e0, #bdbdbd);
}

.loading-spinner {
  width: 48rpx;
  height: 48rpx;
  border: 4rpx solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* 已打开状态 */
.cover-back {
  background: #fff;
  display: flex;
  flex-direction: column;
  animation: flipOpen 0.6s ease;
}

@keyframes flipOpen {
  0% {
    transform: rotateY(-90deg);
    opacity: 0;
  }
  100% {
    transform: rotateY(0);
    opacity: 1;
  }
}

.result-header {
  background: linear-gradient(180deg, #ff4d4f 0%, #d32f2f 100%);
  padding: 40rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.sender-avatar {
  width: 100rpx;
  height: 100rpx;
  border-radius: 50%;
  background: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  margin-bottom: 16rpx;
}

.sender-avatar image {
  width: 100%;
  height: 100%;
}

.avatar-placeholder {
  font-size: 48rpx;
}

.result-header .sender-name {
  font-size: 28rpx;
  color: rgba(255, 255, 255, 0.9);
}

.result-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
}

/* 成功结果 */
.success-result {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.amount-value {
  font-size: 96rpx;
  color: #ff4d4f;
  font-weight: bold;
  line-height: 1;
}

.amount-unit {
  font-size: 32rpx;
  color: #ff4d4f;
  margin-top: 8rpx;
}

.result-tip {
  font-size: 26rpx;
  color: #999;
  margin-top: 24rpx;
}

/* 空结果 */
.empty-result,
.claimed-result,
.error-result {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.empty-icon,
.claimed-icon,
.error-icon {
  font-size: 80rpx;
  margin-bottom: 24rpx;
}

.empty-text,
.claimed-text,
.error-text {
  font-size: 32rpx;
  color: #666;
}

.claimed-amount {
  font-size: 28rpx;
  color: #ff4d4f;
  margin-top: 16rpx;
}

/* 红包详情 */
.packet-detail {
  padding: 24rpx 40rpx;
  border-top: 1rpx solid #f0f0f0;
}

.detail-row {
  display: flex;
  justify-content: space-between;
  padding: 12rpx 0;
}

.detail-label {
  font-size: 26rpx;
  color: #999;
}

.detail-value {
  font-size: 26rpx;
  color: #333;
}

/* 操作按钮 */
.action-btns {
  padding: 24rpx 40rpx 40rpx;
}

.view-records-btn {
  background: #f5f5f5;
  padding: 20rpx;
  border-radius: 40rpx;
  text-align: center;
}

.view-records-btn text {
  font-size: 28rpx;
  color: #666;
}

/* 关闭按钮 */
.close-btn {
  margin-top: 40rpx;
  width: 64rpx;
  height: 64rpx;
  border: 2rpx solid rgba(255, 255, 255, 0.5);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.close-btn text {
  font-size: 32rpx;
  color: #fff;
}
</style>
