<template>
  <view class="category-page">
    <!-- 左侧分类导航 -->
    <scroll-view scroll-y class="sidebar" :scroll-into-view="scrollIntoView">
      <view 
        v-for="item in categories" 
        :key="item.id" 
        :id="`cat-${item.id}`"
        class="category-item" 
        :class="{ active: currentCategoryId === item.id }" 
        @click="selectCategory(item)"
      >
        <image v-if="item.icon && isImageUrl(item.icon)" :src="item.icon" class="category-icon" mode="aspectFill" />
        <text v-else-if="item.icon" class="category-emoji">{{ item.icon }}</text>
        <text class="category-name">{{ item.name }}</text>
        <view v-if="currentCategoryId === item.id" class="active-indicator"></view>
      </view>
      
      <!-- 分类加载骨架屏 -->
      <view v-if="categoryLoading" class="category-skeleton">
        <view v-for="i in 8" :key="i" class="skeleton-item"></view>
      </view>
      
      <!-- 空状态 -->
      <view v-if="!categoryLoading && categories.length === 0" class="category-empty">
        <text>暂无分类</text>
      </view>
    </scroll-view>
    
    <!-- 右侧内容区 -->
    <scroll-view 
      scroll-y 
      class="content" 
      @scrolltolower="loadMoreProducts"
      :scroll-top="contentScrollTop"
    >
      <!-- 商品列表区域 -->
      <view class="products-section">
        <view class="section-header">
          <text class="section-title">{{ currentCategory?.name || '全部商品' }}</text>
          <view class="sort-options">
            <text 
              class="sort-item" 
              :class="{ active: sortBy === 'default' }"
              @click="setSort('default')"
            >综合</text>
            <text 
              class="sort-item" 
              :class="{ active: sortBy === 'sales' }"
              @click="setSort('sales')"
            >销量</text>
            <text 
              class="sort-item" 
              :class="{ active: sortBy.startsWith('price') }"
              @click="togglePriceSort"
            >
              价格
              <text v-if="sortBy === 'price_asc'" class="sort-arrow">↑</text>
              <text v-else-if="sortBy === 'price_desc'" class="sort-arrow">↓</text>
            </text>
          </view>
        </view>
        
        <!-- 商品列表 -->
        <view v-if="productLoading && products.length === 0" class="product-skeleton">
          <view v-for="i in 4" :key="i" class="skeleton-product">
            <view class="skeleton-image"></view>
            <view class="skeleton-info">
              <view class="skeleton-name"></view>
              <view class="skeleton-price"></view>
            </view>
          </view>
        </view>
        
        <view v-else-if="products.length > 0" :class="productListClass">
          <view 
            v-for="item in products" 
            :key="item.id" 
            class="product-item"
            @click="goProductDetail(item.id)"
          >
            <image 
              :src="item.main_image || item.images?.[0] || item.image" 
              class="product-image" 
              mode="aspectFill" 
              lazy-load
            />
            <view class="product-info">
              <text class="product-name">{{ item.name }}</text>
              <view class="product-meta">
                <view class="price-wrapper">
                  <text class="currency">¥</text>
                  <text class="price">{{ formatPrice(item.price) }}</text>
                  <text v-if="item.original_price && item.original_price > item.price" class="original-price">
                    ¥{{ formatPrice(item.original_price) }}
                  </text>
                </view>
                <text v-if="categoryConfig.showSales" class="sales">已售{{ formatSales(item.sales || 0) }}</text>
              </view>
            </view>
          </view>
        </view>
        
        <!-- 空状态 -->
        <view v-else-if="!productLoading" class="empty-state">
          <view class="empty-icon"><text class="icon-text">📦</text></view>
          <text class="empty-text">暂无商品</text>
          <text class="empty-hint">换个分类看看吧</text>
        </view>
        
        <!-- 加载更多 -->
        <view v-if="products.length > 0" class="load-more">
          <text v-if="productLoading" class="loading-text">加载中...</text>
          <text v-else-if="noMore" class="no-more-text">— 没有更多了 —</text>
          <text v-else class="load-more-text" @click="loadMoreProducts">加载更多</text>
        </view>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getCategories, getProductList } from '../../api'
