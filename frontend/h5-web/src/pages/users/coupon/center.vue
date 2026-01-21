<template>
  <view class="coupon-center-page">
    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Coupon List -->
    <scroll-view 
      v-else
      scroll-y 
      class="coupon-scroll"
      @scrolltolower="loadMore"
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
    >
      <!-- Empty State -->
      <view v-if="couponList.length === 0 && !loading" class="empty-container">
        <text class="empty-icon">🎫</text>
        <text class="empty-text">暂无可领取的优惠券</text>
        <text class="empty-tip">去逛逛商城吧~</text>
        <button class="go-shop-btn" @click="goShop">去逛逛</button>
      </view>

      <!-- Coupon Items -->
      <view v-else class="coupon-list">
        <view 
          v-for="coupon in couponList" 
          :key="coupon.id" 
          class="coupon-card"
          :class="{ 'received': coupon.received || coupon.remain <= 0 }"
        >
          <!-- Left: Value -->
          <view class="coupon-left" :style="{ background: getCouponBgColor(coupon.type) }">
            <view class="coupon-value">
              <text v-if="coupon.type === 'discount'" class="value-num">{{ (coupon.value * 10).toFixed(1) }}</text>
              <template v-else>
                <text class="value-symbol">¥</text>
                <text class="value-num">{{ coupon.value }}</text>
              </template>
            </view>
            <text class="coupon-condition">{{ formatCondition(coupon.min_price) }}</text>
            <text v-if="coupon.type === 'discount'" class="coupon-type-tag">折扣券</text>
          </view>

          <!-- Right: Info -->
          <view class="coupon-right">
            <view class="coupon-header">
              <text class="coupon-name">{{ coupon.name }}</text>
              <view class="coupon-scope" :class="coupon.scope">
                {{ coupon.scope_name || getScopeLabel(coupon.scope) }}
              </view>
            </view>
            
            <text class="coupon-time">{{ formatTime(coupon.use_start_time, coupon.use_end_time) }}</text>
            
            <view class="coupon-footer">
              <view class="coupon-remain">
                <text v-if="coupon.remain > 0">剩余 {{ coupon.remain }} 张</text>
                <text v-else class="no-remain">已领完</text>
              </view>
              
              <button 
                class="claim-btn"
                :class="{ 
                  'disabled': coupon.received || coupon.remain <= 0,
                  'claiming': claimingId === coupon.id 
                }"
                :disabled="coupon.received || coupon.remain <= 0 || claimingId === coupon.id"
                @click="handleClaim(coupon)"
              >
                <text v-if="claimingId === coupon.id">领取中...</text>
                <text v-else-if="coupon.received">已领取</text>
                <text v-else-if="coupon.remain <= 0">已领完</text>
                <text v-else>立即领取</text>
              </button>
            </view>
          </view>
        </view>

        <!-- Load More -->
        <view v-if="hasMore" class="load-more">
          <text v-if="loadingMore">加载中...</text>
          <text v-else>上拉加载更多</text>
        </view>
        <view v-else-if="couponList.length > 0" class="no-more">
          <text>没有更多了</text>
        </view>
      </view>
    </scroll-view>

    <!-- Success Toast -->
    <view v-if="showSuccessToast" class="success-toast">
      <text class="success-icon">✓</text>
      <text class="success-text">领取成功</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { useFeatureSwitchStore } from '../../../store/featureSwitch'
import { useUserStore } from '../../../store/user'
import { 
  getAvailableCoupons, 
  claimCoupon,
  type AvailableCoupon,
  type CouponType
} from '../../../api/coupon'

// Feature switch check (Requirements 16.7)
const featureSwitchStore = useFeatureSwitchStore()
const userStore = useUserStore()

