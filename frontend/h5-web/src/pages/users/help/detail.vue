<template>
  <view class="article-detail">
    <!-- Loading State -->
    <view class="loading-state" v-if="loading">
      <text class="loading-icon">⏳</text>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Article Content -->
    <view class="article-container" v-else-if="article">
      <!-- Article Header -->
      <view class="article-header">
        <text class="article-title">{{ article.title }}</text>
        <view class="article-meta">
          <text class="category-tag" v-if="article.category_name">{{ article.category_name }}</text>
          <text class="meta-item" v-if="article.author">{{ article.author }}</text>
          <text class="meta-item">{{ formatDate(article.published_at || article.created_at) }}</text>
          <text class="meta-item">{{ article.view_count || 0 }}次浏览</text>
        </view>
      </view>

      <!-- Cover Image -->
      <view class="article-cover" v-if="article.cover">
        <image :src="article.cover" mode="widthFix" class="cover-image" />
      </view>

      <!-- Article Summary -->
      <view class="article-summary" v-if="article.summary">
        <text>{{ article.summary }}</text>
      </view>

      <!-- Article Body -->
      <view class="article-body">
        <rich-text :nodes="article.content" class="rich-content"></rich-text>
      </view>

      <!-- Article Footer -->
      <view class="article-footer">
        <text class="footer-text">本文对您有帮助吗？</text>
        <view class="feedback-buttons">
          <view 
            :class="['feedback-btn', { active: feedback === 'helpful' }]" 
            @click="submitFeedback('helpful')"
          >
            <text class="feedback-icon">👍</text>
            <text>有帮助</text>
          </view>
          <view 
            :class="['feedback-btn', { active: feedback === 'not_helpful' }]" 
            @click="submitFeedback('not_helpful')"
          >
            <text class="feedback-icon">👎</text>
            <text>没帮助</text>
          </view>
        </view>
      </view>
    </view>

    <!-- Error State -->
    <view class="error-state" v-else>
      <text class="error-icon">😕</text>
      <text class="error-text">文章加载失败</text>
      <view class="error-action" @click="loadArticle">
        <text>重新加载</text>
      </view>
    </view>

    <!-- Related Articles -->
    <view class="related-section" v-if="relatedArticles.length > 0">
      <view class="section-title">相关文章</view>
      <view class="related-list">
        <view
          v-for="item in relatedArticles"
          :key="item.id"
          class="related-item"
          @click="goArticleDetail(item.id)"
        >
          <text class="related-title">{{ item.title }}</text>
          <text class="related-arrow">›</text>
        </view>
      </view>
    </view>

    <!-- Bottom Safe Area -->
    <view class="safe-area-bottom"></view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getHelpArticleDetail, getHelpArticles, type Article } from '../../../api/content'

// State
const loading = ref(true)
const articleId = ref('')
const article = ref<Article | null>(null)
const relatedArticles = ref<Article[]>([])
const feedback = ref<'helpful' | 'not_helpful' | null>(null)

// Format date
function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const date = new Date(dateStr)
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

// Load article
async function loadArticle() {
  if (!articleId.value) return
  
  loading.value = true
  try {
    const res = await getHelpArticleDetail(articleId.value)
    if (res) {
      article.value = res
      // Set page title
      uni.setNavigationBarTitle({
        title: res.title || '文章详情'
      })
      // Load related articles
      loadRelatedArticles(res.category_id)
    }
  } catch (error) {
    console.error('Failed to load article:', error)
    article.value = null
  } finally {
    loading.value = false
  }
}

// Load related articles
async function loadRelatedArticles(categoryId: string) {
  if (!categoryId) return
  
  try {
    const res = await getHelpArticles({
      category_id: categoryId,
      page: 1,
      per_page: 5
    })
    if (res && res.data) {
      // Filter out current article
      relatedArticles.value = res.data.filter(item => item.id !== articleId.value).slice(0, 3)
    }
  } catch (error) {
    console.error('Failed to load related articles:', error)
  }
}

// Submit feedback
function submitFeedback(type: 'helpful' | 'not_helpful') {
  if (feedback.value === type) return
  
  feedback.value = type
  uni.showToast({
    title: '感谢您的反馈',
    icon: 'success'
  })
  
  // TODO: Send feedback to server
  // submitArticleFeedback(articleId.value, type)
}

// Go to article detail
function goArticleDetail(id: string) {
  uni.navigateTo({
    url: `/pages/users/help/detail?id=${id}`
  })
}

// Page load
onLoad((options: any) => {
  if (options?.id) {
    articleId.value = options.id
    loadArticle()
  }
})
</script>

