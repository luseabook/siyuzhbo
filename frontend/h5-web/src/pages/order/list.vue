<template>
  <view class="order-list-page">
    <!-- 状态筛选Tab -->
    <view class="status-tabs">
      <view 
        v-for="tab in tabs" 
        :key="tab.value" 
        :class="['tab-item', { active: currentStatus === tab.value }]" 
        @click="changeStatus(tab.value)"
      >
        <text class="tab-text">{{ tab.label }}</text>
        <view class="tab-badge" v-if="tab.count && tab.count > 0">{{ tab.count > 99 ? '99+' : tab.count }}</view>
      </view>
    </view>

    <!-- 订单列表 -->
    <scroll-view 
      scroll-y 
      class="order-list" 
      @scrolltolower="loadMore"
      :refresher-enabled="true"
      :refresher-triggered="refreshing"
      @refresherrefresh="onRefresh"
    >
      <!-- 订单卡片 -->
      <view class="order-item" v-for="order in orderList" :key="order.id">
        <!-- 订单头部 -->
        <view class="order-header" @click="goDetail(order)">
          <view class="shop-info">
            <image v-if="order.shop_logo" :src="order.shop_logo" class="shop-logo" />
            <text class="shop-name">{{ order.shop_name || '店铺' }}</text>
          </view>
          <text :class="['order-status', `status-${order.status}`]">{{ statusText(order.status) }}</text>
        </view>

        <!-- 商品列表 -->
        <view class="goods-list" @click="goDetail(order)">
          <view class="goods-item" v-for="item in order.items" :key="item.id">
            <image :src="item.image" class="goods-image" mode="aspectFill" />
            <view class="goods-info">
              <text class="goods-name">{{ item.name }}</text>
              <text class="goods-spec" v-if="item.spec_text">{{ item.spec_text }}</text>
            </view>
            <view class="goods-right">
              <text class="goods-price">¥{{ formatPrice(item.price) }}</text>
              <text class="goods-quantity">x{{ item.quantity }}</text>
            </view>
          </view>
        </view>

        <!-- 订单底部 -->
        <view class="order-footer">
          <view class="order-summary">
            <text class="total-text">共{{ order.total_quantity || getTotalQuantity(order) }}件商品</text>
            <text class="total-amount">
              实付: <text class="price">¥{{ formatPrice(order.pay_amount) }}</text>
            </text>
          </view>
          
          <!-- 操作按钮 -->
          <view class="actions">
            <!-- 待付款状态 -->
            <template v-if="order.status === 'pending_pay'">
              <view class="action-btn" @click.stop="cancelOrder(order)">取消订单</view>
              <view class="action-btn primary" @click.stop="payOrder(order)">去支付</view>
            </template>
            
            <!-- 待发货状态 -->
            <template v-else-if="order.status === 'pending_ship'">
              <view class="action-btn" @click.stop="contactService(order)">联系客服</view>
              <view class="action-btn" @click.stop="remindShip(order)">提醒发货</view>
            </template>
            
            <!-- 待收货状态 -->
            <template v-else-if="order.status === 'shipped'">
              <view class="action-btn" @click.stop="viewLogistics(order)">查看物流</view>
              <view class="action-btn primary" @click.stop="confirmReceipt(order)">确认收货</view>
            </template>
            
            <!-- 已完成状态 -->
            <template v-else-if="order.status === 'completed'">
              <view class="action-btn" @click.stop="buyAgain(order)">再次购买</view>
              <view class="action-btn primary" v-if="!order.is_evaluated" @click.stop="goEvaluate(order)">去评价</view>
              <view class="action-btn" v-else @click.stop="viewEvaluation(order)">查看评价</view>
            </template>
            
            <!-- 已取消状态 -->
            <template v-else-if="order.status === 'cancelled'">
              <view class="action-btn" @click.stop="deleteOrder(order)">删除订单</view>
              <view class="action-btn primary" @click.stop="buyAgain(order)">再次购买</view>
            </template>
            
            <!-- 退款中状态 -->
            <template v-else-if="order.status === 'refunding'">
              <view class="action-btn" @click.stop="viewRefund(order)">查看退款</view>
            </template>
          </view>
        </view>
      </view>

      <!-- 加载状态 -->
      <view class="loading-tip" v-if="loading">
        <text class="loading-icon">⏳</text>
        <text>加载中...</text>
      </view>
      
      <!-- 没有更多 -->
      <view class="loading-tip" v-else-if="noMore && orderList.length > 0">
        <text>— 没有更多订单了 —</text>
      </view>
      
      <!-- 空状态 -->
      <view class="empty-state" v-else-if="!loading && orderList.length === 0">
        <view class="empty-icon">📦</view>
        <text class="empty-text">{{ emptyText }}</text>
        <view class="empty-btn" @click="goShopping">去逛逛</view>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { getOrderList, confirmOrder, cancelOrder as cancelOrderApi } from '../../api'

