<template>
  <view class="diy-title" :style="{ textAlign: componentProps.align || 'left' }">
    <view class="title-content">
      <text class="main-title">{{ componentProps.title || '标题' }}</text>
      <text v-if="componentProps.subtitle" class="sub-title">{{ componentProps.subtitle }}</text>
    </view>
    <view
      v-if="componentProps.showMore"
      class="more-link"
      @click="handleMore"
    >
      <text class="more-text">更多</text>
      <text class="more-icon">></text>
    </view>
  </view>
</template>

<script setup lang="ts">
import type { TitleProps } from '@/api/diy'

const props = defineProps<{
  props: TitleProps
}>()

const componentProps = props.props

function handleMore() {
  if (componentProps.moreLink) {
    uni.navigateTo({ url: componentProps.moreLink })
  }
}
</script>

<style scoped>
.diy-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24rpx 20rpx;
  background: #fff;
}

.title-content {
  display: flex;
  flex-direction: column;
  gap: 8rpx;
}

.main-title {
  font-size: 32rpx;
  font-weight: bold;
  color: #333;
}

.sub-title {
  font-size: 24rpx;
  color: #999;
}

.more-link {
  display: flex;
  align-items: center;
  gap: 4rpx;
}

.more-text {
  font-size: 26rpx;
  color: #999;
}

.more-icon {
  font-size: 24rpx;
  color: #999;
}
</style>
