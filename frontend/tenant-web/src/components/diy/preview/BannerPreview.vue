<template>
  <div class="banner-preview" :style="{ height: props.height + 'px' }">
    <el-carousel
      v-if="props.images && props.images.length > 0"
      :height="props.height + 'px'"
      :autoplay="props.autoplay"
      :interval="props.interval"
      :indicator-position="props.indicatorType === 'none' ? 'none' : 'outside'"
    >
      <el-carousel-item v-for="(img, index) in props.images" :key="index">
        <img :src="img.url || defaultImage" class="banner-image" />
      </el-carousel-item>
    </el-carousel>
    <div v-else class="empty-banner">
      <el-icon :size="32"><Picture /></el-icon>
      <span>请添加轮播图</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Picture } from '@element-plus/icons-vue'
import type { BannerProps } from '@/api/diy'

defineProps<{ props: BannerProps }>()

const defaultImage = 'https://via.placeholder.com/375x200?text=Banner'
</script>

<style scoped lang="scss">
.banner-preview {
  width: 100%;
  background: #f5f5f5;
}

.banner-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.empty-banner {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #999;
  gap: 8px;
}
</style>
