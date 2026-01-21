<template>
  <view class="combination-detail">
    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Combination Content -->
    <template v-else-if="combination.id">
      <!-- Product Image -->
      <view class="image-section">
        <image 
          :src="combination.product_image || combination.cover_image" 
          mode="aspectFill" 
          class="product-image"
          @click="previewImage"
        />
        <!-- Status Banner -->
        <view class="status-banner" :class="timeStatus">
          <view class="status-content">
            <text class="status-label">{{ statusLabel }}</text>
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
          <view class="combination-price">
            <text class="price-label">{{ combination.people_count }}人拼团价</text>
            <text class="currency">¥</text>
            <text class="price-value">{{ formatPrice(combination.combination_price) }}</text>
          </view>
          <view class="original-price-section">
            <text class="original-label">原价</text>
            <text class="original-price">¥{{ formatPrice(combination.original_price) }}</text>
          </view>
        </view>
        
        <!-- Discount & Limit -->
        <view class="info-row">
          <view v-if="discountPercent > 0" class="discount-tag">
            省{{ getSavingsAmount(combination).toFixed(0) }}元
          </view>
          <view class="limit-tag" v-if="combination.limit_per_user > 0">
            限购{{ combination.limit_per_user }}件
          </view>
          <view class="time-tag">
            {{ combination.effective_hours }}小时成团
          </view>
        </view>

        <!-- Stats -->
        <view class="stats-row">
          <view class="stat-item">
            <text class="stat-value">{{ combination.success_group_count }}</text>
            <text class="stat-label">成团数</text>
          </view>
          <view class="stat-item">
            <text class="stat-value">{{ combination.sold_count }}</text>
            <text class="stat-label">已售</text>
          </view>
          <view class="stat-item">
            <text class="stat-value">{{ getRemainingStock(combination) }}</text>
            <text class="stat-label">剩余</text>
          </view>
        </view>
      </view>

      <!-- Product Info -->
      <view class="product-card">
        <text class="product-name">{{ combination.title || combination.product_name }}</text>
        <text v-if="combination.description" class="product-desc">{{ combination.description }}</text>
      </view>

      <!-- Ongoing Groups Section -->
      <view class="groups-card" v-if="ongoingGroups.length > 0">
        <view class="card-header">
          <text class="card-title">正在拼团</text>
          <text class="card-subtitle">{{ ongoingGroups.length }}个团正在进行</text>
        </view>
        <view class="groups-list">
          <view 
            v-for="group in ongoingGroups" 
            :key="group.id" 
            class="group-item"
          >
            <!-- Leader Info -->
            <view class="leader-info">
              <image :src="group.leader_avatar || '/static/default-avatar.png'" class="leader-avatar" />
              <view class="leader-detail">
                <text class="leader-name">{{ group.leader_name }}</text>
                <text class="group-time">还差{{ group.remaining_count }}人成团</text>
              </view>
            </view>
            
            <!-- Group Progress -->
            <view class="group-progress">
              <view class="progress-avatars">
                <view 
                  v-for="(member, index) in getGroupMembers(group)" 
                  :key="index"
                  class="member-avatar-wrapper"
                  :class="{ 'empty': !member }"
                >
                  <image 
                    v-if="member" 
                    :src="member.member_avatar || '/static/default-avatar.png'" 
                    class="member-avatar"
                  />
                  <text v-else class="empty-slot">?</text>
                </view>
              </view>
              <view class="progress-countdown">
                <text class="countdown-text">剩余 {{ formatGroupCountdown(group) }}</text>
              </view>
            </view>

            <!-- Join Button -->
            <button 
              class="join-group-btn"
              :disabled="!isGroupJoinable(group)"
              @click.stop="handleJoinGroup(group)"
            >
              去参团
            </button>
          </view>
        </view>
      </view>

      <!-- Activity Rules -->
      <view class="rules-card">
        <view class="card-header">
          <text class="card-title">拼团规则</text>
        </view>
        <view class="rules-content">
          <view class="rule-item">
            <text class="rule-icon">👥</text>
            <text class="rule-text">{{ combination.people_count }}人成团，邀请好友一起拼更划算</text>
          </view>
          <view class="rule-item">
            <text class="rule-icon">⏰</text>
            <text class="rule-text">开团后{{ combination.effective_hours }}小时内未成团自动退款</text>
          </view>
          <view class="rule-item" v-if="combination.limit_per_user > 0">
            <text class="rule-icon">📦</text>
            <text class="rule-text">每人限购{{ combination.limit_per_user }}件</text>
          </view>
          <view class="rule-item">
            <text class="rule-icon">💰</text>
            <text class="rule-text">拼团成功后按拼团价结算</text>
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
    <view class="bottom-bar" v-if="combination.id">
      <view class="action-icons">
        <view class="icon-item" @click="goHome">
          <text class="icon">🏠</text>
          <text class="icon-text">首页</text>
        </view>
        <view class="icon-item" @click="shareCombination">
          <text class="icon">📤</text>
          <text class="icon-text">分享</text>
        </view>
      </view>
      <view class="action-buttons">
        <button 
          class="create-group-btn"
          :class="{ 'disabled': !canJoin }"
          :disabled="!canJoin || creating"
          @click="handleCreateGroup"
        >
          <text v-if="creating">开团中...</text>
          <text v-else>{{ createButtonText }}</text>
        </button>
      </view>
    </view>

    <!-- Quantity Selector Modal -->
    <view v-if="showQuantityModal" class="modal-overlay" @click="closeQuantityModal">
      <view class="quantity-modal" @click.stop>
        <view class="modal-header">
          <text class="modal-title">{{ isJoiningGroup ? '参与拼团' : '发起拼团' }}</text>
          <text class="modal-close" @click="closeQuantityModal">×</text>
        </view>
        <view class="modal-content">
          <view class="product-preview">
            <image :src="combination.product_image" class="preview-image" />
            <view class="preview-info">
              <text class="preview-price">¥{{ formatPrice(combination.combination_price) }}</text>
              <text class="preview-stock">库存{{ getRemainingStock(combination) }}件</text>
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
          <button class="confirm-btn" @click="confirmAction">
            {{ isJoiningGroup ? '确认参团' : '确认开团' }}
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
  getCombinationDetail,
  getCombinationGroups,
  createGroup,
  joinGroup,
  type Combination,
  type CombinationGroup,
  getCombinationTimeStatus,
  isCombinationJoinable,
  isGroupJoinable,
  getDiscountPercent,
  getSavingsAmount,
  getRemainingStock,
  formatCountdown,
  getSecondsUntil
} from '../../api/combination'

