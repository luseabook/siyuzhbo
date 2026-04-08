<template>
  <view class="diy-rich-text">
    <rich-text :nodes="formattedContent" />
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'

import type { RichTextProps } from '@/api/diy'
import { formatDiyRichText } from '@/utils/richText'

const props = defineProps<{
  props: RichTextProps
}>()

const componentProps = props.props
const formattedContent = computed(() => formatDiyRichText(componentProps.content || ''))
</script>

<style scoped>
.diy-rich-text {
  padding: 20rpx;
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
}
</style>
