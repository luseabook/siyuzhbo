<template>
  <view class="combination-page">
    <!-- Header -->
    <view class="page-header">
      <view class="header-bg"></view>
      <view class="header-content">
        <text class="header-title">超值拼团</text>
        <text class="header-subtitle">多人拼团 更低价格</text>
      </view>
    </view>

    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Combination List -->
    <scroll-view 
      v-else
      scroll-y 
      class="combination-scroll"
      @scrolltolower="loadMore"
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
    >
      <!-- Empty State -->
      <view v-if="combinationList.length === 0 && !loading" class="empty-container">
        <text class="empty-icon">👥</text>
        <text class="empty-text">暂无拼团活动</text>
        <text class="empty-tip">敬请期待更多精彩活动~</text>
        <button class="go-shop-btn" @click="goShop">去逛逛</button>
      </view>

      <!-- Combination Items -->
      <view v-else class="combination-list">
        <view 
          v-for="combination in combinationList" 
          :key="combination.id" 
          class="combination-card"
          @click="goToDetail(combination.id)"
        >
          <!-- Product Image -->
          <view class="product-image-wrapper">
            <image 
              :src="combination.product_image || combination.cover_image" 
              mode="aspectFill" 
              class="product-image"
            />
            <!-- Discount Badge -->
            <view v-if="getDiscountPercent(combination) > 0" class="discount-badge">
              省{{ getSavingsAmount(combination).toFixed(0) }}元
            </view>
            <!-- People Count Badge -->
            <view class="people-badge">
              {{ combination.people_count }}人团
            </view>
          </view>

          <!-- Product Info -->
          <view class="product-info">
            <text class="product-name">{{ combination.title || combination.product_name }}</text>
            
            <!-- Price Section -->
            <view class="price-section">
              <view class="combination-price">
                <text class="price-label">拼团价</text>
                <text class="currency">¥</text>
                <text class="price-value">{{ formatPrice(combination.combination_price) }}</text>
              </view>
              <text class="original-price">¥{{ formatPrice(combination.original_price) }}</text>
            </view>

            <!-- Stats Section -->
            <view class="stats-section">
              <view class="stat-item">
                <text class="stat-value">{{ combination.success_group_count }}</text>
                <text class="stat-label">成团</text>
              </view>
              <view class="stat-divider"></view>
              <view class="stat-item">
                <text class="stat-value">{{ combination.sold_count }}</text>
                <text class="stat-label">已售</text>
              </view>
              <view class="stat-divider"></view>
              <view class="stat-item">
                <text class="stat-value">{{ getRemainingStock(combination) }}</text>
                <text class="stat-label">剩余</text>
              </view>
            </view>

            <!-- Action Button -->
            <view class="action-section">
              <button 
                class="join-btn"
                :class="{ 
                  'disabled': !isCombinationJoinable(combination),
                  'pending': getCombinationTimeStatus(combination) === 'not_started'
                }"
                :disabled="!isCombinationJoinable(combination)"
                @click.stop="handleJoin(combination)"
              >
                {{ getButtonText(combination) }}
              </button>
            </view>
          </view>
        </view>

        <!-- No More -->
        <view v-if="combinationList.length > 0" class="no-more">
          <text>没有更多了</text>
        </view>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useUserStore } from '../../store/user'
import { 
  getActiveCombinations,
  type Combination,
  getCombinationTimeStatus,
  isCombinationJoinable,
  getDiscountPercent,
  getSavingsAmount,
  getRemainingStock
} from '../../api/combination'

const userStore = useUserStore()

// State
const loading = ref(true)
const refreshing = ref(false)
const combinationList = ref<Combination[]>([])

// Format price
const formatPrice = (price: number) => {
  return (price || 0).toFixed(2)
}

// Get button text
const getButtonText = (combination: Combination) => {
  const timeStatus = getCombinationTimeStatus(combination)
  if (timeStatus === 'not_started') return '即将开始'
  if (timeStatus === 'ended') return '已结束'
  if (getRemainingStock(combination) <= 0) return '已售罄'
  return '去拼团'
}

// Load combinations
const loadCombinations = async () => {
  try {
    const res = await getActiveCombinations()
    combinationList.value = Array.isArray(res) ? res : []
  } catch (e) {
    console.error('Failed to load combinations:', e)
    combinationList.value = []
  }
}

// Initial load
onMounted(async () => {
  loading.value = true
  await loadCombinations()
  loading.value = false
})

// Refresh on show
onShow(() => {
  if (!loading.value) {
    loadCombinations()
  }
})

// Pull to refresh
const onRefresh = async () => {
  refreshing.value = true
  await loadCombinations()
  refreshing.value = false
}

// Load more (currently no pagination for active combinations)
const loadMore = () => {
  // No pagination needed for active combinations
}

// Go to detail page
const goToDetail = (id: string) => {
  uni.navigateTo({ url: `/pages/combination/detail?id=${id}` })
}

// Handle join
const handleJoin = (combination: Combination) => {
  if (!isCombinationJoinable(combination)) return
  
  if (!userStore.checkLogin()) return
  
  uni.navigateTo({ url: `/pages/combination/detail?id=${combination.id}` })
}

// Go to shop
const goShop = () => {
  uni.switchTab({ url: '/pages/index/index' })
}
</script>

<style lang="scss" scoped>
.combination-page {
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
  background: linear-gradient(135deg, #52c41a, #73d13d);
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
  border-top-color: #52c41a;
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

.combination-scroll {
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
  background: linear-gradient(135deg, #52c41a, #73d13d);
  color: #fff;
  font-size: 28rpx;
  padding: 20rpx 60rpx;
  border-radius: 40rpx;
  border: none;
}

.combination-list {
  padding: 20rpx;
}

.combination-card {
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
  height: 280rpx;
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

.people-badge {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  text-align: center;
  font-size: 24rpx;
  padding: 10rpx 0;
  color: #fff;
  background: linear-gradient(135deg, rgba(82, 196, 26, 0.9), rgba(115, 209, 61, 0.9));
  font-weight: 500;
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
  flex-wrap: wrap;
}

.combination-price {
  display: flex;
  align-items: baseline;
}

.price-label {
  font-size: 20rpx;
  color: #fff;
  background: #52c41a;
  padding: 2rpx 8rpx;
  border-radius: 4rpx;
  margin-right: 8rpx;
}

.currency {
  font-size: 24rpx;
  color: #52c41a;
  font-weight: 500;
}

.price-value {
  font-size: 40rpx;
  font-weight: bold;
  color: #52c41a;
  line-height: 1;
}

.original-price {
  font-size: 24rpx;
  color: #999;
  text-decoration: line-through;
  margin-left: 12rpx;
}

.stats-section {
  display: flex;
  align-items: center;
  margin-top: 12rpx;
  padding: 12rpx 0;
  border-top: 1rpx solid #f5f5f5;
  border-bottom: 1rpx solid #f5f5f5;
}

.stat-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stat-value {
  font-size: 28rpx;
  color: #333;
  font-weight: 600;
}

.stat-label {
  font-size: 20rpx;
  color: #999;
  margin-top: 4rpx;
}

.stat-divider {
  width: 1rpx;
  height: 40rpx;
  background: #f0f0f0;
}

.action-section {
  margin-top: auto;
  padding-top: 12rpx;
}

.join-btn {
  width: 100%;
  height: 60rpx;
  background: linear-gradient(135deg, #52c41a, #73d13d);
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
