<template>
  <view class="promotion-tip" v-if="tipText">
    <view class="tip-icon">🎁</view>
    <view class="tip-content">
      <text class="tip-text">{{ tipText }}</text>
    </view>
    <view class="tip-action" v-if="showAction" @click="handleAction">
      <text class="action-text">去凑单</text>
      <text class="action-arrow">›</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Promotion } from '../../api/promotion'
import { getPromotionTip } from '../../api/promotion'

interface Props {
  promotion?: Promotion
  currentAmount: number
  showAction?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  currentAmount: 0,
  showAction: true
})

const emit = defineEmits<{
  (e: 'action'): void
}>()

const tipText = computed(() => {
  if (!props.promotion) return ''
  return getPromotionTip(props.promotion, props.currentAmount)
})

const handleAction = () => {
  emit('action')
}
</script>

<style scoped>
.promotion-tip {
  display: flex;
  align-items: center;
  background: linear-gradient(135deg, #fff5f0, #fff0e6);
  padding: 20rpx 24rpx;
  border-radius: 12rpx;
  margin: 20rpx;
}

.tip-icon {
  font-size: 32rpx;
  margin-right: 12rpx;
}

.tip-content {
  flex: 1;
}

.tip-text {
  font-size: 26rpx;
  color: #ff6b35;
}

.tip-action {
  display: flex;
  align-items: center;
  padding: 8rpx 16rpx;
  background: linear-gradient(135deg, #ff6b35, #ff8f5a);
  border-radius: 24rpx;
}

.action-text {
  font-size: 24rpx;
  color: #fff;
}

.action-arrow {
  font-size: 24rpx;
  color: #fff;
  margin-left: 4rpx;
}
</style>
