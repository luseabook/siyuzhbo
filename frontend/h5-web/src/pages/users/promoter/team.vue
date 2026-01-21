<template>
  <view class="team-page">
    <view class="tabs">
      <view class="tab" :class="{ active: currentTab === 1 }" @click="currentTab = 1">一级团队({{ level1Count }})</view>
      <view class="tab" :class="{ active: currentTab === 2 }" @click="currentTab = 2">二级团队({{ level2Count }})</view>
    </view>
    <view class="team-list">
      <view class="team-item" v-for="item in teamList" :key="item.id">
        <image :src="item.avatar || '/static/default-avatar.png'" class="avatar" />
        <view class="info">
          <text class="name">{{ item.nickname }}</text>
          <text class="time">加入时间：{{ item.joinTime }}</text>
        </view>
        <view class="stats">
          <text class="amount">贡献佣金：¥{{ item.contribution || '0.00' }}</text>
        </view>
      </view>
      <view class="empty" v-if="teamList.length === 0">
        <text class="iconfont icon-team"></text>
        <text class="text">暂无团队成员</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getTeamList } from '../../../api'
import { useFeatureSwitchStore } from '../../../store/featureSwitch'

// Feature switch check (Requirements 16.3: Hide distribution features in review mode)
const featureSwitchStore = useFeatureSwitchStore()
onLoad(() => {
  if (!featureSwitchStore.enableDistribution) {
    uni.showToast({ title: '该功能暂未开放', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
  }
})

const currentTab = ref(1)
const teamList = ref<any[]>([])
const level1Count = ref(0)
const level2Count = ref(0)
const loadTeam = async () => {
  try {
    const res = await getTeamList({ level: currentTab.value, page: 1, pageSize: 50 })
    teamList.value = res.data?.list || []
    if (currentTab.value === 1) level1Count.value = res.data?.total || 0
    else level2Count.value = res.data?.total || 0
  } catch (e) { console.error(e) }
}
watch(currentTab, loadTeam)
onMounted(loadTeam)
</script>

<style lang="scss" scoped>
.team-page { min-height: 100vh; background: #f5f5f5; }
.tabs { display: flex; background: #fff; }
.tab { flex: 1; text-align: center; padding: 24rpx 0; font-size: 28rpx; color: #666; position: relative; }
.tab.active { color: #FF6B35; }
.tab.active::after { content: ''; position: absolute; bottom: 0; left: 50%; transform: translateX(-50%); width: 60rpx; height: 4rpx; background: #FF6B35; border-radius: 2rpx; }
.team-list { padding: 20rpx; }
.team-item { display: flex; align-items: center; background: #fff; border-radius: 12rpx; padding: 24rpx; margin-bottom: 16rpx; }
.avatar { width: 80rpx; height: 80rpx; border-radius: 50%; margin-right: 20rpx; }
.info { flex: 1; }
.name { font-size: 28rpx; color: #333; font-weight: bold; }
.time { font-size: 24rpx; color: #999; margin-top: 8rpx; }
.amount { font-size: 24rpx; color: #FF6B35; }
.empty { display: flex; flex-direction: column; align-items: center; padding: 120rpx 0; }
.empty .iconfont { font-size: 120rpx; color: #ddd; }
.empty .text { font-size: 28rpx; color: #999; margin-top: 20rpx; }
</style>
