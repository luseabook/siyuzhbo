<template>
  <div class="category-nav-preview">
    <div class="nav-grid" :style="{ gridTemplateColumns: `repeat(${props.columns}, 1fr)` }">
      <div v-for="(cat, index) in displayCategories" :key="index" class="nav-item">
        <div class="nav-icon" :class="props.style">
          <el-icon v-if="props.style === 'icon'" :size="24"><Grid /></el-icon>
          <img v-else :src="cat.image || defaultImage" class="nav-image" />
        </div>
        <span class="nav-name">{{ cat.name || '分类' + (index + 1) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Grid } from '@element-plus/icons-vue'
import type { CategoryNavProps } from '@/api/diy'

const props = defineProps<{ props: CategoryNavProps }>()

const defaultImage = 'https://via.placeholder.com/48'

const displayCategories = computed(() => {
  if (props.props.categories && props.props.categories.length > 0) {
    return props.props.categories
  }
  return Array(props.props.columns || 5).fill({ name: '', image: '' })
})
</script>

<style scoped lang="scss">
.category-nav-preview {
  padding: 15px 10px;
  background: #fff;
}

.nav-grid {
  display: grid;
  gap: 10px;
}

.nav-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
}

.nav-icon {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;

  &.icon {
    background: #f5f5f5;
    color: #666;
  }

  &.image {
    overflow: hidden;
  }
}

.nav-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.nav-name {
  font-size: 12px;
  color: #333;
}
</style>