import { useCategoryConfigStore } from '../../store/categoryConfig'

interface Category { id: string; name: string; icon?: string; sort?: number; product_count?: number }
interface Product { id: string; name: string; price: number; original_price?: number; main_image?: string; image?: string; images?: string[]; sales?: number }

const categoryConfigStore = useCategoryConfigStore()
const categoryConfig = computed(() => categoryConfigStore.config)

const categories = ref<Category[]>([])
const currentCategoryId = ref('')
const products = ref<Product[]>([])
const sortBy = ref('default')
const page = ref(1)
const pageSize = 10
const categoryLoading = ref(true)
const productLoading = ref(false)
const noMore = ref(false)
const scrollIntoView = ref('')
const contentScrollTop = ref(0)

const currentCategory = computed(() => categories.value.find(c => c.id === currentCategoryId.value))

// 根据配置计算商品列表样式
const productListClass = computed(() => {
  const layout = categoryConfig.value.productLayout
  return `product-list layout-${layout}`
})

onMounted(async () => {
  await categoryConfigStore.loadConfig()
  await fetchCategories()
})

async function fetchCategories() {
  categoryLoading.value = true
  try {
    const res = await getCategories()
    categories.value = res?.data || res || []
    if (categories.value.length > 0) { selectCategory(categories.value[0]) }
    else { fetchProducts() }
  } catch (error) {
    console.error('获取分类失败:', error)
    uni.showToast({ title: '获取分类失败', icon: 'none' })
    fetchProducts()
  } finally { categoryLoading.value = false }
}

function selectCategory(category: Category) {
  if (currentCategoryId.value === category.id) return
  currentCategoryId.value = category.id
  contentScrollTop.value = 0
  resetProducts()
  fetchProducts()
}

function resetProducts() { products.value = []; page.value = 1; noMore.value = false }

async function fetchProducts() {
  if (productLoading.value || noMore.value) return
  productLoading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize, status: 'online' }
    if (currentCategoryId.value) params.category_id = currentCategoryId.value
    if (sortBy.value !== 'default') params.sort = sortBy.value
    const res = await getProductList(params)
    const list = res?.data?.list || res?.data || res?.list || []
    if (page.value === 1) { products.value = list } else { products.value = [...products.value, ...list] }
    if (list.length < pageSize) { noMore.value = true } else { page.value++ }
  } catch (error) {
    console.error('获取商品失败:', error)
    uni.showToast({ title: '获取商品失败', icon: 'none' })
  } finally { productLoading.value = false }
}

function loadMoreProducts() { if (!noMore.value && !productLoading.value) fetchProducts() }
function setSort(sort: string) { if (sortBy.value === sort) return; sortBy.value = sort; resetProducts(); fetchProducts() }
function togglePriceSort() { sortBy.value = sortBy.value === 'price_asc' ? 'price_desc' : 'price_asc'; resetProducts(); fetchProducts() }
function goProductDetail(id: string) { uni.navigateTo({ url: `/pages/goods/detail?id=${id}` }) }
function formatPrice(price: number): string { return price.toFixed(2) }
function formatSales(sales: number): string { if (sales >= 10000) return (sales / 10000).toFixed(1) + 'w'; if (sales >= 1000) return (sales / 1000).toFixed(1) + 'k'; return sales.toString() }
function isImageUrl(str: string): boolean { return str.startsWith('http') || str.startsWith('/') || str.startsWith('data:') }
</script>


