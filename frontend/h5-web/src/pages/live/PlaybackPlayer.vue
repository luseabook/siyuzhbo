<template>
  <view class="playback-player-page">
    <!-- 视频播放器 -->
    <view class="player-container">
      <!-- #ifdef H5 -->
      <video 
        v-if="playbackInfo.video_url" 
        ref="videoRef" 
        :src="playbackInfo.video_url" 
        controls 
        autoplay 
        playsinline 
        class="video-player" 
        @play="onVideoPlay" 
        @pause="onVideoPause"
        @error="onVideoError" 
        @timeupdate="onTimeUpdate" 
        @ended="onVideoEnded"
        @loadedmetadata="onLoadedMetadata"
      />
      <!-- #endif -->
      <!-- #ifdef MP-WEIXIN -->
      <video 
        v-if="playbackInfo.video_url" 
        :src="playbackInfo.video_url" 
        controls 
        autoplay 
        :show-fullscreen-btn="true" 
        :show-play-btn="true" 
        :enable-progress-gesture="true"
        class="video-player" 
        @play="onVideoPlay" 
        @pause="onVideoPause"
        @error="onVideoError" 
        @timeupdate="onTimeUpdate" 
        @ended="onVideoEnded"
        @loadedmetadata="onLoadedMetadata"
      />
      <!-- #endif -->
      
      <!-- 加载中 -->
      <view v-if="loading" class="loading-overlay">
        <view class="loading-spinner"></view>
        <text class="loading-text">加载中...</text>
      </view>

      <!-- 播放错误 -->
      <view v-if="playError" class="error-overlay">
        <text class="error-icon">⚠️</text>
        <text class="error-text">视频加载失败</text>
        <view class="retry-btn" @click="retryLoad">重新加载</view>
      </view>
    </view>
    
    <!-- 进度条信息 -->
    <view class="progress-info" v-if="!loading && playbackInfo.video_url">
      <text class="current-time">{{ formatTime(currentTime) }}</text>
      <view class="progress-bar">
        <view class="progress-fill" :style="{ width: progressPercent + '%' }"></view>
      </view>
      <text class="total-time">{{ formatTime(totalDuration) }}</text>
    </view>
    
    <!-- 回放信息 -->
    <view class="playback-info">
      <view class="info-header">
        <text class="playback-title">{{ playbackInfo.title || playbackInfo.room_name }}</text>
        <view class="playback-meta">
          <text class="meta-item">👁 {{ formatNumber(playbackInfo.view_count) }}次观看</text>
          <text class="meta-item">⏱ {{ formatDuration(playbackInfo.duration) }}</text>
        </view>
      </view>
      
      <view class="room-info" v-if="playbackInfo.room_name">
        <image :src="playbackInfo.cover || '/static/default-cover.png'" class="room-cover" mode="aspectFill" />
        <view class="room-text">
          <text class="room-name">{{ playbackInfo.room_name }}</text>
          <text class="room-date">{{ formatDate(playbackInfo.live_start_at) }}</text>
        </view>
      </view>

      <!-- 回放描述 -->
      <view class="description" v-if="playbackInfo.description">
        <text class="desc-text">{{ playbackInfo.description }}</text>
      </view>
    </view>
    
    <!-- 商品列表 -->
    <view class="products-section" v-if="productList.length">
      <view class="section-header">
        <text class="section-title">直播商品 ({{ productList.length }})</text>
        <text class="view-all" @click="showAllProducts = true">查看全部 ></text>
      </view>
      <scroll-view scroll-x class="products-scroll">
        <view class="product-item" v-for="product in productList.slice(0, 6)" :key="product.id" @click="goProductDetail(product)">
          <image :src="product.product_image" class="product-image" mode="aspectFill" />
          <text class="product-name">{{ product.product_name }}</text>
          <text class="product-price">{{ getLiveRoomProductPriceLabel(product) }}</text>
        </view>
      </scroll-view>
    </view>

    <!-- 相关回放推荐 -->
    <view class="related-section" v-if="relatedList.length">
      <view class="section-header">
        <text class="section-title">相关回放</text>
      </view>
      <view class="related-list">
        <view class="related-item" v-for="item in relatedList" :key="item.id" @click="goRelatedPlayback(item)">
          <view class="related-cover">
            <image :src="item.cover || '/static/default-cover.png'" class="related-image" mode="aspectFill" />
            <view class="related-duration">{{ formatDuration(item.duration) }}</view>
          </view>
          <view class="related-info">
            <text class="related-title">{{ item.title || item.room_name }}</text>
            <text class="related-views">{{ formatNumber(item.view_count) }}次观看</text>
          </view>
        </view>
      </view>
    </view>
    
    <!-- 底部操作栏 -->
    <view class="bottom-bar">
      <view class="action-btn" @click="handleShare">
        <text class="action-icon">📤</text>
        <text>分享</text>
      </view>
      <view class="action-btn" :class="{ liked: isLiked }" @click="handleLike">
        <text class="action-icon">{{ isLiked ? '❤️' : '🤍' }}</text>
        <text>{{ formatNumber(playbackInfo.like_count || 0) }}</text>
      </view>
      <view class="action-btn" @click="handleCollect">
        <text class="action-icon">{{ isCollected ? '⭐' : '☆' }}</text>
        <text>{{ isCollected ? '已收藏' : '收藏' }}</text>
      </view>
    </view>

    <!-- 商品列表弹窗 -->
    <view class="products-modal" v-if="showAllProducts" @click="showAllProducts = false">
      <view class="products-content" @click.stop>
        <view class="modal-header">
          <text class="modal-title">直播商品 ({{ productList.length }})</text>
          <text class="modal-close" @click="showAllProducts = false">✕</text>
        </view>
        <scroll-view scroll-y class="modal-scroll">
          <view class="modal-product-item" v-for="product in productList" :key="product.id" @click="goProductDetail(product)">
            <image :src="product.product_image" class="modal-product-image" mode="aspectFill" />
            <view class="modal-product-info">
              <text class="modal-product-name">{{ product.product_name }}</text>
              <text class="modal-product-price">{{ getLiveRoomProductPriceLabel(product) }}</text>
            </view>
            <view class="modal-buy-btn">购买</view>
          </view>
        </scroll-view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
