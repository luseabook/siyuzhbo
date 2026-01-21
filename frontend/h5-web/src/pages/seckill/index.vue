<template>
  <view class="seckill-page">
    <!-- Header -->
    <view class="page-header">
      <view class="header-bg"></view>
      <view class="header-content">
        <text class="header-title">限时秒杀</text>
        <text class="header-subtitle">超值好物 限时抢购</text>
      </view>
    </view>

    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Seckill List -->
    <scroll-view 
      v-else
      scroll-y 
      class="seckill-scroll"
      @scrolltolower="loadMore"
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
    >
      <!-- Empty State -->
      <view v-if="seckillList.length === 0 && !loading" class="empty-container">
        <text class="empty-icon">⏰</text>
        <text class="empty-text">暂无秒杀活动</text>
        <text class="empty-tip">敬请期待更多精彩活动~</text>
        <button class="go-shop-btn" @click="goShop">去逛逛</button>
      </view>

      <!-- Seckill Items -->
      <view v-else class="seckill-list">
        <view 
          v-for="seckill in seckillList" 
          :key="seckill.id" 
          class="seckill-card"
          @click="goToDetail(seckill.id)"
        >
          <!-- Product Image -->
          <view class="product-image-wrapper">
            <image 
              :src="seckill.product_image || seckill.cover_image" 
              mode="aspectFill" 
              class="product-image"
            />
            <!-- Discount Badge -->
            <view v-if="getDiscountPercent(seckill) > 0" class="discount-badge">
              {{ getDiscountPercent(seckill) }}%OFF
            </view>
            <!-- Status Badge -->
            <view 
              class="status-badge" 
              :class="getSeckillTimeStatus(seckill)"
            >
              {{ getStatusText(seckill) }}
            </view>
          </view>

          <!-- Product Info -->
          <view class="product-info">
            <text class="product-name">{{ seckill.title || seckill.product_name }}</text>
            
            <!-- Price Section -->
            <view class="price-section">
              <view class="seckill-price">
                <text class="currency">¥</text>
                <text class="price-value">{{ formatPrice(seckill.seckill_price) }}</text>
              </view>
              <text class="original-price">¥{{ formatPrice(seckill.original_price) }}</text>
            </view>

            <!-- Progress & Countdown -->
            <view class="progress-section">
              <!-- Stock Progress -->
              <view class="stock-progress">
                <view class="progress-bar">
                  <view 
                    class="progress-fill" 
                    :style="{ width: getProgressPercent(seckill) + '%' }"
                  ></view>
                </view>
                <text class="progress-text">
                  {{ getSoldText(seckill) }}
                </text>
              </view>

              <!-- Countdown -->
              <view class="countdown-section">
                <SeckillCountdown 
                  :seckill="seckill"
                  @status-change="handleStatusChange"
                />
              </view>
            </view>

            <!-- Action Button -->
            <view class="action-section">
              <button 
                class="buy-btn"
                :class="{ 
                  'disabled': !isSeckillPurchasable(seckill),
                  'pending': getSeckillTimeStatus(seckill) === 'not_started'
                }"
                :disabled="!isSeckillPurchasable(seckill)"
                @click.stop="handleBuy(seckill)"
              >
                {{ getButtonText(seckill) }}
              </button>
            </view>
          </view>
        </view>

        <!-- No More -->
        <view v-if="seckillList.length > 0" class="no-more">
          <text>没有更多了</text>
        </view>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import SeckillCountdown from '../../components/business/SeckillCountdown.vue'
import { useUserStore } from '../../store/user'
import { 
  getActiveSeckills,
  type Seckill,
  getSeckillTimeStatus,
  isSeckillPurchasable,
  getDiscountPercent,
  getRemainingStock
} from '../../api/seckill'

const userStore = useUserStore()

// State
const loading = ref(true)
const refreshing = ref(false)
const seckillList = ref<Seckill[]>([])

// Format price
const formatPrice = (price: number) => {
  return (price || 0).toFixed(2)
}

// Get progress percentage
const getProgressPercent = (seckill: Seckill) => {
  if (seckill.total_stock <= 0) return 100
  return Math.min(100, Math.round((seckill.sold_count / seckill.total_stock) * 100))
}

// Get sold text
const getSoldText = (seckill: Seckill) => {
  const percent = getProgressPercent(seckill)
  if (percent >= 100) return '已抢光'
  if (percent >= 80) return `仅剩${getRemainingStock(seckill)}件`
  return `已抢${percent}%`
}

// Get status text
const getStatusText = (seckill: Seckill) => {
  const timeStatus = getSeckillTimeStatus(seckill)
  if (timeStatus === 'not_started') return '即将开始'
  if (timeStatus === 'ended') return '已结束'
  if (seckill.status === 'sold_out' || getRemainingStock(seckill) <= 0) return '已售罄'
  return '抢购中'
}

// Get button text
const getButtonText = (seckill: Seckill) => {
  const timeStatus = getSeckillTimeStatus(seckill)
  if (timeStatus === 'not_started') return '即将开始'
  if (timeStatus === 'ended') return '已结束'
  if (seckill.status === 'sold_out' || getRemainingStock(seckill) <= 0) return '已售罄'
  return '立即抢购'
}

