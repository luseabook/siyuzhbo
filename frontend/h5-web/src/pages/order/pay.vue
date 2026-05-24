<template>
  <view class="pay-page">
    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <template v-else>
      <!-- Order Info -->
      <view class="order-info">
        <view class="order-amount">
          <text class="amount-label">支付金额</text>
          <text class="amount-value">¥{{ orderAmount }}</text>
        </view>
        <view class="order-no">
          <text>订单编号：{{ orderNo }}</text>
        </view>
      </view>

      <!-- Payment Methods -->
      <view class="payment-methods">
        <view class="section-title">选择支付方式</view>
        <view class="method-list">
          <view class="method-item" :class="{ active: paymentMethod === 'wechat' }" @click="paymentMethod = 'wechat'">
            <view class="method-icon wechat">💳</view>
            <view class="method-info">
              <text class="method-name">微信支付</text>
              <text class="method-desc">推荐使用微信支付</text>
            </view>
            <view class="method-check" v-if="paymentMethod === 'wechat'">✓</view>
          </view>
          <view class="method-item" :class="{ active: paymentMethod === 'balance' }" @click="paymentMethod = 'balance'">
            <view class="method-icon balance">💰</view>
            <view class="method-info">
              <text class="method-name">余额支付</text>
              <text class="method-desc">可用余额：¥{{ userBalance }}</text>
            </view>
            <view class="method-check" v-if="paymentMethod === 'balance'">✓</view>
          </view>
        </view>
      </view>

      <!-- Pay Button -->
      <view class="pay-footer">
        <view class="pay-btn" :class="{ disabled: paying }" @click="handlePay">
          {{ paying ? '支付中...' : '立即支付' }}
        </view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getOrderDetail, payOrder, getUserInfo } from '../../api'

const loading = ref(true)
const paying = ref(false)
const orderId = ref('')
const orderNo = ref('')
const orderAmount = ref('0.00')
const paymentMethod = ref('wechat')
const userBalance = ref('0.00')

onLoad((options: any) => {
  orderId.value = options?.order_id || ''
  loadOrderInfo()
})

const loadOrderInfo = async () => {
  loading.value = true
  try {
    const [orderRes, userRes] = await Promise.all([
      getOrderDetail(orderId.value),
      getUserInfo()
    ])
    const order = orderRes?.data || orderRes
    orderNo.value = order?.order_no || order?.orderNo || ''
    orderAmount.value = (order?.total_amount || order?.totalAmount || 0).toFixed(2)
    userBalance.value = (userRes?.balance || 0).toFixed(2)
  } catch (e) {
    console.error('Failed to load order info:', e)
    uni.showToast({ title: '加载订单信息失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

const handlePay = async () => {
  if (paying.value) return
  
  if (paymentMethod.value === 'balance') {
    if (parseFloat(userBalance.value) < parseFloat(orderAmount.value)) {
      uni.showToast({ title: '余额不足', icon: 'none' })
      return
    }
  }
  
  paying.value = true
  try {
    const res = await payOrder(orderId.value, { payment_method: paymentMethod.value })
    
    if (paymentMethod.value === 'wechat' && res?.payment_params) {
      // Call WeChat payment
      // @ts-expect-error wx.requestPayment is injected by the mini-program runtime
      wx.requestPayment({
        ...res.payment_params,
        success: () => {
          uni.redirectTo({ url: `/pages/order/pay-result?status=success&order_id=${orderId.value}` })
        },
        fail: (err: any) => {
          console.error('Payment failed:', err)
          if (err.errMsg !== 'requestPayment:fail cancel') {
            uni.showToast({ title: '支付失败', icon: 'none' })
          }
        }
      })
    } else {
      // Balance payment or other methods
      uni.redirectTo({ url: `/pages/order/pay-result?status=success&order_id=${orderId.value}` })
    }
  } catch (e: any) {
    console.error('Payment error:', e)
    uni.showToast({ title: e?.message || '支付失败', icon: 'none' })
  } finally {
    paying.value = false
  }
}
</script>

<style scoped>
.pay-page { min-height: 100vh; background: #f5f5f5; }
.loading-container { display: flex; flex-direction: column; align-items: center; justify-content: center; padding-top: 300rpx; }
.loading-spinner { width: 60rpx; height: 60rpx; border: 4rpx solid #f0f0f0; border-top-color: #ff6b35; border-radius: 50%; animation: spin 0.8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
.loading-text { color: #999; font-size: 28rpx; margin-top: 20rpx; }

.order-info { background: #fff; padding: 40rpx; text-align: center; margin-bottom: 20rpx; }
.order-amount { margin-bottom: 20rpx; }
.amount-label { font-size: 28rpx; color: #666; display: block; margin-bottom: 16rpx; }
.amount-value { font-size: 64rpx; color: #ff4d4f; font-weight: bold; }
.order-no { font-size: 24rpx; color: #999; }

.payment-methods { background: #fff; padding: 24rpx; }
.section-title { font-size: 28rpx; color: #333; font-weight: bold; margin-bottom: 20rpx; }
.method-list { }
.method-item { display: flex; align-items: center; padding: 24rpx; border: 2rpx solid #f0f0f0; border-radius: 12rpx; margin-bottom: 20rpx; }
.method-item.active { border-color: #ff6b35; background: #fff8f5; }
.method-item:last-child { margin-bottom: 0; }
.method-icon { width: 80rpx; height: 80rpx; border-radius: 12rpx; display: flex; align-items: center; justify-content: center; font-size: 40rpx; margin-right: 20rpx; }
.method-icon.wechat { background: #07c160; }
.method-icon.balance { background: #ff6b35; }
.method-info { flex: 1; }
.method-name { font-size: 30rpx; color: #333; font-weight: bold; display: block; }
.method-desc { font-size: 24rpx; color: #999; margin-top: 8rpx; display: block; }
.method-check { width: 40rpx; height: 40rpx; background: #ff6b35; color: #fff; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 24rpx; }

.pay-footer { position: fixed; bottom: 0; left: 0; right: 0; background: #fff; padding: 20rpx 30rpx; padding-bottom: calc(20rpx + env(safe-area-inset-bottom)); border-top: 1rpx solid #eee; }
.pay-btn { background: linear-gradient(135deg, #ff6b35, #ff8f5a); color: #fff; text-align: center; padding: 24rpx; border-radius: 44rpx; font-size: 32rpx; font-weight: 500; }
.pay-btn.disabled { background: #ccc; }
</style>