const userStore = useUserStore()

// State
const combinationId = ref('')
const combination = ref<Combination>({} as Combination)
const ongoingGroups = ref<CombinationGroup[]>([])
const loading = ref(true)
const creating = ref(false)
const showQuantityModal = ref(false)
const quantity = ref(1)
const remainingSeconds = ref(0)
const isJoiningGroup = ref(false)
const selectedGroupId = ref('')
let timer: number | null = null

// Computed
const timeStatus = computed(() => getCombinationTimeStatus(combination.value))
const discountPercent = computed(() => getDiscountPercent(combination.value))
const countdown = computed(() => formatCountdown(remainingSeconds.value))

const statusLabel = computed(() => {
  if (timeStatus.value === 'not_started') return '距开始'
  if (timeStatus.value === 'ended') return '活动已结束'
  return '距结束'
})

const canJoin = computed(() => isCombinationJoinable(combination.value))

const createButtonText = computed(() => {
  if (timeStatus.value === 'not_started') return '即将开始'
  if (timeStatus.value === 'ended') return '已结束'
  if (getRemainingStock(combination.value) <= 0) return '已售罄'
  return `¥${formatPrice(combination.value.combination_price)} 发起拼团`
})

const maxQuantity = computed(() => {
  const limit = combination.value.limit_per_user || 999
  return Math.min(limit, getRemainingStock(combination.value))
})

// Format helpers
const formatPrice = (price: number) => (price || 0).toFixed(2)

// Get group members with empty slots
const getGroupMembers = (group: CombinationGroup) => {
  const members = group.members || []
  const slots: (typeof members[0] | null)[] = [...members]
  while (slots.length < group.people_count) {
    slots.push(null)
  }
  return slots
}

// Format group countdown
const formatGroupCountdown = (group: CombinationGroup) => {
  const seconds = getSecondsUntil(group.expire_time)
  if (seconds <= 0) return '已过期'
  
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  
  if (hours > 0) {
    return `${hours}小时${minutes}分`
  }
  return `${minutes}分钟`
}

