<template>
  <view class="seckill-detail">
    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Seckill Content -->
    <template v-else-if="seckill.id">
      <!-- Product Image -->
      <view class="image-section">
        <image 
          :src="seckill.product_image || seckill.cover_image" 
          mode="aspectFill" 
          class="product-image"
          @click="previewImage"
        />
        <!-- Countdown Banner -->
        <view class="countdown-banner" :class="timeStatus">
          <view class="countdown-content">
            <text class="countdown-label">{{ countdownLabel }}</text>
            <view class="countdown-timer" v-if="timeStatus !== 'ended'">
              <view class="time-block">
                <text class="time-value">{{ countdown.hours }}</text>
              </view>
              <text class="time-separator">:</text>
              <view class="time-block">
                <text class="time-value">{{ countdown.minutes }}</text>
              </view>
              <text class="time-separator">:</text>
              <view class="time-block">
                <text class="time-value">{{ countdown.seconds }}</text>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- Price Section -->
      <view class="price-card">
        <view class="price-row">
          <view class="seckill-price">
            <text class="price-label">秒杀价</text>
            <text class="currency">¥</text>
            <text class="price-value">{{ formatPrice(seckill.seckill_price) }}</text>
          </view>
          <view class="original-price-section">
            <text class="original-label">原价</text>
            <text class="original-price">¥{{ formatPrice(seckill.original_price) }}</text>
          </view>
        </view>
        
        <!-- Discount & Limit -->
        <view class="info-row">
          <view v-if="discountPercent > 0" class="discount-tag">
            省{{ formatPrice(seckill.original_price - seckill.seckill_price) }}元
          </view>
          <view class="limit-tag" v-if="seckill.limit_per_user > 0">
            限购{{ seckill.limit_per_user }}件
          </view>
        </view>

        <!-- Progress -->
        <view class="progress-section">
          <view class="progress-bar">
            <view 
              class="progress-fill" 
              :style="{ width: progressPercent + '%' }"
            ></view>
            <view class="progress-text-overlay">
              {{ soldText }}
            </view>
          </view>
        </view>
      </view>

      <!-- Product Info -->
      <view class="product-card">
        <text class="product-name">{{ seckill.title || seckill.product_name }}</text>
        <text v-if="seckill.description" class="product-desc">{{ seckill.description }}</text>
      </view>

      <!-- Activity Rules -->
      <view class="rules-card">
        <view class="card-header">
          <text class="card-title">活动规则</text>
        </view>
        <view class="rules-content">
          <view class="rule-item">
            <text class="rule-icon">⏰</text>
            <text class="rule-text">活动时间：{{ formatDateTime(seckill.start_time) }} - {{ formatDateTime(seckill.end_time) }}</text>
          </view>
          <view class="rule-item" v-if="seckill.limit_per_user > 0">
            <text class="rule-icon">📦</text>
            <text class="rule-text">每人限购{{ seckill.limit_per_user }}件</text>
          </view>
          <view class="rule-item">
            <text class="rule-icon">💰</text>
            <text class="rule-text">秒杀商品不与其他优惠同享</text>
          </view>
          <view class="rule-item">
            <text class="rule-icon">🚚</text>
            <text class="rule-text">下单后请尽快支付，超时订单将自动取消</text>
          </view>
        </view>
      </view>

      <view class="bottom-placeholder"></view>
    </template>

    <!-- Empty State -->
    <view v-else class="empty-container">
      <text class="empty-text">活动不存在或已结束</text>
      <view class="back-btn" @click="goBack">返回</view>
    </view>

    <!-- Bottom Bar -->
    <view class="bottom-bar" v-if="seckill.id">
      <view class="action-icons">
        <view class="icon-item" @click="goHome">
          <text class="icon">🏠</text>
          <text class="icon-text">首页</text>
        </view>
        <view class="icon-item" @click="shareSeckill">
          <text class="icon">📤</text>
          <text class="icon-text">分享</text>
        </view>
      </view>
      <view class="action-buttons">
        <button 
          class="buy-btn"
          :class="{ 
            'disabled': !canPurchase,
            'pending': timeStatus === 'not_started'
          }"
          :disabled="!canPurchase || purchasing"
          @click="handlePurchase"
        >
          <text v-if="purchasing">抢购中...</text>
          <text v-else>{{ buttonText }}</text>
        </button>
      </view>
    </view>

    <!-- Quantity Selector Modal -->
    <view v-if="showQuantityModal" class="modal-overlay" @click="closeQuantityModal">
      <view class="quantity-modal" @click.stop>
        <view class="modal-header">
          <text class="modal-title">选择数量</text>
          <text class="modal-close" @click="closeQuantityModal">×</text>
        </view>
        <view class="modal-content">
          <view class="product-preview">
            <image :src="seckill.product_image" class="preview-image" />
            <view class="preview-info">
              <text class="preview-price">¥{{ formatPrice(seckill.seckill_price) }}</text>
              <text class="preview-stock">库存{{ remainingStock }}件</text>
            </view>
          </view>
          <view class="quantity-selector">
            <text class="quantity-label">购买数量</text>
            <view class="quantity-control">
              <view 
                class="qty-btn minus" 
                :class="{ disabled: quantity <= 1 }"
                @click="decreaseQuantity"
              >-</view>
              <text class="qty-value">{{ quantity }}</text>
              <view 
                class="qty-btn plus" 
                :class="{ disabled: quantity >= maxQuantity }"
                @click="increaseQuantity"
              >+</view>
            </view>
          </view>
        </view>
        <view class="modal-footer">
          <button class="confirm-btn" @click="confirmPurchase">
            确认抢购
          </button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { onLoad, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
import { useUserStore } from '../../store/user'
import { 
  getSeckillDetail,
  purchaseSeckill,
  type Seckill,
  getSeckillTimeStatus,
  isSeckillPurchasable,
  getDiscountPercent,
  getRemainingStock,
  formatCountdown,
  getSecondsUntil
} from '../../api/seckill'

const userStore = useUserStore()

// State
const seckillId = ref('')
const seckill = ref<Seckill>({} as Seckill)
const loading = ref(true)
const purchasing = ref(false)
const showQuantityModal = ref(false)
const quantity = ref(1)
const remainingSeconds = ref(0)
let timer: number | null = null

// Computed
const timeStatus = computed(() => getSeckillTimeStatus(seckill.value))
const discountPercent = computed(() => getDiscountPercent(seckill.value))
const remainingStock = computed(() => getRemainingStock(seckill.value))
const countdown = computed(() => formatCountdown(remainingSeconds.value))

const progressPercent = computed(() => {
  if (!seckill.value.total_stock) return 0
  return Math.min(100, Math.round((seckill.value.sold_count / seckill.value.total_stock) * 100))
})

const soldText = computed(() => {
  if (progressPercent.value >= 100) return '已抢光'
  if (progressPercent.value >= 80) return `仅剩${remainingStock.value}件`
  return `已抢${progressPercent.value}%`
})

const countdownLabel = computed(() => {
  if (timeStatus.value === 'not_started') return '距开始'
  if (timeStatus.value === 'ended') return '活动已结束'
  return '距结束'
})

const canPurchase = computed(() => isSeckillPurchasable(seckill.value))

const buttonText = computed(() => {
  if (timeStatus.value === 'not_started') return '即将开始'
  if (timeStatus.value === 'ended') return '已结束'
  if (remainingStock.value <= 0) return '已售罄'
  return '立即抢购'
})

const maxQuantity = computed(() => {
  const limit = seckill.value.limit_per_user || 999
  return Math.min(limit, remainingStock.value)
})

// Format helpers
const formatPrice = (price: number) => (price || 0).toFixed(2)

const formatDateTime = (dateStr: string) => {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  return `${date.getMonth() + 1}月${date.getDate()}日 ${date.getHours().toString().padStart(2, '0')}:${date.getMinutes().toString().padStart(2, '0')}`
}

// Update countdown
const updateCountdown = () => {
  const status = getSeckillTimeStatus(seckill.value)
  
  if (status === 'not_started') {
    remainingSeconds.value = getSecondsUntil(seckill.value.start_time)
  } else if (status === 'ongoing') {
    remainingSeconds.value = getSecondsUntil(seckill.value.end_time)
  } else {
    remainingSeconds.value = 0
    stopTimer()
  }
}

// Timer management
const startTimer = () => {
  stopTimer()
  updateCountdown()
  timer = setInterval(() => {
    if (remainingSeconds.value > 0) {
      remainingSeconds.value--
    }
    // Refresh data when status changes
    const currentStatus = timeStatus.value
    updateCountdown()
    if (getSeckillTimeStatus(seckill.value) !== currentStatus) {
      fetchSeckill()
    }
  }, 1000) as unknown as number
}

const stopTimer = () => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

// Fetch seckill data
const fetchSeckill = async () => {
  try {
    const res = await getSeckillDetail(seckillId.value)
    seckill.value = res || ({} as Seckill)
    updateCountdown()
  } catch (e) {
    console.error('Failed to fetch seckill:', e)
    seckill.value = {} as Seckill
  }
}

// Preview image
const previewImage = () => {
  const url = seckill.value.product_image || seckill.value.cover_image
  if (url) {
    uni.previewImage({ urls: [url], current: 0 })
  }
}

// Quantity modal
const openQuantityModal = () => {
  quantity.value = 1
  showQuantityModal.value = true
}

const closeQuantityModal = () => {
  showQuantityModal.value = false
}

const decreaseQuantity = () => {
  if (quantity.value > 1) quantity.value--
}

const increaseQuantity = () => {
  if (quantity.value < maxQuantity.value) quantity.value++
}

// Purchase handlers
const handlePurchase = () => {
  if (!canPurchase.value || purchasing.value) return
  
  if (!userStore.checkLogin()) return
  
  openQuantityModal()
}

const confirmPurchase = async () => {
  if (purchasing.value) return
  
  purchasing.value = true
  closeQuantityModal()
  
  try {
    uni.showLoading({ title: '抢购中...' })
    
    const result = await purchaseSeckill(seckillId.value, quantity.value)
    
    uni.hideLoading()
    
    if (result.success) {
      uni.showToast({ title: '抢购成功！', icon: 'success' })
      
      // Navigate to order confirm or payment
      setTimeout(() => {
        if (result.order_id) {
          uni.navigateTo({ url: `/pages/order/pay?order_id=${result.order_id}` })
        } else {
          uni.navigateTo({ url: '/pages/order/list?status=pending' })
        }
      }, 1500)
      
      // Refresh seckill data
      fetchSeckill()
    } else {
      uni.showToast({ title: result.message || '抢购失败', icon: 'none' })
    }
  } catch (e: any) {
    uni.hideLoading()
    uni.showToast({ title: e?.message || '抢购失败', icon: 'none' })
  } finally {
    purchasing.value = false
  }
}

// Navigation
const goHome = () => {
  uni.switchTab({ url: '/pages/index/index' })
}

const goBack = () => {
  uni.navigateBack({ fail: () => uni.switchTab({ url: '/pages/index/index' }) })
}

const shareSeckill = () => {
  // Trigger share menu
  uni.showShareMenu({ withShareTicket: true })
}

// Lifecycle
onLoad((options: any) => {
  seckillId.value = options.id
})

onMounted(async () => {
  if (seckillId.value) {
    loading.value = true
    await fetchSeckill()
    loading.value = false
    startTimer()
  }
})

onUnmounted(() => {
  stopTimer()
})

// Share
onShareAppMessage(() => ({
  title: `限时秒杀 | ${seckill.value.title || seckill.value.product_name}`,
  path: `/pages/seckill/detail?id=${seckillId.value}`,
  imageUrl: seckill.value.product_image || seckill.value.cover_image
}))

onShareTimeline(() => ({
  title: `限时秒杀 | ${seckill.value.title || seckill.value.product_name}`,
  query: `id=${seckillId.value}`,
  imageUrl: seckill.value.product_image || seckill.value.cover_image
}))
</script>


<style lang="scss" scoped>
.seckill-detail {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: env(safe-area-inset-bottom);
}

.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 60vh;
}