import { getPlaybackDetail, getPlaybackList, getLiveRoomProducts } from '../../api'
import { buildExternalLinkWebViewRoute } from '../../utils/externalLink'
import { getLiveRoomProductPriceLabel, resolveLiveRoomProductNavigation } from '../../utils/liveRoomProduct'
import { getShareParams } from '../../utils/promoter'

interface PlaybackInfo { 
  id: string
  room_id: string
  room_name?: string
  title: string
  cover?: string
  video_url?: string
  duration: number
  view_count: number
  like_count?: number
  live_start_at?: string
  description?: string
}

interface RoomProduct { 
  id: string
  product_id?: string
  product_type?: 'internal' | 'external'
  product_name: string
  product_image: string
  product_price: number 
  external_url?: string
  external_price?: string
}

interface RelatedPlayback {
  id: string
  room_id: string
  room_name?: string
  title: string
  cover?: string
  duration: number
  view_count: number
}

const playbackId = ref('')
const roomId = ref('')
const playbackInfo = ref<PlaybackInfo>({ id: '', room_id: '', title: '', duration: 0, view_count: 0 })
const productList = ref<RoomProduct[]>([])
const relatedList = ref<RelatedPlayback[]>([])
const loading = ref(true)
const playError = ref(false)
const currentTime = ref(0)
const totalDuration = ref(0)
const isLiked = ref(false)
const isCollected = ref(false)
const showAllProducts = ref(false)

// 进度百分比
const progressPercent = computed(() => {
  if (!totalDuration.value) return 0
  return (currentTime.value / totalDuration.value) * 100
})

onLoad((options: any) => {
  playbackId.value = options.id
  roomId.value = options.room_id
  if (!playbackId.value && !roomId.value) { 
    uni.showToast({ title: '回放不存在', icon: 'none' })
    setTimeout(() => uni.navigateBack(), 1500)
    return 
  }
  fetchPlaybackInfo()
  fetchRelatedPlaybacks()
})

