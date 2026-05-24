<template>
  <view class="order-create-page">
    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <template v-else>
      <!-- 收货地址 -->
      <view class="address-section" @click="openAddressWindow">
        <view class="section-icon">📍</view>
        <view v-if="selectedAddress" class="address-info">
          <view class="address-top">
            <text class="name">{{ selectedAddress.name }}</text>
            <text class="phone">{{ selectedAddress.phone }}</text>
            <text class="default-tag" v-if="selectedAddress.isDefault">默认</text>
          </view>
          <text class="address-detail">{{ formatAddress(selectedAddress) }}</text>
        </view>
        <view v-else class="no-address">
          <text class="no-address-text">请选择收货地址</text>
          <text class="no-address-tip">添加收货地址后才能下单</text>
        </view>
        <text class="arrow">›</text>
      </view>

      <!-- 商品列表 -->
      <view class="goods-section">
        <view class="section-title">商品信息</view>
        <view class="goods-list">
          <view class="goods-item" v-for="item in orderItems" :key="item.id">
            <image :src="item.image || '/static/default-product.png'" class="goods-image" mode="aspectFill" />
            <view class="goods-info">
              <text class="goods-name">{{ item.name }}</text>
              <text class="goods-spec" v-if="item.spec_text">{{ item.spec_text }}</text>
              <view class="goods-bottom">
                <text class="goods-price">¥{{ formatPrice(item.price) }}</text>
                <text class="goods-quantity">x{{ item.quantity }}</text>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- 优惠券选择 -->
      <view class="coupon-section" @click="openCouponWindow">
        <view class="section-row">
          <text class="row-label">优惠券</text>
          <view class="row-value">
            <text v-if="selectedCoupon" class="coupon-selected">-¥{{ formatPrice(selectedCoupon.value ?? selectedCoupon.amount ?? 0) }}</text>
            <text v-else-if="availableCoupons.length > 0" class="coupon-available">{{ availableCoupons.length }}张可用</text>
            <text v-else class="coupon-none">暂无可用</text>
            <text class="arrow">›</text>
          </view>
        </view>
      </view>

      <!-- 订单信息 -->
      <view class="order-info-section">
        <view class="info-row">
          <text class="info-label">商品金额</text>
          <text class="info-value">¥{{ goodsAmount }}</text>
        </view>
        <view class="info-row">
          <text class="info-label">运费</text>
          <view class="info-value-wrap">
            <text v-if="freightCalculating" class="info-value calculating">计算中...</text>
            <text v-else-if="!freightInfo.canDeliver" class="info-value no-deliver">{{ freightInfo.noDeliverMsg || '不支持配送' }}</text>
            <text v-else-if="freightInfo.isFree" class="info-value free">免运费</text>
            <text v-else class="info-value">¥{{ formatPrice(freightInfo.freight) }}</text>
          </view>
        </view>
        <view class="info-row" v-if="freightInfo.isFree && freightInfo.freeReason">
          <text class="info-label"></text>
          <text class="info-value free-reason">{{ freightInfo.freeReason }}</text>
        </view>
        <!-- 促销优惠 -->
        <view class="info-row" v-if="promotionDiscount > 0">
          <text class="info-label">促销优惠</text>
          <text class="info-value discount">-¥{{ formatPrice(promotionDiscount) }}</text>
        </view>
        <view class="promotion-details" v-if="promotionResults.length > 0">
          <view class="promo-item" v-for="promo in promotionResults" :key="promo.rule_id">
            <text class="promo-name">{{ promo.promotion_name }}</text>
            <text class="promo-desc">{{ promo.description }}</text>
            <text class="promo-amount" v-if="promo.discount_amount > 0">-¥{{ formatPrice(promo.discount_amount) }}</text>
            <text class="promo-gift" v-if="promo.gift_product_name">赠{{ promo.gift_product_name }}×{{ promo.gift_quantity }}</text>
          </view>
        </view>
        <view class="info-row" v-if="discountAmount > 0">
          <text class="info-label">优惠券</text>
          <text class="info-value discount">-¥{{ formatPrice(discountAmount) }}</text>
        </view>
      </view>

      <!-- 买家留言 -->
      <view class="remark-section">
        <text class="remark-label">买家留言</text>
        <input class="remark-input" v-model="remark" placeholder="选填，请先和商家协商一致" maxlength="200" />
      </view>

      <!-- 底部结算栏 -->
      <view class="bottom-bar">
        <view class="total-info">
          <text class="total-label">合计：</text>
          <text class="total-price">¥{{ totalAmount }}</text>
          <text class="total-tip" v-if="discountAmount + promotionDiscount > 0">已优惠¥{{ formatPrice(discountAmount + promotionDiscount) }}</text>
        </view>
        <view class="submit-btn" :class="{ disabled: !canSubmit || submitting }" @click="submitOrder">
          {{ submitting ? '提交中...' : '提交订单' }}
        </view>
      </view>
    </template>

    <!-- 地址选择弹窗 -->
    <AddressWindow
      :show="showAddressWindow"
      :addresses="addressList"
      :selected="selectedAddress?.id"
      @close="showAddressWindow = false"
      @select="handleAddressSelect"
      @add="goAddAddress"
    />

    <!-- 优惠券选择弹窗 -->
    <CouponWindow
      :show="showCouponWindow"
      :coupons="formattedCoupons"
      :selected="selectedCoupon?.id"
      @close="showCouponWindow = false"
      @select="handleCouponSelect"
    />
  </view>
