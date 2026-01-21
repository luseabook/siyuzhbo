<template>
  <view class="diy-search" @click="goSearch">
    <view
      class="search-box"
      :style="{
        borderRadius: componentProps.borderRadius + 'rpx',
        backgroundColor: componentProps.backgroundColor || '#f5f5f5',
        justifyContent: componentProps.textAlign === 'center' ? 'center' : 'flex-start'
      }"
    >
      <text class="search-icon">🔍</text>
      <text class="search-placeholder">{{ componentProps.placeholder || '搜索商品' }}</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import type { SearchProps } from '@/api/diy'

const props = defineProps<{
  props: SearchProps
}>()

const componentProps = props.props

function goSearch() {
  uni.navigateTo({ url: '/pages/goods/search' })
}
</script>

<style scoped>
.diy-search {
  padding: 20rpx;
  background: #fff;
}

.search-box {
  display: flex;
  align-items: center;
  padding: 16rpx 24rpx;
  gap: 12rpx;
}

.search-icon {
  font-size: 28rpx;
}

.search-placeholder {
  font-size: 28rpx;
  color: #999;
}
</style>