const fetchPlaybackInfo = async () => {
  loading.value = true
  playError.value = false
  try {
    const res = await getPlaybackDetail(playbackId.value || roomId.value)
    playbackInfo.value = res || {}
    if (playbackInfo.value.room_id) {
      fetchProducts(playbackInfo.value.room_id)
    }
    if (playbackInfo.value.duration) {
      totalDuration.value = playbackInfo.value.duration
    }
    uni.setNavigationBarTitle({ title: playbackInfo.value.title || '直播回放' })
  } catch (e) { 
    console.error('Fetch playback error:', e)
    uni.showToast({ title: '加载失败', icon: 'none' }) 
  } finally { 
    loading.value = false 
  }
}

const fetchProducts = async (rid: string) => {
  try { 
    const res = await getLiveRoomProducts(rid)
    productList.value = res?.list || res || [] 
  } catch (e) { 
    console.error('Fetch products error:', e) 
  }
}

const fetchRelatedPlaybacks = async () => {
  try {
    const res = await getPlaybackList({ page: 1, page_size: 4 })
    // 过滤掉当前回放
    relatedList.value = (res?.list || []).filter((item: RelatedPlayback) => item.id !== playbackId.value).slice(0, 3)
  } catch (e) {
    console.error('Fetch related playbacks error:', e)
  }
}

const retryLoad = () => {
  playError.value = false
  fetchPlaybackInfo()
}

const onVideoPlay = () => { 
  loading.value = false 
  playError.value = false
}

const onVideoPause = () => {
  // 可以在这里记录播放进度
}

const onVideoError = (e: any) => { 
  console.error('Video error:', e)
  loading.value = false
  playError.value = true
}

const onTimeUpdate = (e: any) => { 
  currentTime.value = e.detail.currentTime 
}

const onLoadedMetadata = (e: any) => {
  if (e.detail.duration) {
    totalDuration.value = e.detail.duration
  }
}

const onVideoEnded = () => { 
  uni.showToast({ title: '播放结束', icon: 'none' }) 
}

const goProductDetail = (product: RoomProduct) => { 
  showAllProducts.value = false
  const target = resolveLiveRoomProductNavigation(product)
  if (!target) {
    uni.showToast({ title: '商品链接无效', icon: 'none' })
    return
  }
  if (target.kind === 'internal') {
    uni.navigateTo({ url: target.url })
    return
  }
  openExternalProduct(target.url)
}

const openExternalProduct = (targetUrl: string) => {
  // #ifdef H5
  window.location.href = targetUrl
  // #endif
  // #ifdef MP-WEIXIN
  uni.navigateTo({ url: buildExternalLinkWebViewRoute(targetUrl) })
  // #endif
}

const goRelatedPlayback = (item: RelatedPlayback) => {
  uni.redirectTo({ url: `/pages/live/PlaybackPlayer?id=${item.id}` })
}

const handleShare = () => { 
  uni.showToast({ title: '请点击右上角分享', icon: 'none' }) 
}

const handleLike = () => { 
  isLiked.value = !isLiked.value
  if (isLiked.value) {
    playbackInfo.value.like_count = (playbackInfo.value.like_count || 0) + 1
    uni.showToast({ title: '点赞成功', icon: 'success' }) 
  } else {
    playbackInfo.value.like_count = Math.max(0, (playbackInfo.value.like_count || 0) - 1)
  }
}

const handleCollect = () => {
  isCollected.value = !isCollected.value
  uni.showToast({ title: isCollected.value ? '收藏成功' : '已取消收藏', icon: 'success' })
}

const formatNumber = (num: number) => { 
  if (!num) return '0'
  if (num >= 10000) return (num / 10000).toFixed(1) + 'w'
  return num.toString() 
}

const formatDuration = (seconds: number) => { 
  if (!seconds) return '00:00'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  if (h > 0) return `${h}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
  return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}` 
}

