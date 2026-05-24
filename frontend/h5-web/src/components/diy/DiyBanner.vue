<template>
  <view class="diy-banner" v-if="props.images && props.images.length > 0">
    <swiper
      class="banner-swiper"
      :style="{ height: props.height + 'rpx' }"
      :indicator-dots="props.indicatorType !== 'none'"
      :autoplay="props.autoplay"
      :interval="props.interval"
      circular
    >
      <swiper-item v-for="(img, index) in props.images" :key="index">
        <image
          :src="img.url"
          mode="aspectFill"
          class="banner-image"
          @click="handleClick(img)"
        />
      </swiper-item>
    </swiper>
  </view>
</template>

<script setup lang="ts">
import type { BannerProps, BannerImage } from '@/api/diy'

const { props } = defineProps<{
  props: BannerProps
}>()

function handleClick(img: BannerImage) {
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
.diy-banner {
  width: 100%;
  padding: 20rpx;
  box-sizing: border-box;
}

.banner-swiper {
  width: 100%;
  border-radius: 16rpx;
  overflow: hidden;
}

.banner-image {
  width: 100%;
  height: 100%;
}
</style>
