<template>
  <view class="live-list-page">
    <!-- 顶部状态筛选 -->
    <view class="status-tabs">
      <view 
        class="tab-item" 
        :class="{ active: currentStatus === 'all' }"
        @click="changeStatus('all')"
      >
        全部
      </view>
      <view 
        class="tab-item" 
        :class="{ active: currentStatus === 'live' }"
        @click="changeStatus('live')"
      >
        <text class="live-dot"></text>
        直播中
      </view>
      <view 
        class="tab-item" 
        :class="{ active: currentStatus === 'pending' }"
        @click="changeStatus('pending')"
      >
        预告
      </view>
      <view 
        class="tab-item" 
        :class="{ active: currentStatus === 'playback' }"
        @click="changeStatus('playback')"
      >
        回放
      </view>
    </view>

    <!-- 直播列表 -->
    <scroll-view 
      scroll-y 
      class="live-scroll"
      @scrolltolower="loadMore"
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
    >
      <!-- 加载中骨架屏 -->
      <view v-if="loading && !list.length" class="skeleton-list">
        <view class="skeleton-item" v-for="i in 4" :key="i">
          <view class="skeleton-cover"></view>
          <view class="skeleton-info">
            <view class="skeleton-title"></view>
            <view class="skeleton-desc"></view>
          </view>
        </view>
      </view>

      <!-- 直播列表内容 -->
      <view v-else-if="list.length" class="live-grid">
        <view 
          class="live-card" 
          v-for="room in list" 
          :key="room.id"
          @click="goLiveRoom(room)"
        >
          <!-- 封面图 -->
          <view class="card-cover">
            <image :src="room.cover || '/static/default-cover.png'" mode="aspectFill" class="cover-image" />
            <!-- 状态标签 -->
            <view class="status-badge" :class="getStatusClass(room.status)">
              {{ getStatusText(room.status) }}
            </view>
            <!-- 观看人数 -->
            <view class="viewer-count" v-if="room.status === 'live'">
              <text class="icon">👁</text>
              <text>{{ formatViewCount(room.view_count) }}</text>
            </view>
            <!-- 预告时间 -->
            <view class="schedule-time" v-if="room.status === 'pending' && room.scheduled_at">
              {{ formatScheduleTime(room.scheduled_at) }}
            </view>
          </view>

          <!-- 直播间信息 -->
          <view class="card-info">
            <view class="room-name">{{ room.name }}</view>
            <view class="room-meta">
              <view class="anchor-info" v-if="room.anchor_name">
                <image :src="room.anchor_avatar || '/static/default-avatar.png'" class="anchor-avatar" />
                <text class="anchor-name">{{ room.anchor_name }}</text>
              </view>
              <view class="like-count" v-if="room.like_count">
                <text class="icon">❤️</text>
                <text>{{ formatViewCount(room.like_count) }}</text>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- 空状态 -->
      <view v-else class="empty-state">
        <image src="/static/empty.png" class="empty-image" mode="aspectFit" />
        <text class="empty-text">{{ getEmptyText() }}</text>
      </view>

      <!-- 加载更多 -->
      <view class="load-more" v-if="list.length">
        <text v-if="loadingMore">加载中...</text>
        <text v-else-if="noMore">没有更多了</text>
        <text v-else @click="loadMore">加载更多</text>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { onPullDownRefresh, onReachBottom, onShow, onLoad } from '@dcloudio/uni-app'
import { getLiveRoomList, getPlaybackList } from '../../api'
import { useFeatureSwitchStore } from '../../store/featureSwitch'

// Feature switch check (Requirements 16.2: Hide live features in review mode)
const featureSwitchStore = useFeatureSwitchStore()