const formatTime = (seconds: number) => {
  if (!seconds) return '00:00'
  const m = Math.floor(seconds / 60)
  const s = Math.floor(seconds % 60)
  return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`
}

const formatDate = (dateStr?: string) => { 
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${(d.getMonth() + 1).toString().padStart(2, '0')}-${d.getDate().toString().padStart(2, '0')}` 
}

onShareAppMessage(() => { 
  const shareParams = getShareParams(`/pages/live/PlaybackPlayer?id=${playbackId.value}`)
  return { 
    title: playbackInfo.value.title || '直播回放', 
    path: shareParams.path, 
    imageUrl: playbackInfo.value.cover 
  } 
})

onShareTimeline(() => { 
  const shareParams = getShareParams(`/pages/live/PlaybackPlayer?id=${playbackId.value}`)
  return { 
    title: playbackInfo.value.title || '直播回放', 
    query: shareParams.query, 
    imageUrl: playbackInfo.value.cover 
  } 
})
</script>


<style scoped>
.playback-player-page { 
  min-height: 100vh; 
  background: #f5f5f5; 
  display: flex; 
  flex-direction: column;
  padding-bottom: 120rpx;
}

.player-container { 
  position: relative; 
  width: 100%; 
  background: #000; 
}

.video-player { 
  width: 100%; 
  height: 420rpx; 
}

.loading-overlay { 
  position: absolute; 
  top: 0; 
  left: 0; 
  right: 0; 
  bottom: 0; 
  display: flex; 
  flex-direction: column; 
  align-items: center; 
  justify-content: center; 
  background: rgba(0, 0, 0, 0.8); 
}

.loading-spinner { 
  width: 60rpx; 
  height: 60rpx; 
  border: 4rpx solid rgba(255, 255, 255, 0.3); 
  border-top-color: #fff; 
  border-radius: 50%; 
  animation: spin 1s linear infinite; 
}

@keyframes spin { 
  to { transform: rotate(360deg); } 
}

.loading-text { 
  color: #fff; 
  font-size: 28rpx; 
  margin-top: 20rpx; 
}

.error-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.9);
}

.error-icon {
  font-size: 60rpx;
  margin-bottom: 20rpx;
}

.error-text {
  color: #fff;
  font-size: 28rpx;
  margin-bottom: 30rpx;
}

.retry-btn {
  background: #ff4d4f;
  color: #fff;
  padding: 16rpx 40rpx;
  border-radius: 32rpx;
  font-size: 28rpx;
}

/* 进度条信息 */
.progress-info {
  display: flex;
  align-items: center;
  padding: 16rpx 24rpx;
  background: #fff;
}

.current-time,
.total-time {
  font-size: 22rpx;
  color: #999;
  min-width: 80rpx;
}

.progress-bar {
  flex: 1;
  height: 6rpx;
  background: #e0e0e0;
  border-radius: 3rpx;
  margin: 0 16rpx;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: #ff4d4f;
  border-radius: 3rpx;
  transition: width 0.3s;
}

.playback-info { 
  background: #fff; 
  padding: 24rpx 30rpx; 
}

.info-header { 
  margin-bottom: 20rpx; 
}

.playback-title { 
  font-size: 32rpx; 
  font-weight: 500; 
  color: #333; 
  display: block; 
  line-height: 1.4; 
}

.playback-meta { 
  display: flex; 
  margin-top: 12rpx; 
}

.meta-item { 
  font-size: 24rpx; 
  color: #999; 
  margin-right: 24rpx; 
}

.room-info { 
  display: flex; 
  align-items: center; 
  padding-top: 20rpx; 
  border-top: 1rpx solid #f5f5f5; 
}

.room-cover { 
  width: 80rpx; 
  height: 80rpx; 
  border-radius: 8rpx; 
}

.room-text { 
  margin-left: 16rpx; 
}

.room-name { 
  font-size: 28rpx; 
  color: #333; 
  display: block; 
}

.room-date { 
  font-size: 24rpx; 
  color: #999; 
}

.description {
  margin-top: 20rpx;
  padding-top: 20rpx;
  border-top: 1rpx solid #f5f5f5;
}

.desc-text {
  font-size: 26rpx;
  color: #666;
  line-height: 1.6;
}