// 订单状态Tab配置
const tabs = ref([
  { label: '全部', value: '', count: 0 },
  { label: '待付款', value: 'pending_pay', count: 0 },
  { label: '待发货', value: 'pending_ship', count: 0 },
  { label: '待收货', value: 'shipped', count: 0 },
  { label: '已完成', value: 'completed', count: 0 }
])

// 状态
const currentStatus = ref('')
const orderList = ref<any[]>([])
const page = ref(1)
const pageSize = ref(10)
const loading = ref(false)
const noMore = ref(false)
const refreshing = ref(false)

// 状态文本映射
const statusTextMap: Record<string, string> = {
  pending_pay: '待付款',
  pending_ship: '待发货',
  shipped: '待收货',
  completed: '已完成',
  cancelled: '已取消',
  refunding: '退款中',
  refunded: '已退款'
}

// 空状态文本
const emptyText = computed(() => {
  const textMap: Record<string, string> = {
    '': '暂无订单',
    pending_pay: '暂无待付款订单',
    pending_ship: '暂无待发货订单',
    shipped: '暂无待收货订单',
    completed: '暂无已完成订单'
  }
  return textMap[currentStatus.value] || '暂无订单'
})

// 获取状态文本
const statusText = (status: string) => statusTextMap[status] || status

// 格式化价格
const formatPrice = (price: number | string) => {
  const num = typeof price === 'string' ? parseFloat(price) : price
  return num.toFixed(2)
}

// 计算商品总数量
const getTotalQuantity = (order: any) => {
  if (!order.items) return 0
  return order.items.reduce((sum: number, item: any) => sum + (item.quantity || 0), 0)
}

// 页面加载
onLoad((options: any) => {
  if (options?.status) {
    currentStatus.value = options.status
  }
})

// 页面显示时刷新
onShow(() => {
  fetchOrders(true)
})

