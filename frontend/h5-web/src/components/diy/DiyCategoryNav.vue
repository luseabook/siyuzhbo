<template>
  <view class="diy-category-nav">
    <view
      class="nav-grid"
      :style="{ gridTemplateColumns: `repeat(${componentProps.columns || 5}, 1fr)` }"
    >
      <view
        v-for="(cat, index) in componentProps.categories"
        :key="index"
        class="nav-item"
        @click="handleClick(cat)"
      >
        <view class="nav-icon" :class="componentProps.style">
          <image
            v-if="componentProps.style === 'image' && cat.image"
            :src="cat.image"
            mode="aspectFill"
            class="nav-image"
          />
          <text v-else class="nav-icon-text">{{ cat.icon || '📦' }}</text>
        </view>
        <text class="nav-name">{{ cat.name }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import type { CategoryNavProps, CategoryNavItem } from '@/api/diy'

const props = defineProps<{
  props: CategoryNavProps
}>()

const componentProps = props.props

function handleClick(cat: CategoryNavItem) {
  if (!cat.link) {
    // 默认跳转到分类页面
    if (cat.id) {
      uni.navigateTo({ url: `/pages/goods/list?category_id=${cat.id}` })
    }
    return
  }
  
  // 自定义链接
  uni.navigateTo({ url: cat.link })
}
</script>

<style scoped>
.diy-category-nav {
  padding: 30rpx 20rpx;
  background: #fff;
  margin: 20rpx;
  border-radius: 16rpx;
}

.nav-grid {
  display: grid;
  gap: 20rpx;
}

.nav-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12rpx;
}

.nav-icon {
  width: 96rpx;
  height: 96rpx;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.nav-icon.icon {
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e7eb 100%);
}

.nav-icon.image {
  background: #f5f5f5;
}

.nav-image {
  width: 100%;
  height: 100%;
}

.nav-icon-text {
  font-size: 40rpx;
}

.nav-name {
  font-size: 24rpx;
  color: #333;
  text-align: center;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
}
</style>
