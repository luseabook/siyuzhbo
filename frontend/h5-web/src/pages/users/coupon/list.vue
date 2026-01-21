<template>
  <view class="my-coupon-page">
    <!-- Tabs -->
    <view class="tabs">
      <view 
        v-for="tab in tabs" 
        :key="tab.value"
        class="tab" 
        :class="{ active: currentTab === tab.value }" 
        @click="switchTab(tab.value)"
      >
        {{ tab.label }}
        <view v-if="tab.count > 0" class="tab-badge">{{ tab.count }}</view>
      </view>
    </view>

    <!-- Coupon List -->
    <scroll-view 
      scroll-y 
      class="coupon-scroll"
      @scrolltolower="loadMore"
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
    >
      <!-- Loading -->
      <view v-if="loading" class="loading-container">
        <view class="loading-spinner"></view>
        <text class="loading-text">加载中...</text>
      </view>

      <!-- Empty State -->
      <view v-else-if="couponList.length === 0" class="empty-container">
        <text class="empty-icon">🎫</text>
        <text class="empty-text">{{ getEmptyText() }}</text>
        <button v-if="currentTab === 'unused'" class="go-claim-btn" @click="goCouponCenter">
          去领券
        </button>
      </view>

      <!-- Coupon Items -->
      <view v-else class="coupon-list">
        <view 
          v-for="coupon in couponList" 
          :key="coupon.id" 
          class="coupon-card"
          :class="{ disabled: currentTab !== 'unused' }"
        >
          <!-- Left: Value -->
          <view class="coupon-left" :style="{ background: getCouponBgColor(coupon.coupon_type) }">
            <view class="coupon-value">
              <text v-if="coupon.coupon_type === 'discount'" class="value-num">
                {{ (coupon.coupon_value * 10).toFixed(1) }}
              </text>
              <template v-else>
                <text class="value-symbol">¥</text>
                <text class="value-num">{{ coupon.coupon_value }}</text>
              </template>
            </view>
            <text class="coupon-condition">{{ formatCondition(coupon.min_price) }}</text>
            <text v-if="coupon.coupon_type === 'discount'" class="coupon-type-tag">折</text>
          </view>

          <!-- Right: Info -->
          <view class="coupon-right">
            <view class="coupon-header">
              <text class="coupon-name">{{ coupon.coupon_name }}</text>
              <view v-if="isExpiringSoon(coupon.use_end_time) && currentTab === 'unused'" class="expiring-tag">
                即将过期
              </view>
            </view>
            
            <text class="coupon-time">
              有效期：{{ formatTime(coupon.use_start_time, coupon.use_end_time) }}
            </text>

            <view class="coupon-footer">
              <view class="coupon-status">
                <text v-if="currentTab === 'used'" class="status-text used">
                  已使用 {{ formatUsedTime(coupon.used_at) }}
                </text>
                <text v-else-if="currentTab === 'expired'" class="status-text expired">
                  已过期
                </text>
              </view>
              
              <button 
                v-if="currentTab === 'unused'"
                class="use-btn"
                @click="useCoupon(coupon)"
              >
                立即使用
              </button>
            </view>
          </view>

          <!-- Disabled Overlay -->
          <view v-if="currentTab !== 'unused'" class="disabled-overlay">
            <text class="disabled-stamp">{{ currentTab === 'used' ? '已使用' : '已过期' }}</text>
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

    <!-- Bottom: Go to Coupon Center -->
    <view class="bottom-bar" v-if="currentTab === 'unused'">
      <button class="center-btn" @click="goCouponCenter">
        <text class="btn-icon">🎁</text>
        <text>领券中心</text>
      </button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { useFeatureSwitchStore } from '../../../store/featureSwitch'