// Load seckills
const loadSeckills = async () => {
  try {
    const res = await getActiveSeckills()
    seckillList.value = Array.isArray(res) ? res : []
  } catch (e) {
    console.error('Failed to load seckills:', e)
    seckillList.value = []
  }
}

// Initial load
onMounted(async () => {
  loading.value = true
  await loadSeckills()
  loading.value = false
})

// Refresh on show
onShow(() => {
  if (!loading.value) {
    loadSeckills()
  }
})

// Pull to refresh
const onRefresh = async () => {
  refreshing.value = true
  await loadSeckills()
  refreshing.value = false
}

// Load more (currently no pagination for active seckills)
const loadMore = () => {
  // No pagination needed for active seckills
}

// Handle status change from countdown
const handleStatusChange = () => {
  loadSeckills()
}

// Go to detail page
const goToDetail = (id: string) => {
  uni.navigateTo({ url: `/pages/seckill/detail?id=${id}` })
}

// Handle buy
const handleBuy = (seckill: Seckill) => {
  if (!isSeckillPurchasable(seckill)) return
  
  if (!userStore.checkLogin()) return
  
  uni.navigateTo({ url: `/pages/seckill/detail?id=${seckill.id}` })
}

// Go to shop
const goShop = () => {
  uni.switchTab({ url: '/pages/index/index' })
}
</script>


<style lang="scss" scoped>
.seckill-page {
  min-height: 100vh;
  background: #f5f5f5;
}

.page-header {
  position: relative;
  height: 200rpx;
  overflow: hidden;
}

.header-bg {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, #ff4d4f, #ff7a45);
}

.header-content {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #fff;
}

.header-title {
  font-size: 44rpx;
  font-weight: bold;
  letter-spacing: 4rpx;
}

.header-subtitle {
  font-size: 26rpx;
  margin-top: 12rpx;
  opacity: 0.9;
}

.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding-top: 200rpx;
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
  color: #999;
  font-size: 28rpx;
  margin-top: 20rpx;
}

.seckill-scroll {
  height: calc(100vh - 200rpx);
}

.empty-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 150rpx;
}

.empty-icon {
  font-size: 120rpx;
}

.empty-text {
  font-size: 32rpx;
  color: #333;
  margin-top: 30rpx;
}

.empty-tip {
  font-size: 26rpx;
  color: #999;
  margin-top: 16rpx;
}

.go-shop-btn {
  margin-top: 40rpx;
  background: linear-gradient(135deg, #ff4d4f, #ff7a45);
  color: #fff;
  font-size: 28rpx;
  padding: 20rpx 60rpx;
  border-radius: 40rpx;
  border: none;
}

.seckill-list {
  padding: 20rpx;
}

.seckill-card {
  display: flex;
  background: #fff;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
  overflow: hidden;
  box-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.05);
}

.product-image-wrapper {
  position: relative;
  width: 240rpx;
  height: 240rpx;
  flex-shrink: 0;
}

.product-image {
  width: 100%;
  height: 100%;
}

.discount-badge {
  position: absolute;
  top: 0;
  left: 0;
  background: linear-gradient(135deg, #ff4d4f, #ff7a45);
  color: #fff;
  font-size: 20rpx;
  padding: 6rpx 12rpx;
  border-radius: 0 0 12rpx 0;
  font-weight: bold;
}

.status-badge {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  text-align: center;
  font-size: 22rpx;
  padding: 8rpx 0;
  color: #fff;

  &.ongoing {
    background: rgba(255, 77, 79, 0.9);
  }

  &.not_started {
    background: rgba(255, 122, 69, 0.9);
  }

  &.ended {
    background: rgba(153, 153, 153, 0.9);
  }
}

.product-info {
  flex: 1;
  padding: 20rpx;
  display: flex;
  flex-direction: column;
}

.product-name {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.price-section {
  display: flex;
  align-items: baseline;
  margin-top: 12rpx;
}

.seckill-price {
  display: flex;
  align-items: baseline;
  color: #ff4d4f;
}

.currency {
  font-size: 24rpx;
  font-weight: 500;
}

.price-value {
  font-size: 40rpx;
  font-weight: bold;
  line-height: 1;
}

.original-price {
  font-size: 24rpx;
  color: #999;
  text-decoration: line-through;
  margin-left: 12rpx;
}

.progress-section {
  margin-top: auto;
  padding-top: 12rpx;
}

.stock-progress {
  display: flex;
  align-items: center;
  gap: 12rpx;
}

.progress-bar {
  flex: 1;
  height: 12rpx;
  background: #ffe0e0;
  border-radius: 6rpx;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #ff4d4f, #ff7a45);
  border-radius: 6rpx;
  transition: width 0.3s ease;
}

.progress-text {
  font-size: 22rpx;
  color: #ff4d4f;
  white-space: nowrap;
}

.countdown-section {
  margin-top: 8rpx;
}

.action-section {
  margin-top: 12rpx;
}

.buy-btn {
  width: 100%;
  height: 60rpx;
  background: linear-gradient(135deg, #ff4d4f, #ff7a45);
  color: #fff;
  font-size: 26rpx;
  font-weight: 500;
  border-radius: 30rpx;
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

.no-more {
  text-align: center;
  padding: 30rpx;
  color: #999;
  font-size: 26rpx;
}
</style>
