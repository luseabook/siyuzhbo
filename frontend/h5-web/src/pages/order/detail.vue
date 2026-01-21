<template>
  <view class="order-detail">
    <!-- 订单状态 -->
    <view class="status-card" :class="'status-' + order.status">
      <view class="status-icon">
        <text class="iconfont" :class="statusIcon"></text>
      </view>
      <view class="status-info">
        <text class="status-text">{{ statusText }}</text>
        <text class="status-desc">{{ statusDesc }}</text>
      </view>
    </view>

    <!-- 收货地址 -->
    <view class="address-card">
      <view class="address-icon">
        <text class="iconfont icon-location"></text>
      </view>
      <view class="address-info">
        <view class="contact">
          <text class="name">{{ order.address?.name }}</text>
          <text class="phone">{{ order.address?.phone }}</text>
        </view>
        <text class="detail">{{ order.address?.province }}{{ order.address?.city }}{{ order.address?.district }}{{ order.address?.detail }}</text>
      </view>
    </view>

    <!-- 商品列表 -->
    <view class="goods-card">
      <view class="goods-item" v-for="item in order.items" :key="item.id">
        <image :src="item.image" class="goods-image" mode="aspectFill" />
        <view class="goods-info">
          <text class="goods-name">{{ item.name }}</text>
          <text class="goods-spec">{{ item.spec }}</text>
          <view class="goods-price">
            <text class="price">¥{{ item.price }}</text>
            <text class="quantity">x{{ item.quantity }}</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 订单信息 -->
    <view class="info-card">
      <view class="info-item">
        <text class="label">订单编号</text>
        <view class="value">
          <text>{{ order.orderNo }}</text>
          <text class="copy-btn" @click="copyOrderNo">复制</text>
        </view>
      </view>
      <view class="info-item">
        <text class="label">下单时间</text>
        <text class="value">{{ order.createdAt }}</text>
      </view>
      <view class="info-item" v-if="order.payTime">
        <text class="label">支付时间</text>
        <text class="value">{{ order.payTime }}</text>
      </view>
      <view class="info-item" v-if="order.shipTime">
        <text class="label">发货时间</text>
        <text class="value">{{ order.shipTime }}</text>
      </view>
    </view>

    <!-- 金额明细 -->
    <view class="amount-card">
      <view class="amount-item">
        <text class="label">商品金额</text>
        <text class="value">¥{{ order.goodsAmount }}</text>
      </view>
      <view class="amount-item">
        <text class="label">运费</text>
        <text class="value">¥{{ order.freight }}</text>
      </view>
      <view class="amount-item" v-if="order.discount > 0">
        <text class="label">优惠</text>
        <text class="value discount">-¥{{ order.discount }}</text>
      </view>
      <view class="amount-total">
        <text class="label">实付金额</text>
        <text class="value">¥{{ order.payAmount }}</text>
      </view>
    </view>

    <!-- 底部操作 -->
    <view class="bottom-bar" v-if="showActions">
      <view class="actions">
        <!-- 待付款状态 -->
        <template v-if="order.status === 'pending' || order.status === 'pending_pay'">
          <button class="btn btn-default" @click="cancelOrder">取消订单</button>
          <button class="btn btn-primary" @click="payOrder">立即支付</button>
        </template>
        
        <!-- 待发货状态 -->
        <template v-else-if="order.status === 'paid' || order.status === 'pending_ship'">
          <button class="btn btn-default" @click="contactService">联系客服</button>
        </template>
        
        <!-- 待收货状态 -->
        <template v-else-if="order.status === 'shipped'">
          <button class="btn btn-default" @click="viewLogistics">查看物流</button>
          <button class="btn btn-primary" @click="confirmReceipt">确认收货</button>
        </template>
        
        <!-- 已完成状态 -->
        <template v-else-if="order.status === 'completed'">
          <button class="btn btn-default" @click="applyRefund">申请售后</button>
          <button class="btn btn-primary" v-if="!order.is_evaluated" @click="goEvaluate">去评价</button>
          <button class="btn btn-default" v-else @click="viewEvaluation">查看评价</button>
        </template>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getOrderDetail, confirmOrder, cancelOrder as cancelOrderApi } from '../../api'

const orderId = ref('')
const order = ref<any>({})

const statusMap: Record<string, { text: string; desc: string; icon: string }> = {
  pending: { text: '待付款', desc: '请在30分钟内完成支付', icon: 'icon-clock' },
  pending_pay: { text: '待付款', desc: '请在30分钟内完成支付', icon: 'icon-clock' },
  paid: { text: '待发货', desc: '商家正在准备发货', icon: 'icon-package' },
  pending_ship: { text: '待发货', desc: '商家正在准备发货', icon: 'icon-package' },
  shipped: { text: '待收货', desc: '商品已发出，请注意查收', icon: 'icon-truck' },
  completed: { text: '已完成', desc: '订单已完成，感谢您的购买', icon: 'icon-check' },
  cancelled: { text: '已取消', desc: '订单已取消', icon: 'icon-close' },
  refunding: { text: '退款中', desc: '退款申请处理中', icon: 'icon-refund' }
}

const statusText = computed(() => statusMap[order.value.status]?.text || '')
const statusDesc = computed(() => statusMap[order.value.status]?.desc || '')
const statusIcon = computed(() => statusMap[order.value.status]?.icon || '')
const showActions = computed(() => ['pending', 'pending_pay', 'paid', 'pending_ship', 'shipped', 'completed'].includes(order.value.status))

onLoad((options: any) => {
  if (options?.id) {
    orderId.value = options.id
    loadOrder()
  }
})

