<template>
  <div class="magic-cube-preview" :style="containerStyle">
    <div class="cube-grid" :class="layoutClass" :style="gridStyle">
      <div
        v-for="(item, index) in displayItems"
        :key="index"
        class="cube-item"
        :style="getItemStyle(item, index)"
      >
        <img v-if="item.image" :src="item.image" class="cube-image" />
        <div v-else class="empty-cube">
          <el-icon :size="24"><Picture /></el-icon>
          <span>{{ index + 1 }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Picture } from '@element-plus/icons-vue'
import type { MagicCubeProps, MagicCubeItem } from '../components/types'

const props = defineProps<{ props: MagicCubeProps }>()

// 容器样式
const containerStyle = computed(() => ({
  marginTop: `${props.props.marginTop || 0}px`,
  marginBottom: `${props.props.marginBottom || 0}px`,
  marginLeft: `${props.props.marginLeft || 0}px`,
  marginRight: `${props.props.marginRight || 0}px`,
  backgroundColor: props.props.backgroundColor || 'transparent',
  backgroundImage: props.props.backgroundImage ? `url(${props.props.backgroundImage})` : 'none'
}))

// 布局类名
const layoutClass = computed(() => `layout-${props.props.layout}`)

// 网格样式
const gridStyle = computed(() => ({
  gap: `${props.props.gap || 4}px`
}))

// 获取布局所需的格子数量
const getLayoutItemCount = (layout: string): number => {
  const counts: Record<string, number> = {
    'row2': 2,
    'row3': 3,
    'row4': 4,
    'left1right2': 3,
    'top1bottom2': 3,
    'left2right1': 3,
    'custom': (props.props.customRows || 2) * (props.props.customCols || 2)
  }
  return counts[layout] || 4
}

// 显示的格子项
const displayItems = computed(() => {
  const items = [...(props.props.items || [])]
  const count = getLayoutItemCount(props.props.layout)
  
  // 填充空项
  while (items.length < count) {
    items.push({ image: '', link: { type: 'none', value: '' } })
  }
  
  return items.slice(0, count)
})

// 获取单个格子的样式
const getItemStyle = (item: MagicCubeItem, index: number) => {
  const style: Record<string, string> = {
    borderRadius: `${props.props.borderRadius || 0}px`
  }
  
  // 自定义布局时处理跨行跨列
  if (props.props.layout === 'custom' && item.colspan) {
    style.gridColumn = `span ${item.colspan}`
  }
  if (props.props.layout === 'custom' && item.rowspan) {
    style.gridRow = `span ${item.rowspan}`
  }
  
  return style
}
</script>

<style scoped lang="scss">
.magic-cube-preview {
  padding: 0;
}

.cube-grid {
  display: grid;
  
  // 一行两个
  &.layout-row2 {
    grid-template-columns: repeat(2, 1fr);
    .cube-item {
      aspect-ratio: 1;
    }
  }
  
  // 一行三个
  &.layout-row3 {
    grid-template-columns: repeat(3, 1fr);
    .cube-item {
      aspect-ratio: 1;
    }
  }
  
  // 一行四个
  &.layout-row4 {
    grid-template-columns: repeat(4, 1fr);
    .cube-item {
      aspect-ratio: 1;
    }
  }
  
  // 左一右二
  &.layout-left1right2 {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: repeat(2, 1fr);
    
    .cube-item {
      aspect-ratio: 1;
      
      &:first-child {
        grid-row: span 2;
        aspect-ratio: auto;
      }
    }
  }
  
  // 上一下二
  &.layout-top1bottom2 {
    grid-template-columns: repeat(2, 1fr);
    grid-template-rows: 2fr 1fr;
    
    .cube-item {
      &:first-child {
        grid-column: span 2;
        aspect-ratio: 2/1;
      }
      
      &:not(:first-child) {
        aspect-ratio: 1;
      }
    }
  }
  
  // 左二右一
  &.layout-left2right1 {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: repeat(2, 1fr);
    
    .cube-item {
      aspect-ratio: 1;
      
      &:nth-child(3) {
        grid-row: span 2;
        grid-column: 2;
        aspect-ratio: auto;
      }
    }
  }
  
  // 自定义布局
  &.layout-custom {
    grid-template-columns: repeat(v-bind('props.props.customCols || 2'), 1fr);
    
    .cube-item {
      aspect-ratio: 1;
    }
  }
}

.cube-item {
  overflow: hidden;
  background: #f5f5f5;
  cursor: pointer;
  transition: transform 0.2s;
  
  &:hover {
    transform: scale(1.02);
  }
}

.cube-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.empty-cube {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  color: #ccc;
  
  span {
    font-size: 12px;
  }
}
</style>
