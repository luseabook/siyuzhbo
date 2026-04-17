<template>
  <view v-if="show" class="sku-selector" @click="close">
    <view class="selector-content" @click.stop>
      <!-- 头部：商品图片和价格 -->
      <view class="selector-header">
        <image 
          :src="currentImage" 
          class="sku-image" 
          mode="aspectFill" 
          @click="previewImage"
        />
        <view class="sku-info">
          <view class="price-row">
            <text class="currency">¥</text>
            <text class="price">{{ displayPrice }}</text>
            <text v-if="Number(originalPrice) > Number(displayPrice.split(' - ')[0])" class="original-price">¥{{ originalPrice }}</text>
          </view>
          <view class="stock-row">
            <text class="stock">库存: {{ displayStock }}</text>
          </view>
          <view v-if="selectedSpecText" class="selected-text">
            已选: {{ selectedSpecText }}
          </view>
        </view>
        <view class="close-btn" @click="close">
          <text class="close-icon">×</text>
        </view>
      </view>

      <!-- 规格选择区域 -->
      <scroll-view scroll-y class="selector-body">
        <!-- 规格组 -->
        <view v-for="(spec, index) in specs" :key="index" class="spec-group">
          <view class="spec-title">{{ spec.name }}</view>
          <view class="spec-values">
            <view
              v-for="value in spec.values"
              :key="value"
              class="spec-item"
              :class="{
                active: selectedSpecs[spec.name] === value,
                disabled: isSpecDisabled(spec.name, value)
              }"
              @click="selectSpec(spec.name, value)"
            >
              {{ value }}
            </view>
          </view>
        </view>

        <!-- 数量选择 -->
        <view class="quantity-group">
          <text class="quantity-label">购买数量</text>
          <view class="quantity-control">
            <view 
              class="qty-btn minus" 
              :class="{ disabled: quantity <= 1 }"
              @click="decreaseQuantity"
            >
              <text>-</text>
            </view>
            <input 
              type="number" 
              class="qty-input" 
              :value="quantity"
              @input="onQuantityInput"
              @blur="onQuantityBlur"
            />
            <view 
              class="qty-btn plus" 
              :class="{ disabled: quantity >= maxQuantity }"
              @click="increaseQuantity"
            >
              <text>+</text>
            </view>
          </view>
        </view>
      </scroll-view>

      <!-- 底部操作按钮 -->
      <view class="selector-footer">
        <view v-if="mode === 'cart'" class="action-btn cart-btn" @click="handleAddCart">
          加入购物车
        </view>
        <view v-else-if="mode === 'buy'" class="action-btn buy-btn" @click="handleBuyNow">
          立即购买
        </view>
        <template v-else>
          <view class="action-btn cart-btn" @click="handleAddCart">
            加入购物车
          </view>
          <view class="action-btn buy-btn" @click="handleBuyNow">
            立即购买
          </view>
        </template>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, watch, PropType } from 'vue'

// 类型定义
interface SpecItem {
  name: string
  values: string[]
}

interface SkuItem {
  id: string | number
  specs: Record<string, string>
  price: number
  stock: number
  image?: string
}

interface ProductInfo {
  id: string | number
  name: string
  image: string
  images?: string[]
  price: number
  originalPrice?: number
  stock: number
  specs?: SpecItem[]
  skus?: SkuItem[]
}

// Props
const props = defineProps({
  show: {
    type: Boolean,
    default: false
  },
  product: {
    type: Object as PropType<ProductInfo | null>,
    default: null
  },
  mode: {
    type: String as PropType<'cart' | 'buy' | 'both'>,
    default: 'both'
  },
  defaultSpecs: {
    type: Object as PropType<Record<string, string>>,
    default: () => ({})
  },
  defaultQuantity: {
    type: Number,
    default: 1
  }
})

// Emits
const emit = defineEmits<{
  (e: 'close'): void
  (e: 'addCart', data: { productId: string | number; skuId?: string | number; quantity: number; specs: Record<string, string> }): void
  (e: 'buyNow', data: { productId: string | number; skuId?: string | number; quantity: number; specs: Record<string, string> }): void
  (e: 'change', data: { sku: SkuItem | null; quantity: number; specs: Record<string, string> }): void
}>()

// 响应式数据
const selectedSpecs = ref<Record<string, string>>({})
const quantity = ref(1)

// 计算属性
const specs = computed(() => props.product?.specs || [])
const skus = computed(() => props.product?.skus || [])

