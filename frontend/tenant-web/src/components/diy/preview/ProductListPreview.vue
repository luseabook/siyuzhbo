<template>
  <div class="product-list-preview">
    <div v-if="props.showTitle" class="list-title">{{ props.title || '商品列表' }}</div>
    <div class="product-grid" :class="'layout-' + props.layout">
      <div v-for="i in displayCount" :key="i" class="product-item">
        <div class="product-image">
          <el-icon :size="24"><Goods /></el-icon>
        </div>
        <div class="product-info">
          <div class="product-name">商品名称示例</div>
          <div v-if="props.showPrice" class="product-price">¥99.00</div>
          <div v-if="props.showSales" class="product-sales">已售 100</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Goods } from '@element-plus/icons-vue'
import type { ProductListProps } from '@/api/diy'

const props = defineProps<{ props: ProductListProps }>()

const displayCount = computed(() => {
  const layout = props.props.layout
  if (layout === 'one') return 2
  if (layout === 'two') return 4
  return 6
})
</script>

<style scoped lang="scss">
.product-list-preview {
  padding: 10px;
  background: #fff;
}

.list-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 10px;
}

.product-grid {
  display: grid;
  gap: 10px;

  &.layout-one {
    grid-template-columns: 1fr;
    .product-item {
      display: flex;
      .product-image { width: 100px; height: 100px; }
      .product-info { flex: 1; padding-left: 10px; }
    }
  }

  &.layout-two {
    grid-template-columns: repeat(2, 1fr);
  }

  &.layout-three {
    grid-template-columns: repeat(3, 1fr);
  }
}

.product-item {
  background: #f9f9f9;
  border-radius: 8px;
  overflow: hidden;
}

.product-image {
  aspect-ratio: 1;
  background: #eee;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #ccc;
}

.product-info {
  padding: 8px;
}

.product-name {
  font-size: 13px;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-price {
  font-size: 14px;
  color: #ff4d4f;
  font-weight: 600;
  margin-top: 4px;
}

.product-sales {
  font-size: 11px;
  color: #999;
  margin-top: 2px;
}
</style>