<style lang="scss" scoped>
.category-page { display: flex; height: 100vh; background: #f5f5f5; }
.sidebar { width: 180rpx; background: #fff; height: 100%; }
.category-item { position: relative; padding: 28rpx 12rpx; text-align: center; border-left: 6rpx solid transparent; transition: all 0.2s ease; display: flex; flex-direction: column; align-items: center; &.active { background: #f5f5f5; border-left-color: #FF6B35; .category-name { color: #FF6B35; font-weight: 600; } } }
.category-icon { width: 60rpx; height: 60rpx; border-radius: 8rpx; margin-bottom: 8rpx; }
.category-emoji { font-size: 48rpx; margin-bottom: 8rpx; }
.category-name { font-size: 26rpx; color: #666; line-height: 1.4; word-break: break-all; }
.category-skeleton { padding: 20rpx 0; .skeleton-item { height: 60rpx; margin: 20rpx 16rpx; background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%); background-size: 200% 100%; border-radius: 8rpx; animation: skeleton-loading 1.4s ease infinite; } }
.category-empty { padding: 40rpx 20rpx; text-align: center; color: #999; font-size: 24rpx; }
.content { flex: 1; height: 100%; padding: 20rpx; box-sizing: border-box; }
.products-section { background: #fff; border-radius: 16rpx; padding: 24rpx; min-height: calc(100vh - 40rpx); }
.section-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20rpx; padding-bottom: 16rpx; border-bottom: 1rpx solid #f0f0f0; }
.section-title { font-size: 28rpx; font-weight: 600; color: #333; }
.sort-options { display: flex; gap: 24rpx; }
.sort-item { font-size: 24rpx; color: #999; transition: color 0.2s ease; &.active { color: #FF6B35; font-weight: 500; } }
.sort-arrow { font-size: 20rpx; margin-left: 4rpx; }
.product-list { display: flex; flex-wrap: wrap; gap: 16rpx; }
.product-list.layout-two .product-item { width: calc(50% - 8rpx); }
.product-list.layout-three .product-item { width: calc(33.33% - 11rpx); }
.product-list.layout-list .product-item { width: 100%; flex-direction: row; }
.product-list.layout-list .product-image { width: 200rpx; height: 200rpx; }
.product-list.layout-list .product-info { flex: 1; padding: 16rpx; display: flex; flex-direction: column; justify-content: space-between; }
.product-item { width: calc(50% - 8rpx); background: #fff; border-radius: 12rpx; overflow: hidden; box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04); transition: transform 0.2s ease; &:active { transform: scale(0.98); } }
.product-image { width: 100%; height: 240rpx; background: #f5f5f5; }
.product-info { padding: 16rpx; }
.product-name { font-size: 26rpx; color: #333; line-height: 1.4; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; height: 72rpx; }
.product-meta { display: flex; justify-content: space-between; align-items: flex-end; margin-top: 12rpx; }
.price-wrapper { display: flex; align-items: baseline; }
.currency { font-size: 22rpx; color: #FF6B35; font-weight: 600; }
.price { font-size: 32rpx; color: #FF6B35; font-weight: 700; }
.original-price { font-size: 22rpx; color: #999; text-decoration: line-through; margin-left: 8rpx; }
.sales { font-size: 22rpx; color: #999; }
.product-skeleton { display: flex; flex-wrap: wrap; gap: 16rpx; }
.skeleton-product { width: calc(50% - 8rpx); background: #fff; border-radius: 12rpx; overflow: hidden; }
.skeleton-image { width: 100%; height: 240rpx; background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%); background-size: 200% 100%; animation: skeleton-loading 1.4s ease infinite; }
.skeleton-info { padding: 16rpx; }
.skeleton-name { height: 32rpx; background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%); background-size: 200% 100%; border-radius: 6rpx; margin-bottom: 12rpx; animation: skeleton-loading 1.4s ease infinite; }
.skeleton-price { width: 60%; height: 28rpx; background: linear-gradient(90deg, #f0f0f0 25%, #e8e8e8 50%, #f0f0f0 75%); background-size: 200% 100%; border-radius: 6rpx; animation: skeleton-loading 1.4s ease infinite; }
@keyframes skeleton-loading { 0% { background-position: 100% 50%; } 100% { background-position: 0 50%; } }
.empty-state { display: flex; flex-direction: column; align-items: center; padding: 80rpx 0; }
.empty-icon { width: 160rpx; height: 160rpx; border-radius: 50%; background: #f5f5f5; display: flex; align-items: center; justify-content: center; }
.icon-text { font-size: 64rpx; }
.empty-text { font-size: 28rpx; color: #666; margin-top: 24rpx; }
.empty-hint { font-size: 24rpx; color: #999; margin-top: 8rpx; }
.load-more { text-align: center; padding: 30rpx 0; }
.loading-text, .no-more-text, .load-more-text { font-size: 24rpx; color: #999; }
.load-more-text { color: #FF6B35; }
</style>
