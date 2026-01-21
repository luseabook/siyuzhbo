<template>
  <view class="skeleton" :class="{ animate }">
    <slot>
      <view v-if="type === 'product'" class="skeleton-product">
        <view class="skeleton-image"></view>
        <view class="skeleton-info">
          <view class="skeleton-title"></view>
          <view class="skeleton-price"></view>
        </view>
      </view>
      <view v-else-if="type === 'list'" class="skeleton-list">
        <view v-for="i in rows" :key="i" class="skeleton-row" :style="{ width: getRowWidth(i) }"></view>
      </view>
      <view v-else-if="type === 'card'" class="skeleton-card">
        <view class="skeleton-avatar"></view>
        <view class="skeleton-content">
          <view class="skeleton-title"></view>
          <view class="skeleton-desc"></view>
        </view>
      </view>
      <view v-else class="skeleton-default">
        <view class="skeleton-rect" :style="{ width, height, borderRadius }"></view>
      </view>
    </slot>
  </view>
</template>

<script setup lang="ts">
defineProps<{
  type?: 'product' | 'list' | 'card' | 'default'
  rows?: number
  width?: string
  height?: string
  borderRadius?: string
  animate?: boolean
}>()

function getRowWidth(index: number): string {
  const widths = ['100%', '80%', '60%', '90%', '70%']
  return widths[(index - 1) % widths.length]
}
</script>

<style scoped lang="scss">
.skeleton {
  &.animate {
    .skeleton-image,
    .skeleton-title,
    .skeleton-price,
    .skeleton-row,
    .skeleton-avatar,
    .skeleton-desc,
    .skeleton-rect {
      animation: skeleton-loading 1.4s ease infinite;
    }
  }
}

@keyframes skeleton-loading {
  0% { background-position: 100% 50%; }
  100% { background-position: 0 50%; }
}

@mixin skeleton-bg {
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
}

.skeleton-product {
  display: flex;
  padding: 10px;
  
  .skeleton-image {
    width: 100px;
    height: 100px;
    border-radius: 8px;
    @include skeleton-bg;
  }
  
  .skeleton-info {
    flex: 1;
    margin-left: 10px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
  }
  
  .skeleton-title {
    height: 16px;
    border-radius: 4px;
    @include skeleton-bg;
  }
  
  .skeleton-price {
    width: 60%;
    height: 20px;
    border-radius: 4px;
    @include skeleton-bg;
  }
}

.skeleton-list {
  padding: 10px;
  
  .skeleton-row {
    height: 16px;
    margin-bottom: 12px;
    border-radius: 4px;
    @include skeleton-bg;
    
    &:last-child {
      margin-bottom: 0;
    }
  }
}

.skeleton-card {
  display: flex;
  padding: 15px;
  
  .skeleton-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    @include skeleton-bg;
  }
  
  .skeleton-content {
    flex: 1;
    margin-left: 12px;
  }
  
  .skeleton-title {
    width: 40%;
    height: 16px;
    border-radius: 4px;
    margin-bottom: 10px;
    @include skeleton-bg;
  }
  
  .skeleton-desc {
    width: 80%;
    height: 14px;
    border-radius: 4px;
    @include skeleton-bg;
  }
}

.skeleton-default {
  .skeleton-rect {
    @include skeleton-bg;
  }
}
</style>
