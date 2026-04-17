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

const { props } = defineProps<{ props: BannerProps }>()

const defaultImage = 'https://via.placeholder.com/375x200?text=Banner'
</script>

<style scoped lang="scss">
.banner-preview {
  width: 100%;
  background: transparent;
  padding: 0 12px;
  box-sizing: border-box;

  :deep(.el-carousel) {
    border-radius: 12px;
    overflow: hidden;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.04);
  }

  :deep(.el-carousel__indicators--outside) {
    display: none;
  }
}

.banner-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.empty-banner {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #a0a5aa;
  background: linear-gradient(135deg, #f0f2f5 0%, #e6e8eb 100%);
  border-radius: 12px;
  gap: 8px;
  border: 1px dashed #dcdfe6;
  font-size: 13px;
}
</style>