</template>


<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { createOrder, getAddressList, getProductDetail, getCart, calculateFreight } from '../../api'
import { getMyCoupons, getCouponsForOrder, type UserCoupon, type OrderCoupon } from '../../api/coupon'
import { calculateDiscount, type CalculateDiscountResult, type Promotion } from '../../api/promotion'
import { getCurrentPromoterSpid } from '../../utils/promoter'
import AddressWindow from '../../components/business/AddressWindow.vue'
import CouponWindow from '../../components/business/CouponWindow.vue'

// Types
interface Address {
  id: number | string
  name: string
  phone: string
  province: string
  city: string
  district: string
  detail: string
  isDefault: boolean
}

interface OrderItem {
  id: string
  product_id: string
  sku_id?: string
  name: string
  image: string
  price: number
  spec_text?: string
  quantity: number
  weight?: number
  freight_template_id?: string
}

interface Coupon {
  id: number | string
  name: string
  value?: number
  amount?: number
  minAmount: number
  expireTime?: string
  startTime?: string
  endTime?: string
  available?: boolean
}

interface FreightInfo {
  freight: number
  isFree: boolean
  freeReason: string
  canDeliver: boolean
  noDeliverMsg: string
}

// State
const loading = ref(true)
const submitting = ref(false)
const selectedAddress = ref<Address | null>(null)
const addressList = ref<Address[]>([])
const orderItems = ref<OrderItem[]>([])
const remark = ref('')
const productId = ref('')
const skuId = ref('')
const quantity = ref(1)
const cartIds = ref('')
const freightCalculating = ref(false)
const freightInfo = ref<FreightInfo>({
  freight: 0,
  isFree: false,
  freeReason: '',
  canDeliver: true,
  noDeliverMsg: ''
})

// Address window state
const showAddressWindow = ref(false)

// Coupon state
const showCouponWindow = ref(false)
const availableCoupons = ref<Coupon[]>([])
const selectedCoupon = ref<Coupon | null>(null)

// Promotion state
const promotionResults = ref<CalculateDiscountResult[]>([])
const promotionDiscount = ref(0)

// Computed
const goodsAmount = computed(() => {
  return orderItems.value.reduce((sum, item) => sum + item.price * item.quantity, 0).toFixed(2)
})

const totalQuantity = computed(() => {
  return orderItems.value.reduce((sum, item) => sum + item.quantity, 0)
})

const totalWeight = computed(() => {
  return orderItems.value.reduce((sum, item) => sum + (item.weight || 0) * item.quantity, 0)
})

const discountAmount = computed(() => {
  if (!selectedCoupon.value) return 0
  const goods = parseFloat(goodsAmount.value)
  const couponValue = selectedCoupon.value.value || selectedCoupon.value.amount || 0
  const minAmount = selectedCoupon.value.minAmount || 0
  if (goods >= minAmount) {
    return Math.min(couponValue, goods)
  }
  return 0
})

const totalAmount = computed(() => {
  const goods = parseFloat(goodsAmount.value)
  const freight = freightInfo.value.isFree ? 0 : freightInfo.value.freight
  const couponDisc = discountAmount.value
  const promoDisc = promotionDiscount.value
  return Math.max(0, goods + freight - couponDisc - promoDisc).toFixed(2)
})

const canSubmit = computed(() => {
  return selectedAddress.value && 
         orderItems.value.length > 0 && 
         freightInfo.value.canDeliver &&
         !freightCalculating.value
})

