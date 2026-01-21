<template>
  <view class="cart-page">
    <!-- Loading State -->
    <view v-if="loading" class="loading-container">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Empty State -->
    <view v-else-if="cartList.length === 0" class="empty">
      <view class="empty-icon">🛒</view>
      <text class="empty-text">购物车是空的</text>
      <text class="empty-tip">快去挑选心仪的商品吧</text>
      <view class="go-shop" @click="goShop">去逛逛</view>
    </view>

    <!-- Cart Content -->
    <template v-else>
      <!-- Invalid Items Section -->
      <view v-if="invalidItems.length > 0" class="invalid-section">
        <view class="invalid-header">
          <text class="invalid-title">失效商品 ({{ invalidItems.length }})</text>
          <text class="clear-invalid" @click="clearInvalidItems">清空</text>
        </view>
        <view class="invalid-list">
          <view class="cart-item invalid" v-for="item in invalidItems" :key="item.id">
            <view class="checkbox disabled">✓</view>
            <image :src="item.image || '/static/default-product.png'" class="item-image" mode="aspectFill" />
            <view class="item-info">
              <text class="item-name">{{ item.name }}</text>
              <text class="item-spec">{{ item.spec_text || item.spec || '默认规格' }}</text>
              <view class="item-bottom">
                <text class="invalid-tag">已失效</text>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- Valid Items Section -->
      <view class="cart-list">
        <view 
          class="cart-item-wrapper" 
          v-for="item in validItems" 
          :key="item.id"
        >
          <view class="cart-item" @touchstart="onTouchStart" @touchmove="onTouchMove($event, item)" @touchend="onTouchEnd(item)">
            <view 
              class="checkbox" 
              :class="{ checked: item.selected }" 
              @click.stop="toggleCheck(item)"
            >
              <text v-if="item.selected">✓</text>
            </view>
            <image 
              :src="item.image || '/static/default-product.png'" 
              class="item-image" 
              mode="aspectFill"
              @click="goProduct(item)" 
            />
            <view class="item-info" @click="goProduct(item)">
              <text class="item-name">{{ item.name }}</text>
              <text class="item-spec">{{ item.spec_text || item.spec || '默认规格' }}</text>
              <view class="item-bottom">
                <text class="item-price">¥{{ formatPrice(item.price) }}</text>
                <view class="quantity-control" @click.stop>
                  <view 
                    class="qty-btn minus" 
                    :class="{ disabled: item.quantity <= 1 }" 
                    @click="changeQuantity(item, -1)"
                  >-</view>
                  <input 
                    type="number" 
                    class="qty-input" 
                    :value="item.quantity" 
                    @blur="onQuantityInput(item, $event)"
                  />
                  <view 
                    class="qty-btn plus" 
                    :class="{ disabled: item.quantity >= item.stock }" 
                    @click="changeQuantity(item, 1)"
                  >+</view>
                </view>
              </view>
              <!-- Stock Warning -->
              <text v-if="item.stock <= 5 && item.stock > 0" class="stock-warning">
                仅剩{{ item.stock }}件
              </text>
            </view>
          </view>
          <!-- Swipe Delete Button -->
          <view class="swipe-delete" :class="{ show: item.showDelete }" @click="removeItem(item)">
            删除
          </view>
        </view>
      </view>

      <!-- Cart Footer -->
      <view class="cart-footer">
        <view class="footer-left">
          <view class="select-all" @click="toggleSelectAll">
            <view class="checkbox" :class="{ checked: isAllChecked }">
              <text v-if="isAllChecked">✓</text>
            </view>
            <text>全选</text>
          </view>
          <text v-if="isEditMode" class="batch-delete" @click="batchDelete">删除</text>
        </view>
        <view class="footer-right">
          <view class="total-info" v-if="!isEditMode">
            <text class="total-label">合计:</text>
            <text class="total-price">¥{{ totalPrice }}</text>
          </view>
          <view 
            class="checkout-btn" 
            :class="{ disabled: checkedCount === 0 }"
            @click="isEditMode ? toggleEditMode() : checkout()"
          >
            {{ isEditMode ? '完成' : `结算(${checkedCount})` }}
          </view>
        </view>
      </view>

      <!-- Edit Mode Toggle -->
      <view class="edit-toggle" @click="toggleEditMode">
        {{ isEditMode ? '完成' : '管理' }}
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { getCart, updateCartItem, removeCartItem, selectAllCartItems } from '../../api'

