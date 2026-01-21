<template>
  <view class="evaluate-page">
    <!-- 商品列表 -->
    <view class="goods-section">
      <view class="section-title">评价商品</view>
      <view class="goods-list">
        <view 
          class="goods-item" 
          v-for="(item, index) in evaluationItems" 
          :key="item.id"
        >
          <!-- 商品信息 -->
          <view class="goods-info">
            <image :src="item.image" class="goods-image" mode="aspectFill" />
            <view class="goods-detail">
              <text class="goods-name">{{ item.name }}</text>
              <text class="goods-spec" v-if="item.spec_text">{{ item.spec_text }}</text>
            </view>
          </view>
          
          <!-- 评分 -->
          <view class="rating-section">
            <text class="rating-label">商品评分</text>
            <view class="rating-stars">
              <text 
                v-for="star in 5" 
                :key="star"
                :class="['star', { active: star <= item.rating }]"
                @click="setRating(index, star)"
              >★</text>
            </view>
            <text class="rating-text">{{ ratingText(item.rating) }}</text>
          </view>
          
          <!-- 评价内容 -->
          <view class="content-section">
            <textarea 
              v-model="item.content"
              class="content-input"
              placeholder="分享您的使用体验，帮助其他买家做出选择~"
              :maxlength="500"
            />
            <text class="content-count">{{ item.content?.length || 0 }}/500</text>
          </view>
          
          <!-- 上传图片 -->
          <view class="image-section">
            <view class="image-list">
              <view 
                class="image-item" 
                v-for="(img, imgIndex) in item.images" 
                :key="imgIndex"
              >
                <image :src="img" class="preview-image" mode="aspectFill" />
                <view class="delete-btn" @click="removeImage(index, imgIndex)">×</view>
              </view>
              <view 
                class="upload-btn" 
                v-if="(item.images?.length || 0) < 9"
                @click="chooseImage(index)"
              >
                <text class="upload-icon">+</text>
                <text class="upload-text">添加图片</text>
              </view>
            </view>
            <text class="image-tip">最多上传9张图片</text>
          </view>
          
          <!-- 匿名评价 -->
          <view class="anonymous-section">
            <text>匿名评价</text>
            <switch 
              :checked="item.anonymous" 
              @change="toggleAnonymous(index)"
              color="#ff4d4f"
            />
          </view>
        </view>
      </view>
    </view>
    
    <!-- 提交按钮 -->
    <view class="submit-section">
      <button 
        class="submit-btn" 
        :disabled="!canSubmit || submitting"
        @click="submitEvaluation"
      >
        {{ submitting ? '提交中...' : '提交评价' }}
      </button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getOrderDetail, submitEvaluation as submitEvaluationApi } from '../../api'

interface EvaluationItem {
  id: string
  product_id: string
  name: string
  image: string
  spec_text?: string
  rating: number
  content: string
  images: string[]
  anonymous: boolean
}

const orderId = ref('')
const orderInfo = ref<any>({})
const evaluationItems = ref<EvaluationItem[]>([])
const submitting = ref(false)

// 评分文本
const ratingText = (rating: number) => {
  const texts = ['', '非常差', '差', '一般', '好', '非常好']
  return texts[rating] || ''
}

// 是否可以提交
const canSubmit = computed(() => {
  return evaluationItems.value.every(item => item.rating > 0)
})

// 页面加载
onLoad((options: any) => {
  if (options?.id) {
    orderId.value = options.id
    loadOrderDetail()
  }
})

// 加载订单详情
const loadOrderDetail = async () => {
  try {
    uni.showLoading({ title: '加载中...' })
    const res = await getOrderDetail(orderId.value)
    orderInfo.value = res?.data || res
    
    // 初始化评价项
    const items = orderInfo.value.items || []
    evaluationItems.value = items.map((item: any) => ({
      id: item.id,
      product_id: item.product_id,
      name: item.name,
      image: item.image,
      spec_text: item.spec_text || item.spec,
      rating: 5, // 默认5星
      content: '',
      images: [],
      anonymous: false
    }))
    
    uni.hideLoading()
  } catch (e) {
    uni.hideLoading()
    uni.showToast({ title: '加载失败', icon: 'none' })
  }
}

// 设置评分
const setRating = (index: number, rating: number) => {
  evaluationItems.value[index].rating = rating
}

