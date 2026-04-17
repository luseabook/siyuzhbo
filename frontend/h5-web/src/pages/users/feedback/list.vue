<template>
  <view class="feedback-list">
    <!-- Empty State -->
    <view class="empty-state" v-if="!loading && feedbacks.length === 0">
      <text class="empty-icon">📝</text>
      <text class="empty-text">暂无反馈记录</text>
      <view class="empty-action" @click="goSubmit">
        <text>去提交反馈</text>
      </view>
    </view>

    <!-- Feedback List -->
    <view class="list-container" v-if="feedbacks.length > 0">
      <view
        v-for="item in feedbacks"
        :key="item.id"
        class="feedback-item"
        @click="goDetail(item.id)"
      >
        <view class="item-header">
          <view class="type-tag" :style="{ background: getTypeColor(item.type) }">
            {{ getTypeLabel(item.type) }}
          </view>
          <view class="status-tag" :class="item.status">
            {{ getStatusLabel(item.status) }}
          </view>
        </view>
        <view class="item-content">
          <text class="item-title" v-if="item.title">{{ item.title }}</text>
          <text class="item-desc">{{ item.content }}</text>
        </view>
        <view class="item-footer">
          <text class="item-time">{{ formatTime(item.created_at) }}</text>
          <view class="item-images" v-if="item.images && item.images.length > 0">
            <text class="image-icon">🖼️</text>
            <text class="image-count">{{ item.images.length }}张图片</text>
          </view>
        </view>
        <view class="reply-preview" v-if="item.reply_content">
          <text class="reply-label">回复：</text>
          <text class="reply-text">{{ item.reply_content }}</text>
        </view>
      </view>
    </view>

    <!-- Loading State -->
    <view class="loading-state" v-if="loading">
      <text class="loading-icon">⏳</text>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Load More -->
    <view class="load-more" v-if="hasMore && !loading && feedbacks.length > 0">
      <view class="load-more-btn" @click="loadMore">
        <text>加载更多</text>
      </view>
    </view>

    <!-- No More -->
    <view class="no-more" v-if="!hasMore && feedbacks.length > 0">
      <text>没有更多了</text>
    </view>

    <!-- Float Button -->
    <view class="float-btn" @click="goSubmit">
      <text class="float-icon">✏️</text>
    </view>

    <!-- Bottom Safe Area -->
    <view class="safe-area-bottom"></view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onPullDownRefresh } from '@dcloudio/uni-app'
import { 
  getMyFeedbackList, 
  getFeedbackTypeLabel, 
  getFeedbackStatusLabel,
  type UserFeedback, 
  type FeedbackType, 
  type FeedbackStatus 
} from '../../../api/feedback'

// State
const loading = ref(false)
const feedbacks = ref<UserFeedback[]>([])
const page = ref(1)
const perPage = ref(10)
const total = ref(0)
const hasMore = ref(false)

// Load feedbacks
async function loadFeedbacks(reset = true) {
  if (reset) {
    page.value = 1
    feedbacks.value = []
  }

  loading.value = true
  try {
    const res = await getMyFeedbackList({
      page: page.value,
      per_page: perPage.value
    })
    
    if (res) {
      if (reset) {
        feedbacks.value = res.data || []
      } else {
        feedbacks.value = [...feedbacks.value, ...(res.data || [])]
      }
      total.value = res.total || 0
      hasMore.value = feedbacks.value.length < total.value
    }
  } catch (error) {
    console.error('Failed to load feedbacks:', error)
  } finally {
    loading.value = false
  }
}

// Load more
function loadMore() {
  if (loading.value || !hasMore.value) return
  page.value++
  loadFeedbacks(false)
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
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  
  if (diff < 60000) return '刚刚'
  if (diff < 3600000) return `${Math.floor(diff / 60000)}分钟前`
  if (diff < 86400000) return `${Math.floor(diff / 3600000)}小时前`
  if (diff < 604800000) return `${Math.floor(diff / 86400000)}天前`
  
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

// Go to detail
function goDetail(id: string) {
  uni.navigateTo({
    url: `/pages/users/feedback/detail?id=${id}`
  })
}

// Go to submit
function goSubmit() {
  uni.navigateTo({
    url: '/pages/users/feedback/submit'
  })
}

// Initialize
onMounted(() => {
  loadFeedbacks()
})

// Pull down refresh
onPullDownRefresh(() => {
  loadFeedbacks().finally(() => {
    uni.stopPullDownRefresh()
  })
})
</script>

<style scoped>
.feedback-list {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 120rpx;
}

/* List Container */
.list-container {
  padding: 20rpx;
}

/* Feedback Item */
.feedback-item {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.04);
}

.item-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16rpx;
}

.type-tag {
  font-size: 22rpx;
  color: #fff;
  padding: 4rpx 16rpx;
  border-radius: 4rpx;
}

.status-tag {
  font-size: 22rpx;
  padding: 4rpx 16rpx;
  border-radius: 4rpx;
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

.item-content {
  margin-bottom: 16rpx;
}

.item-title {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  display: block;
  margin-bottom: 8rpx;
}

.item-desc {
  font-size: 26rpx;
  color: #666;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.5;
}

.item-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.item-time {
  font-size: 24rpx;
  color: #999;
}

.item-images {
  display: flex;
  align-items: center;
}

.image-icon {
  font-size: 24rpx;
  margin-right: 4rpx;
}

.image-count {
  font-size: 24rpx;
  color: #999;
}

.reply-preview {
  margin-top: 16rpx;
  padding-top: 16rpx;
  border-top: 1rpx solid #f0f0f0;
  display: flex;
}

.reply-label {
  font-size: 24rpx;
  color: #ff6b35;
  flex-shrink: 0;
}

.reply-text {
  font-size: 24rpx;
  color: #666;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Loading State */
.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 80rpx 0;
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

/* Empty State */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 160rpx 0;
}

.empty-icon {
  font-size: 100rpx;
  margin-bottom: 24rpx;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
  margin-bottom: 32rpx;
}

.empty-action {
  padding: 20rpx 60rpx;
  background: linear-gradient(135deg, #ff6b35 0%, #ff8f5a 100%);
  color: #fff;
  font-size: 28rpx;
  border-radius: 40rpx;
}

/* Load More */
.load-more {
  padding: 24rpx;
  text-align: center;
}

.load-more-btn {
  display: inline-block;
  padding: 16rpx 48rpx;
  font-size: 26rpx;
  color: #666;
  background: #fff;
  border-radius: 32rpx;
  border: 1rpx solid #ddd;
}

/* No More */
.no-more {
  text-align: center;
  padding: 24rpx;
  font-size: 24rpx;
  color: #bbb;
}

/* Float Button */
.float-btn {
  position: fixed;
  right: 32rpx;
  bottom: 120rpx;
  width: 100rpx;
  height: 100rpx;
  background: linear-gradient(135deg, #ff6b35 0%, #ff8f5a 100%);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 8rpx 24rpx rgba(255, 107, 53, 0.4);
}

.float-icon {
  font-size: 40rpx;
}

/* Safe Area */
.safe-area-bottom {
  height: env(safe-area-inset-bottom);
}
</style>