<style scoped>
.article-detail {
  min-height: 100vh;
  background: #f5f5f5;
}

/* Loading State */
.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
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

/* Article Container */
.article-container {
  background: #fff;
}

/* Article Header */
.article-header {
  padding: 32rpx 24rpx;
  border-bottom: 1rpx solid #f5f5f5;
}

.article-title {
  font-size: 36rpx;
  color: #333;
  font-weight: bold;
  line-height: 1.4;
  display: block;
}

.article-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  margin-top: 20rpx;
  gap: 16rpx;
}

.category-tag {
  font-size: 22rpx;
  color: #ff6b35;
  background: #fff3ef;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
}

.meta-item {
  font-size: 24rpx;
  color: #999;
}

.meta-item::before {
  content: '·';
  margin-right: 8rpx;
}

.meta-item:first-child::before,
.category-tag + .meta-item::before {
  content: '';
  margin-right: 0;
}

/* Cover Image */
.article-cover {
  padding: 0 24rpx;
}

.cover-image {
  width: 100%;
  border-radius: 8rpx;
}

/* Article Summary */
.article-summary {
  padding: 24rpx;
  background: #f9f9f9;
  margin: 24rpx;
  border-radius: 8rpx;
  border-left: 4rpx solid #ff6b35;
}

.article-summary text {
  font-size: 28rpx;
  color: #666;
  line-height: 1.6;
}

/* Article Body */
.article-body {
  padding: 24rpx;
}

.rich-content {
  font-size: 30rpx;
  color: #333;
  line-height: 1.8;
}

/* Rich text styles */
.rich-content :deep(p) {
  margin: 16rpx 0;
}

.rich-content :deep(h1),
.rich-content :deep(h2),
.rich-content :deep(h3),
.rich-content :deep(h4) {
  margin: 24rpx 0 16rpx;
  font-weight: bold;
}

.rich-content :deep(img) {
  max-width: 100%;
  border-radius: 8rpx;
  margin: 16rpx 0;
}

.rich-content :deep(ul),
.rich-content :deep(ol) {
  padding-left: 32rpx;
  margin: 16rpx 0;
}

.rich-content :deep(li) {
  margin: 8rpx 0;
}

.rich-content :deep(a) {
  color: #ff6b35;
}

.rich-content :deep(blockquote) {
  padding: 16rpx 24rpx;
  background: #f9f9f9;
  border-left: 4rpx solid #ddd;
  margin: 16rpx 0;
  color: #666;
}

.rich-content :deep(code) {
  background: #f5f5f5;
  padding: 4rpx 8rpx;
  border-radius: 4rpx;
  font-family: monospace;
}

.rich-content :deep(pre) {
  background: #f5f5f5;
  padding: 16rpx;
  border-radius: 8rpx;
  overflow-x: auto;
}

/* Article Footer */
.article-footer {
  padding: 32rpx 24rpx;
  border-top: 1rpx solid #f5f5f5;
  text-align: center;
}

.footer-text {
  font-size: 28rpx;
  color: #666;
  display: block;
  margin-bottom: 24rpx;
}

.feedback-buttons {
  display: flex;
  justify-content: center;
  gap: 32rpx;
}

.feedback-btn {
  display: flex;
  align-items: center;
  padding: 16rpx 32rpx;
  background: #f5f5f5;
  border-radius: 32rpx;
  font-size: 26rpx;
  color: #666;
}

.feedback-btn.active {
  background: #fff3ef;
  color: #ff6b35;
}

.feedback-icon {
  font-size: 32rpx;
  margin-right: 8rpx;
}

/* Error State */
.error-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
  background: #fff;
}

.error-icon {
  font-size: 80rpx;
  margin-bottom: 24rpx;
}

.error-text {
  font-size: 28rpx;
  color: #999;
}

.error-action {
  margin-top: 32rpx;
  padding: 16rpx 48rpx;
  background: #ff6b35;
  color: #fff;
  font-size: 28rpx;
  border-radius: 36rpx;
}

/* Related Section */
.related-section {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx;
}

.section-title {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 16rpx;
}

.related-list {
  border-radius: 8rpx;
  overflow: hidden;
}

.related-item {
  display: flex;
  align-items: center;
  padding: 24rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}

.related-item:last-child {
  border-bottom: none;
}

.related-title {
  flex: 1;
  font-size: 28rpx;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.related-arrow {
  font-size: 32rpx;
  color: #ccc;
  margin-left: 16rpx;
}

/* Safe Area */
.safe-area-bottom {
  height: 40rpx;
}
</style>