// Types
interface CartItem {
  id: string
  product_id: string
  sku_id?: string
  name: string
  image: string
  price: number | string
  spec?: string
  spec_text?: string
  quantity: number
  selected: boolean
  stock: number
  showDelete?: boolean
}

// State
const loading = ref(true)
const cartList = ref<CartItem[]>([])
const isEditMode = ref(false)
const touchStartX = ref(0)

// Computed
const validItems = computed(() => cartList.value.filter(item => item.stock > 0))
const invalidItems = computed(() => cartList.value.filter(item => item.stock <= 0))
const checkedItems = computed(() => validItems.value.filter(item => item.selected))
const checkedCount = computed(() => checkedItems.value.reduce((sum, item) => sum + item.quantity, 0))
const totalPrice = computed(() => {
  const total = checkedItems.value.reduce((sum, item) => {
    const price = typeof item.price === 'string' ? parseFloat(item.price) : item.price
    return sum + price * item.quantity
  }, 0)
  return total.toFixed(2)
})
const isAllChecked = computed(() => {
  return validItems.value.length > 0 && validItems.value.every(item => item.selected)
})

// Methods
const formatPrice = (price: number | string) => {
  const num = typeof price === 'string' ? parseFloat(price) : price
  return num.toFixed(2)
}

const fetchCart = async () => {
  loading.value = true
  try {
    const res = await getCart()
    cartList.value = (res?.list || []).map((item: any) => ({
      ...item,
      selected: item.selected !== false,
      showDelete: false
    }))
  } catch (e) {
    console.error('Failed to fetch cart:', e)
    // 未登录时显示空购物车
    cartList.value = []
  } finally {
    loading.value = false
  }
}

const toggleCheck = async (item: CartItem) => {
  const newSelected = !item.selected
  try {
    await updateCartItem(item.id, { quantity: item.quantity, selected: newSelected })
    item.selected = newSelected
  } catch (e) {
    console.error('Failed to update selection:', e)
    uni.showToast({ title: '操作失败', icon: 'none' })
  }
}

const toggleSelectAll = async () => {
  const newSelected = !isAllChecked.value
  try {
    // Use batch API for better performance
    await selectAllCartItems(newSelected)
    validItems.value.forEach(item => item.selected = newSelected)
  } catch (e) {
    console.error('Failed to toggle select all:', e)
    uni.showToast({ title: '操作失败', icon: 'none' })
  }
}

const changeQuantity = async (item: CartItem, delta: number) => {
  const newQty = item.quantity + delta
  if (newQty < 1 || newQty > item.stock) {
    if (newQty > item.stock) {
      uni.showToast({ title: `库存不足，最多可购买${item.stock}件`, icon: 'none' })
    }
    return
  }
  
  const oldQty = item.quantity
  item.quantity = newQty // Optimistic update
  
  try {
    await updateCartItem(item.id, { quantity: newQty, selected: item.selected })
  } catch (e) {
    item.quantity = oldQty // Rollback
    console.error('Failed to update quantity:', e)
    uni.showToast({ title: '修改数量失败', icon: 'none' })
  }
}

const onQuantityInput = async (item: CartItem, event: any) => {
  let newQty = parseInt(event.detail.value) || 1
  newQty = Math.max(1, Math.min(newQty, item.stock))
  
  if (newQty === item.quantity) return
  
  const oldQty = item.quantity
  item.quantity = newQty
  
  try {
    await updateCartItem(item.id, { quantity: newQty, selected: item.selected })
  } catch (e) {
    item.quantity = oldQty
    console.error('Failed to update quantity:', e)
    uni.showToast({ title: '修改数量失败', icon: 'none' })
  }
}

