<template>
  <div class="ranking-preview" :style="wrapperStyle">
    <!-- 标题区 -->
    <div class="ranking-header" :style="{ backgroundColor: themeColor }">
      <div class="header-left">
        <svg class="trophy-icon" viewBox="0 0 24 24" width="20" height="20">
          <path fill="#FFD700" d="M5 3h14l-1 7h2a1 1 0 0 1 0 2h-2.3l-.3 2H14l-2 7-2-7H6.6l-.3-2H4a1 1 0 0 1 0-2h2L5 3zm4.5 0L8 10h8l-1.5-7h-5zM10 14h4l1 3.3L12 21l-3-3.7 1-3.3z"/>
        </svg>
        <span class="header-title">{{ props.title || '热销排行榜' }}</span>
      </div>
      <div class="rank-tabs">
        <span class="rank-tab active">{{ rankTypeLabel }}</span>
      </div>
    </div>
    <!-- 商品列表 -->
    <div class="ranking-list" :class="`card-${props.cardStyle || 'shadow'}`">
      <div v-for="i in displayCount" :key="i" class="ranking-item">
        <div v-if="props.showIndex" class="rank-index" :class="`rank-${i}`" :style="i <= 3 ? { backgroundColor: themeColor, color: '#fff' } : {}">
          {{ i }}
        </div>
        <div class="item-image">
          <div v-if="props.showBadge && i <= 3" class="rank-badge" :style="{ backgroundColor: badgeColors[i - 1] }">
            TOP{{ i }}
          </div>
        </div>
        <div class="item-info">
          <div class="item-name">热销商品名称 {{ i }}</div>
          <div class="item-meta">
            <span class="sold">已售 {{ (100 - i * 12) }}件</span>
          </div>
          <div v-if="props.showPrice" class="item-price" :style="{ color: themeColor }">
            ¥{{ (29.9 + i * 15).toFixed(1) }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { RankingProps } from '../components/types'

const { props } = defineProps<{ props: RankingProps }>()

const themeColor = computed(() => props.themeColor || '#e93323')
const displayCount = computed(() => Math.min(props.limit || 5, 5))

const rankTypeLabel = computed(() => {
  const labels: Record<string, string> = { hot: '热销', new: '新品', price: '高价', rating: '好评' }
  return labels[props.rankType || 'hot'] || '热销'
})

const badgeColors = ['#ff4d4f', '#ff7a45', '#ffa940']

const wrapperStyle = computed(() => ({
  marginTop: `${props.marginTop || 0}px`,
  marginBottom: `${props.marginBottom || 0}px`,
  backgroundColor: props.backgroundColor || '#fff'
}))
</script>

<style scoped lang="scss">
.ranking-preview {
  padding: 10px;
}
.ranking-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 14px;
  border-radius: 10px 10px 0 0;
  color: #fff;
  .header-left {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .header-title { font-size: 15px; font-weight: 600; }
  .rank-tabs {
    display: flex;
    gap: 8px;
  }
  .rank-tab {
    font-size: 11px;
    padding: 3px 10px;
    border-radius: 12px;
    background: rgba(255,255,255,0.25);
    &.active { background: #fff; color: #333; font-weight: 500; }
  }
}
.ranking-list {
  border-radius: 0 0 10px 10px;
  overflow: hidden;
  &.card-shadow { box-shadow: 0 2px 8px rgba(0,0,0,0.06); }
  &.card-border { border: 1px solid #eee; }
}
.ranking-item {
  display: flex;
  align-items: center;
  padding: 10px 12px;
  gap: 10px;
  background: #fff;
  border-bottom: 1px solid #f5f5f5;
  &:last-child { border-bottom: none; }
}
.rank-index {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
  background: #f0f0f0;
  color: #999;
  flex-shrink: 0;
}
.item-image {
  width: 60px;
  height: 60px;
  border-radius: 8px;
  background: linear-gradient(135deg, #f0f0f0 0%, #e8e8e8 100%);
  flex-shrink: 0;
  position: relative;
  overflow: hidden;
}
.rank-badge {
  position: absolute;
  top: 0;
  left: 0;
  font-size: 9px;
  color: #fff;
  padding: 1px 5px;
  border-radius: 0 0 6px 0;
  font-weight: 500;
}
.item-info {
  flex: 1;
  min-width: 0;
  .item-name { font-size: 13px; color: #333; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .item-meta { font-size: 11px; color: #999; margin-top: 3px; }
  .item-price { font-size: 15px; font-weight: 600; margin-top: 3px; }
}
</style>
