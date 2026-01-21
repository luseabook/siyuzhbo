<template>
  <view class="feedback-detail">
    <!-- Loading State -->
    <view class="loading-state" v-if="loading">
      <text class="loading-icon">⏳</text>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Content -->
    <view class="content" v-if="!loading && feedback">
      <!-- Header -->
      <view class="header">
        <view class="header-top">
          <view class="type-tag" :style="{ background: getTypeColor(feedback.type) }">
            {{ getTypeLabel(feedback.type) }}
          </view>
          <view class="status-tag" :class="feedback.status">
            {{ getStatusLabel(feedback.status) }}
          </view>
        </view>
        <text class="submit-time">提交于 {{ formatTime(feedback.created_at) }}</text>
      </view>

      <!-- Feedback Content -->
      <view class="section">
        <view class="section-title">反馈内容</view>
        <text class="feedback-title" v-if="feedback.title">{{ feedback.title }}</text>
        <text class="feedback-content">{{ feedback.content }}</text>
        
        <!-- Images -->
        <view class="image-list" v-if="feedback.images && feedback.images.length > 0">
          <image
            v-for="(image, index) in feedback.images"
            :key="index"
            :src="image"
            class="feedback-image"
            mode="aspectFill"
            @click="previewImage(index)"
          />
        </view>

        <!-- Contact -->
        <view class="contact-info" v-if="feedback.contact">
          <text class="contact-label">联系方式：</text>
          <text class="contact-value">{{ feedback.contact }}</text>
        </view>
      </view>

      <!-- Reply Section -->
      <view class="section reply-section" v-if="feedback.reply_content">
        <view class="section-title">
          <text class="reply-icon">💬</text>
          <text>官方回复</text>
        </view>
        <text class="reply-content">{{ feedback.reply_content }}</text>
        <view class="reply-meta">
          <text class="reply-admin" v-if="feedback.reply_admin_name">
            {{ feedback.reply_admin_name }}
          </text>
          <text class="reply-time" v-if="feedback.replied_at">
            {{ formatTime(feedback.replied_at) }}
          </text>
        </view>
      </view>

      <!-- Waiting Reply -->
      <view class="section waiting-section" v-else>
        <view class="waiting-icon">⏳</view>
        <text class="waiting-text">等待回复中...</text>
        <text class="waiting-desc">我们会尽快处理您的反馈</text>
      </view>
    </view>

    <!-- Error State -->
    <view class="error-state" v-if="!loading && !feedback">
      <text class="error-icon">😕</text>
      <text class="error-text">反馈不存在或已删除</text>
      <view class="error-action" @click="goBack">
        <text>返回列表</text>
      </view>
    </view>

    <!-- Bottom Safe Area -->
    <view class="safe-area-bottom"></view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { 
  getFeedbackDetail, 
  getFeedbackTypeLabel, 
  getFeedbackStatusLabel,
  type UserFeedback, 
  type FeedbackType, 
  type FeedbackStatus 
} from '../../../api/feedback'

// Props
const props = defineProps<{
  id?: string
}>()

// State
const loading = ref(true)
const feedback = ref<UserFeedback | null>(null)

// Get feedback ID from page params
function getFeedbackId(): string {
  // Try to get from props first
  if (props.id) return props.id
  
  // Get from page query params
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1]
  const options = (currentPage as any)?.options || {}
  return options.id || ''
}

// Load feedback detail
async function loadFeedback() {
  const id = getFeedbackId()
  if (!id) {
    loading.value = false
    return
  }

  loading.value = true
  try {
    const res = await getFeedbackDetail(id)
    feedback.value = res
  } catch (error) {
    console.error('Failed to load feedback:', error)
    feedback.value = null
  } finally {
    loading.value = false
  }
}

// Get type label
function getTypeLabel(type: FeedbackType): string {
  return getFeedbackTypeLabel(type)
}

// Get type color
function getTypeColor(type: FeedbackType): string {
  const colors: Record<FeedbackType, string> = {
    suggestion: '#67c23a',
    bug: '#f56c6c',
    complaint: '#e6a23c',
    other: '#909399'
  }
  return colors[type] || '#909399'
}

// Get status label
function getStatusLabel(status: FeedbackStatus): string {
  return getFeedbackStatusLabel(status)
}

