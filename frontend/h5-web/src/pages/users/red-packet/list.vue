<template>
  <view class="red-packet-record-page">
    <!-- 统计卡片 -->
    <view class="stats-card">
      <view class="stats-bg"></view>
      <view class="stats-content">
        <view class="stats-item">
          <text class="stats-value">{{ formatAmount(stats.total_amount) }}</text>
          <text class="stats-label">累计领取(元)</text>
        </view>
        <view class="stats-divider"></view>
        <view class="stats-item">
          <text class="stats-value">{{ stats.total_count }}</text>
          <text class="stats-label">领取次数</text>
        </view>
        <view class="stats-divider"></view>
        <view class="stats-item">
          <text class="stats-value">{{ stats.total_points }}</text>
          <text class="stats-label">累计积分</text>
        </view>
      </view>
    </view>

    <!-- 筛选标签 -->
    <view class="filter-tabs">
      <view 
        class="filter-tab" 
        :class="{ 'is-active': currentFilter === 'all' }"
        @click="changeFilter('all')"
      >
        <text>全部</text>
      </view>
      <view 
        class="filter-tab" 
        :class="{ 'is-active': currentFilter === 'cash' }"
        @click="changeFilter('cash')"
      >
        <text>现金红包</text>
      </view>
      <view 
        class="filter-tab" 
        :class="{ 'is-active': currentFilter === 'points' }"
        @click="changeFilter('points')"
      >
        <text>积分红包</text>
      </view>
    </view>

    <!-- 记录列表 -->
    <scroll-view 
      scroll-y 
      class="record-list"
      @scrolltolower="loadMore"
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
    >
      <!-- 加载中 -->
      <view class="loading-state" v-if="loading && records.length === 0">
        <view class="loading-spinner"></view>
        <text>加载中...</text>
      </view>

      <!-- 记录项 -->
      <view 
        class="record-item" 
        v-for="record in records" 
        :key="record.id"
        @click="showRecordDetail(record)"
      >
        <view class="record-icon" :class="record.reward_type">
          <text>{{ record.reward_type === 'points' ? '⭐' : '💰' }}</text>
        </view>
        <view class="record-info">
          <view class="record-title">
            <text class="title-text">{{ record.red_packet_name || '直播红包' }}</text>
            <text class="record-tag" :class="record.type">
              {{ record.type === 'random' ? '拼手气' : '普通' }}
            </text>
          </view>
          <view class="record-meta">
            <text class="meta-room">{{ record.room_name || '直播间' }}</text>
            <text class="meta-time">{{ formatTime(record.claimed_at) }}</text>
          </view>
        </view>
        <view class="record-amount" :class="record.reward_type">
          <text class="amount-value">+{{ record.amount }}</text>
          <text class="amount-unit">{{ record.reward_type === 'points' ? '积分' : '元' }}</text>
        </view>
      </view>

      <!-- 空状态 -->
      <view class="empty-state" v-if="!loading && records.length === 0">
        <text class="empty-icon">🧧</text>
        <text class="empty-text">暂无红包记录</text>
        <text class="empty-tip">去直播间抢红包吧~</text>
        <view class="go-live-btn" @click="goLiveList">
          <text>去看直播</text>
        </view>
      </view>

      <!-- 加载更多 -->
      <view class="load-more" v-if="records.length > 0">
        <text v-if="loadingMore">加载中...</text>
        <text v-else-if="noMore">没有更多了</text>
        <text v-else>上拉加载更多</text>
      </view>
    </scroll-view>

    <!-- 记录详情弹窗 -->
    <view class="detail-modal" v-if="showDetail" @click="showDetail = false">
      <view class="detail-content" @click.stop>
        <view class="detail-header">
          <text class="detail-title">红包详情</text>
          <view class="detail-close" @click="showDetail = false">✕</view>
        </view>
        <view class="detail-body" v-if="currentRecord">
          <view class="detail-amount" :class="currentRecord.reward_type">
            <text class="amount-num">{{ currentRecord.amount }}</text>
            <text class="amount-unit">{{ currentRecord.reward_type === 'points' ? '积分' : '元' }}</text>
          </view>
          <view class="detail-rows">
            <view class="detail-row">
              <text class="row-label">红包名称</text>
              <text class="row-value">{{ currentRecord.red_packet_name || '直播红包' }}</text>
            </view>
            <view class="detail-row">
              <text class="row-label">红包类型</text>
              <text class="row-value">{{ currentRecord.type === 'random' ? '拼手气红包' : '普通红包' }}</text>
            </view>
            <view class="detail-row">
              <text class="row-label">奖励类型</text>
              <text class="row-value">{{ currentRecord.reward_type === 'points' ? '积分' : '现金' }}</text>
            </view>
            <view class="detail-row">
              <text class="row-label">来源直播间</text>
              <text class="row-value">{{ currentRecord.room_name || '-' }}</text>
            </view>
            <view class="detail-row">
              <text class="row-label">发送者</text>
              <text class="row-value">{{ currentRecord.sender_name || '主播' }}</text>
            </view>
            <view class="detail-row">
              <text class="row-label">领取时间</text>
              <text class="row-value">{{ formatFullTime(currentRecord.claimed_at) }}</text>
            </view>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onPullDownRefresh, onReachBottom, onLoad } from '@dcloudio/uni-app'
