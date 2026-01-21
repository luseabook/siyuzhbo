<template>
  <view class="diy-rich-text">
    <rich-text :nodes="componentProps.content || ''" />
  </view>
</template>

<script setup lang="ts">
import type { RichTextProps } from '@/api/diy'

const props = defineProps<{
  props: RichTextProps
}>()

const componentProps = props.props
</script>

<style scoped>
.diy-rich-text {
  padding: 20rpx;
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
}

.diy-rich-text :deep(img) {
  max-width: 100%;
  height: auto;
}
</style>
