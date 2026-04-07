<template>
  <div class="product-list-preview">
    <div v-if="previewProps.showTitle" class="list-title">{{ previewProps.title || '商品列表' }}</div>
    <div class="product-grid" :class="'layout-' + previewProps.layout">
      <div v-for="i in displayCount" :key="i" class="product-item">
        <div class="product-image">
          <!-- Placeholder via CSS ::after -->
        </div>
        <div class="product-info" :class="{ 'has-cart': previewProps.showCart }">
          <div class="product-name">商品名称示例 (高档奢华纯棉舒适版)</div>
          <div v-if="previewProps.showPrice" class="product-price" :style="{ color: previewProps.priceColor || '#e93323' }">99.00</div>
          <div v-if="previewProps.showSales" class="product-sales">已售 100</div>
        </div>
        <div v-if="previewProps.showCart" class="cart-btn" :style="{ backgroundColor: previewProps.buttonColor || '#e93323' }">
          <span>+</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { ProductListProps } from '../components/types'

const props = defineProps<{ props: ProductListProps }>()
const previewProps = computed(() => props.props)

const displayCount = computed(() => {
  const layout = previewProps.value.layout
  if (layout === 'one') return 2
  if (layout === 'two') return 4
  if (layout === 'three') return 6
  if (layout === 'list') return 3
  return 6
})
</script>

<style scoped lang="scss">
.product-list-preview {
  padding: 12px;
}

.list-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 12px;
  color: #1a1a1a;
  padding: 0 4px;
}

.product-grid {
  display: grid;
  gap: 12px;

  &.layout-one {
    grid-template-columns: 1fr;
    .product-item {
      display: flex;
      flex-direction: row;
      align-items: center;
      padding: 12px;
      .product-image { 
        width: 100px; 
        height: 100px;
        flex-shrink: 0;
        border-radius: 8px;
      }
      .product-info { 
        flex: 1; 
        padding: 0 0 0 12px; 
      }
    }
  }

  &.layout-two {
    grid-template-columns: repeat(2, 1fr);
  }

  &.layout-three {
    grid-template-columns: repeat(3, 1fr);
    .product-name { font-size: 12px; }
  }

  &.layout-list {
    grid-template-columns: 1fr;

    .product-item {
      display: flex;
      align-items: center;
      padding: 12px;
      gap: 12px;
    }

    .product-image {
      width: 100px;
      height: 100px;
      flex-shrink: 0;
      border-radius: 8px;
    }

    .product-info {
      flex: 1;
      padding: 0;
    }
  }
}

.product-item {
  background: #ffffff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.04);
  transition: transform 0.2s, box-shadow 0.2s;
  position: relative;
  
  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);
  }
}

.product-image {
  aspect-ratio: 1;
  background: linear-gradient(135deg, #f0f2f5 0%, #e6e8eb 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  &::after {
    content: '';
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 32px;
    height: 32px;
    background: url('data:image/svg+xml;utf8,<svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M4 16L8.586 11.414C8.96106 11.0391 9.46967 10.8284 10 10.8284C10.5303 10.8284 11.0389 11.0391 11.414 11.414L16 16M14 14L15.586 12.414C15.9611 12.0391 16.4697 11.8284 17 11.8284C17.5303 11.8284 18.0389 12.0391 18.414 12.414L20 14" stroke="%23cccccc" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>') center/contain no-repeat;
  }
}

.product-info {
  padding: 10px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;

  &.has-cart {
    padding-right: 42px;
  }
}

.product-name {
  font-size: 13px;
  color: #1a1a1a;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  line-height: 1.4;
  margin-bottom: 8px;
}

.product-price {
  font-size: 16px;
  color: #e93323;
  font-weight: 600;
  letter-spacing: -0.5px;
  &::before {
    content: '¥';
    font-size: 12px;
    margin-right: 2px;
  }
}

.product-sales {
  font-size: 11px;
  color: #999;
  margin-top: 4px;
}

.cart-btn {
  position: absolute;
  right: 10px;
  bottom: 10px;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  line-height: 1;
  box-shadow: 0 2px 6px rgba(233, 51, 35, 0.3);
}
</style>