// Format coupons for CouponWindow component
const formattedCoupons = computed(() => {
  const goodsTotal = parseFloat(goodsAmount.value)
  return availableCoupons.value.map(c => ({
    id: c.id as number,
    name: c.name,
    value: c.value || c.amount || 0,
    minAmount: c.minAmount,
    expireTime: c.expireTime || `${c.startTime || ''} - ${c.endTime || ''}`,
    available: goodsTotal >= c.minAmount
  }))
})

// Methods
const formatPrice = (price: number | string) => {
  const num = typeof price === 'string' ? parseFloat(price) : price
  return isNaN(num) ? '0.00' : num.toFixed(2)
}

const formatAddress = (addr: Address) => {
  return `${addr.province}${addr.city}${addr.district}${addr.detail}`
}

// Load page data
onLoad(async (options: any) => {
  productId.value = options?.product_id || ''
  skuId.value = options?.sku_id || ''
  quantity.value = parseInt(options?.quantity) || 1
  cartIds.value = options?.cart_ids || ''
  await loadPageData()
})

// Handle address selection callback from address list page
onShow(() => {
  const pages = getCurrentPages()
  const currentPage = pages[pages.length - 1] as any
  if (currentPage.$vm?.selectedAddress) {
    handleAddressSelect(currentPage.$vm.selectedAddress)
    currentPage.$vm.selectedAddress = null
  }
})

// Watch for address changes to recalculate freight
watch(selectedAddress, () => {
  if (selectedAddress.value && orderItems.value.length > 0) {
    doCalculateFreight()
  }
})

// Watch for order items changes to recalculate freight and reload coupons
watch(orderItems, () => {
  if (selectedAddress.value && orderItems.value.length > 0) {
    doCalculateFreight()
  }
  // Reload coupons when order amount changes
  loadCoupons()
}, { deep: true })

const loadPageData = async () => {
  loading.value = true
  try {
    await Promise.all([loadAddress(), loadOrderItems(), loadCoupons()])
    // Calculate promotions after order items are loaded
    await calculatePromotions()
  } catch (e) {
    console.error('Failed to load page data:', e)
  } finally {
    loading.value = false
  }
}

const loadAddress = async () => {
  try {
    const res = await getAddressList()
    const list = res?.data || res?.list || res || []
    addressList.value = Array.isArray(list)
      ? list.map((addr) => ({ ...addr, isDefault: !!addr.isDefault }))
      : []
    // Select default address or first address
    selectedAddress.value = addressList.value.find((a: Address) => a.isDefault) || addressList.value[0] || null
  } catch (e) {
    console.error('Failed to load address:', e)
    addressList.value = []
  }
}

const loadOrderItems = async () => {
  try {
    if (cartIds.value) {
      const res = await getCart()
      const cartList = res?.list || res?.data || res || []
      const selectedIds = cartIds.value.split(',')
      orderItems.value = (Array.isArray(cartList) ? cartList : [])
        .filter((item: any) => selectedIds.includes(String(item.id)))
        .map((item: any) => ({
          id: String(item.id),
          product_id: String(item.product_id),
          sku_id: item.sku_id ? String(item.sku_id) : undefined,
          name: item.name || item.product_name || '',
          image: item.image || item.product_image || '',
          price: typeof item.price === 'string' ? parseFloat(item.price) : (item.price || 0),
          spec_text: item.spec_text || item.spec || '',
          quantity: item.quantity || 1,
          weight: item.weight || 0,
          freight_template_id: item.freight_template_id
        }))
    } else if (productId.value) {
      const res = await getProductDetail(productId.value)
      const product = res?.data || res
      let selectedSku = null
      let price = product.price
      let specText = ''
      let weight = product.weight || 0
      if (skuId.value && product.skus) {
        selectedSku = product.skus.find((s: any) => String(s.id) === skuId.value)
        if (selectedSku) {
          price = selectedSku.price
          weight = selectedSku.weight || weight
          specText = selectedSku.spec_text || selectedSku.specs?.map((s: any) => s.value).join(' ') || ''
        }
      }
      orderItems.value = [{
        id: productId.value,
        product_id: productId.value,
        sku_id: skuId.value || undefined,
        name: product.name || '',
        image: product.images?.[0] || product.image || '',
        price: typeof price === 'string' ? parseFloat(price) : (price || 0),
        spec_text: specText,
        quantity: quantity.value,
        weight: weight,
        freight_template_id: product.freight_template_id
      }]
    }
  } catch (e) {
    console.error('Failed to load order items:', e)
    uni.showToast({ title: '加载商品信息失败', icon: 'none' })
  }
}

