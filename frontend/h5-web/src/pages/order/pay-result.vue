<template>
  <view class="pay-result">
    <view class="result-card" :class="success ? 'success' : 'fail'">
      <view class="icon-wrap">
        <text class="iconfont" :class="success ? 'icon-check-circle' : 'icon-close-circle'"></text>
      </view>
      <text class="title">{{ success ? '支付成功' : '支付失败' }}</text>
      <text class="amount" v-if="success">¥{{ amount }}</text>
      <text class="desc">{{ success ? '感谢您的购买' : '请重新支付或联系客服' }}</text>
    </view>

    <view class="order-info" v-if="success">
      <view class="info-item">
        <text class="label">订单编号</text>
        <text class="value">{{ orderNo }}</text>
      </view>
      <view class="info-item">
        <text class="label">支付方式</text>
        <text class="value">微信支付</text>
      </view>
      <view class="info-item">
        <text class="label">支付时间</text>
        <text class="value">{{ payTime }}</text>
      </view>
    </view>

    <view class="actions">
      <button class="btn btn-primary" @click="viewOrder">查看订单</button>
      <button class="btn btn-default" @click="goHome">返回首页</button>
      <button class="btn btn-default" v-if="!success" @click="repay">重新支付</button>
    </view>

    <view class="recommend" v-if="success">
      <view class="section-title">猜你喜欢</view>
      <view class="goods-list">
        <view class="goods-item" v-for="item in recommendList" :key="item.id" @click="goDetail(item.id)">
          <image :src="item.image" class="goods-image" mode="aspectFill" />
          <text class="goods-name">{{ item.name }}</text>
          <text class="goods-price">¥{{ item.price }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getProductList } from '../../api'

const success = ref(true)
const amount = ref('0.00')
const orderNo = ref('')
const orderId = ref('')
const payTime = ref('')
const recommendList = ref<any[]>([])

onMounted(() => {
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1] as any
  const options = currentPage.options || {}
  
  success.value = options.status === 'success'
  amount.value = options.amount || '0.00'
  orderNo.value = options.orderNo || ''
  orderId.value = options.orderId || ''
  payTime.value = new Date().toLocaleString()
  
  if (success.value) {
    loadRecommend()
  }
})

const loadRecommend = async () => {
  try {
    const res = await getProductList({ page: 1, pageSize: 4 })
    recommendList.value = res.data?.list || []
  } catch (e) {
    console.error(e)
  }
}

const viewOrder = () => {
  uni.redirectTo({ url: `/pages/order/detail?id=${orderId.value}` })
}

const goHome = () => {
  uni.switchTab({ url: '/pages/index/index' })
}

const repay = () => {
  uni.navigateBack()
}

const goDetail = (id: string) => {
  uni.navigateTo({ url: `/pages/goods/detail?id=${id}` })
}
</script>

<style lang="scss" scoped>
.pay-result { min-height: 100vh; background: #f5f5f5; }
.result-card { display: flex; flex-direction: column; align-items: center; padding: 60rpx 30rpx; background: #fff; }
.result-card.success .icon-wrap { background: #52c41a; }
.result-card.fail .icon-wrap { background: #ff4d4f; }
.icon-wrap { width: 120rpx; height: 120rpx; border-radius: 50%; display: flex; align-items: center; justify-content: center; margin-bottom: 30rpx; }
.icon-wrap .iconfont { font-size: 60rpx; color: #fff; }
.title { font-size: 36rpx; font-weight: bold; color: #333; margin-bottom: 16rpx; }
.amount { font-size: 48rpx; font-weight: bold; color: #FF6B35; margin-bottom: 16rpx; }
.desc { font-size: 26rpx; color: #999; }
.order-info { margin: 20rpx; background: #fff; border-radius: 16rpx; padding: 24rpx; }
.info-item { display: flex; justify-content: space-between; padding: 16rpx 0; font-size: 26rpx; }
.info-item .label { color: #999; }
.info-item .value { color: #333; }
.actions { padding: 40rpx 30rpx; display: flex; flex-direction: column; gap: 20rpx; }
.btn { width: 100%; height: 88rpx; border-radius: 44rpx; font-size: 32rpx; display: flex; align-items: center; justify-content: center; }
.btn-primary { background: #FF6B35; color: #fff; border: none; }
.btn-default { background: #fff; border: 1rpx solid #ddd; color: #666; }
.recommend { margin: 20rpx; background: #fff; border-radius: 16rpx; padding: 24rpx; }
.section-title { font-size: 30rpx; font-weight: bold; color: #333; margin-bottom: 24rpx; }
.goods-list { display: flex; flex-wrap: wrap; gap: 20rpx; }
.goods-item { width: calc(50% - 10rpx); }
.goods-image { width: 100%; height: 280rpx; border-radius: 8rpx; }
.goods-name { font-size: 26rpx; color: #333; margin-top: 12rpx; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.goods-price { font-size: 28rpx; color: #FF6B35; font-weight: bold; margin-top: 8rpx; }
</style>