import { getMyRedPacketRecords } from '../../../api'
import { useFeatureSwitchStore } from '../../../store/featureSwitch'

// Feature switch check (Requirements 16.7: Hide red packet features when disabled)
const featureSwitchStore = useFeatureSwitchStore()

onLoad(() => {
  if (!featureSwitchStore.enableRedPacket) {
    uni.showToast({ title: '该功能暂未开放', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
  }
})

interface RedPacketRecord {
  id: string
  red_packet_id: string
  red_packet_name: string
  type: 'random' | 'fixed'
  reward_type: 'cash' | 'points'
  amount: number
  room_id: string
  room_name: string
  sender_name?: string
  claimed_at: string
}

interface Stats {
  total_amount: number
  total_count: number
  total_points: number
}

const records = ref<RedPacketRecord[]>([])
const stats = ref<Stats>({
  total_amount: 0,
  total_count: 0,
  total_points: 0
})
const loading = ref(false)
const loadingMore = ref(false)
const refreshing = ref(false)
const noMore = ref(false)
const currentFilter = ref<'all' | 'cash' | 'points'>('all')
const page = ref(1)
const pageSize = 20

const showDetail = ref(false)
const currentRecord = ref<RedPacketRecord | null>(null)

// 加载记录
async function loadRecords(isRefresh = false) {
  if (loading.value || loadingMore.value) return
  
  if (isRefresh) {
    loading.value = true
    page.value = 1
    noMore.value = false
  } else {
    loadingMore.value = true
  }
  
  try {
    const params: any = {
      page: page.value,
      page_size: pageSize
    }
    
    if (currentFilter.value !== 'all') {
      params.reward_type = currentFilter.value
    }
    
    const res = await getMyRedPacketRecords(params)
    const list = res?.list || res?.records || []
    
    if (isRefresh) {
      records.value = list
      // 更新统计
      if (res?.stats) {
        stats.value = res.stats
      }
    } else {
      records.value = [...records.value, ...list]
    }
    
    if (list.length < pageSize) {
      noMore.value = true
    }
  } catch (err) {
    console.error('Load records error:', err)
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally {
    loading.value = false
    loadingMore.value = false
    refreshing.value = false
  }
}

// 加载更多
function loadMore() {
  if (noMore.value || loadingMore.value) return
  page.value++
  loadRecords()
}

// 下拉刷新
function onRefresh() {
  refreshing.value = true
  loadRecords(true)
}

// 切换筛选
function changeFilter(filter: 'all' | 'cash' | 'points') {
  if (currentFilter.value === filter) return
  currentFilter.value = filter
  loadRecords(true)
}

// 显示详情
function showRecordDetail(record: RedPacketRecord) {
  currentRecord.value = record
  showDetail.value = true
}

// 跳转直播列表
function goLiveList() {
  uni.navigateTo({
    url: '/pages/live/list'
  })
}

// 格式化金额
function formatAmount(amount: number): string {
  if (!amount) return '0.00'
  return amount.toFixed(2)
}

// 格式化时间
function formatTime(time: string): string {
  if (!time) return ''
  const date = new Date(time)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  
  if (diff < 60000) return '刚刚'
  if (diff < 3600000) return Math.floor(diff / 60000) + '分钟前'
  if (diff < 86400000) return Math.floor(diff / 3600000) + '小时前'
  if (diff < 604800000) return Math.floor(diff / 86400000) + '天前'
  
  const month = (date.getMonth() + 1).toString().padStart(2, '0')
  const day = date.getDate().toString().padStart(2, '0')
  return `${month}-${day}`
}

// 格式化完整时间
function formatFullTime(time: string): string {
  if (!time) return ''
  const date = new Date(time)
  const year = date.getFullYear()
  const month = (date.getMonth() + 1).toString().padStart(2, '0')
  const day = date.getDate().toString().padStart(2, '0')
  const hour = date.getHours().toString().padStart(2, '0')
  const minute = date.getMinutes().toString().padStart(2, '0')
  return `${year}-${month}-${day} ${hour}:${minute}`
}

onMounted(() => {
  loadRecords(true)
})

onPullDownRefresh(() => {
  loadRecords(true).then(() => {
    uni.stopPullDownRefresh()
  })
})

onReachBottom(() => {
  loadMore()
})
</script>

<style scoped>
.red-packet-record-page {
  min-height: 100vh;
  background: #f5f5f5;
  display: flex;
  flex-direction: column;
}

/* 统计卡片 */
.stats-card {
  position: relative;
  margin: 20rpx;
  border-radius: 24rpx;
  overflow: hidden;
}

.stats-bg {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
}

.stats-content {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-around;
  padding: 40rpx 20rpx;
}

.stats-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: 1;
}

.stats-value {
  font-size: 48rpx;
  font-weight: bold;
  color: #fff;
}

.stats-label {
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.8);
  margin-top: 8rpx;
}

.stats-divider {
  width: 1rpx;
  height: 60rpx;
  background: rgba(255, 255, 255, 0.3);
}

/* 筛选标签 */
.filter-tabs {
  display: flex;
  background: #fff;
  padding: 20rpx;
  gap: 20rpx;
}

.filter-tab {
  flex: 1;
  padding: 16rpx;
  text-align: center;
  background: #f5f5f5;
  border-radius: 24rpx;
  transition: all 0.3s ease;
}

.filter-tab.is-active {
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
}

.filter-tab text {
  font-size: 28rpx;
  color: #666;
}

.filter-tab.is-active text {
  color: #fff;
  font-weight: 500;
}

/* 记录列表 */
.record-list {
  flex: 1;
  padding: 0 20rpx 20rpx;
}

.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 60rpx 0;
}

