<template>
  <view class="playback-page">
    <!-- 视频播放器 -->
    <view class="player-container">
      <!-- #ifdef H5 -->
      <video v-if="playbackInfo.video_url" ref="videoRef" :src="playbackInfo.video_url" controls autoplay playsinline class="video-player" @play="onVideoPlay" @error="onVideoError" @timeupdate="onTimeUpdate" @ended="onVideoEnded" />
      <!-- #endif -->
      <!-- #ifdef MP-WEIXIN -->
      <video v-if="playbackInfo.video_url" :src="playbackInfo.video_url" controls autoplay :show-fullscreen-btn="true" :show-play-btn="true" class="video-player" @play="onVideoPlay" @error="onVideoError" @timeupdate="onTimeUpdate" @ended="onVideoEnded" />
      <!-- #endif -->
      
      <!-- 加载中 -->
      <view v-if="loading" class="loading-overlay">
        <view class="loading-spinner"></view>
        <text class="loading-text">加载中...</text>
      </view>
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
    </view>
    
    <!-- 商品列表 -->
    <view class="products-section" v-if="productList.length">
      <view class="section-header">
        <text class="section-title">直播商品 ({{ productList.length }})</text>
      </view>
      <scroll-view scroll-x class="products-scroll">
        <view class="product-item" v-for="product in productList" :key="product.id" @click="goProductDetail(product)">
          <image :src="product.product_image" class="product-image" mode="aspectFill" />
          <text class="product-name">{{ product.product_name }}</text>
          <text class="product-price">{{ getLiveRoomProductPriceLabel(product) }}</text>
        </view>
      </scroll-view>
    </view>
    
    <!-- 底部操作栏 -->
    <view class="bottom-bar">
      <view class="action-btn" @click="handleShare">
        <text class="action-icon">📤</text>
        <text>分享</text>
      </view>
      <view class="action-btn" @click="handleLike">
        <text class="action-icon">❤️</text>
        <text>{{ formatNumber(playbackInfo.like_count || 0) }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onLoad, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
import { getPlaybackDetail, getLiveRoomProducts } from '../../api'
import { buildExternalLinkWebViewRoute } from '../../utils/externalLink'
import { getLiveRoomProductPriceLabel, resolveLiveRoomProductNavigation } from '../../utils/liveRoomProduct'
import { getShareParams } from '../../utils/promoter'

interface PlaybackInfo { id: string; room_id: string; room_name?: string; title: string; cover?: string; video_url?: string; duration: number; view_count: number; like_count?: number; live_start_at?: string }
interface RoomProduct { id: string; product_id?: string; product_type?: 'internal' | 'external'; product_name: string; product_image: string; product_price: number; external_url?: string; external_price?: string }

const playbackId = ref('')
const roomId = ref('')
const playbackInfo = ref<PlaybackInfo>({ id: '', room_id: '', title: '', duration: 0, view_count: 0 })
const productList = ref<RoomProduct[]>([])
const loading = ref(true)
const currentTime = ref(0)

onLoad((options: any) => {
  playbackId.value = options.id
  roomId.value = options.room_id
  if (!playbackId.value && !roomId.value) { uni.showToast({ title: '回放不存在', icon: 'none' }); setTimeout(() => uni.navigateBack(), 1500); return }
  fetchPlaybackInfo()
})

const fetchPlaybackInfo = async () => {
  loading.value = true
  try {
    const res = await getPlaybackDetail(playbackId.value || roomId.value)
    playbackInfo.value = res || {}
    if (playbackInfo.value.room_id) fetchProducts(playbackInfo.value.room_id)
    uni.setNavigationBarTitle({ title: playbackInfo.value.title || '直播回放' })
  } catch (e) { console.error('Fetch playback error:', e); uni.showToast({ title: '加载失败', icon: 'none' }) }
  finally { loading.value = false }
}

const fetchProducts = async (rid: string) => {
  try { const res = await getLiveRoomProducts(rid); productList.value = res?.list || res || [] }
  catch (e) { console.error('Fetch products error:', e) }
}

const onVideoPlay = () => { loading.value = false }
const onVideoError = (e: any) => { console.error('Video error:', e); loading.value = false; uni.showToast({ title: '视频加载失败', icon: 'none' }) }
const onTimeUpdate = (e: any) => { currentTime.value = e.detail.currentTime }
const onVideoEnded = () => { uni.showToast({ title: '播放结束', icon: 'none' }) }

const goProductDetail = (product: RoomProduct) => {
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
const handleShare = () => { uni.showToast({ title: '请点击右上角分享', icon: 'none' }) }
const handleLike = () => { playbackInfo.value.like_count = (playbackInfo.value.like_count || 0) + 1; uni.showToast({ title: '点赞成功', icon: 'success' }) }

const formatNumber = (num: number) => { if (!num) return '0'; if (num >= 10000) return (num / 10000).toFixed(1) + 'w'; return num.toString() }
const formatDuration = (seconds: number) => { if (!seconds) return '00:00'; const h = Math.floor(seconds / 3600); const m = Math.floor((seconds % 3600) / 60); const s = seconds % 60; if (h > 0) return `${h}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`; return `${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}` }
const formatDate = (dateStr?: string) => { if (!dateStr) return ''; const d = new Date(dateStr); return `${d.getFullYear()}-${(d.getMonth() + 1).toString().padStart(2, '0')}-${d.getDate().toString().padStart(2, '0')}` }

onShareAppMessage(() => { const shareParams = getShareParams(`/pages/live/playback?id=${playbackId.value}`); return { title: playbackInfo.value.title || '直播回放', path: shareParams.path, imageUrl: playbackInfo.value.cover } })
onShareTimeline(() => { const shareParams = getShareParams(`/pages/live/playback?id=${playbackId.value}`); return { title: playbackInfo.value.title || '直播回放', query: shareParams.query, imageUrl: playbackInfo.value.cover } })
</script>

<style scoped>
.playback-page { min-height: 100vh; background: #f5f5f5; display: flex; flex-direction: column; }
.player-container { position: relative; width: 100%; background: #000; }
.video-player { width: 100%; height: 420rpx; }
.loading-overlay { position: absolute; top: 0; left: 0; right: 0; bottom: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; background: rgba(0, 0, 0, 0.8); }
.loading-spinner { width: 60rpx; height: 60rpx; border: 4rpx solid rgba(255, 255, 255, 0.3); border-top-color: #fff; border-radius: 50%; animation: spin 1s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
.loading-text { color: #fff; font-size: 28rpx; margin-top: 20rpx; }
.playback-info { background: #fff; padding: 24rpx 30rpx; }
.info-header { margin-bottom: 20rpx; }
.playback-title { font-size: 32rpx; font-weight: 500; color: #333; display: block; line-height: 1.4; }
.playback-meta { display: flex; margin-top: 12rpx; }
.meta-item { font-size: 24rpx; color: #999; margin-right: 24rpx; }
.room-info { display: flex; align-items: center; padding-top: 20rpx; border-top: 1rpx solid #f5f5f5; }
.room-cover { width: 80rpx; height: 80rpx; border-radius: 8rpx; }
.room-text { margin-left: 16rpx; }
.room-name { font-size: 28rpx; color: #333; display: block; }
.room-date { font-size: 24rpx; color: #999; }
.products-section { background: #fff; margin-top: 20rpx; padding: 24rpx 0; }
.section-header { padding: 0 30rpx 20rpx; }
.section-title { font-size: 30rpx; font-weight: 500; color: #333; }
.products-scroll { white-space: nowrap; padding: 0 30rpx; }
.product-item { display: inline-block; width: 200rpx; margin-right: 20rpx; vertical-align: top; }
.product-image { width: 200rpx; height: 200rpx; border-radius: 12rpx; }
.product-name { font-size: 26rpx; color: #333; display: block; margin-top: 12rpx; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.product-price { font-size: 28rpx; color: #ff4d4f; font-weight: bold; }
.bottom-bar { position: fixed; bottom: 0; left: 0; right: 0; display: flex; justify-content: center; padding: 20rpx 30rpx; padding-bottom: calc(20rpx + env(safe-area-inset-bottom)); background: #fff; border-top: 1rpx solid #eee; }
.action-btn { display: flex; align-items: center; padding: 16rpx 40rpx; margin: 0 20rpx; background: #f5f5f5; border-radius: 32rpx; font-size: 28rpx; color: #333; }
.action-icon { margin-right: 8rpx; }
</style>
