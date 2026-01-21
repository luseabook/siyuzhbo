<template>
  <view class="diy-image-ad" :style="{ padding: componentProps.gap + 'rpx' }">
    <view class="ad-grid" :class="'layout-' + componentProps.layout" :style="{ gap: componentProps.gap + 'rpx' }">
      <view
        v-for="(img, index) in componentProps.images"
        :key="index"
        class="ad-item"
        :style="{ borderRadius: componentProps.borderRadius + 'rpx' }"
        @click="handleClick(img)"
      >
        <image
          v-if="img.url"
          :src="img.url"
          mode="aspectFill"
          class="ad-image"
        />
        <view v-else class="empty-ad">
          <text class="empty-text">广告位</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import type { ImageAdProps, ImageAdItem } from '@/api/diy'

const props = defineProps<{
  props: ImageAdProps
}>()

const componentProps = props.props

function handleClick(img: ImageAdItem) {
  if (!img.link || img.linkType === 'none') return
  
  switch (img.linkType) {
    case 'product':
      uni.navigateTo({ url: `/pages/goods/detail?id=${img.linkValue}` })
      break
    case 'category':
      uni.navigateTo({ url: `/pages/goods/list?category_id=${img.linkValue}` })
      break
    case 'page':
      uni.navigateTo({ url: img.linkValue })
      break
    case 'url':
      // #ifdef H5
      window.location.href = img.link
      // #endif
      // #ifndef H5
      uni.navigateTo({ url: `/pages/webview/index?url=${encodeURIComponent(img.link)}` })
      // #endif
      break
  }
}
</script>

<style scoped>
.diy-image-ad {
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
}

.ad-grid {
  display: grid;
}

.ad-grid.layout-single {
  grid-template-columns: 1fr;
}

.ad-grid.layout-row2 {
  grid-template-columns: repeat(2, 1fr);
}

.ad-grid.layout-row3 {
  grid-template-columns: repeat(3, 1fr);
}

.ad-grid.layout-row4 {
  grid-template-columns: repeat(4, 1fr);
}

.ad-grid.layout-left1right2 {
  grid-template-columns: 1fr 1fr;
  grid-template-rows: repeat(2, 1fr);
}

.ad-grid.layout-left1right2 .ad-item:first-child {
  grid-row: span 2;
}

.ad-item {
  overflow: hidden;
  aspect-ratio: 16/9;
  background: #f5f5f5;
}

.ad-grid.layout-left1right2 .ad-item:first-child {
  aspect-ratio: auto;
  height: 100%;
}

.ad-image {
  width: 100%;
  height: 100%;
}

.empty-ad {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f0f0f0;
}

.empty-text {
  font-size: 24rpx;
  color: #999;
}
</style>
