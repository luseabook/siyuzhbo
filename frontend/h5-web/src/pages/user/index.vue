<template>
  <view class="user-page">
    <!-- 用户信息卡片 -->
    <view class="user-card" :style="headerStyle">
      <view class="user-info" @click="goProfile">
        <image 
          :src="userInfo?.avatar || '/static/default-avatar.png'" 
          class="avatar" 
          mode="aspectFill"
        />
        <view class="info-text">
          <text class="nickname">{{ userInfo?.nickname || '点击登录' }}</text>
          <view class="user-meta" v-if="userInfo">
            <text v-if="userCenterConfig.member.showLevel" class="level">{{ userInfo.levelName || '普通会员' }}</text>
            <text class="phone" v-if="userInfo.phone">{{ formatPhone(userInfo.phone) }}</text>
          </view>
          <text class="login-tip" v-else>登录后享受更多权益</text>
        </view>
        <text class="arrow iconfont icon-arrow-right"></text>
      </view>
      
      <!-- 用户资产 -->
      <view class="user-assets" v-if="userInfo">
        <view class="asset-item" v-if="userCenterConfig.member.showBalance" @click="goPage('/pages/users/balance/index')">
          <text class="value">{{ formatMoney(userInfo.balance || 0) }}</text>
          <text class="label">余额</text>
        </view>
        <view class="asset-item" v-if="userCenterConfig.member.showPoints" @click="goPage('/pages/users/points/index')">
          <text class="value">{{ userInfo.points || 0 }}</text>
          <text class="label">积分</text>
        </view>
        <view class="asset-item" v-if="userCenterConfig.member.showCoupon" @click="goPage('/pages/users/coupon/list')">
          <text class="value">{{ couponCount }}</text>
          <text class="label">优惠券</text>
        </view>
        <view class="asset-item" v-if="userCenterConfig.member.showCollect" @click="goPage('/pages/users/collection/list')">
          <text class="value">{{ collectionCount }}</text>
          <text class="label">收藏</text>
        </view>
      </view>
    </view>

    <!-- 订单快捷入口 -->
    <view class="order-section" v-if="userCenterConfig.order.show">
      <view class="section-header">
        <text class="title">我的订单</text>
        <view class="more" @click="goOrderList('')">
          <text>全部订单</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
      </view>
      <view class="order-tabs">
        <view class="tab-item" @click="goOrderList('pending_pay')">
          <view class="icon-wrapper">
            <text class="iconfont icon-wallet"></text>
            <view class="badge" v-if="orderCounts.pending_pay > 0">
              {{ orderCounts.pending_pay > 99 ? '99+' : orderCounts.pending_pay }}
            </view>
          </view>
          <text class="text">待付款</text>
        </view>
        <view class="tab-item" @click="goOrderList('pending_ship')">
          <view class="icon-wrapper">
            <text class="iconfont icon-package"></text>
            <view class="badge" v-if="orderCounts.pending_ship > 0">
              {{ orderCounts.pending_ship > 99 ? '99+' : orderCounts.pending_ship }}
            </view>
          </view>
          <text class="text">待发货</text>
        </view>
        <view class="tab-item" @click="goOrderList('shipped')">
          <view class="icon-wrapper">
            <text class="iconfont icon-truck"></text>
            <view class="badge" v-if="orderCounts.shipped > 0">
              {{ orderCounts.shipped > 99 ? '99+' : orderCounts.shipped }}
            </view>
          </view>
          <text class="text">待收货</text>
        </view>
        <view class="tab-item" @click="goOrderList('pending_evaluate')">
          <view class="icon-wrapper">
            <text class="iconfont icon-comment"></text>
            <view class="badge" v-if="orderCounts.pending_evaluate > 0">
              {{ orderCounts.pending_evaluate > 99 ? '99+' : orderCounts.pending_evaluate }}
            </view>
          </view>
          <text class="text">待评价</text>
        </view>
        <view class="tab-item" @click="goAfterSale">
          <view class="icon-wrapper">
            <text class="iconfont icon-service"></text>
            <view class="badge" v-if="orderCounts.after_sale > 0">
              {{ orderCounts.after_sale > 99 ? '99+' : orderCounts.after_sale }}
            </view>
          </view>
          <text class="text">售后</text>
        </view>
      </view>
    </view>

    <!-- 推广中心入口 (Requirements 16.3: Hide distribution features in review mode) -->
    <view class="promoter-card" v-if="isPromoter && showDistributionFeatures" @click="goPromoter">
      <view class="promoter-header">
        <text class="iconfont icon-promotion"></text>
        <text class="title">推广中心</text>
        <view class="promoter-level">{{ promoterInfo.level_name || '推广员' }}</view>
      </view>
      <view class="promoter-stats">
        <view class="stat-item">
          <text class="value">¥{{ formatMoney(promoterInfo.total_commission) }}</text>
          <text class="label">累计佣金</text>
        </view>
        <view class="stat-item">
          <text class="value">¥{{ formatMoney(promoterInfo.available_amount) }}</text>
          <text class="label">可提现</text>
        </view>
        <view class="stat-item">
          <text class="value">{{ promoterInfo.team_count || 0 }}</text>
          <text class="label">团队人数</text>
        </view>
      </view>
      <view class="promoter-actions">
        <view class="action-btn" @click.stop="goPage('/pages/users/promoter/withdraw')">
          <text>立即提现</text>
        </view>
        <view class="action-btn outline" @click.stop="goPage('/pages/users/promoter/poster')">
          <text>推广海报</text>
        </view>
      </view>
    </view>

    <!-- 功能菜单 (Requirements 16.2, 16.3, 16.4, 16.7: Conditional rendering based on feature switches) -->
    <view class="menu-section">
      <view class="menu-group">
        <view class="menu-item" @click="goPage('/pages/users/address/list')">
          <text class="iconfont icon-location"></text>
          <text class="menu-text">收货地址</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
        <!-- 优惠券入口 (Requirements 16.7) -->
        <view class="menu-item" v-if="showCouponFeatures" @click="goPage('/pages/users/coupon/list')">
          <text class="iconfont icon-coupon"></text>
          <text class="menu-text">优惠券</text>
          <view class="menu-extra" v-if="couponCount > 0">{{ couponCount }}张可用</view>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
        <view class="menu-item" @click="goPage('/pages/users/collection/list')">
          <text class="iconfont icon-heart"></text>
          <text class="menu-text">我的收藏</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
        <!-- 红包入口 -->
        <view class="menu-item" v-if="showRedPacketFeatures" @click="goPage('/pages/users/red-packet/list')">
          <text class="iconfont icon-red-packet"></text>
          <text class="menu-text">我的红包</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
      </view>
      
      <!-- 直播功能入口 (Requirements 16.2: Hide live features in review mode) -->
      <view class="menu-group" v-if="showLiveFeatures">
        <view class="menu-item" @click="goPage('/pages/live/list')">
          <text class="iconfont icon-live"></text>
          <text class="menu-text">直播中心</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
        <view class="menu-item" @click="goPage('/pages/live/PlaybackList')">
          <text class="iconfont icon-playback"></text>
          <text class="menu-text">直播回放</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
      </view>
      
      <view class="menu-group">
        <view class="menu-item" @click="goPage('/pages/users/message/list')">
          <text class="iconfont icon-bell"></text>
          <text class="menu-text">消息中心</text>
          <view class="menu-badge" v-if="unreadMessageCount > 0">{{ unreadMessageCount }}</view>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
        <!-- 意见反馈入口 -->
        <view class="menu-item" v-if="showFeedbackFeatures" @click="goPage('/pages/users/feedback/submit')">
          <text class="iconfont icon-feedback"></text>
          <text class="menu-text">意见反馈</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
        <!-- 在线客服入口 -->
        <view class="menu-item" @click="goPage('/pages/users/service/index')">
          <text class="iconfont icon-customer-service"></text>
          <text class="menu-text">在线客服</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
        <view class="menu-item" @click="goPage('/pages/users/help/index')">
          <text class="iconfont icon-help"></text>
          <text class="menu-text">帮助中心</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
        <view class="menu-item" @click="goPage('/pages/users/about/index')">
          <text class="iconfont icon-info"></text>
          <text class="menu-text">关于我们</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
      </view>
      
      <view class="menu-group" v-if="userInfo">
        <view class="menu-item" @click="goPage('/pages/users/setting/index')">
          <text class="iconfont icon-setting"></text>
          <text class="menu-text">设置</text>
          <text class="arrow iconfont icon-arrow-right"></text>
        </view>
      </view>
    </view>
    
    <!-- 退出登录按钮 -->
    <view class="logout-section" v-if="userInfo">
      <button class="logout-btn" @click="handleLogout">退出登录</button>
    </view>
    
    <!-- 底部安全区域 -->
    <view class="safe-area-bottom"></view>
    
    <!-- 悬浮菜单 -->
    <FloatingMenu />
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useUserStore } from '../../store/user'
import { useFeatureSwitchStore } from '../../store/featureSwitch'
import { useUserCenterConfigStore } from '../../store/userCenterConfig'
import FloatingMenu from '../../components/common/FloatingMenu.vue'
import { 
  getUserInfo, 
  getPromoterInfo, 
  getOrderCounts,
  getCouponList,
  getCollectionList 
} from '../../api'

