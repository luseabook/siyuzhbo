<template>
  <view class="help-center">
    <!-- Search Bar -->
    <view class="search-bar">
      <view class="search-input-wrapper">
        <text class="search-icon">🔍</text>
        <input
          v-model="keyword"
          class="search-input"
          type="text"
          placeholder="搜索帮助文章"
          confirm-type="search"
          @confirm="handleSearch"
        />
        <text v-if="keyword" class="clear-icon" @click="clearSearch">✕</text>
      </view>
    </view>

    <!-- Category Tabs -->
    <scroll-view class="category-tabs" scroll-x :show-scrollbar="false">
      <view
        v-for="category in categories"
        :key="category.id"
        :class="['tab-item', { active: activeCategory === category.id }]"
        @click="selectCategory(category.id)"
      >
        <text>{{ category.name }}</text>
        <view v-if="category.article_count > 0" class="count-badge">
          {{ category.article_count }}
        </view>
      </view>
    </scroll-view>

    <!-- Article List -->
    <view class="article-list" v-if="!loading && articles.length > 0">
      <view
        v-for="article in articles"
        :key="article.id"
        class="article-item"
        @click="goArticleDetail(article.id)"
      >
        <view class="article-content">
          <text class="article-title">{{ article.title }}</text>
          <text class="article-summary" v-if="article.summary">{{ article.summary }}</text>
          <view class="article-meta">
            <text class="category-tag" v-if="article.category_name">{{ article.category_name }}</text>
            <text class="view-count">{{ article.view_count || 0 }}次浏览</text>
          </view>
        </view>
        <text class="arrow">›</text>
      </view>
    </view>

    <!-- Loading State -->
    <view class="loading-state" v-if="loading">
      <text class="loading-icon">⏳</text>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Empty State -->
    <view class="empty-state" v-if="!loading && articles.length === 0">
      <text class="empty-icon">📄</text>
      <text class="empty-text">{{ keyword ? '未找到相关文章' : '暂无帮助文章' }}</text>
      <view v-if="keyword" class="empty-action" @click="clearSearch">
        <text>清除搜索</text>
      </view>
    </view>

    <!-- Load More -->
    <view class="load-more" v-if="hasMore && !loading && articles.length > 0">
      <view class="load-more-btn" @click="loadMore">
        <text>加载更多</text>
      </view>
    </view>

    <!-- Quick Links -->
    <view class="quick-links">
      <view class="link-title">常用链接</view>
      <view class="link-list">
        <view class="link-item" @click="goAgreement('user')">
          <text class="link-icon">📋</text>
          <text class="link-text">用户协议</text>
          <text class="link-arrow">›</text>
        </view>
        <view class="link-item" @click="goAgreement('privacy')">
          <text class="link-icon">🔒</text>
          <text class="link-text">隐私政策</text>
          <text class="link-arrow">›</text>
        </view>
      </view>
    </view>

    <!-- Bottom Safe Area -->
    <view class="safe-area-bottom"></view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getHelpCategories, getHelpArticles, type ArticleCategory, type Article } from '../../../api/content'

// State
const loading = ref(false)
const keyword = ref('')
const activeCategory = ref('all')
const categories = ref<(ArticleCategory & { id: string })[]>([
  { id: 'all', name: '全部', sort_order: 0, article_count: 0 }
])
const articles = ref<Article[]>([])
const page = ref(1)
const perPage = ref(10)
const total = ref(0)
const hasMore = ref(false)

// Load categories
async function loadCategories() {
  try {
    const res = await getHelpCategories()
    if (res && Array.isArray(res)) {
      // Calculate total article count
      const totalCount = res.reduce((sum, cat) => sum + (cat.article_count || 0), 0)
      categories.value = [
        { id: 'all', name: '全部', sort_order: 0, article_count: totalCount },
        ...res
      ]
    }
  } catch (error) {
    console.error('Failed to load categories:', error)
  }
}

// Load articles
async function loadArticles(reset = true) {
  if (reset) {
    page.value = 1
    articles.value = []
  }
  
  loading.value = true
  try {
    const params: any = {
      page: page.value,
      per_page: perPage.value
    }
    
    if (activeCategory.value !== 'all') {
      params.category_id = activeCategory.value
    }
    
    if (keyword.value.trim()) {
      params.keyword = keyword.value.trim()
    }
    
    const res = await getHelpArticles(params)
    if (res) {
      if (reset) {
        articles.value = res.data || []
      } else {
        articles.value = [...articles.value, ...(res.data || [])]
      }
      total.value = res.total || 0
      hasMore.value = articles.value.length < total.value
    }
  } catch (error) {
    console.error('Failed to load articles:', error)
  } finally {
    loading.value = false
  }
}

