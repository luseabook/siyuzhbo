<template>
  <view class="search-page">
    <!-- 搜索头部 -->
    <view class="search-header">
      <view class="search-box">
        <text class="search-icon">🔍</text>
        <input
          ref="searchInput"
          v-model="keyword"
          class="search-input"
          type="text"
          placeholder="搜索商品"
          confirm-type="search"
          :focus="inputFocus"
          @confirm="handleSearch"
          @input="onInputChange"
        />
        <text v-if="keyword" class="clear-icon" @click="clearKeyword">✕</text>
      </view>
      <text class="search-btn" @click="handleSearch">搜索</text>
    </view>

    <!-- 搜索前显示历史和热门 -->
    <view v-if="!showResults" class="search-content">
      <!-- 搜索历史 -->
      <view v-if="searchHistory.length > 0" class="history-section">
        <view class="section-header">
          <text class="section-title">搜索历史</text>
          <text class="clear-btn" @click="handleClearHistory">清空</text>
        </view>
        <view class="tag-list">
          <view
            v-for="(item, index) in searchHistory"
            :key="index"
            class="tag-item"
            @click="searchByKeyword(item)"
          >
            <text class="tag-text">{{ item }}</text>
          </view>
        </view>
      </view>

      <!-- 热门搜索 -->
      <view class="hot-section">
        <view class="section-header">
          <text class="section-title">热门搜索</text>
        </view>
        <view v-if="hotLoading" class="hot-skeleton">
          <view v-for="i in 6" :key="i" class="skeleton-tag"></view>
        </view>
        <view v-else class="tag-list">
          <view
            v-for="(item, index) in hotKeywords"
            :key="index"
            class="tag-item hot"
            :class="{ 'is-hot': index < 3 }"
            @click="searchByKeyword(item)"
          >
            <text v-if="index < 3" class="hot-rank">{{ index + 1 }}</text>
            <text class="tag-text">{{ item }}</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 搜索结果 -->
    <scroll-view
      v-else
      scroll-y
      class="search-results"
      @scrolltolower="loadMore"
    >
      <!-- 排序选项 -->
      <view class="sort-bar">
        <view
          class="sort-item"
          :class="{ active: sortBy === 'default' }"
          @click="setSort('default')"
        >
          <text>综合</text>
        </view>
        <view
          class="sort-item"
          :class="{ active: sortBy === 'sales' }"
          @click="setSort('sales')"
        >
          <text>销量</text>
        </view>
        <view
          class="sort-item"
          :class="{ active: sortBy.startsWith('price') }"
          @click="togglePriceSort"
        >
          <text>价格</text>
          <view class="sort-arrows">
            <text class="arrow" :class="{ active: sortBy === 'price_asc' }">↑</text>
            <text class="arrow" :class="{ active: sortBy === 'price_desc' }">↓</text>
          </view>
        </view>
        <view
          class="sort-item"
          :class="{ active: sortBy === 'newest' }"
          @click="setSort('newest')"
        >
          <text>新品</text>
        </view>
      </view>

      <!-- 商品列表 -->
      <view v-if="loading && products.length === 0" class="product-skeleton">
        <view v-for="i in 4" :key="i" class="skeleton-product">
          <view class="skeleton-image"></view>
          <view class="skeleton-info">
            <view class="skeleton-name"></view>
            <view class="skeleton-price"></view>
          </view>
        </view>
      </view>

      <view v-else-if="products.length > 0" class="product-list">
        <view
          v-for="item in products"
          :key="item.id"
          class="product-item"
          @click="goProductDetail(item.id)"
        >
          <image
            :src="item.images?.[0] || item.image"
            class="product-image"
            mode="aspectFill"
            lazy-load
          />
          <view class="product-info">
            <text class="product-name">{{ highlightKeyword(item.name) }}</text>
            <view class="product-meta">
              <view class="price-wrapper">
                <text class="currency">¥</text>
                <text class="price">{{ formatPrice(item.price) }}</text>
                <text v-if="item.originalPrice && item.originalPrice > item.price" class="original-price">
                  ¥{{ formatPrice(item.originalPrice) }}
                </text>
              </view>
              <text class="sales">已售{{ formatSales(item.sales || 0) }}</text>
            </view>
          </view>
        </view>
      </view>

      <!-- 空状态 -->
      <view v-else-if="!loading && searched" class="empty-state">
        <view class="empty-icon">
          <text class="icon-text">🔍</text>
        </view>
        <text class="empty-text">未找到相关商品</text>
        <text class="empty-hint">换个关键词试试吧</text>
      </view>

      <!-- 加载更多 -->
      <view v-if="products.length > 0" class="load-more">
        <text v-if="loading" class="loading-text">加载中...</text>
        <text v-else-if="noMore" class="no-more-text">— 没有更多了 —</text>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { searchProducts, getHotSearchKeywords } from '../../api'
