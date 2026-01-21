<template>
  <view class="collection-page">
    <view class="collection-list">
      <view class="collection-item" v-for="item in collectionList" :key="item.id" @click="goDetail(item.productId)">
        <image :src="item.image" class="goods-image" mode="aspectFill" />
        <view class="goods-info">
          <text class="name">{{ item.name }}</text>
          <view class="price-row">
            <text class="price">¥{{ item.price }}</text>
            <text class="original" v-if="item.originalPrice">¥{{ item.originalPrice }}</text>
          </view>
          <view class="actions">
            <button class="btn btn-cart" @click.stop="addToCart(item)">加入购物车</button>
            <button class="btn btn-remove" @click.stop="removeCollection(item)">取消收藏</button>
          </view>
        </view>
      </view>
      <view class="empty" v-if="collectionList.length === 0">
        <text class="iconfont icon-heart"></text>
        <text class="text">暂无收藏</text>
        <button class="go-btn" @click="goShop">去逛逛</button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { addToCart as addCart } from '../../../api'
const collectionList = ref<any[]>([])
onMounted(() => {
  // Mock data
  collectionList.value = [
    { id: '1', productId: '1', name: '精选商品A', price: '99.00', originalPrice: '199.00', image: '/static/goods/1.jpg' },
    { id: '2', productId: '2', name: '精选商品B', price: '199.00', image: '/static/goods/2.jpg' }
  ]
})
const goDetail = (id: string) => { uni.navigateTo({ url: `/pages/goods/detail?id=${id}` }) }
const addToCart = async (item: any) => {
  try { await addCart({ productId: item.productId, quantity: 1 }); uni.showToast({ title: '已加入购物车', icon: 'success' }) } catch (e) { uni.showToast({ title: '添加失败', icon: 'none' }) }
}
const removeCollection = (item: any) => {
  uni.showModal({ title: '提示', content: '确定取消收藏？', success: (res) => { if (res.confirm) { collectionList.value = collectionList.value.filter(c => c.id !== item.id); uni.showToast({ title: '已取消', icon: 'success' }) } } })
}
const goShop = () => { uni.switchTab({ url: '/pages/index/index' }) }
</script>

<style lang="scss" scoped>
.collection-page { min-height: 100vh; background: #f5f5f5; padding: 20rpx; }
.collection-item { display: flex; background: #fff; border-radius: 12rpx; padding: 20rpx; margin-bottom: 20rpx; }
.goods-image { width: 200rpx; height: 200rpx; border-radius: 8rpx; margin-right: 20rpx; }
.goods-info { flex: 1; display: flex; flex-direction: column; justify-content: space-between; }
.name { font-size: 28rpx; color: #333; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.price-row { display: flex; align-items: baseline; gap: 12rpx; }
.price { font-size: 32rpx; color: #FF6B35; font-weight: bold; }
.original { font-size: 24rpx; color: #999; text-decoration: line-through; }
.actions { display: flex; gap: 16rpx; }
.btn { font-size: 24rpx; padding: 8rpx 20rpx; border-radius: 24rpx; }
.btn-cart { background: #FF6B35; color: #fff; }
.btn-remove { background: #f5f5f5; color: #666; }
.empty { display: flex; flex-direction: column; align-items: center; padding: 120rpx 0; }
.empty .iconfont { font-size: 120rpx; color: #ddd; }
.empty .text { font-size: 28rpx; color: #999; margin-top: 20rpx; }
.go-btn { margin-top: 30rpx; background: #FF6B35; color: #fff; padding: 16rpx 60rpx; border-radius: 32rpx; font-size: 28rpx; }
</style>
