<template>
  <div class="tab-nav-preview" :style="wrapperStyle">
    <!-- 选项卡头部 -->
    <div class="tab-header" :class="`style-${props.tabStyle || 'line'}`">
      <div
        v-for="(tab, index) in displayTabs"
        :key="index"
        class="tab-item"
        :class="{ active: activeTab === index }"
        :style="tabItemStyle(index)"
        @click="activeTab = index"
      >
        {{ tab.title }}
        <div v-if="props.tabStyle === 'line' && activeTab === index" class="tab-line" :style="{ backgroundColor: props.activeColor || '#e93323' }"></div>
      </div>
    </div>
    <!-- 商品网格 -->
    <div class="product-grid" :class="`layout-${props.productLayout || 'two'}`">
      <div v-for="i in displayCount" :key="i" class="product-card">
        <div class="product-image"></div>
        <div class="product-info">
          <div class="product-name">商品名称示例 {{ i }}</div>
          <div v-if="props.showPrice" class="product-price" :style="{ color: props.priceColor || '#e93323' }">
            ¥{{ (19.9 + i * 10).toFixed(1) }}
          </div>
        </div>
        <div v-if="props.showCart" class="cart-btn" :style="{ backgroundColor: props.priceColor || '#e93323' }">
          <span>+</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import type { TabNavProps } from '../components/types'

const { props } = defineProps<{ props: TabNavProps }>()

const activeTab = ref(0)

const displayTabs = computed(() => {
  if (props.tabs && props.tabs.length > 0) return props.tabs
  return [
    { title: '热销', source: 'hot', limit: 6 },
    { title: '新品', source: 'new', limit: 6 },
    { title: '推荐', source: 'recommend', limit: 6 }
  ]
})

const displayCount = computed(() => {
  const tab = displayTabs.value[activeTab.value]
  return Math.min(tab?.limit || 4, 4)
})

const wrapperStyle = computed(() => ({
  marginTop: `${props.marginTop || 0}px`,
  marginBottom: `${props.marginBottom || 0}px`,
  backgroundColor: props.backgroundColor || '#fff'
}))

function tabItemStyle(index: number) {
  const isActive = activeTab.value === index
  const style: Record<string, string> = {}
  style.color = isActive ? (props.activeColor || '#e93323') : (props.inactiveColor || '#666')
  if (props.tabStyle === 'pill' && isActive) {
    style.backgroundColor = props.activeColor || '#e93323'
    style.color = '#fff'
  }
  if (props.tabStyle === 'card' && isActive) {
    style.borderColor = props.activeColor || '#e93323'
    style.color = props.activeColor || '#e93323'
  }
  return style
}
</script>

<style scoped lang="scss">
.tab-nav-preview {
  padding: 10px;
}
.tab-header {
  display: flex;
  gap: 0;
  padding: 0 12px;
  margin-bottom: 10px;
  border-bottom: 1px solid #f0f0f0;
  &.style-pill { border-bottom: none; gap: 8px; padding: 8px 12px; }
  &.style-card { border-bottom: none; gap: 8px; padding: 8px 12px; }
}
.tab-item {
  position: relative;
  padding: 8px 16px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
  white-space: nowrap;
  font-weight: 400;
  &.active { font-weight: 600; }
  .style-pill & {
    border-radius: 20px;
    padding: 5px 14px;
    font-size: 12px;
  }
  .style-card & {
    border: 1px solid #ddd;
    border-radius: 4px;
    padding: 5px 14px;
    font-size: 12px;
    &.active { border-color: currentColor; }
  }
}
.tab-line {
  position: absolute;
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 20px;
  height: 2px;
  border-radius: 1px;
}
.product-grid {
  display: grid;
  gap: 8px;
  padding: 0 8px;
  &.layout-two { grid-template-columns: repeat(2, 1fr); }
  &.layout-three { grid-template-columns: repeat(3, 1fr); }
  &.layout-list { grid-template-columns: 1fr; }
}
.product-card {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 4px rgba(0,0,0,0.06);
  position: relative;
  .product-image {
    width: 100%;
    padding-top: 100%;
    background: linear-gradient(135deg, #f0f0f0 0%, #e8e8e8 100%);
    .layout-list & { width: 80px; padding-top: 80px; }
  }
  .layout-list & {
    display: flex;
    .product-image { flex-shrink: 0; }
  }
}
.product-info {
  padding: 6px 8px;
  .product-name { font-size: 12px; color: #333; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .product-price { font-size: 14px; font-weight: 600; margin-top: 4px; }
}
.cart-btn {
  position: absolute;
  right: 6px;
  bottom: 6px;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  line-height: 1;
}
</style>
