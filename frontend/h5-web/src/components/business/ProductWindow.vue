<template>
  <view v-if="show" class="product-window" @click="close">
    <view class="window-content" @click.stop>
      <view class="window-header">
        <image :src="product?.image" class="product-image" mode="aspectFill" />
        <view class="product-info">
          <view class="product-price">
            <text class="price-symbol">¥</text>
            <text class="price-value">{{ selectedSku?.price || product?.price }}</text>
          </view>
          <view class="product-stock">库存: {{ selectedSku?.stock || product?.stock }}</view>
          <view v-if="selectedSkuText" class="selected-sku">已选: {{ selectedSkuText }}</view>
        </view>
        <view class="close-btn" @click="close">×</view>
      </view>
      
      <scroll-view scroll-y class="window-body">
        <view v-for="spec in product?.specs" :key="spec.name" class="spec-group">
          <view class="spec-name">{{ spec.name }}</view>
          <view class="spec-values">
            <view
              v-for="value in spec.values"
              :key="value"
              class="spec-value"
              :class="{ active: selectedSpecs[spec.name] === value, disabled: isValueDisabled(spec.name, value) }"
              @click="selectSpec(spec.name, value)"
            >
              {{ value }}
            </view>
          </view>
        </view>
        
        <view class="quantity-group">
          <view class="quantity-label">数量</view>
          <view class="quantity-control">
            <view class="qty-btn" :class="{ disabled: quantity <= 1 }" @click="changeQuantity(-1)">-</view>
            <input type="number" class="qty-input" v-model.number="quantity" />
            <view class="qty-btn" :class="{ disabled: quantity >= maxQuantity }" @click="changeQuantity(1)">+</view>
          </view>
        </view>
      </scroll-view>
      
      <view class="window-footer">
        <button v-if="mode === 'cart'" class="action-btn cart-btn" @click="addToCart">加入购物车</button>
        <button v-if="mode === 'buy'" class="action-btn buy-btn" @click="buyNow">立即购买</button>
        <template v-if="mode === 'both'">
          <button class="action-btn cart-btn" @click="addToCart">加入购物车</button>
          <button class="action-btn buy-btn" @click="buyNow">立即购买</button>
        </template>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'

interface Spec {
  name: string
  values: string[]
}

interface Sku {
  id: number
  specs: Record<string, string>
  price: number
  stock: number
}

interface Product {
  id: number
  name: string
  image: string
  price: number
  stock: number
  specs: Spec[]
  skus: Sku[]
}

const props = withDefaults(defineProps<{
  show: boolean
  product: Product | null
  mode?: 'cart' | 'buy' | 'both'
}>(), {
  mode: 'both'
})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'addCart', data: { skuId: number; quantity: number }): void
  (e: 'buyNow', data: { skuId: number; quantity: number }): void
}>()

const selectedSpecs = ref<Record<string, string>>({})
const quantity = ref(1)

const selectedSku = computed(() => {
  if (!props.product?.skus) return null
  return props.product.skus.find(sku => {
    return Object.keys(selectedSpecs.value).every(
      key => sku.specs[key] === selectedSpecs.value[key]
    )
  })
})

const selectedSkuText = computed(() => {
  return Object.values(selectedSpecs.value).filter(Boolean).join(' / ')
})

const maxQuantity = computed(() => {
  return selectedSku.value?.stock || props.product?.stock || 99
})

watch(() => props.show, (val) => {
  if (val) {
    selectedSpecs.value = {}
    quantity.value = 1
  }
})

function selectSpec(name: string, value: string) {
  if (isValueDisabled(name, value)) return
  if (selectedSpecs.value[name] === value) {
    delete selectedSpecs.value[name]
  } else {
    selectedSpecs.value[name] = value
  }
}

function isValueDisabled(name: string, value: string): boolean {
  // 简化逻辑：检查是否有库存
  return false
}

function changeQuantity(delta: number) {
  const newQty = quantity.value + delta
  if (newQty >= 1 && newQty <= maxQuantity.value) {
    quantity.value = newQty
  }
}

function close() {
  emit('close')
}

function addToCart() {
  if (!selectedSku.value) {
    uni.showToast({ title: '请选择规格', icon: 'none' })
    return
  }
  emit('addCart', { skuId: selectedSku.value.id, quantity: quantity.value })
}

function buyNow() {
  if (!selectedSku.value) {
    uni.showToast({ title: '请选择规格', icon: 'none' })
    return
  }
  emit('buyNow', { skuId: selectedSku.value.id, quantity: quantity.value })
}
</script>

<style scoped lang="scss">
.product-window {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 999;
  display: flex;
  align-items: flex-end;
}

.window-content {
  width: 100%;
  max-height: 80vh;
  background: #fff;
  border-radius: 16px 16px 0 0;
  display: flex;
  flex-direction: column;
}

.window-header {
  display: flex;
  padding: 15px;
  border-bottom: 1px solid #f0f0f0;
  position: relative;
}

.product-image {
  width: 100px;
  height: 100px;
  border-radius: 8px;
}

.product-info {
  flex: 1;
  margin-left: 12px;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
}

.product-price {
  color: #ff4d4f;
  .price-symbol { font-size: 14px; }
  .price-value { font-size: 24px; font-weight: 600; }
}

.product-stock {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}

.selected-sku {
  font-size: 12px;
  color: #666;
  margin-top: 4px;
}

.close-btn {
  position: absolute;
  top: 10px;
  right: 10px;
  width: 24px;
  height: 24px;
  font-size: 20px;
  color: #999;
  text-align: center;
  line-height: 24px;
}

.window-body {
  flex: 1;
  padding: 15px;
  max-height: 300px;
}

.spec-group {
  margin-bottom: 20px;
}

.spec-name {
  font-size: 14px;
  color: #333;
  margin-bottom: 10px;
}

.spec-values {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.spec-value {
  padding: 8px 16px;
  font-size: 13px;
  color: #333;
  background: #f5f5f5;
  border-radius: 4px;
  border: 1px solid transparent;
  
  &.active {
    color: #ff6b35;
    background: rgba(255, 107, 53, 0.1);
    border-color: #ff6b35;
  }
  
  &.disabled {
    color: #ccc;
    background: #f5f5f5;
  }
}

.quantity-group {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.quantity-label {
  font-size: 14px;
  color: #333;
}

.quantity-control {
  display: flex;
  align-items: center;
}

.qty-btn {
  width: 32px;
  height: 32px;
  background: #f5f5f5;
  border-radius: 4px;
  text-align: center;
  line-height: 32px;
  font-size: 18px;
  
  &.disabled {
    color: #ccc;
  }
}

.qty-input {
  width: 50px;
  height: 32px;
  text-align: center;
  font-size: 14px;
  border: none;
}

.window-footer {
  display: flex;
  padding: 15px;
  gap: 10px;
  border-top: 1px solid #f0f0f0;
  padding-bottom: calc(15px + env(safe-area-inset-bottom));
}

.action-btn {
  flex: 1;
  height: 44px;
  border-radius: 22px;
  font-size: 15px;
  border: none;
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