// 获取订单列表
const fetchOrders = async (reset = false) => {
  if (loading.value) return
  
  if (reset) {
    page.value = 1
    noMore.value = false
    orderList.value = []
  }
  
  loading.value = true
  
  try {
    const params: any = {
      page: page.value,
      page_size: pageSize.value
    }
    
    if (currentStatus.value) {
      params.status = currentStatus.value
    }
    
    const res = await getOrderList(params)
    const list = res?.list || res?.data?.list || []
    
    if (reset) {
      orderList.value = list
    } else {
      orderList.value = [...orderList.value, ...list]
    }
    
    // 判断是否还有更多
    if (list.length < pageSize.value) {
      noMore.value = true
    } else {
      page.value++
    }
    
    // 更新Tab数量（如果返回了统计数据）
    if (res?.counts) {
      updateTabCounts(res.counts)
    }
  } catch (e) {
    console.error('获取订单列表失败:', e)
    uni.showToast({ title: '获取订单失败', icon: 'none' })
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

// 更新Tab数量
const updateTabCounts = (counts: Record<string, number>) => {
  tabs.value = tabs.value.map(tab => ({
    ...tab,
    count: counts[tab.value] || 0
  }))
}

// 切换状态
const changeStatus = (status: string) => {
  if (currentStatus.value === status) return
  currentStatus.value = status
  fetchOrders(true)
}

// 加载更多
const loadMore = () => {
  if (!noMore.value && !loading.value) {
    fetchOrders()
  }
}

// 下拉刷新
const onRefresh = () => {
  refreshing.value = true
  fetchOrders(true)
}

// 跳转订单详情
const goDetail = (order: any) => {
  uni.navigateTo({ url: `/pages/order/detail?id=${order.id}` })
}

// 去支付
const payOrder = (order: any) => {
  uni.navigateTo({ url: `/pages/order/pay?order_id=${order.id}` })
}

// 取消订单
const cancelOrder = (order: any) => {
  uni.showModal({
    title: '取消订单',
    content: '确定要取消该订单吗？',
    confirmText: '确定取消',
    confirmColor: '#ff4d4f',
    success: async (res) => {
      if (res.confirm) {
        try {
          uni.showLoading({ title: '取消中...' })
          await cancelOrderApi(order.id)
          uni.hideLoading()
          uni.showToast({ title: '订单已取消', icon: 'success' })
          // 刷新列表
          fetchOrders(true)
        } catch (e: any) {
          uni.hideLoading()
          uni.showToast({ 
            title: e?.message || '取消失败', 
            icon: 'none' 
          })
        }
      }
    }
  })
}

// 确认收货
const confirmReceipt = (order: any) => {
  uni.showModal({
    title: '确认收货',
    content: '请确认您已收到商品，确认后订单将完成',
    confirmText: '确认收货',
    confirmColor: '#ff4d4f',
    success: async (res) => {
      if (res.confirm) {
        try {
          uni.showLoading({ title: '确认中...' })
          await confirmOrder(order.id)
          uni.hideLoading()
          uni.showToast({ title: '确认收货成功', icon: 'success' })
          // 刷新列表
          fetchOrders(true)
        } catch (e: any) {
          uni.hideLoading()
          uni.showToast({ 
            title: e?.message || '确认失败', 
            icon: 'none' 
          })
        }
      }
    }
  })
}

// 查看物流
const viewLogistics = (order: any) => {
  uni.navigateTo({ url: `/pages/order/logistics?id=${order.id}` })
}

// 去评价
const goEvaluate = (order: any) => {
  uni.navigateTo({ url: `/pages/order/evaluate?id=${order.id}` })
}

// 查看评价
const viewEvaluation = (order: any) => {
  uni.navigateTo({ url: `/pages/order/evaluation?id=${order.id}` })
}

// 再次购买
const buyAgain = async (order: any) => {
  try {
    // 将订单商品加入购物车
    uni.showLoading({ title: '加载中...' })
    // TODO: 调用批量加入购物车API
    uni.hideLoading()
    uni.switchTab({ url: '/pages/cart/index' })
  } catch (e) {
    uni.hideLoading()
    uni.showToast({ title: '操作失败', icon: 'none' })
  }
}

// 删除订单
const deleteOrder = (order: any) => {
  uni.showModal({
    title: '删除订单',
    content: '确定要删除该订单吗？删除后无法恢复',
    confirmText: '确定删除',
    confirmColor: '#ff4d4f',
    success: async (res) => {
      if (res.confirm) {
        try {
          uni.showLoading({ title: '删除中...' })
          // TODO: 调用删除订单API
          uni.hideLoading()
          uni.showToast({ title: '订单已删除', icon: 'success' })
          fetchOrders(true)
        } catch (e) {
          uni.hideLoading()
          uni.showToast({ title: '删除失败', icon: 'none' })
        }
      }
    }
  })
}

// 联系客服
const contactService = (order: any) => {
  uni.showToast({ title: '客服功能开发中', icon: 'none' })
}

// 提醒发货
const remindShip = (order: any) => {
  uni.showToast({ title: '已提醒商家发货', icon: 'success' })
}

// 查看退款
const viewRefund = (order: any) => {
  uni.navigateTo({ url: `/pages/order/refund-detail?order_id=${order.id}` })
}

// 去逛逛
const goShopping = () => {
  uni.switchTab({ url: '/pages/index/index' })
}
</script>

<style scoped>
.order-list-page {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #f5f5f5;
}

/* 状态Tab */
.status-tabs {
  display: flex;
  background: #fff;
  padding: 24rpx 0;
  position: sticky;
  top: 0;
  z-index: 10;
  box-shadow: 0 2rpx 10rpx rgba(0, 0, 0, 0.05);
}

.tab-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  position: relative;
}

.tab-text {
  font-size: 28rpx;
  color: #666;
  transition: all 0.3s;
}

.tab-item.active .tab-text {
  color: #ff4d4f;
  font-weight: bold;
}

.tab-item.active::after {
  content: '';
  position: absolute;
  bottom: -12rpx;
  left: 50%;
  transform: translateX(-50%);
  width: 48rpx;
  height: 6rpx;
  background: #ff4d4f;
  border-radius: 3rpx;
}

.tab-badge {
  position: absolute;
  top: -8rpx;
  right: 20rpx;
  min-width: 32rpx;
  height: 32rpx;
  line-height: 32rpx;
  text-align: center;
  background: #ff4d4f;
  color: #fff;
  font-size: 20rpx;
  border-radius: 16rpx;
  padding: 0 8rpx;
}

/* 订单列表 */
.order-list {
  flex: 1;
  padding: 20rpx;
}

/* 订单卡片 */
.order-item {
  background: #fff;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
  overflow: hidden;
}

/* 订单头部 */
.order-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx;
  border-bottom: 1rpx solid #f5f5f5;
}