// 选择图片
const chooseImage = (index: number) => {
  const currentImages = evaluationItems.value[index].images || []
  const remainCount = 9 - currentImages.length
  
  uni.chooseImage({
    count: remainCount,
    sizeType: ['compressed'],
    sourceType: ['album', 'camera'],
    success: (res) => {
      // 这里应该上传图片到服务器，获取URL
      // 暂时直接使用本地路径
      evaluationItems.value[index].images = [
        ...currentImages,
        ...res.tempFilePaths
      ]
    }
  })
}

// 删除图片
const removeImage = (itemIndex: number, imgIndex: number) => {
  evaluationItems.value[itemIndex].images.splice(imgIndex, 1)
}

// 切换匿名
const toggleAnonymous = (index: number) => {
  evaluationItems.value[index].anonymous = !evaluationItems.value[index].anonymous
}

// 提交评价
const submitEvaluation = async () => {
  if (!canSubmit.value || submitting.value) return
  
  submitting.value = true
  
  try {
    uni.showLoading({ title: '提交中...' })
    
    const evaluations = evaluationItems.value.map(item => ({
      order_item_id: item.id,
      product_id: item.product_id,
      rating: item.rating,
      content: item.content,
      images: item.images,
      anonymous: item.anonymous
    }))
    
    await submitEvaluationApi(orderId.value, { evaluations })
    
    uni.hideLoading()
    uni.showToast({ title: '评价成功', icon: 'success' })
    
    // 返回上一页
    setTimeout(() => {
      uni.navigateBack()
    }, 1500)
  } catch (e: any) {
    uni.hideLoading()
    uni.showToast({ 
      title: e?.message || '提交失败', 
      icon: 'none' 
    })
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.evaluate-page {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 140rpx;
}

.goods-section {
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
  padding: 24rpx;
}

.section-title {
  font-size: 32rpx;
  font-weight: bold;
  color: #333;
  margin-bottom: 24rpx;
}

.goods-item {
  padding: 24rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
}

.goods-item:last-child {
  border-bottom: none;
}

.goods-info {
  display: flex;
  margin-bottom: 24rpx;
}

.goods-image {
  width: 120rpx;
  height: 120rpx;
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
  margin-bottom: 24rpx;
}

.rating-label {
  font-size: 28rpx;
  color: #666;
  margin-right: 20rpx;
}

.rating-stars {
  display: flex;
  gap: 8rpx;
}

.star {
  font-size: 48rpx;
  color: #ddd;
  transition: all 0.2s;
}

.star.active {
  color: #ffb800;
}

.rating-text {
  font-size: 26rpx;
  color: #ff4d4f;
  margin-left: 16rpx;
}

/* 评价内容 */
.content-section {
  position: relative;
  margin-bottom: 24rpx;
}

.content-input {
  width: 100%;
  height: 200rpx;
  padding: 20rpx;
  background: #f8f8f8;
  border-radius: 12rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}

.content-count {
  position: absolute;
  right: 20rpx;
  bottom: 20rpx;
  font-size: 24rpx;
  color: #999;
}

/* 图片上传 */
.image-section {
  margin-bottom: 24rpx;
}

.image-list {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.image-item {
  position: relative;
  width: 160rpx;
  height: 160rpx;
}

.preview-image {
  width: 100%;
  height: 100%;
  border-radius: 12rpx;
}

.delete-btn {
  position: absolute;
  top: -12rpx;
  right: -12rpx;
  width: 40rpx;
  height: 40rpx;
  background: rgba(0, 0, 0, 0.6);
  color: #fff;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
}

.upload-btn {
  width: 160rpx;
  height: 160rpx;
  background: #f8f8f8;
  border: 2rpx dashed #ddd;
  border-radius: 12rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.upload-icon {
  font-size: 48rpx;
  color: #999;
}

.upload-text {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
}

.image-tip {
  font-size: 24rpx;
  color: #999;
  margin-top: 12rpx;
}

/* 匿名评价 */
.anonymous-section {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 28rpx;
  color: #666;
}

/* 提交按钮 */
.submit-section {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 20rpx 30rpx;
  background: #fff;
  box-shadow: 0 -2rpx 10rpx rgba(0, 0, 0, 0.05);
}

.submit-btn {
  width: 100%;
  height: 88rpx;
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  color: #fff;
  font-size: 32rpx;
  border-radius: 44rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.submit-btn[disabled] {
  background: #ccc;
}
</style>