onLoad(() => {
  if (!featureSwitchStore.enableCoupon) {
    uni.showToast({ title: '该功能暂未开放', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
  }
})

// State
const loading = ref(true)
const refreshing = ref(false)
const loadingMore = ref(false)
const couponList = ref<AvailableCoupon[]>([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const hasMore = ref(true)
const claimingId = ref<string | null>(null)
const showSuccessToast = ref(false)

// Computed
const getCouponBgColor = (type: CouponType) => {
  const colors: Record<CouponType, string> = {
    full_reduce: 'linear-gradient(135deg, #ff6b35, #ff8f5a)',
    discount: 'linear-gradient(135deg, #e6a23c, #f0c78a)',
    product: 'linear-gradient(135deg, #67c23a, #95d475)'
  }
  return colors[type] || 'linear-gradient(135deg, #ff6b35, #ff8f5a)'
}

const formatCondition = (minPrice: number) => {
  if (minPrice <= 0) return '无门槛'
  return `满${minPrice}可用`
}

const formatTime = (start: string, end: string) => {
  const formatDate = (dateStr: string) => {
    if (!dateStr) return ''
    const date = new Date(dateStr)
    return `${date.getMonth() + 1}.${date.getDate()}`
  }
  return `${formatDate(start)} - ${formatDate(end)}`
}

const getScopeLabel = (scope: string) => {
  const labels: Record<string, string> = {
    all: '全场通用',
    category: '指定分类',
    product: '指定商品'
  }
  return labels[scope] || '全场通用'
}

// Load coupons
const loadCoupons = async (isRefresh = false) => {
  if (isRefresh) {
    page.value = 1
    hasMore.value = true
  }

  try {
    const res = await getAvailableCoupons({
      page: page.value,
      page_size: pageSize.value
    })

    const list = res?.list || []
    total.value = res?.total || 0

    if (isRefresh) {
      couponList.value = list
    } else {
      couponList.value = [...couponList.value, ...list]
    }

    hasMore.value = couponList.value.length < total.value
  } catch (e) {
    console.error('Failed to load coupons:', e)
    uni.showToast({ title: '加载失败', icon: 'none' })
  }
}

// Initial load
onMounted(async () => {
  loading.value = true
  await loadCoupons(true)
  loading.value = false
})

// Refresh on show
onShow(() => {
  if (!loading.value) {
    loadCoupons(true)
  }
})

// Pull to refresh
const onRefresh = async () => {
  refreshing.value = true
  await loadCoupons(true)
  refreshing.value = false
}

// Load more
const loadMore = async () => {
  if (!hasMore.value || loadingMore.value) return
  
  loadingMore.value = true
  page.value++
  await loadCoupons()
  loadingMore.value = false
}

// Claim coupon
const handleClaim = async (coupon: AvailableCoupon) => {
  if (!userStore.checkLogin()) return
  if (coupon.received || coupon.remain <= 0 || claimingId.value) return

  claimingId.value = coupon.id

  try {
    await claimCoupon(coupon.id)
    
    // Update local state
    const index = couponList.value.findIndex(c => c.id === coupon.id)
    if (index !== -1) {
      couponList.value[index].received = true
      couponList.value[index].remain = Math.max(0, couponList.value[index].remain - 1)
    }

    // Show success toast
    showSuccessToast.value = true
    setTimeout(() => {
      showSuccessToast.value = false
    }, 2000)
  } catch (e: any) {
    console.error('Failed to claim coupon:', e)
    uni.showToast({ 
      title: e?.message || '领取失败', 
      icon: 'none' 
    })
  } finally {
    claimingId.value = null
  }
}

// Go to shop
const goShop = () => {
  uni.switchTab({ url: '/pages/index/index' })
}
</script>

<style lang="scss" scoped>
.coupon-center-page {
  min-height: 100vh;
  background: #f5f5f5;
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
  border-top-color: #ff6b35;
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

.coupon-scroll {
  height: 100vh;
}

.empty-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 200rpx;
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
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  color: #fff;
  font-size: 28rpx;
  padding: 20rpx 60rpx;
  border-radius: 40rpx;
  border: none;
}

.coupon-list {
  padding: 20rpx;
}

.coupon-card {
  display: flex;
  background: #fff;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
  overflow: hidden;
  box-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.05);

  &.received {
    opacity: 0.7;
    
    .coupon-left {
      background: linear-gradient(135deg, #ccc, #ddd) !important;
    }
  }
}

.coupon-left {
  width: 200rpx;
  padding: 30rpx 20rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #fff;
  position: relative;
}

.coupon-value {
  display: flex;
  align-items: baseline;
}

.value-symbol {
  font-size: 28rpx;
}

.value-num {
  font-size: 56rpx;
  font-weight: bold;
}

.coupon-condition {
  font-size: 22rpx;
  margin-top: 8rpx;
  opacity: 0.9;
}

.coupon-type-tag {
  position: absolute;
  top: 10rpx;
  right: -20rpx;
  font-size: 18rpx;
  background: rgba(255, 255, 255, 0.3);
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
  transform: rotate(45deg);
}

.coupon-right {
  flex: 1;
  padding: 24rpx;
  display: flex;
  flex-direction: column;
}

.coupon-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.coupon-name {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.coupon-scope {
  font-size: 20rpx;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
  margin-left: 12rpx;
  flex-shrink: 0;

  &.all {
    background: #fff0e8;
    color: #ff6b35;
  }

  &.category {
    background: #e8f4ff;
    color: #1890ff;
  }

  &.product {
    background: #e8fff0;
    color: #52c41a;
  }
}

.coupon-time {
  font-size: 24rpx;
  color: #999;
  margin-top: 12rpx;
}

.coupon-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: auto;
  padding-top: 16rpx;
}

.coupon-remain {
  font-size: 22rpx;
  color: #999;

  .no-remain {
    color: #ff4d4f;
  }
}

.claim-btn {
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  color: #fff;
  font-size: 24rpx;
  padding: 12rpx 32rpx;
  border-radius: 30rpx;
  border: none;
  line-height: 1;

  &.disabled {
    background: #ccc;
  }

  &.claiming {
    opacity: 0.7;
  }
}

.load-more, .no-more {
  text-align: center;
  padding: 30rpx;
  color: #999;
  font-size: 26rpx;
}

.success-toast {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  background: rgba(0, 0, 0, 0.7);
  color: #fff;
  padding: 40rpx 60rpx;
  border-radius: 16rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  z-index: 1000;
}

.success-icon {
  font-size: 60rpx;
  margin-bottom: 16rpx;
}

.success-text {
  font-size: 28rpx;
}
</style>