// Select category
function selectCategory(categoryId: string) {
  if (activeCategory.value === categoryId) return
  activeCategory.value = categoryId
  loadArticles(true)
}

// Handle search
function handleSearch() {
  loadArticles(true)
}

// Clear search
function clearSearch() {
  keyword.value = ''
  loadArticles(true)
}

// Load more
function loadMore() {
  if (loading.value || !hasMore.value) return
  page.value++
  loadArticles(false)
}

// Go to article detail
function goArticleDetail(id: string) {
  uni.navigateTo({
    url: `/pages/users/help/detail?id=${id}`
  })
}

// Go to agreement page
function goAgreement(type: 'user' | 'privacy') {
  uni.navigateTo({
    url: `/pages/users/help/agreement?type=${type}`
  })
}

// Initialize
onMounted(() => {
  loadCategories()
  loadArticles()
})
</script>

<style scoped>
.help-center {
  min-height: 100vh;
  background: #f5f5f5;
}

/* Search Bar */
.search-bar {
  background: #fff;
  padding: 20rpx 24rpx;
  position: sticky;
  top: 0;
  z-index: 10;
}

.search-input-wrapper {
  display: flex;
  align-items: center;
  background: #f5f5f5;
  border-radius: 36rpx;
  padding: 0 24rpx;
  height: 72rpx;
}

.search-icon {
  font-size: 32rpx;
  margin-right: 12rpx;
}

.search-input {
  flex: 1;
  height: 72rpx;
  font-size: 28rpx;
  background: transparent;
}

.clear-icon {
  font-size: 28rpx;
  color: #999;
  padding: 8rpx;
}

/* Category Tabs */
.category-tabs {
  background: #fff;
  white-space: nowrap;
  padding: 0 24rpx;
  border-bottom: 1rpx solid #eee;
}

.tab-item {
  display: inline-flex;
  align-items: center;
  padding: 24rpx 32rpx;
  font-size: 28rpx;
  color: #666;
  position: relative;
}

.tab-item.active {
  color: #ff6b35;
  font-weight: 500;
}

.tab-item.active::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 48rpx;
  height: 4rpx;
  background: #ff6b35;
  border-radius: 2rpx;
}

.count-badge {
  background: #f0f0f0;
  color: #999;
  font-size: 20rpx;
  padding: 2rpx 10rpx;
  border-radius: 16rpx;
  margin-left: 8rpx;
}

.tab-item.active .count-badge {
  background: #fff3ef;
  color: #ff6b35;
}

/* Article List */
.article-list {
  background: #fff;
  margin-top: 20rpx;
}

.article-item {
  display: flex;
  align-items: center;
  padding: 28rpx 24rpx;
  border-bottom: 1rpx solid #f5f5f5;
}

.article-item:last-child {
  border-bottom: none;
}

.article-content {
  flex: 1;
  overflow: hidden;
}

.article-title {
  font-size: 30rpx;
  color: #333;
  font-weight: 500;
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.article-summary {
  font-size: 26rpx;
  color: #999;
  margin-top: 8rpx;
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.article-meta {
  display: flex;
  align-items: center;
  margin-top: 12rpx;
}

.category-tag {
  font-size: 22rpx;
  color: #ff6b35;
  background: #fff3ef;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
  margin-right: 16rpx;
}

.view-count {
  font-size: 22rpx;
  color: #bbb;
}

.arrow {
  font-size: 32rpx;
  color: #ccc;
  margin-left: 16rpx;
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
  padding: 120rpx 0;
  background: #fff;
  margin-top: 20rpx;
}

.empty-icon {
  font-size: 80rpx;
  margin-bottom: 24rpx;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
}

.empty-action {
  margin-top: 24rpx;
  padding: 16rpx 48rpx;
  background: #ff6b35;
  color: #fff;
  font-size: 28rpx;
  border-radius: 36rpx;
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

/* Quick Links */
.quick-links {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx;
}

.link-title {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 16rpx;
}

.link-list {
  border-radius: 12rpx;
  overflow: hidden;
}

.link-item {
  display: flex;
  align-items: center;
  padding: 24rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}

.link-item:last-child {
  border-bottom: none;
}

.link-icon {
  font-size: 36rpx;
  margin-right: 16rpx;
}

.link-text {
  flex: 1;
  font-size: 28rpx;
  color: #333;
}

.link-arrow {
  font-size: 32rpx;
  color: #ccc;
}

/* Safe Area */
.safe-area-bottom {
  height: 40rpx;
}
</style>