.loading-spinner {
  width: 60rpx;
  height: 60rpx;
  border: 4rpx solid #f0f0f0;
  border-top-color: #ff4d4f;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-text {
  margin-top: 20rpx;
  font-size: 28rpx;
  color: #999;
}

.image-section {
  position: relative;
}

.product-image {
  width: 100%;
  height: 750rpx;
  background: #fff;
}

.countdown-banner {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 20rpx 24rpx;

  &.ongoing {
    background: linear-gradient(135deg, rgba(255, 77, 79, 0.95), rgba(255, 122, 69, 0.95));
  }

  &.not_started {
    background: linear-gradient(135deg, rgba(255, 122, 69, 0.95), rgba(255, 169, 64, 0.95));
  }

  &.ended {
    background: rgba(153, 153, 153, 0.95);
  }
}

.countdown-content {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16rpx;
}

.countdown-label {
  font-size: 28rpx;
  color: #fff;
  font-weight: 500;
}

.countdown-timer {
  display: flex;
  align-items: center;
}

.time-block {
  background: rgba(0, 0, 0, 0.3);
  border-radius: 8rpx;
  padding: 8rpx 12rpx;
  min-width: 48rpx;
  text-align: center;
}

.time-value {
  font-size: 28rpx;
  color: #fff;
  font-weight: bold;
  font-family: 'Courier New', monospace;
}