const removeItem = async (item: CartItem) => {
  uni.showModal({
    title: '提示',
    content: '确定要删除该商品吗？',
    success: async (res) => {
      if (res.confirm) {
        try {
          await removeCartItem(item.id)
          cartList.value = cartList.value.filter(i => i.id !== item.id)
          uni.showToast({ title: '已删除', icon: 'success' })
        } catch (e) {
          console.error('Failed to remove item:', e)
          uni.showToast({ title: '删除失败', icon: 'none' })
        }
      }
    }
  })
}

const batchDelete = async () => {
  const selectedItems = checkedItems.value
  if (selectedItems.length === 0) {
    uni.showToast({ title: '请选择要删除的商品', icon: 'none' })
    return
  }
  
  uni.showModal({
    title: '提示',
    content: `确定要删除选中的${selectedItems.length}件商品吗？`,
    success: async (res) => {
      if (res.confirm) {
        try {
          const promises = selectedItems.map(item => removeCartItem(item.id))
          await Promise.all(promises)
          const selectedIds = new Set(selectedItems.map(item => item.id))
          cartList.value = cartList.value.filter(item => !selectedIds.has(item.id))
          uni.showToast({ title: '删除成功', icon: 'success' })
        } catch (e) {
          console.error('Failed to batch delete:', e)
          uni.showToast({ title: '删除失败', icon: 'none' })
        }
      }
    }
  })
}

const clearInvalidItems = async () => {
  if (invalidItems.value.length === 0) return
  
  uni.showModal({
    title: '提示',
    content: '确定要清空失效商品吗？',
    success: async (res) => {
      if (res.confirm) {
        try {
          const promises = invalidItems.value.map(item => removeCartItem(item.id))
          await Promise.all(promises)
          cartList.value = cartList.value.filter(item => item.stock > 0)
          uni.showToast({ title: '已清空', icon: 'success' })
        } catch (e) {
          console.error('Failed to clear invalid items:', e)
          uni.showToast({ title: '清空失败', icon: 'none' })
        }
      }
    }
  })
}

const toggleEditMode = () => {
  isEditMode.value = !isEditMode.value
  // Reset swipe delete state
  cartList.value.forEach(item => item.showDelete = false)
}

// Touch handlers for swipe delete
const onTouchStart = (event: TouchEvent) => {
  touchStartX.value = event.touches[0].clientX
}

const onTouchMove = (event: TouchEvent, item: CartItem) => {
  const deltaX = event.touches[0].clientX - touchStartX.value
  if (deltaX < -50) {
    // Reset other items
    cartList.value.forEach(i => {
      if (i.id !== item.id) i.showDelete = false
    })
    item.showDelete = true
  } else if (deltaX > 50) {
    item.showDelete = false
  }
}

const onTouchEnd = (item: CartItem) => {
  // Keep the state as is
}

// Navigation
const goShop = () => {
  uni.switchTab({ url: '/pages/index/index' })
}

const goProduct = (item: CartItem) => {
  uni.navigateTo({ url: `/pages/goods/detail?id=${item.product_id}` })
}

const checkout = () => {
  if (checkedCount.value === 0) {
    uni.showToast({ title: '请选择商品', icon: 'none' })
    return
  }
  const ids = checkedItems.value.map(item => item.id).join(',')
  uni.navigateTo({ url: `/pages/order/confirm?cart_ids=${ids}` })
}

// Lifecycle
onShow(() => {
  fetchCart()
})
</script>

<style scoped>
.cart-page {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: 140rpx;
}

/* Loading State */
.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding-top: 300rpx;
}

.loading-spinner {
  width: 60rpx;
  height: 60rpx;
  border: 4rpx solid #f0f0f0;
  border-top-color: #ff6b35;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.loading-text {
  color: #999;
  font-size: 28rpx;
  margin-top: 20rpx;
}

/* Empty State */
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 200rpx;
}

.empty-icon {
  font-size: 160rpx;
  margin-bottom: 20rpx;
}

.empty-text {
  font-size: 32rpx;
  color: #333;
  margin-bottom: 10rpx;
}

.empty-tip {
  font-size: 26rpx;
  color: #999;
  margin-bottom: 40rpx;
}

.go-shop {
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  color: #fff;
  padding: 20rpx 60rpx;
  border-radius: 40rpx;
  font-size: 28rpx;
}

/* Invalid Items Section */
.invalid-section {
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
  overflow: hidden;
}

