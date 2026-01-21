<template>
  <view class="promotion-tag" :style="{ backgroundColor: bgColor, color: textColor }">
    <text class="tag-text">{{ tagText }}</text>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Promotion, PromotionType } from '../../api/promotion'
import { formatPromotionTag, getPromotionTypeColor } from '../../api/promotion'

interface Props {
  promotion?: Promotion
  type?: PromotionType
  text?: string
  bgColor?: string
  textColor?: string
}

const props = withDefaults(defineProps<Props>(), {
  textColor: '#fff'
})

const tagText = computed(() => {
  if (props.text) return props.text
  if (props.promotion) return formatPromotionTag(props.promotion)
  return ''
})

const bgColor = computed(() => {
  if (props.bgColor) return props.bgColor
  if (props.promotion) return getPromotionTypeColor(props.promotion.type)
  if (props.type) return getPromotionTypeColor(props.type)
  return '#ff4d4f'
})
</script>

<style scoped>
.promotion-tag {
  display: inline-flex;
  align-items: center;
  padding: 4rpx 12rpx;
  border-radius: 4rpx;
  font-size: 22rpx;
  line-height: 1.4;
}

.tag-text {
  white-space: nowrap;
}
</style>