import { getSearchHistory, addSearchHistory, clearSearchHistory } from '../../utils/cache'

// 商品接口
interface Product {
  id: string
  name: string
  price: number
  originalPrice?: number
  image?: string
  images?: string[]
  sales?: number
}

// 状态
const keyword = ref('')
const inputFocus = ref(true)
const searchHistory = ref<string[]>([])
const hotKeywords = ref<string[]>([])
const hotLoading = ref(true)
const products = ref<Product[]>([])
const loading = ref(false)
const searched = ref(false)
const showResults = ref(false)
const sortBy = ref('default')
const page = ref(1)
const pageSize = 10
const noMore = ref(false)

// 生命周期
onMounted(() => {
  loadSearchHistory()
  loadHotKeywords()
  
  // 检查是否有传入的关键词
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1] as any
  const options = currentPage?.options || {}
  if (options.keyword) {
    keyword.value = decodeURIComponent(options.keyword)
    handleSearch()
  }
})

// 加载搜索历史
function loadSearchHistory() {
  searchHistory.value = getSearchHistory()
}

// 加载热门搜索
async function loadHotKeywords() {
  hotLoading.value = true
  try {
    const res = await getHotSearchKeywords()
    hotKeywords.value = res?.data || res || []
  } catch (error) {
    console.error('获取热门搜索失败:', error)
    // 使用默认热门词
    hotKeywords.value = ['连衣裙', '手机', '零食', '护肤品', '运动鞋', '数码配件']
  } finally {
    hotLoading.value = false
  }
}

// 输入变化
function onInputChange() {
  if (!keyword.value) {
    showResults.value = false
    searched.value = false
  }
}

// 清空关键词
function clearKeyword() {
  keyword.value = ''
  showResults.value = false
  searched.value = false
  inputFocus.value = true
}

// 执行搜索
async function handleSearch() {
  const kw = keyword.value.trim()
  if (!kw) {
    uni.showToast({ title: '请输入搜索关键词', icon: 'none' })
    return
  }

  // 保存搜索历史
  addSearchHistory(kw)
  loadSearchHistory()

  // 重置状态
  showResults.value = true
  searched.value = true
  page.value = 1
  noMore.value = false
  products.value = []

  await fetchProducts()
}

// 通过关键词搜索
function searchByKeyword(kw: string) {
  keyword.value = kw
  handleSearch()
}

// 清空搜索历史
function handleClearHistory() {
  uni.showModal({
    title: '提示',
    content: '确定要清空搜索历史吗？',
    success: (res) => {
      if (res.confirm) {
        clearSearchHistory()
        searchHistory.value = []
      }
    }
  })
}