// Store
const userStore = useUserStore()
const featureSwitchStore = useFeatureSwitchStore()
const userCenterConfigStore = useUserCenterConfigStore()
const userInfo = computed(() => userStore.userInfo)

// 个人中心配置
const userCenterConfig = computed(() => userCenterConfigStore.config)
const headerStyle = computed(() => userCenterConfigStore.getHeaderStyle())

// Feature switch computed properties (Requirements 16.2, 16.3, 16.4, 16.7)
const showLiveFeatures = computed(() => featureSwitchStore.enableLive)
const showDistributionFeatures = computed(() => featureSwitchStore.enableDistribution)
const showCouponFeatures = computed(() => featureSwitchStore.enableCoupon)
const showRedPacketFeatures = computed(() => featureSwitchStore.enableRedPacket)
const showFeedbackFeatures = computed(() => featureSwitchStore.enableFeedback)

// 订单数量
const orderCounts = ref({
  pending_pay: 0,
  pending_ship: 0,
  shipped: 0,
  pending_evaluate: 0,
  after_sale: 0
})

// 推广员信息
const isPromoter = ref(false)
const promoterInfo = ref({
  total_commission: '0.00',
  available_amount: '0.00',
  pending_amount: '0.00',
  team_count: 0,
  level_name: ''
})