const loadCoupons = async () => {
  try {
    // Use getCouponsForOrder API to get coupons available for this order amount
    const orderAmount = parseFloat(goodsAmount.value) || 0
    if (orderAmount > 0) {
      const coupons = await getCouponsForOrder(orderAmount)
      availableCoupons.value = Array.isArray(coupons) ? coupons.map((c: OrderCoupon) => ({
        id: c.id,
        name: c.name,
        value: c.value,
        amount: c.value,
        minAmount: c.min_price,
        expireTime: `${c.use_start_time} - ${c.use_end_time}`,
        available: c.available
      })) : []
    } else {
      // Fallback to getMyCoupons if order amount is not ready
      const res = await getMyCoupons({ status: 'unused' })
      const coupons = res?.list || []
      availableCoupons.value = Array.isArray(coupons) ? coupons.map((c: UserCoupon) => ({
        id: c.id,
        name: c.coupon_name,
        value: c.coupon_value,
        amount: c.coupon_value,
        minAmount: c.min_price,
        expireTime: `${c.use_start_time} - ${c.use_end_time}`,
        available: true
      })) : []
    }
    filterAvailableCoupons()
  } catch (e) {
    console.error('Failed to load coupons:', e)
    availableCoupons.value = []
  }
}

const filterAvailableCoupons = () => {
  const goodsTotal = parseFloat(goodsAmount.value)
  // Filter coupons that meet the minimum amount requirement
  availableCoupons.value = availableCoupons.value.filter((c: Coupon) => {
    const minAmount = c.minAmount || 0
    return goodsTotal >= minAmount
  })
  // If selected coupon is no longer available, clear it
  if (selectedCoupon.value) {
    const stillAvailable = availableCoupons.value.some(c => c.id === selectedCoupon.value?.id)
    if (!stillAvailable) {
      selectedCoupon.value = null
    }
  }
}

const calculatePromotions = async () => {
  try {
    if (orderItems.value.length === 0) {
      promotionResults.value = []
      promotionDiscount.value = 0
      return
    }

    const productIds = orderItems.value.map(item => item.product_id)
    const categoryIds: string[] = [] // Would need to get from product data
    const orderAmount = parseFloat(goodsAmount.value)
    const itemCount = orderItems.value.reduce((sum, item) => sum + item.quantity, 0)

    const result = await calculateDiscount({
      order_amount: orderAmount,
      item_count: itemCount,
      product_ids: productIds,
      category_ids: categoryIds
    })

    if (result && result.promotions) {
      promotionResults.value = result.promotions
      promotionDiscount.value = result.total_discount || 0
    } else {
      promotionResults.value = []
      promotionDiscount.value = 0
    }
  } catch (e) {
    console.error('Failed to calculate promotions:', e)
    promotionResults.value = []
    promotionDiscount.value = 0
  }
}

const doCalculateFreight = async () => {
  if (!selectedAddress.value || orderItems.value.length === 0) {
    freightInfo.value = {
      freight: 0,
      isFree: false,
      freeReason: '',
      canDeliver: true,
      noDeliverMsg: ''
    }
    return
  }

  freightCalculating.value = true
  try {
    // Get freight template ID from first item (assuming same template for all items)
    const templateId = orderItems.value[0]?.freight_template_id

    if (templateId) {
      // Call backend API to calculate freight
      const res = await calculateFreight({
        template_id: templateId,
        province: selectedAddress.value.province,
        city: selectedAddress.value.city,
        quantity: totalQuantity.value,
        weight: totalWeight.value,
        amount: parseFloat(goodsAmount.value)
      })

      freightInfo.value = {
        freight: res?.freight || 0,
        isFree: res?.is_free || false,
        freeReason: res?.free_reason || '',
        canDeliver: res?.can_deliver !== false,
        noDeliverMsg: res?.no_deliver_msg || ''
      }
    } else {
      // Fallback: simple freight calculation if no template
      const goodsTotal = parseFloat(goodsAmount.value)
      freightInfo.value = {
        freight: goodsTotal >= 99 ? 0 : 10,
        isFree: goodsTotal >= 99,
        freeReason: goodsTotal >= 99 ? '满99元免运费' : '',
        canDeliver: true,
        noDeliverMsg: ''
      }
    }
  } catch (e) {
    console.error('Failed to calculate freight:', e)
    // Fallback to simple calculation on error
    const goodsTotal = parseFloat(goodsAmount.value)
    freightInfo.value = {
      freight: goodsTotal >= 99 ? 0 : 10,
      isFree: goodsTotal >= 99,
      freeReason: goodsTotal >= 99 ? '满99元免运费' : '',
      canDeliver: true,
      noDeliverMsg: ''
    }
  } finally {
    freightCalculating.value = false
  }
}