.invalid-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20rpx 24rpx;
  border-bottom: 1rpx solid #f0f0f0;
}

.invalid-title {
  font-size: 26rpx;
  color: #999;
}

.clear-invalid {
  font-size: 26rpx;
  color: #ff6b35;
}

.invalid-list .cart-item {
  opacity: 0.6;
}

.invalid-tag {
  background: #f0f0f0;
  color: #999;
  font-size: 22rpx;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
}

/* Cart List */
.cart-list {
  padding: 20rpx;
}

.cart-item-wrapper {
  position: relative;
  margin-bottom: 20rpx;
  overflow: hidden;
  border-radius: 16rpx;
}

.cart-item {
  display: flex;
  align-items: center;
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  transition: transform 0.2s ease;
}

.cart-item.invalid {
  border-radius: 0;
  margin-bottom: 0;
}

/* Checkbox */
.checkbox {
  width: 44rpx;
  height: 44rpx;
  border: 2rpx solid #ddd;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20rpx;
  flex-shrink: 0;
  font-size: 24rpx;
  color: transparent;
  transition: all 0.2s ease;
}

.checkbox.checked {
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  border-color: #ff6b35;
  color: #fff;
}

.checkbox.disabled {
  background: #f0f0f0;
  border-color: #ddd;
}

/* Item Image */
.item-image {
  width: 180rpx;
  height: 180rpx;
  border-radius: 12rpx;
  flex-shrink: 0;
  background: #f5f5f5;
}

/* Item Info */
.item-info {
  flex: 1;
  margin-left: 20rpx;
  min-width: 0;
}

.item-name {
  font-size: 28rpx;
  color: #333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.4;
}

.item-spec {
  font-size: 24rpx;
  color: #999;
  margin-top: 8rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 16rpx;
}

.item-price {
  font-size: 34rpx;
  color: #ff4d4f;
  font-weight: bold;
}

/* Quantity Control */
.quantity-control {
  display: flex;
  align-items: center;
  background: #f5f5f5;
  border-radius: 8rpx;
  overflow: hidden;
}

.qty-btn {
  width: 56rpx;
  height: 48rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32rpx;
  color: #333;
}

.qty-btn.disabled {
  color: #ccc;
}

.qty-input {
  width: 70rpx;
  height: 48rpx;
  text-align: center;
  font-size: 26rpx;
  background: #fff;
  border: none;
}

.stock-warning {
  font-size: 22rpx;
  color: #ff4d4f;
  margin-top: 8rpx;
}

/* Swipe Delete */
.swipe-delete {
  position: absolute;
  right: 0;
  top: 0;
  bottom: 0;
  width: 160rpx;
  background: #ff4d4f;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
  transform: translateX(100%);
  transition: transform 0.2s ease;
  border-radius: 0 16rpx 16rpx 0;
}

.swipe-delete.show {
  transform: translateX(0);
}

/* Cart Footer */
.cart-footer {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: #fff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20rpx 24rpx;
  border-top: 1rpx solid #eee;
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
  z-index: 100;
}

.footer-left {
  display: flex;
  align-items: center;
}

.select-all {
  display: flex;
  align-items: center;
}

.select-all text {
  margin-left: 12rpx;
  font-size: 28rpx;
  color: #333;
}

.batch-delete {
  margin-left: 30rpx;
  font-size: 28rpx;
  color: #ff4d4f;
}

.footer-right {
  display: flex;
  align-items: center;
}

.total-info {
  margin-right: 20rpx;
}

.total-label {
  font-size: 28rpx;
  color: #333;
}

.total-price {
  font-size: 40rpx;
  color: #ff4d4f;
  font-weight: bold;
}

.checkout-btn {
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  color: #fff;
  padding: 20rpx 48rpx;
  border-radius: 40rpx;
  font-size: 30rpx;
  font-weight: 500;
}

.checkout-btn.disabled {
  background: #ccc;
}

/* Edit Toggle */
.edit-toggle {
  position: fixed;
  top: calc(env(safe-area-inset-top) + 20rpx);
  right: 24rpx;
  font-size: 28rpx;
  color: #666;
  z-index: 100;
}
</style>