// 其他统计
const couponCount = ref(0)
const collectionCount = ref(0)
const unreadMessageCount = ref(0)

// 格式化手机号
const formatPhone = (phone: string) => {
  if (!phone || phone.length !== 11) return phone
  return phone.replace(/(\d{3})\d{4}(\d{4})/, '$1****$2')
}

// 格式化金额
const formatMoney = (amount: number | string) => {
  const num = typeof amount === 'string' ? parseFloat(amount) : amount
  return isNaN(num) ? '0.00' : num.toFixed(2)
}

// 获取用户信息
const fetchUserInfo = async () => {
  if (!userStore.isLoggedIn) return
  try {
    const res = await getUserInfo()
    if (res) {
      userStore.setUserInfo(res)
    }
  } catch (e) {
    console.error('获取用户信息失败:', e)
  }
}

// 获取订单数量
const fetchOrderCounts = async () => {
  if (!userStore.isLoggedIn) return
  try {
    const res = await getOrderCounts()
    if (res) {
      orderCounts.value = {
        pending_pay: res.pending_pay || 0,
        pending_ship: res.pending_ship || 0,
        shipped: res.shipped || 0,
        pending_evaluate: res.pending_evaluate || 0,
        after_sale: res.after_sale || 0
      }
    }
  } catch (e) {
    console.error('获取订单数量失败:', e)
  }
}

