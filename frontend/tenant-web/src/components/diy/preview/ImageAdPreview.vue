<template>
  <div class="image-ad-preview" :style="{ padding: props.gap + 'px' }">
    <div class="ad-grid" :class="'layout-' + props.layout" :style="{ gap: props.gap + 'px' }">
      <div
        v-for="(img, index) in displayImages"
        :key="index"
        class="ad-item"
        :style="{ borderRadius: props.borderRadius + 'px' }"
      >
        <img v-if="img.url" :src="img.url" class="ad-image" />
        <div v-else class="empty-ad">
          <el-icon :size="24"><Picture /></el-icon>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Picture } from '@element-plus/icons-vue'
import type { ImageAdProps } from '@/api/diy'

const props = defineProps<{ props: ImageAdProps }>()

const displayImages = computed(() => {
  const images = props.props.images || []
  const layout = props.props.layout
  let count = 1
  if (layout === 'row2') count = 2
  else if (layout === 'row3') count = 3
  else if (layout === 'row4') count = 4
  else if (layout === 'left1right2') count = 3

  while (images.length < count) {
    images.push({ url: '', link: '', linkType: 'none', linkValue: '' })
  }
  return images.slice(0, count)
})
</script>

<style scoped lang="scss">
.image-ad-preview {
  background: #fff;
}

.ad-grid {
  display: grid;

  &.layout-single {
    grid-template-columns: 1fr;
  }

  &.layout-row2 {
    grid-template-columns: repeat(2, 1fr);
  }

  &.layout-row3 {
    grid-template-columns: repeat(3, 1fr);
  }

  &.layout-row4 {
    grid-template-columns: repeat(4, 1fr);
  }

  &.layout-left1right2 {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: repeat(2, 1fr);
    .ad-item:first-child {
      grid-row: span 2;
    }
  }
}

.ad-item {
  overflow: hidden;
  aspect-ratio: 16/9;
  background: #f5f5f5;
}

.ad-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.empty-ad {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #ccc;
}
</style>
