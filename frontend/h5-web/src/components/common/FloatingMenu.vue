<template>
  <view v-if="config.enabled" class="floating-menu" :class="[positionClass, { expanded: isExpanded }]">
    <!-- 主按钮 -->
    <view class="main-btn" :style="mainBtnStyle" @click="toggleMenu">
      <text class="main-icon">{{ isExpanded ? '✕' : getIconEmoji(config.mainIcon) }}</text>
    </view>
    
    <!-- 菜单项 -->
    <view v-if="isExpanded" class="menu-items">
      <view
        v-for="(item, index) in config.menuItems"
        :key="index"
        class="menu-item"
        :class="config.style"
        :style="{ animationDelay: `${index * 0.05}s` }"
        @click="handleItemClick(item)"
      >
        <text class="item-icon">{{ getIconEmoji(item.icon) }}</text>
        <text class="item-name">{{ item.name }}</text>
      </view>
    </view>
    
    <!-- 遮罩层 -->
    <view v-if="isExpanded" class="overlay" @click="isExpanded = false"></view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getFloatingMenuConfig, type FloatingMenuConfig, type FloatingMenuItem } from '../../api/diy'

const isExpanded = ref(false)
const config = ref<FloatingMenuConfig>({
  enabled: false,
  position: 'right-bottom',
  style: 'circle',
  mainIcon: 'menu',
  mainColor: '#e93323',
  menuItems: []
})

// 图标名称到 emoji 的映射
const iconMap: Record<string, string> = {
  menu: '☰',
  service: '💬',
  phone: '📞',
  home: '🏠',
  cart: '🛒',
  user: '👤',
  search: '🔍',
  share: '📤',
  collect: '❤️',
  coupon: '🎫',
  message: '📩',
  setting: '⚙️',
  help: '❓',
  feedback: '📝',
  live: '📺',
  order: '📋',
  address: '📍'
}

const getIconEmoji = (iconName: string): string => {
  return iconMap[iconName] || iconName || '☰'
}

const positionClass = computed(() => `position-${config.value.position}`)

const mainBtnStyle = computed(() => ({
  backgroundColor: config.value.mainColor,
  borderRadius: config.value.style === 'circle' ? '50%' : '8px'
}))

const toggleMenu = () => {
  if (config.value.menuItems.length > 0) {
    isExpanded.value = !isExpanded.value
  }
}

const handleItemClick = (item: FloatingMenuItem) => {
  isExpanded.value = false
  
  switch (item.linkType) {
    case 'page':
      uni.navigateTo({ url: item.linkValue })
      break
    case 'service':
      // 打开客服
      // #ifdef MP-WEIXIN
      uni.openCustomerServiceChat?.({
        extInfo: { url: '' },
        corpId: '',
        success: () => {},
        fail: () => uni.showToast({ title: '暂不支持', icon: 'none' })
      })
      // #endif
      // #ifndef MP-WEIXIN
      uni.showToast({ title: '请联系客服', icon: 'none' })
      // #endif
      break
    case 'phone':
      uni.makePhoneCall({ phoneNumber: item.linkValue })
      break
    case 'url':
      // #ifdef H5
      window.open(item.linkValue, '_blank')
      // #endif
      // #ifndef H5
      uni.navigateTo({ url: `/pages/webview/index?url=${encodeURIComponent(item.linkValue)}` })
      // #endif
      break
  }
}

onMounted(async () => {
  try {
    const res = await getFloatingMenuConfig()
    if (res?.data) {
      config.value = res.data
    }
  } catch (e) {
    console.error('Failed to load floating menu config:', e)
  }
})
</script>

<style scoped>
.floating-menu {
  position: fixed;
  z-index: 999;
}

.position-right-bottom {
  right: 30rpx;
  bottom: 200rpx;
}

.position-left-bottom {
  left: 30rpx;
  bottom: 200rpx;
}

.position-right-center {
  right: 30rpx;
  top: 50%;
  transform: translateY(-50%);
}

.main-btn {
  width: 100rpx;
  height: 100rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4rpx 20rpx rgba(0, 0, 0, 0.2);
  position: relative;
  z-index: 1001;
}

.main-icon {
  font-size: 40rpx;
  color: #fff;
}

.menu-items {
  position: absolute;
  bottom: 120rpx;
  right: 0;
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.position-left-bottom .menu-items {
  left: 0;
  right: auto;
}

.menu-item {
  display: flex;
  align-items: center;
  background: #fff;
  padding: 16rpx 24rpx;
  box-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.1);
  animation: slideIn 0.2s ease forwards;
  opacity: 0;
  transform: translateY(20rpx);
}

.menu-item.circle {
  border-radius: 50rpx;
}

.menu-item.square {
  border-radius: 8rpx;
}

@keyframes slideIn {
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.item-icon {
  font-size: 32rpx;
  margin-right: 12rpx;
}

.item-name {
  font-size: 26rpx;
  color: #333;
  white-space: nowrap;
}

.overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.3);
  z-index: 1000;
}
</style>