// Check feature on page load
onLoad(() => {
  if (!featureSwitchStore.enableLive) {
    uni.showToast({ title: '该功能暂未开放', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
  }
})

// 状态类型
type StatusType = 'all' | 'live' | 'pending' | 'playback'

// 直播间数据接口
interface LiveRoom {
  id: string
  name: string
  cover: string
  status: string
  view_count: number
  like_count: number
  anchor_name?: string
  anchor_avatar?: string
  scheduled_at?: string
  started_at?: string
  ended_at?: string
}

// 状态
const currentStatus = ref<StatusType>('all')
const list = ref<LiveRoom[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const refreshing = ref(false)
const noMore = ref(false)
const page = ref(1)
const pageSize = 10

// 切换状态
const changeStatus = (status: StatusType) => {
  if (currentStatus.value === status) return
  currentStatus.value = status
  page.value = 1
  noMore.value = false
  list.value = []
  fetchList()
}

// 获取列表数据
const fetchList = async (isLoadMore = false) => {
  if (loading.value || loadingMore.value) return
  
  if (isLoadMore) {
    loadingMore.value = true
  } else {
    loading.value = true
  }

  try {
    let res: any
    
    if (currentStatus.value === 'playback') {
      // 回放列表使用单独的API
      res = await getPlaybackList({
        page: page.value,
        page_size: pageSize
      })
    } else {
      // 直播间列表
      const params: any = {
        page: page.value,
        page_size: pageSize
      }
      
      if (currentStatus.value !== 'all') {
        params.status = currentStatus.value
      }
      
      res = await getLiveRoomList(params)
    }

    // res 可能是数组（request.ts已提取data），也可能是对象
    const newList = Array.isArray(res) ? res : (res?.data || res?.list || [])
    
    if (isLoadMore) {
      list.value = [...list.value, ...newList]
    } else {
      list.value = newList
    }

    // 判断是否还有更多
    noMore.value = newList.length < pageSize
  } catch (e) {
    console.error('Fetch live list error:', e)
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally {
    loading.value = false
    loadingMore.value = false
    refreshing.value = false
  }
}

// 加载更多
const loadMore = () => {
  if (noMore.value || loadingMore.value) return
  page.value++
  fetchList(true)
}

// 下拉刷新
const onRefresh = () => {
  refreshing.value = true
  page.value = 1
  noMore.value = false
  fetchList()
}

// 进入直播间/回放
const goLiveRoom = (room: LiveRoom) => {
  if (currentStatus.value === 'playback') {
    // 回放页面
    uni.navigateTo({ url: `/pages/live/playback?id=${room.id}` })
  } else if (room.status === 'pending') {
    // 预告直播间 - 显示预约提示
    uni.showModal({
      title: '直播预告',
      content: `直播将于 ${formatScheduleTime(room.scheduled_at)} 开始，是否设置提醒？`,
      confirmText: '设置提醒',
      cancelText: '取消',
      success: (res) => {
        if (res.confirm) {
          // TODO: 设置直播提醒
          uni.showToast({ title: '已设置提醒', icon: 'success' })
        }
      }
    })
  } else {
    // 直播中或已结束 - 使用新的直播间页面
    uni.navigateTo({ url: `/pages/live/room?room_id=${room.id}` })
  }
}

// 获取状态样式类
const getStatusClass = (status: string) => {
  switch (status) {
    case 'live': return 'status-live'
    case 'pending': return 'status-pending'
    case 'ended': return 'status-ended'
    default: return ''
  }
}

// 获取状态文本
const getStatusText = (status: string) => {
  switch (status) {
    case 'live': return '直播中'
    case 'pending': return '预告'
    case 'ended': return '已结束'
    default: return ''
  }
}

// 格式化观看人数
const formatViewCount = (count: number) => {
  if (!count) return '0'
  if (count >= 10000) {
    return (count / 10000).toFixed(1) + 'w'
  }
  return count.toString()
}

// 格式化预告时间
const formatScheduleTime = (time?: string) => {
  if (!time) return ''
  const date = new Date(time)
  const now = new Date()
  const isToday = date.toDateString() === now.toDateString()
  const tomorrow = new Date(now)
  tomorrow.setDate(tomorrow.getDate() + 1)
  const isTomorrow = date.toDateString() === tomorrow.toDateString()
  
  const hours = date.getHours().toString().padStart(2, '0')
  const minutes = date.getMinutes().toString().padStart(2, '0')
  const timeStr = `${hours}:${minutes}`
  
  if (isToday) {
    return `今天 ${timeStr}`
  } else if (isTomorrow) {
    return `明天 ${timeStr}`
  } else {
    const month = (date.getMonth() + 1).toString().padStart(2, '0')
    const day = date.getDate().toString().padStart(2, '0')
    return `${month}-${day} ${timeStr}`
  }
}

// 获取空状态文本
const getEmptyText = () => {
  switch (currentStatus.value) {
    case 'live': return '暂无直播中的直播间'
    case 'pending': return '暂无预告直播'
    case 'playback': return '暂无回放视频'
    default: return '暂无直播间'
  }
}

// 页面显示时刷新
onShow(() => {
  if (list.value.length === 0) {
    fetchList()
  }
})

onMounted(() => {
  fetchList()
})
</script>


<style scoped>
.live-list-page {
  min-height: 100vh;
  background: #f5f5f5;
  display: flex;
  flex-direction: column;
}

/* 状态筛选标签 */
.status-tabs {
  display: flex;
  background: #fff;
  padding: 20rpx 0;
  position: sticky;
  top: 0;
  z-index: 10;
  border-bottom: 1rpx solid #eee;
}

.tab-item {
  flex: 1;
  text-align: center;
  font-size: 28rpx;
  color: #666;
  padding: 16rpx 0;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

.tab-item.active {
  color: #ff4d4f;
  font-weight: bold;
}

.tab-item.active::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 48rpx;
  height: 4rpx;
  background: #ff4d4f;
  border-radius: 2rpx;
}

.live-dot {
  width: 12rpx;
  height: 12rpx;
  background: #ff4d4f;
  border-radius: 50%;
  margin-right: 8rpx;
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

/* 滚动区域 */
.live-scroll {
  flex: 1;
  height: calc(100vh - 100rpx);
}

/* 骨架屏 */
.skeleton-list {
  padding: 20rpx;
}

.skeleton-item {
  background: #fff;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
  overflow: hidden;
}

.skeleton-cover {
  width: 100%;
  height: 360rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}

.skeleton-info {
  padding: 20rpx;
}

.skeleton-title {
  height: 32rpx;
  background: #f0f0f0;
  border-radius: 4rpx;
  margin-bottom: 16rpx;
  width: 70%;
}

.skeleton-desc {
  height: 24rpx;
  background: #f0f0f0;
  border-radius: 4rpx;
  width: 40%;
}

@keyframes shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

/* 直播列表网格 */
.live-grid {
  padding: 20rpx;
}

/* 直播卡片 */
.live-card {
  background: #fff;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
  overflow: hidden;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.05);
}

.card-cover {
  position: relative;
  width: 100%;
  height: 360rpx;
}

.cover-image {
  width: 100%;
  height: 100%;
}

/* 状态标签 */
.status-badge {
  position: absolute;
  top: 20rpx;
  left: 20rpx;
  padding: 8rpx 16rpx;
  border-radius: 8rpx;
  font-size: 22rpx;
  color: #fff;
}

.status-live {
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  animation: pulse-bg 2s infinite;
}

@keyframes pulse-bg {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.8; }
}

.status-pending {
  background: linear-gradient(135deg, #1890ff, #69c0ff);
}

.status-ended {
  background: rgba(0, 0, 0, 0.5);
}

/* 观看人数 */
.viewer-count {
  position: absolute;
  top: 20rpx;
  right: 20rpx;
  background: rgba(0, 0, 0, 0.5);
  padding: 8rpx 16rpx;
  border-radius: 20rpx;
  font-size: 22rpx;
  color: #fff;
  display: flex;
  align-items: center;
}

.viewer-count .icon {
  margin-right: 6rpx;
}

/* 预告时间 */
.schedule-time {
  position: absolute;
  bottom: 20rpx;
  left: 20rpx;
  background: rgba(0, 0, 0, 0.6);
  padding: 8rpx 16rpx;
  border-radius: 8rpx;
  font-size: 24rpx;
  color: #fff;
}

/* 直播间信息 */
.card-info {
  padding: 20rpx;
}

.room-name {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 16rpx;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.4;
}

.room-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.anchor-info {
  display: flex;
  align-items: center;
}

.anchor-avatar {
  width: 48rpx;
  height: 48rpx;
  border-radius: 50%;
  margin-right: 12rpx;
}

.anchor-name {
  font-size: 24rpx;
  color: #666;
}

.like-count {
  display: flex;
  align-items: center;
  font-size: 24rpx;
  color: #999;
}

.like-count .icon {
  margin-right: 6rpx;
}

/* 空状态 */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 100rpx 0;
}

.empty-image {
  width: 300rpx;
  height: 300rpx;
  margin-bottom: 30rpx;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
}

/* 加载更多 */
.load-more {
  text-align: center;
  padding: 30rpx;
  font-size: 26rpx;
  color: #999;
}
</style>
