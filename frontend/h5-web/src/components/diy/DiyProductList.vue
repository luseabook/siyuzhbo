<template>
  <view class="diy-product-list">
    <view v-if="componentProps.showTitle" class="list-header">
      <text class="list-title">{{ componentProps.title || '商品列表' }}</text>
    </view>
    
    <view class="product-grid" :class="'layout-' + componentProps.layout">
      <view
        v-for="product in products"
        :key="product.id"
        class="product-item"
        @click="goDetail(product)"
      >
        <image
          :src="product.images?.[0] || product.image"
          mode="aspectFill"
          class="product-image"
        />
        <view class="product-info">
          <text class="product-name">{{ product.name }}</text>
          <view class="product-bottom">
            <text v-if="componentProps.showPrice" class="product-price">¥{{ product.price }}</text>
            <text v-if="componentProps.showSales" class="product-sales">已售{{ product.sales || 0 }}</text>
          </view>
        </view>
      </view>
    </view>
    
    <view v-if="loading" class="loading-wrapper">
      <text class="loading-text">加载中...</text>
    </view>
    
    <view v-if="!loading && products.length === 0" class="empty-wrapper">
      <text class="empty-text">暂无商品</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import type { ProductListProps } from '@/api/diy'
import { getProductList } from '@/api'

interface Product {
  id: string | number
  name: string
  price: number
  images?: string[]
  image?: string
  sales?: number
}

const props = defineProps<{
  props: ProductListProps
}>()

const componentProps = props.props
const products = ref<Product[]>([])
const loading = ref(false)

async function fetchProducts() {
  loading.value = true
  try {
    const params: Record<string, any> = {
      page_size: componentProps.limit || 10
    }
    
    if (componentProps.source === 'manual' && componentProps.productIds?.length) {
      params.ids = componentProps.productIds.join(',')
    } else if (componentProps.source === 'category' && componentProps.categoryId) {
      params.category_id = componentProps.categoryId
    } else if (componentProps.source === 'new') {
      params.sort = 'created_at'
      params.order = 'desc'
    } else if (componentProps.source === 'hot') {
      params.recommend = 'hot'
    }
    
    const res = await getProductList(params)
    products.value = res?.list || []
  } catch (e) {
    console.error('Fetch products error:', e)
  } finally {
    loading.value = false
  }
}

function goDetail(product: Product) {
  uni.navigateTo({ url: `/pages/goods/detail?id=${product.id}` })
}

onMounted(fetchProducts)

watch(() => props.props, fetchProducts, { deep: true })
</script>

<style scoped>
.diy-product-list {
  padding: 20rpx;
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
}

.list-header {
  margin-bottom: 20rpx;
}

.list-title {
  font-size: 32rpx;
  font-weight: bold;
  color: #333;
}

.product-grid {
  display: flex;
  flex-wrap: wrap;
  margin: -10rpx;
}

/* 一行一个布局 */
.product-grid.layout-one .product-item {
  width: 100%;
  display: flex;
  flex-direction: row;
  padding: 10rpx;
  box-sizing: border-box;
}

.product-grid.layout-one .product-image {
  width: 200rpx;
  height: 200rpx;
  border-radius: 12rpx;
  flex-shrink: 0;
}

.product-grid.layout-one .product-info {
  flex: 1;
  padding-left: 20rpx;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

/* 一行两个布局 */
.product-grid.layout-two .product-item {
  width: 50%;
  padding: 10rpx;
  box-sizing: border-box;
}

.product-grid.layout-two .product-image {
  width: 100%;
  height: 320rpx;
  border-radius: 12rpx;
}

/* 一行三个布局 */
.product-grid.layout-three .product-item {
  width: 33.33%;
  padding: 10rpx;
  box-sizing: border-box;
}

.product-grid.layout-three .product-image {
  width: 100%;
  height: 200rpx;
  border-radius: 8rpx;
}

.product-grid.layout-three .product-name {
  font-size: 24rpx;
}

.product-grid.layout-three .product-price {
  font-size: 26rpx;
}

.product-item {
  background: #fff;
  overflow: hidden;
}

.product-info {
  padding: 12rpx 0;
}

.product-name {
  font-size: 26rpx;
  color: #333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.4;
}

.product-bottom {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 12rpx;
}

.product-price {
  font-size: 32rpx;
  color: #ff4d4f;
  font-weight: bold;
}

.product-sales {
  font-size: 22rpx;
  color: #999;
}

.loading-wrapper,
.empty-wrapper {
  padding: 40rpx;
  text-align: center;
}

.loading-text,
.empty-text {
  font-size: 26rpx;
  color: #999;
}
</style>