.time-separator {
  font-size: 28rpx;
  color: #fff;
  font-weight: bold;
  margin: 0 8rpx;
}

.price-card {
  background: #fff;
  padding: 24rpx;
}

.price-row {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
}

.seckill-price {
  display: flex;
  align-items: baseline;
}

.price-label {
  font-size: 24rpx;
  color: #ff4d4f;
  margin-right: 8rpx;
  background: #fff0f0;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
}

.currency {
  font-size: 32rpx;
  color: #ff4d4f;
  font-weight: 500;
}

.price-value {
  font-size: 56rpx;
  color: #ff4d4f;
  font-weight: bold;
  line-height: 1;
}

.original-price-section {
  display: flex;
  align-items: baseline;
  gap: 8rpx;
}

.original-label {
  font-size: 24rpx;
  color: #999;
}

.original-price {
  font-size: 28rpx;
  color: #999;
  text-decoration: line-through;
}

.info-row {
  display: flex;
  gap: 16rpx;
  margin-top: 16rpx;
}

.discount-tag {
  background: #fff0f0;
  color: #ff4d4f;
  font-size: 22rpx;
  padding: 6rpx 16rpx;
  border-radius: 4rpx;
}

.limit-tag {
  background: #fff7e6;
  color: #fa8c16;
  font-size: 22rpx;
  padding: 6rpx 16rpx;
  border-radius: 4rpx;
}