// Address window handlers
const openAddressWindow = () => {
  if (addressList.value.length === 0) {
    // If no addresses, go to add address page
    goAddAddress()
  } else {
    showAddressWindow.value = true
  }
}

const handleAddressSelect = (address: Address) => {
  selectedAddress.value = address
  showAddressWindow.value = false
}

const goAddAddress = () => {
  showAddressWindow.value = false
  uni.navigateTo({ url: '/pages/users/address/edit' })
}

// Coupon window handlers
const openCouponWindow = () => {
  if (availableCoupons.value.length === 0) {
    uni.showToast({ title: '暂无可用优惠券', icon: 'none' })
    return
  }
  showCouponWindow.value = true
}

const handleCouponSelect = (coupon: any) => {
  if (coupon) {
    // Find the original coupon from availableCoupons
    const originalCoupon = availableCoupons.value.find(c => c.id === coupon.id)
    selectedCoupon.value = originalCoupon || coupon
  } else {
    selectedCoupon.value = null
  }
  showCouponWindow.value = false
}

const submitOrder = async () => {
  if (!canSubmit.value || submitting.value) return
  
  if (!selectedAddress.value) {
    uni.showToast({ title: '请选择收货地址', icon: 'none' })
    return
  }
  if (orderItems.value.length === 0) {
    uni.showToast({ title: '请选择商品', icon: 'none' })
    return
  }
  if (!freightInfo.value.canDeliver) {
    uni.showToast({ title: freightInfo.value.noDeliverMsg || '该地区暂不支持配送', icon: 'none' })
    return
  }

  submitting.value = true
  try {
    const orderData: any = {
      address_id: selectedAddress.value.id,
      remark: remark.value,
      promoter_spid: getCurrentPromoterSpid(),
      freight: freightInfo.value.isFree ? 0 : freightInfo.value.freight
    }
    
    if (selectedCoupon.value) {
      orderData.coupon_id = selectedCoupon.value.id
    }
    
    if (cartIds.value) {
      orderData.cart_ids = cartIds.value.split(',')
    } else {
      orderData.items = [{
        product_id: productId.value,
        sku_id: skuId.value || undefined,
        quantity: quantity.value
      }]
    }
    
    const res = await createOrder(orderData)
    const orderId = res?.id || res?.order_id || res?.data?.id
    
    if (orderId) {
      uni.redirectTo({ url: `/pages/order/pay?order_id=${orderId}` })
    } else {
      throw new Error('Order creation failed')
    }
  } catch (e: any) {
    console.error('Create order error:', e)
    uni.showToast({ title: e?.message || '订单创建失败，请重试', icon: 'none' })
  } finally {
    submitting.value = false
  }
}
</script>