.shop-info {
  display: flex;
  align-items: center;
}

.shop-logo {
  width: 40rpx;
  height: 40rpx;
  border-radius: 4rpx;
  margin-right: 12rpx;
}

.shop-name {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
}

.order-status {
  font-size: 26rpx;
  font-weight: 500;
}

.status-pending_pay { color: #ff4d4f; }
.status-pending_ship { color: #faad14; }
.status-shipped { color: #1890ff; }
.status-completed { color: #52c41a; }
.status-cancelled { color: #999; }
.status-refunding { color: #ff7a45; }

/* 商品列表 */
.goods-list {
  padding: 20rpx 24rpx;
}

.goods-item {
  display: flex;
  margin-bottom: 20rpx;
}

.goods-item:last-child {
  margin-bottom: 0;
}

.goods-image {
  width: 160rpx;
  height: 160rpx;
  border-radius: 12rpx;
  background: #f5f5f5;
}

.goods-info {
  flex: 1;
  margin-left: 20rpx;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.goods-name {
  font-size: 28rpx;
  color: #333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.4;
}

.goods-spec {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
}

.goods-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  justify-content: space-between;
}

.goods-price {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
}

.goods-quantity {
  font-size: 24rpx;
  color: #999;
}

/* 订单底部 */
.order-footer {
  padding: 20rpx 24rpx;
  border-top: 1rpx solid #f5f5f5;
}

.order-summary {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20rpx;
}

.total-text {
  font-size: 24rpx;
  color: #999;
}

.total-amount {
  font-size: 26rpx;
  color: #666;
}

.total-amount .price {
  color: #ff4d4f;
  font-size: 32rpx;
  font-weight: bold;
}

/* 操作按钮 */
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 16rpx;
}

.action-btn {
  padding: 14rpx 28rpx;
  border: 1rpx solid #ddd;
  border-radius: 32rpx;
  font-size: 26rpx;
  color: #666;
  background: #fff;
}

.action-btn.primary {
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  color: #fff;
  border-color: transparent;
}

/* 加载状态 */
.loading-tip {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  color: #999;
  font-size: 26rpx;
}

.loading-icon {
  margin-right: 8rpx;
  animation: rotate 1s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* 空状态 */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 120rpx 40rpx;
}

.empty-icon {
  font-size: 120rpx;
  margin-bottom: 32rpx;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
  margin-bottom: 32rpx;
}

.empty-btn {
  padding: 20rpx 60rpx;
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  color: #fff;
  font-size: 28rpx;
  border-radius: 40rpx;
}
</style>
