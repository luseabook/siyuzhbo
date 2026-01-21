<template>
  <view class="commission-page">
    <view class="summary">
      <view class="item"><text class="value">¥{{ summary.total || '0.00' }}</text><text class="label">累计佣金</text></view>
      <view class="item"><text class="value">¥{{ summary.available || '0.00' }}</text><text class="label">可提现</text></view>
      <view class="item"><text class="value">¥{{ summary.withdrawn || '0.00' }}</text><text class="label">已提现</text></view>
    </view>
    <view class="tabs">
      <view class="tab" :class="{ active: currentTab === 'all' }" @click="currentTab = 'all'">全部</view>
      <view class="tab" :class="{ active: currentTab === 'pending' }" @click="currentTab = 'pending'">待结算</view>
      <view class="tab" :class="{ active: currentTab === 'settled' }" @click="currentTab = 'settled'">已结算</view>
    </view>
    <view class="list">
      <view class="item" v-for="item in list" :key="item.id">
        <view class="left">
          <text class="title">{{ item.orderNo }}</text>
          <text class="time">{{ item.createdAt }}</text>
        </view>
        <view class="right">
          <text class="amount" :class="{ pending: item.status === 'pending' }">+¥{{ item.amount }}</text>
          <text class="status">{{ item.status === 'pending' ? '待结算' : '已结算' }}</text>
        </view>
      </view>
      <view class="empty" v-if="list.length === 0"><text>暂无佣金记录</text></view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getCommissionList, getPromoterInfo } from '../../../api'
import { useFeatureSwitchStore } from '../../../store/featureSwitch'

// Feature switch check (Requirements 16.3: Hide distribution features in review mode)
const featureSwitchStore = useFeatureSwitchStore()
onLoad(() => {
  if (!featureSwitchStore.enableDistribution) {
    uni.showToast({ title: '该功能暂未开放', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
  }
})

const currentTab = ref('all')
const list = ref<any[]>([])
const summary = ref<any>({})
const loadData = async () => {
  try {
    const [infoRes, listRes] = await Promise.all([getPromoterInfo(), getCommissionList({ status: currentTab.value === 'all' ? '' : currentTab.value, page: 1, pageSize: 50 })])
    summary.value = { total: infoRes.data?.totalCommission, available: infoRes.data?.availableCommission, withdrawn: infoRes.data?.withdrawnCommission }
    list.value = listRes.data?.list || []
  } catch (e) { console.error(e) }
}
watch(currentTab, loadData)
onMounted(loadData)
</script>

<style lang="scss" scoped>
.commission-page { min-height: 100vh; background: #f5f5f5; }
.summary { display: flex; background: linear-gradient(135deg, #FF6B35, #FF8F5E); padding: 40rpx 20rpx; }
.summary .item { flex: 1; text-align: center; color: #fff; }
.summary .value { font-size: 40rpx; font-weight: bold; display: block; }
.summary .label { font-size: 24rpx; opacity: 0.8; }
.tabs { display: flex; background: #fff; margin-top: 20rpx; }
.tab { flex: 1; text-align: center; padding: 24rpx 0; font-size: 28rpx; color: #666; }
.tab.active { color: #FF6B35; border-bottom: 4rpx solid #FF6B35; }
.list { padding: 20rpx; }
.item { display: flex; justify-content: space-between; background: #fff; border-radius: 12rpx; padding: 24rpx; margin-bottom: 16rpx; }
.left .title { font-size: 28rpx; color: #333; display: block; }
.left .time { font-size: 24rpx; color: #999; margin-top: 8rpx; }
.right { text-align: right; }
.amount { font-size: 32rpx; color: #52c41a; font-weight: bold; display: block; }
.amount.pending { color: #faad14; }
.status { font-size: 24rpx; color: #999; }
.empty { text-align: center; padding: 80rpx 0; color: #999; }
</style>