const loadOrder = async () => {
  try {
    const res = await getOrderDetail(orderId.value)
    order.value = res?.data || res
  } catch (e) {
    console.error('加载订单详情失败:', e)
    uni.showToast({ title: '加载失败', icon: 'none' })
  }
}

const copyOrderNo = () => {
  uni.setClipboardData({ 
    data: order.value.orderNo || order.value.order_no,
    success: () => {
      uni.showToast({ title: '复制成功', icon: 'success' })
    }
  })
}

const cancelOrder = () => {
  uni.showModal({
    title: '取消订单',
    content: '确定要取消该订单吗？',
    confirmText: '确定取消',
    confirmColor: '#ff4d4f',
    success: async (res) => {
      if (res.confirm) {
        try {
          uni.showLoading({ title: '取消中...' })
          await cancelOrderApi(orderId.value)
          uni.hideLoading()
          uni.showToast({ title: '订单已取消', icon: 'success' })
          loadOrder()
        } catch (e: any) {
          uni.hideLoading()
          uni.showToast({ title: e?.message || '取消失败', icon: 'none' })
        }
      }
    }
  })
}

const payOrder = () => {
  uni.navigateTo({ url: `/pages/order/pay?order_id=${orderId.value}` })
}

const contactService = () => {
  uni.showToast({ title: '客服功能开发中', icon: 'none' })
}

const viewLogistics = () => {
  uni.showToast({ title: '物流查询开发中', icon: 'none' })
}

const confirmReceipt = async () => {
  uni.showModal({
    title: '确认收货',
    content: '请确认您已收到商品，确认后订单将完成',
    confirmText: '确认收货',
    confirmColor: '#ff4d4f',
    success: async (res) => {
      if (res.confirm) {
        try {
          uni.showLoading({ title: '确认中...' })
          await confirmOrder(orderId.value)
          uni.hideLoading()
          uni.showToast({ title: '确认收货成功', icon: 'success' })
          loadOrder()
        } catch (e: any) {
          uni.hideLoading()
          uni.showToast({ title: e?.message || '确认失败', icon: 'none' })
        }
      }
    }
  })
}

const applyRefund = () => {
  uni.navigateTo({ url: `/pages/order/refund?id=${orderId.value}` })
}

const goEvaluate = () => {
  uni.navigateTo({ url: `/pages/order/evaluate?id=${orderId.value}` })
}

const viewEvaluation = () => {
  uni.navigateTo({ url: `/pages/order/evaluation?id=${orderId.value}` })
}
</script>

<style lang="scss" scoped>
.order-detail { padding-bottom: 120rpx; background: #f5f5f5; min-height: 100vh; }
.status-card { display: flex; align-items: center; padding: 40rpx 30rpx; background: linear-gradient(135deg, #FF6B35, #FF8F5E); color: #fff; }
.status-icon { width: 80rpx; height: 80rpx; border-radius: 50%; background: rgba(255,255,255,0.2); display: flex; align-items: center; justify-content: center; margin-right: 24rpx; }
.status-icon .iconfont { font-size: 40rpx; }
.status-text { font-size: 36rpx; font-weight: bold; }
.status-desc { font-size: 24rpx; opacity: 0.8; margin-top: 8rpx; }
.address-card, .goods-card, .info-card, .amount-card { margin: 20rpx; background: #fff; border-radius: 16rpx; padding: 24rpx; }
.address-card { display: flex; }
.address-icon { width: 60rpx; color: #FF6B35; }
.contact { margin-bottom: 8rpx; }
.contact .name { font-weight: bold; margin-right: 20rpx; }
.contact .phone { color: #666; }
.address-info .detail { font-size: 26rpx; color: #666; }
.goods-item { display: flex; padding: 20rpx 0; border-bottom: 1rpx solid #f0f0f0; }
.goods-item:last-child { border-bottom: none; }
.goods-image { width: 160rpx; height: 160rpx; border-radius: 8rpx; margin-right: 20rpx; }
.goods-info { flex: 1; display: flex; flex-direction: column; justify-content: space-between; }
.goods-name { font-size: 28rpx; color: #333; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.goods-spec { font-size: 24rpx; color: #999; }
.goods-price { display: flex; justify-content: space-between; align-items: center; }
.goods-price .price { color: #FF6B35; font-weight: bold; }
.goods-price .quantity { color: #999; }
.info-item { display: flex; justify-content: space-between; padding: 16rpx 0; font-size: 26rpx; }
.info-item .label { color: #999; }
.info-item .value { color: #333; display: flex; align-items: center; }
.copy-btn { color: #FF6B35; margin-left: 16rpx; font-size: 24rpx; }
.amount-item { display: flex; justify-content: space-between; padding: 12rpx 0; font-size: 26rpx; }
.amount-item .label { color: #666; }
.amount-item .discount { color: #FF6B35; }
.amount-total { display: flex; justify-content: space-between; padding-top: 20rpx; margin-top: 12rpx; border-top: 1rpx solid #f0f0f0; }
.amount-total .value { color: #FF6B35; font-size: 36rpx; font-weight: bold; }
.bottom-bar { position: fixed; bottom: 0; left: 0; right: 0; background: #fff; padding: 20rpx 30rpx; box-shadow: 0 -2rpx 10rpx rgba(0,0,0,0.05); }
.actions { display: flex; justify-content: flex-end; gap: 20rpx; }
.btn { padding: 16rpx 32rpx; border-radius: 32rpx; font-size: 28rpx; }
.btn-default { background: #fff; border: 1rpx solid #ddd; color: #666; }
.btn-primary { background: #FF6B35; color: #fff; border: none; }
</style>
