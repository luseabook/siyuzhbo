<template>
  <view class="playback-list-page">
    <!-- 搜索栏 -->
    <view class="search-bar">
      <view class="search-input-wrap">
        <text class="search-icon">🔍</text>
        <input 
          class="search-input" 
          v-model="searchKeyword" 
          placeholder="搜索回放" 
          @confirm="handleSearch"
        />
        <text v-if="searchKeyword" class="clear-icon" @click="clearSearch">✕</text>
      </view>
    </view>

    <!-- 回放列表 -->
    <scroll-view 
      scroll-y 
      class="playback-scroll"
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
            <view class="skeleton-meta"></view>
          </view>
        </view>
      </view>

      <!-- 回放列表内容 -->
      <view v-else-if="list.length" class="playback-grid">
        <view 
          class="playback-card" 
          v-for="item in list" 
          :key="item.id"
          @click="goPlayback(item)"
        >
          <!-- 封面图 -->
          <view class="card-cover">
            <image :src="item.cover || '/static/default-cover.png'" mode="aspectFill" class="cover-image" />
            <!-- 时长标签 -->
            <view class="duration-badge">
              {{ formatDuration(item.duration) }}
            </view>
            <!-- 播放图标 -->
            <view class="play-icon">▶</view>
          </view>

          <!-- 回放信息 -->
          <view class="card-info">
            <view class="playback-title">{{ item.title || item.room_name }}</view>
            <view class="playback-meta">
              <view class="meta-item">
                <text class="icon">👁</text>
                <text>{{ formatViewCount(item.view_count) }}次观看</text>
              </view>
              <view class="meta-item">
                <text class="icon">📅</text>
                <text>{{ formatDate(item.live_start_at || item.created_at) }}</text>
              </view>
            </view>
            <view class="room-info" v-if="item.room_name">
              <image :src="item.room_cover || '/static/default-cover.png'" class="room-avatar" mode="aspectFill" />
              <text class="room-name">{{ item.room_name }}</text>
            </view>
          </view>
        </view>
      </view>

      <!-- 空状态 -->
      <view v-else class="empty-state">
        <image src="/static/empty.png" class="empty-image" mode="aspectFit" />
        <text class="empty-text">{{ searchKeyword ? '未找到相关回放' : '暂无回放视频' }}</text>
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
import { ref, onMounted } from 'vue'
import { onShow, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
import { getPlaybackList } from '../../api'
import { getShareParams } from '../../utils/promoter'

// 回放数据接口
interface PlaybackItem {
  id: string
  room_id: string
  room_name?: string
  room_cover?: string
  title: string
  cover?: string
  video_url?: string
  duration: number
  view_count: number
  like_count?: number
  live_start_at?: string
  created_at?: string
}

// 状态
const searchKeyword = ref('')
const list = ref<PlaybackItem[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const refreshing = ref(false)
const noMore = ref(false)
const page = ref(1)
const pageSize = 10

// 获取列表数据
const fetchList = async (isLoadMore = false) => {
  if (loading.value || loadingMore.value) return
  
  if (isLoadMore) {
    loadingMore.value = true
  } else {
    loading.value = true
  }

  try {
    const params: any = {
      page: page.value,
      page_size: pageSize
    }
    
    if (searchKeyword.value) {
      params.keyword = searchKeyword.value
    }
    
    const res = await getPlaybackList(params)
    const newList = res?.list || res || []
    
    if (isLoadMore) {
      list.value = [...list.value, ...newList]
    } else {
      list.value = newList
    }

    // 判断是否还有更多
    noMore.value = newList.length < pageSize
  } catch (e) {
    console.error('Fetch playback list error:', e)
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally {
    loading.value = false
    loadingMore.value = false
    refreshing.value = false
  }
}

// 搜索
const handleSearch = () => {
  page.value = 1
  noMore.value = false
  list.value = []
  fetchList()
}

// 清除搜索
const clearSearch = () => {
  searchKeyword.value = ''
  handleSearch()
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

// 进入回放播放页
const goPlayback = (item: PlaybackItem) => {
  uni.navigateTo({ url: `/pages/live/PlaybackPlayer?id=${item.id}` })
}

// 格式化观看人数
const formatViewCount = (count: number) => {
  if (!count) return '0'
  if (count >= 10000) {
    return (count / 10000).toFixed(1) + 'w'
  }
  return count.toString()
}

// 格式化时长
const formatDuration = (seconds: number) => {
  if (!seconds) return '00:00'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  if (h > 0) {
    return `${h}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
  }
  return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
}

// 格式化日期
const formatDate = (dateStr?: string) => {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  const now = new Date()
  const isToday = d.toDateString() === now.toDateString()
  const yesterday = new Date(now)
  yesterday.setDate(yesterday.getDate() - 1)
  const isYesterday = d.toDateString() === yesterday.toDateString()
  
  if (isToday) {
    return '今天'
  } else if (isYesterday) {
    return '昨天'
  } else {
    const month = (d.getMonth() + 1).toString().padStart(2, '0')
    const day = d.getDate().toString().padStart(2, '0')
    return `${month}-${day}`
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

// 分享配置
onShareAppMessage(() => {
  const shareParams = getShareParams('/pages/live/PlaybackList')
  return { 
    title: '精彩直播回放', 
    path: shareParams.path, 
    imageUrl: '/static/share-playback.png' 
  }
})

onShareTimeline(() => {
  const shareParams = getShareParams('/pages/live/PlaybackList')
  return { 
    title: '精彩直播回放', 
    query: shareParams.query 
  }
})
</script>


<style scoped>
.playback-list-page {
  min-height: 100vh;
  background: #f5f5f5;
  display: flex;
  flex-direction: column;
}

/* 搜索栏 */
.search-bar {
  background: #fff;
  padding: 20rpx 30rpx;
  position: sticky;
  top: 0;
  z-index: 10;
}

.search-input-wrap {
  display: flex;
  align-items: center;
  background: #f5f5f5;
  border-radius: 32rpx;
  padding: 16rpx 24rpx;
}

.search-icon {
  font-size: 28rpx;
  margin-right: 12rpx;
}

.search-input {
  flex: 1;
  font-size: 28rpx;
  color: #333;
}

.clear-icon {
  font-size: 24rpx;
  color: #999;
  padding: 8rpx;
}

/* 滚动区域 */
.playback-scroll {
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
  height: 320rpx;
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
  width: 80%;
}

.skeleton-meta {
  height: 24rpx;
  background: #f0f0f0;
  border-radius: 4rpx;
  width: 50%;
}

@keyframes shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

/* 回放列表网格 */
.playback-grid {
  padding: 20rpx;
}

/* 回放卡片 */
.playback-card {
  background: #fff;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
  overflow: hidden;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.05);
}

.card-cover {
  position: relative;
  width: 100%;
  height: 320rpx;
}

.cover-image {
  width: 100%;
  height: 100%;
}

/* 时长标签 */
.duration-badge {
  position: absolute;
  bottom: 16rpx;
  right: 16rpx;
  background: rgba(0, 0, 0, 0.7);
  padding: 6rpx 12rpx;
  border-radius: 6rpx;
  font-size: 22rpx;
  color: #fff;
}

/* 播放图标 */
.play-icon {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 80rpx;
  height: 80rpx;
  background: rgba(0, 0, 0, 0.5);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32rpx;
  color: #fff;
}

/* 回放信息 */
.card-info {
  padding: 20rpx;
}

.playback-title {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 12rpx;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.4;
}

.playback-meta {
  display: flex;
  flex-wrap: wrap;
  margin-bottom: 12rpx;
}

.meta-item {
  display: flex;
  align-items: center;
  font-size: 24rpx;
  color: #999;
  margin-right: 24rpx;
}

.meta-item .icon {
  margin-right: 6rpx;
}

.room-info {
  display: flex;
  align-items: center;
  padding-top: 12rpx;
  border-top: 1rpx solid #f5f5f5;
}

.room-avatar {
  width: 40rpx;
  height: 40rpx;
  border-radius: 6rpx;
  margin-right: 12rpx;
}

.room-name {
  font-size: 24rpx;
  color: #666;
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
