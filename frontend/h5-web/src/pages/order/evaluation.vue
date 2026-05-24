<template>
  <view class="evaluation-page">
    <!-- 评价列表 -->
    <view class="evaluation-list" v-if="evaluations.length > 0">
      <view 
        class="evaluation-item" 
        v-for="item in evaluations" 
        :key="item.id"
      >
        <!-- 商品信息 -->
        <view class="goods-info">
          <image :src="item.product_image" class="goods-image" mode="aspectFill" />
          <view class="goods-detail">
            <text class="goods-name">{{ item.product_name }}</text>
            <text class="goods-spec" v-if="item.spec_text">{{ item.spec_text }}</text>
          </view>
        </view>
        
        <!-- 评分 -->
        <view class="rating-section">
          <view class="rating-stars">
            <text 
              v-for="star in 5" 
              :key="star"
              :class="['star', { active: star <= item.rating }]"
            >★</text>
          </view>
          <text class="rating-text">{{ ratingText(item.rating) }}</text>
          <text class="evaluation-time">{{ formatTime(item.created_at) }}</text>
        </view>
        
        <!-- 评价内容 -->
        <view class="content-section" v-if="item.content">
          <text class="content-text">{{ item.content }}</text>
        </view>
        
        <!-- 评价图片 -->
        <view class="image-section" v-if="item.images && item.images.length > 0">
          <view class="image-list">
            <image 
              v-for="(img, index) in item.images" 
              :key="index"
              :src="img"
              class="evaluation-image"
              mode="aspectFill"
              @click="previewImage(item.images, index)"
            />
          </view>
        </view>
        
        <!-- 商家回复 -->
        <view class="reply-section" v-if="item.reply">
          <view class="reply-header">
            <text class="reply-label">商家回复</text>
          <text class="reply-time">{{ formatTime(item.reply_at || '') }}</text>
          </view>
          <text class="reply-content">{{ item.reply }}</text>
        </view>
      </view>
    </view>
    
    <!-- 空状态 -->
    <view class="empty-state" v-else-if="!loading">
      <text class="empty-text">暂无评价</text>
    </view>
    
    <!-- 加载中 -->
    <view class="loading-state" v-if="loading">
      <text>加载中...</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getOrderEvaluation } from '../../api'

interface Evaluation {
  id: string
  product_id: string
  product_name: string
  product_image: string
  spec_text?: string
  rating: number
  content: string
  images: string[]
  anonymous: boolean
  reply?: string
  reply_at?: string
  created_at: string
}

const orderId = ref('')
const evaluations = ref<Evaluation[]>([])
const loading = ref(false)

// 评分文本
const ratingText = (rating: number) => {
  const texts = ['', '非常差', '差', '一般', '好', '非常好']
  return texts[rating] || ''
}

// 格式化时间
const formatTime = (time: string) => {
  if (!time) return ''
  const date = new Date(time)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

// 预览图片
const previewImage = (images: string[], current: number) => {
  uni.previewImage({
    urls: images,
    current: images[current]
  })
}

// 页面加载
onLoad((options: any) => {
  if (options?.id) {
    orderId.value = options.id
    loadEvaluation()
  }
})

// 加载评价
const loadEvaluation = async () => {
  loading.value = true
  try {
    const res = await getOrderEvaluation(orderId.value)
    evaluations.value = res?.data || res?.list || []
  } catch (e) {
    console.error('加载评价失败:', e)
    uni.showToast({ title: '加载失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.evaluation-page {
  min-height: 100vh;
  background: #f5f5f5;
  padding: 20rpx;
}

.evaluation-list {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.evaluation-item {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
}

/* 商品信息 */
.goods-info {
  display: flex;
  padding-bottom: 20rpx;
  border-bottom: 1rpx solid #f0f0f0;
  margin-bottom: 20rpx;
}

.goods-image {
  width: 100rpx;
  height: 100rpx;
  border-radius: 12rpx;
  background: #f5f5f5;
}

.goods-detail {
  flex: 1;
  margin-left: 20rpx;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.goods-name {
  font-size: 28rpx;
  color: #333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.goods-spec {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
}

/* 评分 */
.rating-section {
  display: flex;
  align-items: center;
  margin-bottom: 16rpx;
}

.rating-stars {
  display: flex;
  gap: 4rpx;
}

.star {
  font-size: 32rpx;
  color: #ddd;
}

.star.active {
  color: #ffb800;
}

.rating-text {
  font-size: 24rpx;
  color: #ff4d4f;
  margin-left: 12rpx;
}

.evaluation-time {
  font-size: 24rpx;
  color: #999;
  margin-left: auto;
}

/* 评价内容 */
.content-section {
  margin-bottom: 16rpx;
}

.content-text {
  font-size: 28rpx;
  color: #333;
  line-height: 1.6;
}

/* 评价图片 */
.image-section {
  margin-bottom: 16rpx;
}

.image-list {
  display: flex;
  flex-wrap: wrap;
  gap: 12rpx;
}

.evaluation-image {
  width: 160rpx;
  height: 160rpx;
  border-radius: 12rpx;
  background: #f5f5f5;
}

/* 商家回复 */
.reply-section {
  background: #f8f8f8;
  border-radius: 12rpx;
  padding: 20rpx;
  margin-top: 16rpx;
}

.reply-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12rpx;
}

.reply-label {
  font-size: 26rpx;
  color: #ff4d4f;
  font-weight: 500;
}

.reply-time {
  font-size: 24rpx;
  color: #999;
}

.reply-content {
  font-size: 26rpx;
  color: #666;
  line-height: 1.6;
}

/* 空状态 */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 120rpx 40rpx;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
}

/* 加载状态 */
.loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  color: #999;
  font-size: 28rpx;
}
</style>