// 获取推广员信息
const fetchPromoterInfo = async () => {
  if (!userStore.isLoggedIn) return
  try {
    const res = await getPromoterInfo()
    if (res) {
      isPromoter.value = true
      promoterInfo.value = {
        total_commission: res.total_commission || '0.00',
        available_amount: res.available_amount || '0.00',
        pending_amount: res.pending_amount || '0.00',
        team_count: res.team_count || 0,
        level_name: res.level_name || ''
      }
    }
  } catch (e) {
    isPromoter.value = false
  }
}

// 获取优惠券数量
const fetchCouponCount = async () => {
  if (!userStore.isLoggedIn) return
  try {
    const res = await getCouponList({ status: 'available', page: 1, page_size: 1 })
    if (res && res.total !== undefined) {
      couponCount.value = res.total
    }
  } catch (e) {
    console.error('获取优惠券数量失败:', e)
  }
}

// 获取收藏数量
const fetchCollectionCount = async () => {
  if (!userStore.isLoggedIn) return
  try {
    const res = await getCollectionList()
    if (res && Array.isArray(res)) {
      collectionCount.value = res.length
    } else if (res && res.total !== undefined) {
      collectionCount.value = res.total
    }
  } catch (e) {
    console.error('获取收藏数量失败:', e)
  }
}

// 刷新所有数据
const refreshData = async () => {
  // 确保功能开关配置已加载
  if (!featureSwitchStore.loaded) {
    await featureSwitchStore.fetchConfig()
  }
  
  // 加载个人中心配置
  if (!userCenterConfigStore.loaded) {
    await userCenterConfigStore.loadConfig()
  }
  
  fetchUserInfo()
  fetchOrderCounts()
  fetchPromoterInfo()
  fetchCouponCount()
  fetchCollectionCount()
}

// 跳转个人资料
const goProfile = () => {
  if (!userStore.isLoggedIn) {
    uni.navigateTo({ url: '/pages/login/index' })
    return
  }
  uni.navigateTo({ url: '/pages/users/profile/index' })
}

// 跳转订单列表
const goOrderList = (status: string) => {
  if (!userStore.checkLogin()) return
  uni.navigateTo({ url: `/pages/order/list?status=${status}` })
}

// 跳转售后列表
const goAfterSale = () => {
  if (!userStore.checkLogin()) return
  // TODO: 售后页面待开发
  uni.showToast({ title: '功能开发中', icon: 'none' })
}

// 跳转推广中心
const goPromoter = () => {
  if (!userStore.checkLogin()) return
  uni.navigateTo({ url: '/pages/users/promoter/index' })
}

// 通用页面跳转
const goPage = (url: string) => {
  // 部分页面需要登录
  const needLoginPages = [
    '/pages/users/address',
    '/pages/users/coupon',
    '/pages/users/collection',
    '/pages/users/red-packet',
    '/pages/users/message',
    '/pages/users/promoter',
    '/pages/users/setting',
    '/pages/users/balance',
    '/pages/users/points',
    '/pages/users/service'
  ]
  
  const needLogin = needLoginPages.some(page => url.startsWith(page))
  if (needLogin && !userStore.checkLogin()) return
  
  uni.navigateTo({ url })
}

// 退出登录
const handleLogout = () => {
  uni.showModal({
    title: '提示',
    content: '确定要退出登录吗？',
    success: (res) => {
      if (res.confirm) {
        userStore.logout()
        // 重置数据
        orderCounts.value = { pending_pay: 0, pending_ship: 0, shipped: 0, pending_evaluate: 0, after_sale: 0 }
        isPromoter.value = false
        couponCount.value = 0
        collectionCount.value = 0
        unreadMessageCount.value = 0
        uni.showToast({ title: '已退出登录', icon: 'success' })
      }
    }
  })
}