// Update countdown
const updateCountdown = () => {
  const status = getCombinationTimeStatus(combination.value)
  
  if (status === 'not_started') {
    remainingSeconds.value = getSecondsUntil(combination.value.start_time)
  } else if (status === 'ongoing') {
    remainingSeconds.value = getSecondsUntil(combination.value.end_time)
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
    const currentStatus = timeStatus.value
    updateCountdown()
    if (getCombinationTimeStatus(combination.value) !== currentStatus) {
      fetchCombination()
    }
  }, 1000) as unknown as number
}

const stopTimer = () => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

// Fetch combination data
const fetchCombination = async () => {
  try {
    const res = await getCombinationDetail(combinationId.value)
    combination.value = res || ({} as Combination)
    updateCountdown()
  } catch (e) {
    console.error('Failed to fetch combination:', e)
    combination.value = {} as Combination
  }
}

// Fetch ongoing groups
const fetchGroups = async () => {
  try {
    const res = await getCombinationGroups(combinationId.value)
    ongoingGroups.value = Array.isArray(res) ? res.filter(g => g.status === 'pending') : []
  } catch (e) {
    console.error('Failed to fetch groups:', e)
    ongoingGroups.value = []
  }
}

// Preview image
const previewImage = () => {
  const url = combination.value.product_image || combination.value.cover_image
  if (url) {
    uni.previewImage({ urls: [url], current: 0 })
  }
}

// Quantity modal
const openQuantityModal = (joining: boolean = false, groupId: string = '') => {
  quantity.value = 1
  isJoiningGroup.value = joining
  selectedGroupId.value = groupId
  showQuantityModal.value = true
}

const closeQuantityModal = () => {
  showQuantityModal.value = false
  isJoiningGroup.value = false
  selectedGroupId.value = ''
}

const decreaseQuantity = () => {
  if (quantity.value > 1) quantity.value--
}

const increaseQuantity = () => {
  if (quantity.value < maxQuantity.value) quantity.value++
}

// Handle create group
const handleCreateGroup = () => {
  if (!canJoin.value || creating.value) return
  
  if (!userStore.checkLogin()) return
  
  openQuantityModal(false)
}

// Handle join group
const handleJoinGroup = (group: CombinationGroup) => {
  if (!isGroupJoinable(group)) return
  
  if (!userStore.checkLogin()) return
  
  openQuantityModal(true, group.id)
}

// Confirm action
const confirmAction = async () => {
  if (creating.value) return
  
  creating.value = true
  closeQuantityModal()
  
  try {
    uni.showLoading({ title: isJoiningGroup.value ? '参团中...' : '开团中...' })
    
    let result
    if (isJoiningGroup.value && selectedGroupId.value) {
      result = await joinGroup(combinationId.value, selectedGroupId.value, quantity.value)
    } else {
      result = await createGroup(combinationId.value, quantity.value)
    }
    
    uni.hideLoading()
    
    if (result.success) {
      uni.showToast({ 
        title: isJoiningGroup.value ? '参团成功！' : '开团成功！', 
        icon: 'success' 
      })
      
      setTimeout(() => {
        if (result.order_id) {
          uni.navigateTo({ url: `/pages/order/pay?order_id=${result.order_id}` })
        } else if (result.group_id) {
          // Refresh to show updated group
          fetchCombination()
          fetchGroups()
        }
      }, 1500)
    } else {
      uni.showToast({ title: result.message || '操作失败', icon: 'none' })
    }
  } catch (e: any) {
    uni.hideLoading()
    uni.showToast({ title: e?.message || '操作失败', icon: 'none' })
  } finally {
    creating.value = false
  }
}

// Navigation
const goHome = () => {
  uni.switchTab({ url: '/pages/index/index' })
}

const goBack = () => {
  uni.navigateBack({ fail: () => uni.switchTab({ url: '/pages/index/index' }) })
}

const shareCombination = () => {
  uni.showShareMenu({ withShareTicket: true })
}

// Lifecycle
onLoad((options: any) => {
  combinationId.value = options.id
})

onMounted(async () => {
  if (combinationId.value) {
    loading.value = true
    await Promise.all([fetchCombination(), fetchGroups()])
    loading.value = false
    startTimer()
  }
})

onUnmounted(() => {
  stopTimer()
})

