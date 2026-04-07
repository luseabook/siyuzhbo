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
            {{ (19.9 + i * 10).toFixed(1) }}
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
  padding: 10px 16px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  white-space: nowrap;
  font-weight: 400;
  color: #666;
  
  &.active { 
    font-weight: 600; 
    color: #1a1a1a;
  }
  
  .style-pill & {
    border-radius: 20px;
    padding: 6px 16px;
    font-size: 13px;
    background: transparent;
    &.active {
      box-shadow: 0 2px 6px rgba(233, 51, 35, 0.2);
    }
  }
  
  .style-card & {
    border: 1px solid #ebedf0;
    border-radius: 8px;
    padding: 6px 16px;
    font-size: 13px;
    background: #fff;
    &.active { 
      border-color: currentColor; 
      background: rgba(233, 51, 35, 0.05);
    }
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
  background: #ffffff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.04);
  position: relative;
  transition: transform 0.2s, box-shadow 0.2s;
  
  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);
  }

  .product-image {
    width: 100%;
    padding-top: 100%;
    background: linear-gradient(135deg, #f0f2f5 0%, #e6e8eb 100%);
    position: relative;
    &::after {
      content: '';
      position: absolute;
      top: 50%;
      left: 50%;
      transform: translate(-50%, -50%);
      width: 40px;
      height: 40px;
      background: url('data:image/svg+xml;utf8,<svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M4 16L8.586 11.414C8.96106 11.0391 9.46967 10.8284 10 10.8284C10.5303 10.8284 11.0389 11.0391 11.414 11.414L16 16M14 14L15.586 12.414C15.9611 12.0391 16.4697 11.8284 17 11.8284C17.5303 11.8284 18.0389 12.0391 18.414 12.414L20 14M14 8H14.01M6 20H18C19.1046 20 20 19.1046 20 18V6C20 4.89543 19.1046 4 18 4H6C4.89543 4 4 4.89543 4 6V18C4 19.1046 4.89543 20 6 20Z" stroke="%23cccccc" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>') center/contain no-repeat;
    }
    .layout-list & { width: 100px; padding-top: 100px; }
  }
  .layout-list & {
    display: flex;
    padding: 12px;
    gap: 12px;
    .product-image { 
      flex-shrink: 0; 
      border-radius: 8px;
      overflow: hidden;
    }
  }
}
.product-info {
  padding: 10px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;

  .layout-list & {
    padding: 2px 0;
    flex: 1;
  }

  .product-name { 
    font-size: 13px; 
    color: #1a1a1a; 
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    overflow: hidden;
    line-height: 1.4;
    white-space: normal;
  }
  .product-price { 
    font-size: 16px; 
    font-weight: 600; 
    margin-top: 8px;
    letter-spacing: -0.5px;
    &::before {
      content: '¥';
      font-size: 12px;
      margin-right: 2px;
    }
  }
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
  box-shadow: 0 2px 6px rgba(233, 51, 35, 0.3); /* Brand aligned shadow */
  transition: transform 0.2s;
  
  &:active {
    transform: scale(0.9);
  }
}
</style>
