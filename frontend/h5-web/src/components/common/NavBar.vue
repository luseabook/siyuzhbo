<template>
  <view class="nav-bar" :style="{ paddingTop: statusBarHeight + 'px' }">
    <view class="nav-content" :style="{ height: navBarHeight + 'px' }">
      <view class="nav-left" @click="handleBack">
        <view v-if="showBack" class="back-btn">
          <text class="iconfont icon-arrow-left"></text>
        </view>
        <slot name="left"></slot>
      </view>
      <view class="nav-title">
        <slot name="title">
          <text class="title-text">{{ title }}</text>
        </slot>
      </view>
      <view class="nav-right">
        <slot name="right"></slot>
      </view>
    </view>
  </view>
  <!-- 占位 -->
  <view :style="{ height: statusBarHeight + navBarHeight + 'px' }"></view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

defineProps<{
  title?: string
  showBack?: boolean
  backDelta?: number
}>()

const emit = defineEmits<{
  (e: 'back'): void
}>()

const statusBarHeight = ref(20)
const navBarHeight = ref(44)

onMounted(() => {
  const systemInfo = uni.getSystemInfoSync()
  statusBarHeight.value = systemInfo.statusBarHeight || 20
  // #ifdef MP-WEIXIN
  const menuButton = uni.getMenuButtonBoundingClientRect()
  navBarHeight.value = (menuButton.top - statusBarHeight.value) * 2 + menuButton.height
  // #endif
})

function handleBack() {
  emit('back')
  const pages = getCurrentPages()
  if (pages.length > 1) {
    uni.navigateBack({ delta: 1 })
  } else {
    uni.switchTab({ url: '/pages/index/index' })
  }
}
</script>

<style scoped lang="scss">
.nav-bar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  background: #fff;
  z-index: 999;
}

.nav-content {
  display: flex;
  align-items: center;
  padding: 0 15px;
}

.nav-left {
  width: 80px;
  display: flex;
  align-items: center;
}

.back-btn {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
}

.nav-title {
  flex: 1;
  text-align: center;
}

.title-text {
  font-size: 17px;
  font-weight: 500;
  color: #333;
}

.nav-right {
  width: 80px;
  display: flex;
  align-items: center;
  justify-content: flex-end;
}
</style>
