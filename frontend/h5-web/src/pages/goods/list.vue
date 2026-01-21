<template>
  <view class="goods-list-page">
    <view class="filter-bar">
      <view :class="['filter-item', { active: sortBy === 'default' }]" @click="setSort('default')">综合</view>
      <view :class="['filter-item', { active: sortBy === 'sales' }]" @click="setSort('sales')">销量</view>
      <view :class="['filter-item', { active: sortBy.startsWith('price') }]" @click="togglePriceSort">
        价格 <text>{{ sortBy === 'price_asc' ? '↑' : sortBy === 'price_desc' ? '↓' : '' }}</text>
      </view>
    </view>
    <scroll-view scroll-y class="product-list" @scrolltolower="loadMore">
      <view class="product-grid">
        <view class="product-item" v-for="p in productList" :key="p.id" @click="goDetail(p)">
          <image :src="p.images?.[0]" class="product-image" mode="aspectFill" />
          <view class="product-info">
            <text class="product-name">{{ p.name }}</text>
            <view class="price-row">
              <text class="price">¥{{ p.price }}</text>
              <text class="sales">{{ p.sales }}人付款</text>
            </view>
          </view>
        </view>
      </view>
      <view class="loading-tip" v-if="loading">加载中...</view>
      <view class="loading-tip" v-else-if="noMore">没有更多了</view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getProductList } from '../../api'

const categoryId = ref('')
const keyword = ref('')
const sortBy = ref('default')
const productList = ref<any[]>([])
const page = ref(1)
const loading = ref(false)
const noMore = ref(false)

onLoad((options: any) => {
  categoryId.value = options.category_id || ''
  keyword.value = options.keyword || ''
  if (options.keyword) uni.setNavigationBarTitle({ title: `搜索: ${options.keyword}` })
  fetchProducts()
})

const fetchProducts = async (reset = false) => {
  if (loading.value) return
  if (reset) { page.value = 1; noMore.value = false; productList.value = [] }
  loading.value = true
  try {
    const res = await getProductList({ category_id: categoryId.value, keyword: keyword.value, sort: sortBy.value, page: page.value, page_size: 20 })
    const list = res?.list || []
    productList.value = reset ? list : [...productList.value, ...list]
    if (list.length < 20) noMore.value = true
    else page.value++
  } catch (e) { console.error(e) }
  loading.value = false
}

const setSort = (sort: string) => { sortBy.value = sort; fetchProducts(true) }
const togglePriceSort = () => {
  if (sortBy.value === 'price_asc') sortBy.value = 'price_desc'
  else sortBy.value = 'price_asc'
  fetchProducts(true)
}
const loadMore = () => { if (!noMore.value) fetchProducts() }
const goDetail = (p: any) => uni.navigateTo({ url: `/pages/goods/detail?id=${p.id}` })
</script>

<style scoped>
.goods-list-page { display: flex; flex-direction: column; height: 100vh; }
.filter-bar { display: flex; background: #fff; padding: 20rpx 0; border-bottom: 1rpx solid #eee; }
.filter-item { flex: 1; text-align: center; font-size: 28rpx; color: #666; }
.filter-item.active { color: #ff4d4f; font-weight: bold; }
.product-list { flex: 1; background: #f5f5f5; }
.product-grid { display: flex; flex-wrap: wrap; padding: 10rpx; }
.product-item { width: calc(50% - 20rpx); margin: 10rpx; background: #fff; border-radius: 12rpx; overflow: hidden; }
.product-image { width: 100%; height: 320rpx; }
.product-info { padding: 16rpx; }
.product-name { font-size: 26rpx; color: #333; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; line-height: 1.4; }
.price-row { display: flex; justify-content: space-between; align-items: center; margin-top: 12rpx; }
.price { font-size: 32rpx; color: #ff4d4f; font-weight: bold; }
.sales { font-size: 22rpx; color: #999; }
.loading-tip { text-align: center; padding: 30rpx; color: #999; font-size: 26rpx; }
</style>
