<template>
  <view
    class="diy-notice"
    :style="{
      backgroundColor: componentProps.backgroundColor || '#fffbe6'
    }"
    v-if="componentProps.content && componentProps.content.length > 0"
  >
    <text class="notice-icon">📢</text>
    <swiper
      class="notice-swiper"
      vertical
      circular
      autoplay
      :interval="componentProps.speed || 3000"
    >
      <swiper-item v-for="(text, index) in componentProps.content" :key="index">
        <text
          class="notice-text"
          :style="{ color: componentProps.textColor || '#faad14' }"
        >
          {{ text }}
        </text>
      </swiper-item>
    </swiper>
  </view>
</template>

<script setup lang="ts">
import type { NoticeProps } from '@/api/diy'

const props = defineProps<{
  props: NoticeProps
}>()

const componentProps = props.props
</script>

<style scoped>
.diy-notice {
  display: flex;
  align-items: center;
  padding: 16rpx 24rpx;
  margin: 20rpx;
  border-radius: 12rpx;
}

.notice-icon {
  font-size: 28rpx;
  margin-right: 16rpx;
  flex-shrink: 0;
}

.notice-swiper {
  flex: 1;
  height: 40rpx;
}

.notice-text {
  font-size: 26rpx;
  line-height: 40rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