// 当前选中的SKU
const currentSku = computed<SkuItem | null>(() => {
  if (!skus.value.length) return null
  if (!specs.value.length) return skus.value[0] || null
  
  // 检查是否所有规格都已选择
  const allSelected = specs.value.every(spec => selectedSpecs.value[spec.name])
  if (!allSelected) return null
  
  // 查找匹配的SKU
  return skus.value.find(sku => {
    return Object.entries(selectedSpecs.value).every(
      ([key, value]) => sku.specs[key] === value
    )
  }) || null
})

// 显示的图片
const currentImage = computed(() => {
  return currentSku.value?.image || props.product?.image || ''
})

// 显示的价格
const displayPrice = computed(() => {
  if (currentSku.value) {
    return currentSku.value.price.toFixed(2)
  }
  // 如果有多个SKU，显示价格范围
  if (skus.value.length > 1) {
    const prices = skus.value.map(s => s.price)
    const min = Math.min(...prices)
    const max = Math.max(...prices)
    if (min === max) return min.toFixed(2)
    return `${min.toFixed(2)} - ${max.toFixed(2)}`
  }
  return (props.product?.price || 0).toFixed(2)
})

// 原价
const originalPrice = computed(() => {
  return props.product?.originalPrice || 0
})

// 显示的库存
const displayStock = computed(() => {
  if (currentSku.value) {
    return currentSku.value.stock
  }
  // 如果有多个SKU，显示总库存
  if (skus.value.length) {
    return skus.value.reduce((sum, s) => sum + s.stock, 0)
  }
  return props.product?.stock || 0
})

// 最大可购买数量
const maxQuantity = computed(() => {
  if (currentSku.value) {
    return currentSku.value.stock
  }
  return props.product?.stock || 99
})

// 已选规格文本
const selectedSpecText = computed(() => {
  const values = Object.values(selectedSpecs.value).filter(Boolean)
  return values.length ? values.join(' / ') : ''
})

// 监听显示状态，重置数据
watch(() => props.show, (val) => {
  if (val) {
    // 初始化选中的规格
    if (Object.keys(props.defaultSpecs).length) {
      selectedSpecs.value = { ...props.defaultSpecs }
    } else {
      selectedSpecs.value = {}
      // 自动选择第一个可用的规格值
      specs.value.forEach(spec => {
        const availableValue = spec.values.find(v => !isSpecDisabled(spec.name, v))
        if (availableValue) {
          selectedSpecs.value[spec.name] = availableValue
        }
      })
    }
    quantity.value = props.defaultQuantity
  }
})

// 监听选择变化
watch([selectedSpecs, quantity], () => {
  emit('change', {
    sku: currentSku.value,
    quantity: quantity.value,
    specs: { ...selectedSpecs.value }
  })
}, { deep: true })

// 方法
function close() {
  emit('close')
}

function previewImage() {
  const images = props.product?.images || [props.product?.image].filter(Boolean)
  if (images.length) {
    uni.previewImage({
      urls: images as string[],
      current: currentImage.value
    })
  }
}

function selectSpec(name: string, value: string) {
  if (isSpecDisabled(name, value)) return
  
  if (selectedSpecs.value[name] === value) {
    // 取消选择
    delete selectedSpecs.value[name]
    selectedSpecs.value = { ...selectedSpecs.value }
  } else {
    selectedSpecs.value = {
      ...selectedSpecs.value,
      [name]: value
    }
  }
}

// 检查规格值是否禁用（无库存）
function isSpecDisabled(name: string, value: string): boolean {
  if (!skus.value.length) return false
  
  // 构建临时选择
  const tempSpecs = { ...selectedSpecs.value, [name]: value }
  
  // 检查是否有匹配的SKU有库存
  return !skus.value.some(sku => {
    // 检查当前选择的规格是否匹配
    const matches = Object.entries(tempSpecs).every(
      ([k, v]) => !v || sku.specs[k] === v
    )
    return matches && sku.stock > 0
  })
}

function decreaseQuantity() {
  if (quantity.value > 1) {
    quantity.value--
  }
}

function increaseQuantity() {
  if (quantity.value < maxQuantity.value) {
    quantity.value++
  }
}

function onQuantityInput(e: any) {
  const val = parseInt(e.detail.value) || 1
  quantity.value = Math.max(1, Math.min(val, maxQuantity.value))
}

function onQuantityBlur() {
  if (quantity.value < 1) quantity.value = 1
  if (quantity.value > maxQuantity.value) quantity.value = maxQuantity.value
}