.products-section { 
  background: #fff; 
  margin-top: 20rpx; 
  padding: 24rpx 0; 
}

.section-header { 
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 30rpx 20rpx; 
}

.section-title { 
  font-size: 30rpx; 
  font-weight: 500; 
  color: #333; 
}

.view-all {
  font-size: 24rpx;
  color: #999;
}

.products-scroll { 
  white-space: nowrap; 
  padding: 0 30rpx; 
}

.product-item { 
  display: inline-block; 
  width: 200rpx; 
  margin-right: 20rpx; 
  vertical-align: top; 
}

.product-image { 
  width: 200rpx; 
  height: 200rpx; 
  border-radius: 12rpx; 
}

.product-name { 
  font-size: 26rpx; 
  color: #333; 
  display: block; 
  margin-top: 12rpx; 
  overflow: hidden; 
  text-overflow: ellipsis; 
  white-space: nowrap; 
}

.product-price { 
  font-size: 28rpx; 
  color: #ff4d4f; 
  font-weight: bold; 
}

/* 相关回放 */
.related-section {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx 30rpx;
}

.related-list {
  margin-top: 16rpx;
}

.related-item {
  display: flex;
  margin-bottom: 20rpx;
}

.related-item:last-child {
  margin-bottom: 0;
}

.related-cover {
  position: relative;
  width: 240rpx;
  height: 140rpx;
  border-radius: 8rpx;
  overflow: hidden;
  flex-shrink: 0;
}

.related-image {
  width: 100%;
  height: 100%;
}

.related-duration {
  position: absolute;
  bottom: 8rpx;
  right: 8rpx;
  background: rgba(0, 0, 0, 0.7);
  padding: 4rpx 8rpx;
  border-radius: 4rpx;
  font-size: 20rpx;
  color: #fff;
}

.related-info {
  flex: 1;
  margin-left: 16rpx;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.related-title {
  font-size: 26rpx;
  color: #333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.4;
}

.related-views {
  font-size: 22rpx;
  color: #999;
  margin-top: 8rpx;
}

.bottom-bar { 
  position: fixed; 
  bottom: 0; 
  left: 0; 
  right: 0; 
  display: flex; 
  justify-content: center; 
  padding: 20rpx 30rpx; 
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom)); 
  background: #fff; 
  border-top: 1rpx solid #eee; 
}

.action-btn { 
  display: flex; 
  align-items: center; 
  padding: 16rpx 40rpx; 
  margin: 0 20rpx; 
  background: #f5f5f5; 
  border-radius: 32rpx; 
  font-size: 28rpx; 
  color: #333; 
}

.action-btn.liked {
  background: #fff0f0;
  color: #ff4d4f;
}

.action-icon { 
  margin-right: 8rpx; 
}

/* 商品弹窗 */
.products-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: flex-end;
  z-index: 100;
}

.products-content {
  background: #fff;
  width: 100%;
  max-height: 70vh;
  border-radius: 24rpx 24rpx 0 0;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 30rpx;
  border-bottom: 1rpx solid #eee;
}

.modal-title {
  font-size: 32rpx;
  font-weight: 500;
  color: #333;
}

.modal-close {
  font-size: 36rpx;
  color: #999;
  padding: 10rpx;
}

.modal-scroll {
  max-height: 60vh;
  padding: 0 30rpx;
}

.modal-product-item {
  display: flex;
  align-items: center;
  padding: 20rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}

.modal-product-image {
  width: 160rpx;
  height: 160rpx;
  border-radius: 12rpx;
  flex-shrink: 0;
}

.modal-product-info {
  flex: 1;
  margin-left: 20rpx;
}

.modal-product-name {
  font-size: 28rpx;
  color: #333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.4;
}

.modal-product-price {
  font-size: 32rpx;
  color: #ff4d4f;
  font-weight: bold;
  margin-top: 12rpx;
  display: block;
}

.modal-buy-btn {
  background: #ff4d4f;
  color: #fff;
  padding: 16rpx 32rpx;
  border-radius: 32rpx;
  font-size: 26rpx;
  flex-shrink: 0;
}
</style>
