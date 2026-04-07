<template>
  <div class="category-nav-preview">
    <div class="nav-grid" :style="{ gridTemplateColumns: `repeat(${props.props.columns || 5}, 1fr)` }">
      <div v-for="(cat, index) in displayCategories" :key="index" class="nav-item">
        <div class="nav-icon" :class="props.props.style || 'image'">
          <el-icon v-if="props.props.style === 'icon'" :size="24"><Grid /></el-icon>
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

const defaultImage = 'data:image/svg+xml;utf8,<svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M4 16L8.586 11.414C8.96106 11.0391 9.46967 10.8284 10 10.8284C10.5303 10.8284 11.0389 11.0391 11.414 11.414L16 16M14 14L15.586 12.414C15.9611 12.0391 16.4697 11.8284 17 11.8284C17.5303 11.8284 18.0389 12.0391 18.414 12.414L20 14" stroke="%23cccccc" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>'

const displayCategories = computed(() => {
  if (props.props.categories && props.props.categories.length > 0) {
    return props.props.categories
  }
  return Array(props.props.columns || 5).fill({ name: '', image: '' })
})
</script>

<style scoped lang="scss">
.category-nav-preview {
  padding: 16px 12px;
  background: transparent; /* Allows parent background to show or config */
}

.nav-grid {
  display: grid;
  gap: 16px 10px;
}

.nav-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  transition: transform 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  
  &:hover {
    transform: translateY(-2px);
  }
}

.nav-icon {
  width: 44px;
  height: 44px;
  border-radius: 12px; /* iOS style rounded squares instead of pure circles */
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;

  &.icon {
    background: linear-gradient(135deg, #f0f2f5 0%, #e6e8eb 100%);
    color: #666;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  }

  &.image {
    background: linear-gradient(135deg, #f0f2f5 0%, #e6e8eb 100%);
  }

  &::after {
    /* Subtle inner border for premium feel */
    content: '';
    position: absolute;
    inset: 0;
    border-radius: inherit;
    border: 1px solid rgba(0, 0, 0, 0.04);
    pointer-events: none;
  }
}

.nav-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: inherit; /* inherit the 12px matching rounded corner */
}

.nav-name {
  font-size: 12px;
  color: #1a1a1a;
  font-weight: 500;
  text-align: center;
}
</style>