// 获取商品列表
async function fetchProducts() {
  if (loading.value || noMore.value) return

  loading.value = true
  try {
    const params: any = {
      keyword: keyword.value.trim(),
      page: page.value,
      page_size: pageSize
    }

    if (sortBy.value !== 'default') {
      params.sort = sortBy.value
    }

    const res = await searchProducts(params)
    const list = res?.data?.list || res?.list || res || []

    if (page.value === 1) {
      products.value = list
    } else {
      products.value = [...products.value, ...list]
    }

    if (list.length < pageSize) {
      noMore.value = true
    } else {
      page.value++
    }
  } catch (error) {
    console.error('搜索商品失败:', error)
    uni.showToast({ title: '搜索失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}

// 加载更多
function loadMore() {
  if (!noMore.value && !loading.value) {
    fetchProducts()
  }
}

// 设置排序
function setSort(sort: string) {
  if (sortBy.value === sort) return
  sortBy.value = sort
  page.value = 1
  noMore.value = false
  products.value = []
  fetchProducts()
}

// 切换价格排序
function togglePriceSort() {
  if (sortBy.value === 'price_asc') {
    sortBy.value = 'price_desc'
  } else {
    sortBy.value = 'price_asc'
  }
  page.value = 1
  noMore.value = false
  products.value = []
  fetchProducts()
}

// 跳转商品详情
function goProductDetail(id: string) {
  uni.navigateTo({
    url: `/pages/goods/detail?id=${id}`
  })
}

// 高亮关键词
function highlightKeyword(text: string): string {
  // 在小程序中不支持v-html，所以直接返回文本
  return text
}

// 格式化价格
function formatPrice(price: number): string {
  return price.toFixed(2)
}

// 格式化销量
function formatSales(sales: number): string {
  if (sales >= 10000) {
    return (sales / 10000).toFixed(1) + 'w'
  } else if (sales >= 1000) {
    return (sales / 1000).toFixed(1) + 'k'
  }
  return sales.toString()
}
</script>

<style lang="scss" scoped>
.search-page {
  min-height: 100vh;
  background: #f5f5f5;
  display: flex;
  flex-direction: column;
}

// 搜索头部
.search-header {
  display: flex;
  align-items: center;
  padding: 20rpx;
  background: #fff;
  gap: 20rpx;
}

.search-box {
  flex: 1;
  display: flex;
  align-items: center;
  background: #f5f5f5;
  border-radius: 36rpx;
  padding: 16rpx 24rpx;
  gap: 12rpx;
}

.search-icon {
  font-size: 28rpx;
  color: #999;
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

.search-btn {
  font-size: 28rpx;
  color: #FF6B35;
  font-weight: 500;
}

// 搜索内容区
.search-content {
  flex: 1;
  padding: 20rpx;
}

// 历史和热门区块
.history-section,
.hot-section {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20rpx;
}

.section-title {
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
}

.clear-btn {
  font-size: 24rpx;
  color: #999;
}

// 标签列表
.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.tag-item {
  display: flex;
  align-items: center;
  background: #f5f5f5;
  border-radius: 24rpx;
  padding: 12rpx 24rpx;
  gap: 8rpx;
  
  &.hot {
    background: #fff5f0;
  }
  
  &.is-hot {
    .hot-rank {
      color: #FF6B35;
    }
    .tag-text {
      color: #FF6B35;
    }
  }
}

.hot-rank {
  font-size: 22rpx;
  font-weight: 600;
  color: #999;
}

.tag-text {
  font-size: 26rpx;
  color: #666;
}

// 热门骨架屏
.hot-skeleton {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.skeleton-tag {
  width: 120rpx;
  height: 56rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  border-radius: 24rpx;
  animation: skeleton-loading 1.4s ease infinite;
}

// 搜索结果
.search-results {
  flex: 1;
  height: calc(100vh - 100rpx);
}

// 排序栏
.sort-bar {
  display: flex;
  background: #fff;
  padding: 20rpx;
  gap: 40rpx;
}

.sort-item {
  display: flex;
  align-items: center;
  gap: 4rpx;
  font-size: 26rpx;
  color: #666;
  
  &.active {
    color: #FF6B35;
    font-weight: 500;
  }
}

.sort-arrows {
  display: flex;
  flex-direction: column;
  line-height: 1;
}

.arrow {
  font-size: 16rpx;
  color: #ccc;
  
  &.active {
    color: #FF6B35;
  }
}

// 商品列表
.product-list {
  display: flex;
  flex-wrap: wrap;
  padding: 20rpx;
  gap: 16rpx;
}

.product-item {
  width: calc(50% - 8rpx);
  background: #fff;
  border-radius: 12rpx;
  overflow: hidden;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
  
  &:active {
    transform: scale(0.98);
  }
}

.product-image {
  width: 100%;
  height: 340rpx;
  background: #f5f5f5;
}

.product-info {
  padding: 16rpx;
}

.product-name {
  font-size: 26rpx;
  color: #333;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  height: 72rpx;
}

.product-meta {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  margin-top: 12rpx;
}

.price-wrapper {
  display: flex;
  align-items: baseline;
}

.currency {
  font-size: 22rpx;
  color: #FF6B35;
  font-weight: 600;
}

.price {
  font-size: 32rpx;
  color: #FF6B35;
  font-weight: 700;
}

.original-price {
  font-size: 22rpx;
  color: #999;
  text-decoration: line-through;
  margin-left: 8rpx;
}

.sales {
  font-size: 22rpx;
  color: #999;
}

// 骨架屏
.product-skeleton {
  display: flex;
  flex-wrap: wrap;
  padding: 20rpx;
  gap: 16rpx;
}

.skeleton-product {
  width: calc(50% - 8rpx);
  background: #fff;
  border-radius: 12rpx;
  overflow: hidden;
}

.skeleton-image {
  width: 100%;
  height: 340rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: skeleton-loading 1.4s ease infinite;
}

.skeleton-info {
  padding: 16rpx;
}

.skeleton-name {
  height: 32rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  border-radius: 6rpx;
  margin-bottom: 12rpx;
  animation: skeleton-loading 1.4s ease infinite;
}

.skeleton-price {
  width: 60%;
  height: 28rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  border-radius: 6rpx;
  animation: skeleton-loading 1.4s ease infinite;
}

@keyframes skeleton-loading {
  0% { background-position: 100% 50%; }
  100% { background-position: 0 50%; }
}

// 空状态
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 120rpx 0;
}

.empty-icon {
  width: 160rpx;
  height: 160rpx;
  border-radius: 50%;
  background: #f5f5f5;
  display: flex;
  align-items: center;
  justify-content: center;
}

.icon-text {
  font-size: 64rpx;
}

.empty-text {
  font-size: 28rpx;
  color: #666;
  margin-top: 24rpx;
}

.empty-hint {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
}

// 加载更多
.load-more {
  text-align: center;
  padding: 30rpx 0;
}

.loading-text,
.no-more-text {
  font-size: 24rpx;
  color: #999;
}
</style>