.loading-spinner {
  width: 48rpx;
  height: 48rpx;
  border: 4rpx solid #f0f0f0;
  border-top-color: #ff4d4f;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 16rpx;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.loading-state text {
  font-size: 28rpx;
  color: #999;
}

/* 记录项 */
.record-item {
  display: flex;
  align-items: center;
  background: #fff;
  padding: 24rpx;
  border-radius: 16rpx;
  margin-bottom: 16rpx;
}

.record-icon {
  width: 80rpx;
  height: 80rpx;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20rpx;
  flex-shrink: 0;
}

.record-icon.cash {
  background: linear-gradient(135deg, #fff3e0, #ffe0b2);
}

.record-icon.points {
  background: linear-gradient(135deg, #e8f5e9, #c8e6c9);
}

.record-icon text {
  font-size: 40rpx;
}

.record-info {
  flex: 1;
  overflow: hidden;
}

.record-title {
  display: flex;
  align-items: center;
  margin-bottom: 8rpx;
}

.title-text {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  margin-right: 12rpx;
}

.record-tag {
  font-size: 20rpx;
  padding: 4rpx 12rpx;
  border-radius: 12rpx;
}

.record-tag.random {
  background: #fff3e0;
  color: #ff9800;
}

.record-tag.fixed {
  background: #e3f2fd;
  color: #2196f3;
}

.record-meta {
  display: flex;
  align-items: center;
}

.meta-room {
  font-size: 24rpx;
  color: #999;
  margin-right: 16rpx;
}

.meta-time {
  font-size: 24rpx;
  color: #bbb;
}

.record-amount {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  flex-shrink: 0;
}

.record-amount.cash .amount-value {
  color: #ff4d4f;
}

.record-amount.points .amount-value {
  color: #4caf50;
}

.amount-value {
  font-size: 36rpx;
  font-weight: bold;
}

.amount-unit {
  font-size: 22rpx;
  color: #999;
}

/* 空状态 */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 100rpx 0;
}

.empty-icon {
  font-size: 120rpx;
  margin-bottom: 24rpx;
}

.empty-text {
  font-size: 32rpx;
  color: #333;
  margin-bottom: 12rpx;
}

.empty-tip {
  font-size: 26rpx;
  color: #999;
  margin-bottom: 40rpx;
}

.go-live-btn {
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  padding: 20rpx 60rpx;
  border-radius: 40rpx;
}

.go-live-btn text {
  font-size: 28rpx;
  color: #fff;
}

/* 加载更多 */
.load-more {
  text-align: center;
  padding: 24rpx 0;
}

.load-more text {
  font-size: 26rpx;
  color: #999;
}

/* 详情弹窗 */
.detail-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: flex-end;
  z-index: 1000;
}

.detail-content {
  width: 100%;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  animation: slideUp 0.3s ease;
}

@keyframes slideUp {
  from {
    transform: translateY(100%);
  }
  to {
    transform: translateY(0);
  }
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx 30rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.detail-title {
  font-size: 32rpx;
  font-weight: 600;
  color: #333;
}

.detail-close {
  font-size: 36rpx;
  color: #999;
  padding: 10rpx;
}

.detail-body {
  padding: 40rpx 30rpx;
  padding-bottom: calc(40rpx + env(safe-area-inset-bottom));
}

.detail-amount {
  display: flex;
  align-items: baseline;
  justify-content: center;
  margin-bottom: 40rpx;
}

.detail-amount.cash .amount-num {
  color: #ff4d4f;
}

.detail-amount.points .amount-num {
  color: #4caf50;
}

.amount-num {
  font-size: 80rpx;
  font-weight: bold;
}

.detail-amount .amount-unit {
  font-size: 32rpx;
  margin-left: 8rpx;
}

.detail-rows {
  background: #f9f9f9;
  border-radius: 16rpx;
  padding: 8rpx 24rpx;
}

.detail-row {
  display: flex;
  justify-content: space-between;
  padding: 20rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
}

.detail-row:last-child {
  border-bottom: none;
}

.row-label {
  font-size: 28rpx;
  color: #999;
}

.row-value {
  font-size: 28rpx;
  color: #333;
}
</style>