// Format time
function formatTime(time: string): string {
  if (!time) return ''
  const date = new Date(time)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hour = String(date.getHours()).padStart(2, '0')
  const minute = String(date.getMinutes()).padStart(2, '0')
  return `${year}-${month}-${day} ${hour}:${minute}`
}

// Preview image
function previewImage(index: number) {
  if (!feedback.value?.images) return
  uni.previewImage({
    current: index,
    urls: feedback.value.images
  })
}

// Go back
function goBack() {
  uni.navigateBack()
}

// Initialize
onMounted(() => {
  loadFeedback()
})
</script>

<style scoped>
.feedback-detail {
  min-height: 100vh;
  background: #f5f5f5;
}

/* Loading State */
.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 160rpx 0;
}

.loading-icon {
  font-size: 48rpx;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.loading-text {
  font-size: 28rpx;
  color: #999;
  margin-top: 16rpx;
}

/* Content */
.content {
  padding: 20rpx;
}

/* Header */
.header {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
}

.header-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12rpx;
}

.type-tag {
  font-size: 24rpx;
  color: #fff;
  padding: 6rpx 20rpx;
  border-radius: 6rpx;
}

.status-tag {
  font-size: 24rpx;
  padding: 6rpx 20rpx;
  border-radius: 6rpx;
}

.status-tag.pending {
  background: #fff7e6;
  color: #fa8c16;
}

.status-tag.processing {
  background: #e6f7ff;
  color: #1890ff;
}

.status-tag.replied {
  background: #f6ffed;
  color: #52c41a;
}

.status-tag.closed {
  background: #f5f5f5;
  color: #999;
}

.submit-time {
  font-size: 24rpx;
  color: #999;
}

/* Section */
.section {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
}

.section-title {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 20rpx;
  display: flex;
  align-items: center;
}

.reply-icon {
  margin-right: 8rpx;
}

/* Feedback Content */
.feedback-title {
  font-size: 32rpx;
  color: #333;
  font-weight: 500;
  display: block;
  margin-bottom: 16rpx;
}

.feedback-content {
  font-size: 28rpx;
  color: #666;
  line-height: 1.8;
  display: block;
}

/* Image List */
.image-list {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-top: 24rpx;
}

.feedback-image {
  width: 200rpx;
  height: 200rpx;
  border-radius: 12rpx;
}

/* Contact Info */
.contact-info {
  margin-top: 24rpx;
  padding-top: 24rpx;
  border-top: 1rpx solid #f0f0f0;
  display: flex;
  align-items: center;
}

.contact-label {
  font-size: 26rpx;
  color: #999;
}

.contact-value {
  font-size: 26rpx;
  color: #333;
}

/* Reply Section */
.reply-section {
  background: linear-gradient(135deg, #fff9f6 0%, #fff 100%);
  border: 1rpx solid #ffe4d9;
}

.reply-content {
  font-size: 28rpx;
  color: #333;
  line-height: 1.8;
  display: block;
}

.reply-meta {
  display: flex;
  align-items: center;
  margin-top: 20rpx;
  padding-top: 20rpx;
  border-top: 1rpx solid #f0f0f0;
}

.reply-admin {
  font-size: 24rpx;
  color: #ff6b35;
  margin-right: 16rpx;
}

.reply-time {
  font-size: 24rpx;
  color: #999;
}

/* Waiting Section */
.waiting-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 60rpx 24rpx;
}

.waiting-icon {
  font-size: 60rpx;
  margin-bottom: 16rpx;
}

.waiting-text {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 8rpx;
}

.waiting-desc {
  font-size: 26rpx;
  color: #999;
}

/* Error State */
.error-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 160rpx 0;
}

.error-icon {
  font-size: 80rpx;
  margin-bottom: 24rpx;
}

.error-text {
  font-size: 28rpx;
  color: #999;
  margin-bottom: 32rpx;
}

.error-action {
  padding: 20rpx 60rpx;
  background: linear-gradient(135deg, #ff6b35 0%, #ff8f5a 100%);
  color: #fff;
  font-size: 28rpx;
  border-radius: 40rpx;
}

/* Safe Area */
.safe-area-bottom {
  height: 40rpx;
}
</style>
