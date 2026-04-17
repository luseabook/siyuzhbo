<template>
  <view v-if="show" class="coupon-window" @click="close">
    <view class="window-content" @click.stop>
      <view class="window-header">
        <text class="header-title">选择优惠券</text>
        <view class="close-btn" @click="close">×</view>
      </view>
      
      <scroll-view scroll-y class="coupon-list">
        <view v-if="coupons.length === 0" class="empty-tip">暂无可用优惠券</view>
        <view
          v-for="coupon in coupons"
          :key="coupon.id"
          class="coupon-item"
          :class="{ selected: selectedId === coupon.id, disabled: !coupon.available }"
          @click="selectCoupon(coupon)"
        >
          <view class="coupon-left">
            <view class="coupon-value">
              <text class="value-symbol">¥</text>
              <text class="value-num">{{ coupon.value }}</text>
            </view>
            <view class="coupon-condition">满{{ coupon.minAmount }}可用</view>
          </view>
          <view class="coupon-right">
            <view class="coupon-name">{{ coupon.name }}</view>
            <view class="coupon-time">{{ coupon.expireTime }}</view>
          </view>
          <view v-if="selectedId === coupon.id" class="selected-icon">✓</view>
        </view>
      </scroll-view>
      
      <view class="window-footer">
        <button class="cancel-btn" @click="clearSelect">不使用优惠券</button>
        <button class="confirm-btn" @click="confirm">确定</button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'

interface Coupon {
  id: number | string
  name: string
  value: number
  minAmount: number
  expireTime: string
  available: boolean
}

const props = defineProps<{
  show: boolean
  coupons: Coupon[]
  selected?: number | string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'select', coupon: Coupon | null): void
}>()

const selectedId = ref<number | string | null>(null)

watch(() => props.show, (val) => {
  if (val) {
    selectedId.value = props.selected || null
  }
})

function selectCoupon(coupon: Coupon) {
  if (!coupon.available) return
  selectedId.value = selectedId.value === coupon.id ? null : coupon.id
}

function clearSelect() {
  selectedId.value = null
  emit('select', null)
  emit('close')
}

function confirm() {
  const coupon = props.coupons.find(c => c.id === selectedId.value) || null
  emit('select', coupon)
  emit('close')
}

function close() {
  emit('close')
}
</script>

<style scoped lang="scss">
.coupon-window {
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
  max-height: 70vh;
  background: #fff;
  border-radius: 16px 16px 0 0;
  display: flex;
  flex-direction: column;
}

.window-header {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 15px;
  border-bottom: 1px solid #f0f0f0;
  position: relative;
}

.header-title {
  font-size: 16px;
  font-weight: 500;
}

.close-btn {
  position: absolute;
  right: 15px;
  font-size: 20px;
  color: #999;
}

.coupon-list {
  flex: 1;
  padding: 15px;
  max-height: 400px;
}

.empty-tip {
  text-align: center;
  padding: 40px;
  color: #999;
  font-size: 14px;
}

.coupon-item {
  display: flex;
  align-items: center;
  padding: 15px;
  margin-bottom: 10px;
  background: linear-gradient(135deg, #fff5f0, #fff);
  border: 1px solid #ffe0d0;
  border-radius: 8px;
  position: relative;
  
  &.selected {
    border-color: #ff6b35;
    background: linear-gradient(135deg, #fff0e8, #fff);
  }
  
  &.disabled {
    opacity: 0.5;
  }
}

.coupon-left {
  width: 80px;
  text-align: center;
  border-right: 1px dashed #ffe0d0;
  padding-right: 15px;
}

.coupon-value {
  color: #ff4d4f;
  .value-symbol { font-size: 14px; }
  .value-num { font-size: 28px; font-weight: 600; }
}

.coupon-condition {
  font-size: 11px;
  color: #999;
  margin-top: 4px;
}

.coupon-right {
  flex: 1;
  padding-left: 15px;
}

.coupon-name {
  font-size: 14px;
  color: #333;
  font-weight: 500;
}

.coupon-time {
  font-size: 12px;
  color: #999;
  margin-top: 6px;
}

.selected-icon {
  position: absolute;
  right: 15px;
  width: 20px;
  height: 20px;
  background: #ff6b35;
  color: #fff;
  border-radius: 50%;
  text-align: center;
  line-height: 20px;
  font-size: 12px;
}

.window-footer {
  display: flex;
  padding: 15px;
  gap: 10px;
  border-top: 1px solid #f0f0f0;
  padding-bottom: calc(15px + env(safe-area-inset-bottom));
}

.cancel-btn, .confirm-btn {
  flex: 1;
  height: 44px;
  border-radius: 22px;
  font-size: 15px;
  border: none;
}

.cancel-btn {
  background: #f5f5f5;
  color: #666;
}

.confirm-btn {
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  color: #fff;
}
</style>