function validateSelection(): boolean {
  // 如果有规格但没有完全选择
  if (specs.value.length && !currentSku.value) {
    const unselected = specs.value.find(spec => !selectedSpecs.value[spec.name])
    if (unselected) {
      uni.showToast({
        title: `请选择${unselected.name}`,
        icon: 'none'
      })
      return false
    }
  }
  
  // 检查库存
  const stock = currentSku.value?.stock ?? props.product?.stock ?? 0
  if (stock < quantity.value) {
    uni.showToast({
      title: '库存不足',
      icon: 'none'
    })
    return false
  }
  
  return true
}

function handleAddCart() {
  if (!validateSelection()) return
  
  emit('addCart', {
    productId: props.product?.id || '',
    skuId: currentSku.value?.id,
    quantity: quantity.value,
    specs: { ...selectedSpecs.value }
  })
}

function handleBuyNow() {
  if (!validateSelection()) return
  
  emit('buyNow', {
    productId: props.product?.id || '',
    skuId: currentSku.value?.id,
    quantity: quantity.value,
    specs: { ...selectedSpecs.value }
  })
}
</script>

<style scoped lang="scss">
.sku-selector {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1000;
  display: flex;
  align-items: flex-end;
}

.selector-content {
  width: 100%;
  max-height: 80vh;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  display: flex;
  flex-direction: column;
  animation: slideUp 0.3s ease;
}

@keyframes slideUp {
  from {
    transform: translateY(100%);
  }
  to {
    transform: translateY(0);
  }
}

.selector-header {
  display: flex;
  padding: 30rpx;
  border-bottom: 1rpx solid #f0f0f0;
  position: relative;
}

.sku-image {
  width: 180rpx;
  height: 180rpx;
  border-radius: 12rpx;
  background: #f5f5f5;
}

.sku-info {
  flex: 1;
  margin-left: 24rpx;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
}

.price-row {
  display: flex;
  align-items: baseline;
}

.currency {
  font-size: 28rpx;
  color: #ff4d4f;
  font-weight: 500;
}

.price {
  font-size: 48rpx;
  color: #ff4d4f;
  font-weight: 600;
  line-height: 1;
}

.original-price {
  font-size: 24rpx;
  color: #999;
  text-decoration: line-through;
  margin-left: 12rpx;
}

.stock-row {
  margin-top: 12rpx;
}

.stock {
  font-size: 24rpx;
  color: #999;
}

.selected-text {
  font-size: 24rpx;
  color: #666;
  margin-top: 8rpx;
}

.close-btn {
  position: absolute;
  top: 20rpx;
  right: 20rpx;
  width: 48rpx;
  height: 48rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.close-icon {
  font-size: 48rpx;
  color: #999;
  line-height: 1;
}

.selector-body {
  flex: 1;
  max-height: 50vh;
  padding: 30rpx;
}

.spec-group {
  margin-bottom: 36rpx;
}

.spec-title {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 20rpx;
}

.spec-values {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
}

.spec-item {
  padding: 16rpx 32rpx;
  font-size: 26rpx;
  color: #333;
  background: #f5f5f5;
  border-radius: 8rpx;
  border: 2rpx solid transparent;
  transition: all 0.2s;
  
  &.active {
    color: #ff6b35;
    background: rgba(255, 107, 53, 0.1);
    border-color: #ff6b35;
  }
  
  &.disabled {
    color: #ccc;
    background: #f9f9f9;
    text-decoration: line-through;
  }
}

.quantity-group {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 20rpx;
  padding-top: 20rpx;
  border-top: 1rpx solid #f0f0f0;
}

.quantity-label {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
}

.quantity-control {
  display: flex;
  align-items: center;
  border: 1rpx solid #e0e0e0;
  border-radius: 8rpx;
  overflow: hidden;
}

.qty-btn {
  width: 64rpx;
  height: 56rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f5f5;
  
  text {
    font-size: 32rpx;
    color: #333;
  }
  
  &.disabled {
    text {
      color: #ccc;
    }
  }
  
  &:active:not(.disabled) {
    background: #e8e8e8;
  }
}

.qty-input {
  width: 80rpx;
  height: 56rpx;
  text-align: center;
  font-size: 28rpx;
  border: none;
  background: #fff;
}

.selector-footer {
  display: flex;
  padding: 24rpx 30rpx;
  gap: 20rpx;
  border-top: 1rpx solid #f0f0f0;
  padding-bottom: calc(24rpx + env(safe-area-inset-bottom));
}

.action-btn {
  flex: 1;
  height: 88rpx;
  border-radius: 44rpx;
  font-size: 30rpx;
  font-weight: 500;
  display: flex;
  align-items: center;
  justify-content: center;
}

.cart-btn {
  background: linear-gradient(135deg, #ffa940, #ff7a45);
  color: #fff;
}

.buy-btn {
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  color: #fff;
}
</style>