.progress-section {
  margin-top: 20rpx;
}

.progress-bar {
  position: relative;
  height: 36rpx;
  background: #ffe0e0;
  border-radius: 18rpx;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #ff4d4f, #ff7a45);
  border-radius: 18rpx;
  transition: width 0.3s ease;
}

.progress-text-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22rpx;
  color: #fff;
  font-weight: 500;
  text-shadow: 0 1rpx 2rpx rgba(0, 0, 0, 0.2);
}

.product-card {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx;
}

.product-name {
  font-size: 32rpx;
  color: #333;
  font-weight: 500;
  line-height: 1.5;
}

.product-desc {
  font-size: 26rpx;
  color: #666;
  margin-top: 12rpx;
  line-height: 1.6;
}

.rules-card {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx;
}

.card-header {
  margin-bottom: 20rpx;
}

.card-title {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
}

.rules-content {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.rule-item {
  display: flex;
  align-items: flex-start;
  gap: 12rpx;
}

.rule-icon {
  font-size: 28rpx;
}

.rule-text {
  font-size: 26rpx;
  color: #666;
  line-height: 1.5;
  flex: 1;
}

.bottom-placeholder {
  height: 140rpx;
}

.bottom-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: #fff;
  display: flex;
  align-items: center;
  padding: 16rpx 24rpx;
  padding-bottom: calc(16rpx + env(safe-area-inset-bottom));
  border-top: 1rpx solid #f0f0f0;
  z-index: 100;
}

.action-icons {
  display: flex;
}

.icon-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 0 24rpx;
}

.icon {
  font-size: 44rpx;
}

.icon-text {
  font-size: 20rpx;
  color: #666;
  margin-top: 4rpx;
}

.action-buttons {
  flex: 1;
  margin-left: 24rpx;
}

.buy-btn {
  width: 100%;
  height: 88rpx;
  background: linear-gradient(135deg, #ff4d4f, #ff7a45);
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  border-radius: 44rpx;
  border: none;
  display: flex;
  align-items: center;
  justify-content: center;

  &.disabled {
    background: #ccc;
  }

  &.pending {
    background: linear-gradient(135deg, #ff7a45, #ffa940);
  }
}

.empty-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 60vh;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
  margin-bottom: 32rpx;
}

.back-btn {
  background: #ff4d4f;
  color: #fff;
  font-size: 28rpx;
  padding: 20rpx 60rpx;
  border-radius: 40rpx;
}

/* Quantity Modal */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1000;
  display: flex;
  align-items: flex-end;
}

.quantity-modal {
  width: 100%;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  padding-bottom: env(safe-area-inset-bottom);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx 24rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.modal-title {
  font-size: 32rpx;
  color: #333;
  font-weight: 500;
}

.modal-close {
  font-size: 48rpx;
  color: #999;
  line-height: 1;
}

.modal-content {
  padding: 24rpx;
}

.product-preview {
  display: flex;
  gap: 20rpx;
  padding-bottom: 24rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.preview-image {
  width: 160rpx;
  height: 160rpx;
  border-radius: 12rpx;
}

.preview-info {
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.preview-price {
  font-size: 36rpx;
  color: #ff4d4f;
  font-weight: bold;
}

.preview-stock {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
}

.quantity-selector {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24rpx 0;
}

.quantity-label {
  font-size: 28rpx;
  color: #333;
}

.quantity-control {
  display: flex;
  align-items: center;
}

.qty-btn {
  width: 60rpx;
  height: 60rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  border-radius: 8rpx;
  font-size: 36rpx;
  color: #333;

  &.disabled {
    color: #ccc;
  }
}

.qty-value {
  width: 100rpx;
  text-align: center;
  font-size: 32rpx;
  color: #333;
  font-weight: 500;
}

.modal-footer {
  padding: 24rpx;
}

.confirm-btn {
  width: 100%;
  height: 88rpx;
  background: linear-gradient(135deg, #ff4d4f, #ff7a45);
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  border-radius: 44rpx;
  border: none;
}
</style>
