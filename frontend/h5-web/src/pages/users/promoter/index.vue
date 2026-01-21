<template>
  <view class="promoter-center">
    <view class="header">
      <view class="user-info">
        <image :src="userInfo.avatar || '/static/default-avatar.png'" class="avatar" />
        <view class="info">
          <text class="name">{{ userInfo.nickname }}</text>
          <text class="level">{{ promoterInfo.levelName || '普通推广员' }}</text>
        </view>
      </view>
      <view class="stats">
        <view class="stat-item">
          <text class="value">¥{{ promoterInfo.totalCommission || '0.00' }}</text>
          <text class="label">累计佣金</text>
        </view>
        <view class="stat-item">
          <text class="value">¥{{ promoterInfo.availableCommission || '0.00' }}</text>
          <text class="label">可提现</text>
        </view>
        <view class="stat-item">
          <text class="value">{{ promoterInfo.teamCount || 0 }}</text>
          <text class="label">团队人数</text>
        </view>
      </view>
    </view>
    <view class="menu-list">
      <view class="menu-item" @click="goTeam"><text class="iconfont icon-team"></text><text>我的团队</text><text class="iconfont icon-arrow-right"></text></view>
      <view class="menu-item" @click="goCommission"><text class="iconfont icon-money"></text><text>佣金明细</text><text class="iconfont icon-arrow-right"></text></view>
      <view class="menu-item" @click="goWithdraw"><text class="iconfont icon-wallet"></text><text>申请提现</text><text class="iconfont icon-arrow-right"></text></view>
      <view class="menu-item" @click="shareCode"><text class="iconfont icon-qrcode"></text><text>推广二维码</text><text class="iconfont icon-arrow-right"></text></view>
    </view>
    <view class="share-section">
      <text class="title">分享赚佣金</text>
      <text class="desc">分享商品给好友，好友下单后您可获得佣金</text>
      <button class="share-btn" open-type="share">立即分享</button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getPromoterInfo } from '../../../api'
import { useUserStore } from '../../../store/user'
import { useFeatureSwitchStore } from '../../../store/featureSwitch'

const userStore = useUserStore()
const featureSwitchStore = useFeatureSwitchStore()
const userInfo = ref<any>({})
const promoterInfo = ref<any>({})

// Check feature on page load (Requirements 16.3: Hide distribution features in review mode)
onLoad(() => {
  if (!featureSwitchStore.enableDistribution) {
    uni.showToast({ title: '该功能暂未开放', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
  }
})

onMounted(async () => {
  userInfo.value = userStore.userInfo || {}
  try { const res = await getPromoterInfo(); promoterInfo.value = res.data || {} } catch (e) { console.error(e) }
})
const goTeam = () => uni.navigateTo({ url: '/pages/users/promoter/team' })
const goCommission = () => uni.navigateTo({ url: '/pages/users/promoter/commission' })
const goWithdraw = () => uni.navigateTo({ url: '/pages/users/promoter/withdraw' })
const shareCode = () => uni.showToast({ title: '生成中...', icon: 'loading' })
</script>


<style lang="scss" scoped>
.promoter-center { min-height: 100vh; background: #f5f5f5; }
.header { background: linear-gradient(135deg, #FF6B35, #FF8F5E); padding: 40rpx 30rpx; color: #fff; }
.user-info { display: flex; align-items: center; margin-bottom: 40rpx; }
.avatar { width: 100rpx; height: 100rpx; border-radius: 50%; margin-right: 24rpx; border: 4rpx solid rgba(255,255,255,0.3); }
.info .name { font-size: 32rpx; font-weight: bold; display: block; }
.info .level { font-size: 24rpx; opacity: 0.8; background: rgba(255,255,255,0.2); padding: 4rpx 16rpx; border-radius: 20rpx; margin-top: 8rpx; display: inline-block; }
.stats { display: flex; }
.stat-item { flex: 1; text-align: center; }
.stat-item .value { font-size: 40rpx; font-weight: bold; display: block; }
.stat-item .label { font-size: 24rpx; opacity: 0.8; }
.menu-list { margin: 20rpx; background: #fff; border-radius: 16rpx; }
.menu-item { display: flex; align-items: center; padding: 30rpx 24rpx; border-bottom: 1rpx solid #f0f0f0; }
.menu-item:last-child { border-bottom: none; }
.menu-item .iconfont:first-child { font-size: 40rpx; color: #FF6B35; margin-right: 20rpx; }
.menu-item text:nth-child(2) { flex: 1; font-size: 28rpx; color: #333; }
.menu-item .icon-arrow-right { font-size: 28rpx; color: #ccc; }
.share-section { margin: 20rpx; background: #fff; border-radius: 16rpx; padding: 30rpx; text-align: center; }
.share-section .title { font-size: 32rpx; font-weight: bold; color: #333; display: block; }
.share-section .desc { font-size: 26rpx; color: #999; margin-top: 12rpx; display: block; }
.share-btn { margin-top: 30rpx; background: #FF6B35; color: #fff; border-radius: 40rpx; height: 80rpx; font-size: 30rpx; }
</style>