<style scoped>
.order-create-page { min-height: 100vh; background: #f5f5f5; padding-bottom: 140rpx; }
.loading-container { display: flex; flex-direction: column; align-items: center; justify-content: center; padding-top: 300rpx; }
.loading-spinner { width: 60rpx; height: 60rpx; border: 4rpx solid #f0f0f0; border-top-color: #ff6b35; border-radius: 50%; animation: spin 0.8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
.loading-text { color: #999; font-size: 28rpx; margin-top: 20rpx; }

.address-section { background: #fff; padding: 24rpx; display: flex; align-items: center; margin-bottom: 20rpx; }
.section-icon { font-size: 40rpx; margin-right: 20rpx; }
.address-info { flex: 1; }
.address-top { display: flex; align-items: center; margin-bottom: 8rpx; }
.name { font-size: 32rpx; font-weight: bold; color: #333; margin-right: 20rpx; }
.phone { font-size: 28rpx; color: #666; }
.default-tag { font-size: 22rpx; color: #ff6b35; border: 1rpx solid #ff6b35; padding: 2rpx 10rpx; border-radius: 4rpx; margin-left: 16rpx; }
.address-detail { font-size: 26rpx; color: #666; line-height: 1.5; }
.no-address { flex: 1; }
.no-address-text { font-size: 30rpx; color: #333; display: block; }
.no-address-tip { font-size: 24rpx; color: #999; margin-top: 8rpx; display: block; }
.arrow { color: #ccc; font-size: 36rpx; margin-left: 16rpx; }

.goods-section { background: #fff; padding: 24rpx; margin-bottom: 20rpx; }
.section-title { font-size: 28rpx; color: #333; font-weight: bold; margin-bottom: 20rpx; }
.goods-item { display: flex; padding: 16rpx 0; border-bottom: 1rpx solid #f5f5f5; }
.goods-item:last-child { border-bottom: none; }
.goods-image { width: 160rpx; height: 160rpx; border-radius: 8rpx; background: #f5f5f5; flex-shrink: 0; }
.goods-info { flex: 1; margin-left: 20rpx; display: flex; flex-direction: column; }
.goods-name { font-size: 28rpx; color: #333; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; line-height: 1.4; }
.goods-spec { font-size: 24rpx; color: #999; margin-top: 8rpx; }
.goods-bottom { display: flex; justify-content: space-between; align-items: center; margin-top: auto; }
.goods-price { font-size: 30rpx; color: #ff4d4f; font-weight: bold; }
.goods-quantity { font-size: 26rpx; color: #999; }

.coupon-section { background: #fff; padding: 24rpx; margin-bottom: 20rpx; }
.section-row { display: flex; justify-content: space-between; align-items: center; }
.row-label { font-size: 28rpx; color: #333; }
.row-value { display: flex; align-items: center; }
.coupon-selected { font-size: 28rpx; color: #ff4d4f; font-weight: bold; }
.coupon-available { font-size: 28rpx; color: #ff6b35; }
.coupon-none { font-size: 28rpx; color: #999; }

.order-info-section { background: #fff; padding: 24rpx; margin-bottom: 20rpx; }
.info-row { display: flex; justify-content: space-between; align-items: center; padding: 12rpx 0; }
.info-label { font-size: 28rpx; color: #666; }
.info-value-wrap { display: flex; align-items: center; }
.info-value { font-size: 28rpx; color: #333; }
.info-value.free { color: #52c41a; }
.info-value.discount { color: #ff4d4f; }
.info-value.calculating { color: #999; font-size: 24rpx; }
.info-value.no-deliver { color: #ff4d4f; font-size: 24rpx; }
.info-value.free-reason { font-size: 22rpx; color: #52c41a; }

.promotion-details { padding: 12rpx 0; border-top: 1rpx dashed #f0f0f0; margin-top: 8rpx; }
.promo-item { display: flex; align-items: center; flex-wrap: wrap; padding: 8rpx 0; gap: 12rpx; }
.promo-name { font-size: 24rpx; color: #ff6b35; background: #fff5f0; padding: 4rpx 12rpx; border-radius: 4rpx; }
.promo-desc { font-size: 24rpx; color: #666; flex: 1; }
.promo-amount { font-size: 26rpx; color: #ff4d4f; font-weight: 500; }
.promo-gift { font-size: 24rpx; color: #52c41a; }

.remark-section { background: #fff; padding: 24rpx; display: flex; align-items: center; margin-bottom: 20rpx; }
.remark-label { font-size: 28rpx; color: #333; margin-right: 20rpx; flex-shrink: 0; }
.remark-input { flex: 1; font-size: 26rpx; color: #333; }

.bottom-bar { position: fixed; bottom: 0; left: 0; right: 0; background: #fff; display: flex; align-items: center; justify-content: flex-end; padding: 20rpx 24rpx; border-top: 1rpx solid #eee; padding-bottom: calc(20rpx + env(safe-area-inset-bottom)); z-index: 100; }
.total-info { flex: 1; display: flex; align-items: baseline; flex-wrap: wrap; }
.total-label { font-size: 28rpx; color: #333; }
.total-price { font-size: 40rpx; color: #ff4d4f; font-weight: bold; }
.total-tip { font-size: 22rpx; color: #ff6b35; margin-left: 12rpx; }
.submit-btn { background: linear-gradient(135deg, #ff6b35, #ff8f5a); color: #fff; padding: 20rpx 60rpx; border-radius: 40rpx; font-size: 30rpx; font-weight: 500; }
.submit-btn.disabled { background: #ccc; }
</style>