// 页面显示时刷新数据
onShow(() => {
  refreshData()
})
</script>


<style scoped>
.user-page {
  background: #f5f5f5;
  min-height: 100vh;
  padding-bottom: env(safe-area-inset-bottom);
}

/* 用户信息卡片 */
.user-card {
  background: linear-gradient(135deg, #ff6b35 0%, #ff8c5a 100%);
  padding: 80rpx 30rpx 40rpx;
  position: relative;
  background-size: cover;
  background-position: center;
}

.user-info {
  display: flex;
  align-items: center;
}

.avatar {
  width: 120rpx;
  height: 120rpx;
  border-radius: 50%;
  border: 4rpx solid rgba(255, 255, 255, 0.5);
  background: #fff;
}

.info-text {
  flex: 1;
  margin-left: 24rpx;
}

.nickname {
  color: #fff;
  font-size: 36rpx;
  font-weight: bold;
  display: block;
}

.user-meta {
  display: flex;
  align-items: center;
  margin-top: 12rpx;
}

.level {
  color: rgba(255, 255, 255, 0.9);
  font-size: 22rpx;
  background: rgba(255, 255, 255, 0.2);
  padding: 4rpx 16rpx;
  border-radius: 16rpx;
}

.phone {
  color: rgba(255, 255, 255, 0.8);
  font-size: 24rpx;
  margin-left: 16rpx;
}

.login-tip {
  color: rgba(255, 255, 255, 0.8);
  font-size: 24rpx;
  margin-top: 8rpx;
  display: block;
}

.user-info .arrow {
  color: rgba(255, 255, 255, 0.8);
  font-size: 28rpx;
}

/* 用户资产 */
.user-assets {
  display: flex;
  justify-content: space-around;
  margin-top: 40rpx;
  padding-top: 30rpx;
  border-top: 1rpx solid rgba(255, 255, 255, 0.2);
}

.asset-item {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.asset-item .value {
  color: #fff;
  font-size: 36rpx;
  font-weight: bold;
}

.asset-item .label {
  color: rgba(255, 255, 255, 0.8);
  font-size: 24rpx;
  margin-top: 8rpx;
}

/* 订单区域 */
.order-section {
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
  padding: 24rpx;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24rpx;
}

.section-header .title {
  font-size: 30rpx;
  font-weight: bold;
  color: #333;
}

.section-header .more {
  display: flex;
  align-items: center;
  color: #999;
  font-size: 26rpx;
}

.section-header .more .arrow {
  font-size: 24rpx;
  margin-left: 4rpx;
}

.order-tabs {
  display: flex;
  justify-content: space-around;
}

.tab-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16rpx;
}

.icon-wrapper {
  position: relative;
  width: 60rpx;
  height: 60rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.icon-wrapper .iconfont {
  font-size: 48rpx;
  color: #ff6b35;
}

.icon-wrapper .badge {
  position: absolute;
  top: -8rpx;
  right: -16rpx;
  background: #ff4d4f;
  color: #fff;
  font-size: 18rpx;
  min-width: 32rpx;
  height: 32rpx;
  line-height: 32rpx;
  text-align: center;
  border-radius: 16rpx;
  padding: 0 6rpx;
}

.tab-item .text {
  font-size: 24rpx;
  color: #666;
  margin-top: 12rpx;
}

/* 推广员卡片 */
.promoter-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  margin: 20rpx;
  border-radius: 16rpx;
  padding: 24rpx;
}

.promoter-header {
  display: flex;
  align-items: center;
  margin-bottom: 20rpx;
}

.promoter-header .iconfont {
  font-size: 40rpx;
  color: #fff;
}

.promoter-header .title {
  color: #fff;
  font-size: 30rpx;
  font-weight: bold;
  margin-left: 12rpx;
  flex: 1;
}

.promoter-level {
  background: rgba(255, 255, 255, 0.2);
  color: #fff;
  font-size: 22rpx;
  padding: 4rpx 16rpx;
  border-radius: 16rpx;
}

.promoter-stats {
  display: flex;
  justify-content: space-around;
  padding: 20rpx 0;
  border-top: 1rpx solid rgba(255, 255, 255, 0.2);
  border-bottom: 1rpx solid rgba(255, 255, 255, 0.2);
}

.promoter-stats .stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.promoter-stats .value {
  color: #fff;
  font-size: 36rpx;
  font-weight: bold;
}

.promoter-stats .label {
  color: rgba(255, 255, 255, 0.8);
  font-size: 22rpx;
  margin-top: 8rpx;
}

.promoter-actions {
  display: flex;
  justify-content: center;
  gap: 24rpx;
  margin-top: 20rpx;
}

.action-btn {
  background: rgba(255, 255, 255, 0.9);
  color: #764ba2;
  padding: 12rpx 40rpx;
  border-radius: 30rpx;
  font-size: 26rpx;
  font-weight: bold;
}

.action-btn.outline {
  background: transparent;
  border: 2rpx solid rgba(255, 255, 255, 0.8);
  color: #fff;
}

/* 菜单区域 */
.menu-section {
  margin: 20rpx;
}

.menu-group {
  background: #fff;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
  overflow: hidden;
}

.menu-item {
  display: flex;
  align-items: center;
  padding: 28rpx 24rpx;
  border-bottom: 1rpx solid #f5f5f5;
}

.menu-item:last-child {
  border-bottom: none;
}

.menu-item .iconfont {
  font-size: 40rpx;
  color: #ff6b35;
  width: 50rpx;
}

.menu-text {
  flex: 1;
  font-size: 28rpx;
  color: #333;
  margin-left: 16rpx;
}

.menu-extra {
  color: #ff6b35;
  font-size: 24rpx;
  margin-right: 12rpx;
}

.menu-badge {
  background: #ff4d4f;
  color: #fff;
  font-size: 20rpx;
  min-width: 32rpx;
  height: 32rpx;
  line-height: 32rpx;
  text-align: center;
  border-radius: 16rpx;
  padding: 0 8rpx;
  margin-right: 12rpx;
}

.menu-item .arrow {
  color: #ccc;
  font-size: 24rpx;
}

/* 退出登录 */
.logout-section {
  padding: 40rpx 20rpx;
}

.logout-btn {
  background: #fff;
  color: #ff4d4f;
  font-size: 30rpx;
  border-radius: 48rpx;
  height: 88rpx;
  line-height: 88rpx;
  border: none;
}

.logout-btn::after {
  border: none;
}

/* 安全区域 */
.safe-area-bottom {
  height: 120rpx;
}

/* iconfont 图标占位（实际项目中应引入图标字体） */
.iconfont {
  font-family: 'iconfont';
}

/* 使用 emoji 作为图标的临时方案 */
.icon-arrow-right::before { content: '›'; }
.icon-wallet::before { content: '💳'; }
.icon-package::before { content: '📦'; }
.icon-truck::before { content: '🚚'; }
.icon-comment::before { content: '⭐'; }
.icon-service::before { content: '🔄'; }
.icon-location::before { content: '📍'; }
.icon-coupon::before { content: '🎫'; }
.icon-heart::before { content: '❤️'; }
.icon-red-packet::before { content: '🧧'; }
.icon-live::before { content: '📺'; }
.icon-playback::before { content: '▶️'; }
.icon-bell::before { content: '🔔'; }
.icon-feedback::before { content: '📝'; }
.icon-customer-service::before { content: '💬'; }
.icon-help::before { content: '❓'; }
.icon-info::before { content: 'ℹ️'; }
.icon-setting::before { content: '⚙️'; }
.icon-promotion::before { content: '📢'; }
</style>