// Share
onShareAppMessage(() => ({
  title: `${combination.value.people_count}人拼团 | ${combination.value.title || combination.value.product_name}`,
  path: `/pages/combination/detail?id=${combinationId.value}`,
  imageUrl: combination.value.product_image || combination.value.cover_image
}))

onShareTimeline(() => ({
  title: `${combination.value.people_count}人拼团 | ${combination.value.title || combination.value.product_name}`,
  query: `id=${combinationId.value}`,
  imageUrl: combination.value.product_image || combination.value.cover_image
}))
</script>

<style lang="scss" scoped>
.combination-detail {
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
  border-top-color: #52c41a;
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

.status-banner {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 20rpx 24rpx;

  &.ongoing {
    background: linear-gradient(135deg, rgba(82, 196, 26, 0.95), rgba(115, 209, 61, 0.95));
  }

  &.not_started {
    background: linear-gradient(135deg, rgba(255, 122, 69, 0.95), rgba(255, 169, 64, 0.95));
  }

  &.ended {
    background: rgba(153, 153, 153, 0.95);
  }
}

.status-content {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16rpx;
}

.status-label {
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

.combination-price {
  display: flex;
  align-items: baseline;
}

.price-label {
  font-size: 24rpx;
  color: #fff;
  background: #52c41a;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
  margin-right: 8rpx;
}

.currency {
  font-size: 32rpx;
  color: #52c41a;
  font-weight: 500;
}

.price-value {
  font-size: 56rpx;
  color: #52c41a;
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
  flex-wrap: wrap;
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

.time-tag {
  background: #e6f7ff;
  color: #1890ff;
  font-size: 22rpx;
  padding: 6rpx 16rpx;
  border-radius: 4rpx;
}

.stats-row {
  display: flex;
  margin-top: 20rpx;
  padding-top: 20rpx;
  border-top: 1rpx solid #f0f0f0;
}

.stat-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stat-value {
  font-size: 36rpx;
  color: #333;
  font-weight: 600;
}

.stat-label {
  font-size: 24rpx;
  color: #999;
  margin-top: 4rpx;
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

.groups-card {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20rpx;
}

.card-title {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
}

.card-subtitle {
  font-size: 24rpx;
  color: #999;
}

.groups-list {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.group-item {
  display: flex;
  align-items: center;
  padding: 20rpx;
  background: #fafafa;
  border-radius: 12rpx;
}

.leader-info {
  display: flex;
  align-items: center;
  gap: 12rpx;
  flex: 1;
}

.leader-avatar {
  width: 80rpx;
  height: 80rpx;
  border-radius: 50%;
}

.leader-detail {
  display: flex;
  flex-direction: column;
}

.leader-name {
  font-size: 26rpx;
  color: #333;
  font-weight: 500;
}

.group-time {
  font-size: 22rpx;
  color: #ff7a45;
  margin-top: 4rpx;
}

.group-progress {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin: 0 20rpx;
}

.progress-avatars {
  display: flex;
  gap: 8rpx;
}

.member-avatar-wrapper {
  width: 48rpx;
  height: 48rpx;
  border-radius: 50%;
  overflow: hidden;
  border: 2rpx solid #52c41a;

  &.empty {
    border: 2rpx dashed #ccc;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #f5f5f5;
  }
}

.member-avatar {
  width: 100%;
  height: 100%;
}

.empty-slot {
  font-size: 24rpx;
  color: #ccc;
}

.progress-countdown {
  margin-top: 8rpx;
}

.countdown-text {
  font-size: 20rpx;
  color: #999;
}

.join-group-btn {
  background: linear-gradient(135deg, #52c41a, #73d13d);
  color: #fff;
  font-size: 24rpx;
  padding: 12rpx 24rpx;
  border-radius: 30rpx;
  border: none;
  white-space: nowrap;

  &[disabled] {
    background: #ccc;
  }
}

.rules-card {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx;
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

.create-group-btn {
  width: 100%;
  height: 88rpx;
  background: linear-gradient(135deg, #52c41a, #73d13d);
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
  background: #52c41a;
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
  color: #52c41a;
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
  background: linear-gradient(135deg, #52c41a, #73d13d);
  color: #fff;
  font-size: 32rpx;
  font-weight: 600;
  border-radius: 44rpx;
  border: none;
}
</style>
