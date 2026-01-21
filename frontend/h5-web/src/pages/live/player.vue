<template>
  <view class="live-player-page">
    <!-- 直播画面区域 -->
    <view class="player-container">
      <!-- #ifdef H5 -->
      <video v-if="roomInfo.play_url" :src="roomInfo.play_url" autoplay playsinline class="player" />
      <!-- #endif -->
      <!-- #ifdef MP-WEIXIN -->
      <web-view v-if="h5Url" :src="h5Url" @message="onWebViewMessage" />
      <!-- #endif -->
      
      <!-- 顶部信息栏 -->
      <view class="top-bar">
        <view class="room-info">
          <image :src="roomInfo.anchor_avatar" class="anchor-avatar" />
          <view class="room-text">
            <text class="room-name">{{ roomInfo.name }}</text>
            <text class="viewer-count">{{ roomInfo.view_count }}人观看</text>
          </view>
        </view>
        <view class="close-btn" @click="closeLive">✕</view>
      </view>
    </view>

    <!-- 商品弹窗 -->
    <view class="product-popup" v-if="currentProduct">
      <image :src="currentProduct.image" class="popup-image" />
      <view class="popup-info">
        <text class="popup-name">{{ currentProduct.name }}</text>
        <text class="popup-price">¥{{ currentProduct.price }}</text>
      </view>
      <view class="popup-btn" @click="goProductDetail(currentProduct)">立即购买</view>
    </view>

    <!-- 弹幕区域 -->
    <scroll-view scroll-y class="danmaku-area" :scroll-top="danmakuScrollTop">
      <view class="danmaku-item" v-for="(item, index) in danmakuList" :key="index">
        <text class="danmaku-user">{{ item.nickname }}:</text>
        <text class="danmaku-content">{{ item.content }}</text>
      </view>
    </scroll-view>

    <!-- 底部操作栏 -->
    <view class="bottom-bar">
      <input class="input" v-model="inputContent" placeholder="说点什么..." @confirm="sendDanmaku" />
      <view class="action-btn" @click="sendDanmaku">发送</view>
      <view class="action-btn" @click="showProducts">🛒</view>
      <view class="action-btn" @click="likeLive">❤️ {{ roomInfo.like_count }}</view>
      <view class="action-btn" @click="shareLive">分享</view>
    </view>

    <!-- 商品列表弹窗 -->
    <view class="products-modal" v-if="showProductList" @click="showProductList = false">
      <view class="products-content" @click.stop>
        <view class="products-header">
          <text>直播间商品</text>
          <text @click="showProductList = false">✕</text>
        </view>
        <scroll-view scroll-y class="products-list">
          <view class="product-item" v-for="product in productList" :key="product.id" @click="goProductDetail(product)">
            <image :src="product.image" class="product-image" />
            <view class="product-info">
              <text class="product-name">{{ product.name }}</text>
              <text class="product-price">¥{{ product.price }}</text>
            </view>
            <view class="buy-btn">购买</view>
          </view>
        </scroll-view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { onLoad, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
import { getLiveRoomDetail, enterLiveRoom, likeLiveRoom, getLiveRoomProducts, sendComment } from '../../api'
import { getShareParams } from '../../utils/promoter'

const roomId = ref('')
const roomInfo = ref<any>({})
const productList = ref<any[]>([])
const currentProduct = ref<any>(null)
const danmakuList = ref<any[]>([])
const danmakuScrollTop = ref(0)
const inputContent = ref('')
const showProductList = ref(false)
const h5Url = ref('')

onLoad((options: any) => {
  roomId.value = options.room_id
  fetchRoomInfo()
  fetchProducts()
  enterRoom()
})

const fetchRoomInfo = async () => {
  try {
    const res = await getLiveRoomDetail(roomId.value)
    roomInfo.value = res || {}
    // #ifdef MP-WEIXIN
    // 小程序使用web-view嵌入H5直播页面
    const token = uni.getStorageSync('token')
    h5Url.value = `${import.meta.env.VITE_H5_BASE_URL}/live/player?room_id=${roomId.value}&token=${token}`
    // #endif
  } catch (e) {
    console.error('Fetch room info error:', e)
  }
}

const fetchProducts = async () => {
  try {
    const res = await getLiveRoomProducts(roomId.value)
    productList.value = res?.list || []
  } catch (e) {
    console.error('Fetch products error:', e)
  }
}

const enterRoom = async () => {
  try {
    await enterLiveRoom(roomId.value)
  } catch (e) {
    console.error('Enter room error:', e)
  }
}

const closeLive = () => uni.navigateBack()

const sendDanmaku = async () => {
  if (!inputContent.value.trim()) return
  try {
    await sendComment(roomId.value, { content: inputContent.value })
    danmakuList.value.push({ nickname: '我', content: inputContent.value })
    inputContent.value = ''
    danmakuScrollTop.value = 99999
  } catch (e) {
    console.error('Send danmaku error:', e)
  }
}

const likeLive = async () => {
  try {
    await likeLiveRoom(roomId.value)
    roomInfo.value.like_count = (roomInfo.value.like_count || 0) + 1
  } catch (e) {
    console.error('Like error:', e)
  }
}

const showProducts = () => { showProductList.value = true }

const goProductDetail = (product: any) => {
  showProductList.value = false
  uni.navigateTo({ url: `/pages/goods/detail?id=${product.id}` })
}

const shareLive = () => {
  // #ifdef H5
  uni.showToast({ title: '请点击右上角分享', icon: 'none' })
  // #endif
}

const onWebViewMessage = (e: any) => {
  const data = e.detail.data?.[0]
  if (data?.action === 'goProduct') {
    uni.navigateTo({ url: `/pages/goods/detail?id=${data.productId}` })
  }
}

// 分享配置
onShareAppMessage(() => {
  const shareParams = getShareParams(`/pages/live/player?room_id=${roomId.value}`)
  return { title: roomInfo.value.name || '精彩直播', path: shareParams.path, imageUrl: roomInfo.value.cover }
})

onShareTimeline(() => {
  const shareParams = getShareParams(`/pages/live/player?room_id=${roomId.value}`)
  return { title: roomInfo.value.name || '精彩直播', query: shareParams.query, imageUrl: roomInfo.value.cover }
})
</script>

<style scoped>
.live-player-page { height: 100vh; display: flex; flex-direction: column; background: #000; }
.player-container { flex: 1; position: relative; }
.player { width: 100%; height: 100%; }
.top-bar { position: absolute; top: 0; left: 0; right: 0; display: flex; justify-content: space-between; align-items: center; padding: 60rpx 20rpx 20rpx; background: linear-gradient(to bottom, rgba(0,0,0,0.5), transparent); }
.room-info { display: flex; align-items: center; }
.anchor-avatar { width: 64rpx; height: 64rpx; border-radius: 50%; margin-right: 16rpx; }
.room-text { display: flex; flex-direction: column; }
.room-name { color: #fff; font-size: 28rpx; }
.viewer-count { color: rgba(255,255,255,0.8); font-size: 22rpx; }
.close-btn { color: #fff; font-size: 40rpx; padding: 10rpx; }
.product-popup { position: absolute; bottom: 200rpx; left: 20rpx; right: 20rpx; background: rgba(255,255,255,0.95); border-radius: 16rpx; display: flex; align-items: center; padding: 16rpx; }
.popup-image { width: 100rpx; height: 100rpx; border-radius: 8rpx; }
.popup-info { flex: 1; margin-left: 16rpx; }
.popup-name { font-size: 26rpx; color: #333; display: block; }
.popup-price { font-size: 28rpx; color: #ff4d4f; font-weight: bold; }
.popup-btn { background: #ff4d4f; color: #fff; padding: 12rpx 24rpx; border-radius: 24rpx; font-size: 24rpx; }
.danmaku-area { position: absolute; bottom: 120rpx; left: 0; right: 0; height: 300rpx; padding: 0 20rpx; }
.danmaku-item { background: rgba(0,0,0,0.5); border-radius: 20rpx; padding: 8rpx 16rpx; margin-bottom: 8rpx; display: inline-block; }
.danmaku-user { color: #ffc107; font-size: 24rpx; }
.danmaku-content { color: #fff; font-size: 24rpx; margin-left: 8rpx; }
.bottom-bar { display: flex; align-items: center; padding: 16rpx 20rpx; background: rgba(0,0,0,0.8); padding-bottom: calc(16rpx + env(safe-area-inset-bottom)); }
.bottom-bar .input { flex: 1; background: rgba(255,255,255,0.2); border-radius: 32rpx; padding: 12rpx 24rpx; color: #fff; font-size: 26rpx; }
.action-btn { color: #fff; font-size: 24rpx; padding: 12rpx 20rpx; }
.products-modal { position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5); display: flex; align-items: flex-end; }
.products-content { background: #fff; width: 100%; max-height: 70vh; border-radius: 24rpx 24rpx 0 0; }
.products-header { display: flex; justify-content: space-between; padding: 24rpx; border-bottom: 1rpx solid #eee; font-size: 32rpx; }
.products-list { max-height: 60vh; }
.product-item { display: flex; align-items: center; padding: 20rpx; border-bottom: 1rpx solid #f5f5f5; }
.product-item .product-image { width: 120rpx; height: 120rpx; border-radius: 8rpx; }
.product-item .product-info { flex: 1; margin-left: 20rpx; }
.product-item .product-name { font-size: 28rpx; color: #333; display: block; }
.product-item .product-price { font-size: 28rpx; color: #ff4d4f; font-weight: bold; }
.buy-btn { background: #ff4d4f; color: #fff; padding: 12rpx 24rpx; border-radius: 24rpx; font-size: 24rpx; }
</style>