import { useUserStore } from '../../../store/user'
import { 
  getMyCoupons,
  type UserCoupon,
  type UserCouponStatus,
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

// Tabs
const tabs = ref([
  { label: '未使用', value: 'unused' as UserCouponStatus, count: 0 },
  { label: '已使用', value: 'used' as UserCouponStatus, count: 0 },
  { label: '已过期', value: 'expired' as UserCouponStatus, count: 0 }
])

// State
const currentTab = ref<UserCouponStatus>('unused')
const loading = ref(true)
const refreshing = ref(false)
const loadingMore = ref(false)
const couponList = ref<UserCoupon[]>([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const hasMore = ref(true)

// Helpers
const getCouponBgColor = (type: CouponType) => {
  if (currentTab.value !== 'unused') {
    return 'linear-gradient(135deg, #ccc, #ddd)'
  }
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
    return `${date.getFullYear()}.${date.getMonth() + 1}.${date.getDate()}`
  }
  return `${formatDate(start)} - ${formatDate(end)}`
}

const formatUsedTime = (usedAt?: string) => {
  if (!usedAt) return ''
  const date = new Date(usedAt)
  return `${date.getMonth() + 1}.${date.getDate()}`
}

const isExpiringSoon = (endTime: string) => {
  const end = new Date(endTime).getTime()
  const now = Date.now()
  const threeDays = 3 * 24 * 60 * 60 * 1000
  return end - now > 0 && end - now < threeDays
}

const getEmptyText = () => {
  const texts: Record<UserCouponStatus, string> = {
    unused: '暂无可用优惠券',
    used: '暂无已使用的优惠券',
    expired: '暂无已过期的优惠券'
  }
  return texts[currentTab.value]
}

// Load coupons
const loadCoupons = async (isRefresh = false) => {
  if (isRefresh) {
    page.value = 1
    hasMore.value = true
  }

  try {
    const res = await getMyCoupons({
      status: currentTab.value,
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

    // Update tab count
    const tabIndex = tabs.value.findIndex(t => t.value === currentTab.value)
    if (tabIndex !== -1) {
      tabs.value[tabIndex].count = total.value
    }
  } catch (e) {
    console.error('Failed to load coupons:', e)
    // Use mock data for development
    if (currentTab.value === 'unused') {
      couponList.value = [
        {
          id: '1',
          coupon_id: 'c1',
          coupon_name: '新人专享券',
          coupon_type: 'full_reduce',
          type_name: '满减券',
          coupon_value: 10,
          min_price: 100,
          use_start_time: '2024-01-01',
          use_end_time: '2024-12-31',
          status: 'unused',
          status_name: '未使用',
          received_at: '2024-01-01'
        },
        {
          id: '2',
          coupon_id: 'c2',
          coupon_name: '满减优惠券',
          coupon_type: 'full_reduce',
          type_name: '满减券',
          coupon_value: 20,
          min_price: 200,
          use_start_time: '2024-01-01',
          use_end_time: '2024-12-31',
          status: 'unused',
          status_name: '未使用',
          received_at: '2024-01-01'
        }
      ]
    } else {
      couponList.value = []
    }
    hasMore.value = false
  }
}

// Load all tab counts
const loadTabCounts = async () => {
  try {
    // Load counts for each status
    for (const tab of tabs.value) {
      const res = await getMyCoupons({
        status: tab.value,
        page: 1,
        page_size: 1
      })
      tab.count = res?.total || 0
    }
  } catch (e) {
    console.error('Failed to load tab counts:', e)
  }
}

// Switch tab
const switchTab = (tab: UserCouponStatus) => {
  if (currentTab.value === tab) return
  currentTab.value = tab
  loading.value = true
  loadCoupons(true).finally(() => {
    loading.value = false
  })
}

// Initial load
onMounted(async () => {
  loading.value = true
  await Promise.all([loadCoupons(true), loadTabCounts()])
  loading.value = false
})

// Refresh on show
onShow(() => {
  if (!loading.value) {
    loadCoupons(true)
    loadTabCounts()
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

// Use coupon - go to shop
const useCoupon = (coupon: UserCoupon) => {
  uni.switchTab({ url: '/pages/index/index' })
}

// Go to coupon center
const goCouponCenter = () => {
  uni.navigateTo({ url: '/pages/users/coupon/center' })
}
</script>

<style lang="scss" scoped>
.my-coupon-page {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 120rpx;
}

.tabs {
  display: flex;
  background: #fff;
  position: sticky;
  top: 0;
  z-index: 10;
}

.tab {
  flex: 1;
  text-align: center;
  padding: 28rpx 0;
  font-size: 28rpx;
  color: #666;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8rpx;

  &.active {
    color: #ff6b35;
    font-weight: 500;

    &::after {
      content: '';
      position: absolute;
      bottom: 0;
      left: 50%;
      transform: translateX(-50%);
      width: 60rpx;
      height: 4rpx;
      background: #ff6b35;
      border-radius: 2rpx;
    }
  }
}

.tab-badge {
  background: #ff4d4f;
  color: #fff;
  font-size: 20rpx;
  min-width: 32rpx;
  height: 32rpx;
  line-height: 32rpx;
  text-align: center;
  border-radius: 16rpx;
  padding: 0 8rpx;
}

.coupon-scroll {
  height: calc(100vh - 88rpx - 120rpx);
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
  font-size: 28rpx;
  color: #999;
  margin-top: 30rpx;
}

.go-claim-btn {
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
  position: relative;

  &.disabled {
    .coupon-left {
      background: linear-gradient(135deg, #ccc, #ddd) !important;
    }
  }
}

.coupon-left {
  width: 180rpx;
  padding: 30rpx 16rpx;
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
  font-size: 24rpx;
}

.value-num {
  font-size: 48rpx;
  font-weight: bold;
}

.coupon-condition {
  font-size: 20rpx;
  margin-top: 8rpx;
  opacity: 0.9;
}

.coupon-type-tag {
  position: absolute;
  top: 8rpx;
  right: 8rpx;
  font-size: 18rpx;
  background: rgba(255, 255, 255, 0.3);
  width: 36rpx;
  height: 36rpx;
  line-height: 36rpx;
  text-align: center;
  border-radius: 50%;
}

.coupon-right {
  flex: 1;
  padding: 20rpx;
  display: flex;
  flex-direction: column;
}

.coupon-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.coupon-name {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.expiring-tag {
  font-size: 20rpx;
  color: #ff4d4f;
  background: #fff0f0;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
  margin-left: 12rpx;
  flex-shrink: 0;
}

.coupon-time {
  font-size: 22rpx;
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

.coupon-status {
  font-size: 22rpx;
}

.status-text {
  &.used {
    color: #999;
  }

  &.expired {
    color: #ff4d4f;
  }
}

.use-btn {
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  color: #fff;
  font-size: 24rpx;
  padding: 12rpx 32rpx;
  border-radius: 30rpx;
  border: none;
  line-height: 1;
}

.disabled-overlay {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding-right: 40rpx;
  pointer-events: none;
}

.disabled-stamp {
  font-size: 32rpx;
  color: rgba(153, 153, 153, 0.5);
  font-weight: bold;
  transform: rotate(-15deg);
  border: 4rpx solid rgba(153, 153, 153, 0.3);
  padding: 8rpx 20rpx;
  border-radius: 8rpx;
}

.load-more, .no-more {
  text-align: center;
  padding: 30rpx;
  color: #999;
  font-size: 26rpx;
}

.bottom-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: #fff;
  padding: 20rpx 30rpx;
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
  box-shadow: 0 -4rpx 16rpx rgba(0, 0, 0, 0.05);
}

.center-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  color: #fff;
  font-size: 30rpx;
  padding: 24rpx;
  border-radius: 48rpx;
  border: none;
}

.btn-icon {
  font-size: 36rpx;
}
</style>
