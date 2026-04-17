<template>
  <view class="webview-page">
    <!-- #ifdef MP-WEIXIN -->
    <web-view v-if="targetUrl && !loadError" :src="targetUrl" @error="handleLoadError" />
    <!-- #endif -->

    <view v-if="showFallback" class="fallback">
      <text class="fallback-title">{{ loadError ? '第三方页面打开失败' : '外链地址无效' }}</text>
      <text class="fallback-desc">{{ fallbackText }}</text>

      <view v-if="targetUrl" class="fallback-actions">
        <button class="fallback-button" @click="() => copyLink()">复制链接</button>
        <!-- #ifdef H5 -->
        <button class="fallback-button fallback-button-secondary" @click="openInBrowser">打开链接</button>
        <!-- #endif -->
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'

import { isSupportedExternalLinkUrl, resolveExternalLinkTarget, shouldShowExternalLinkFallback } from '../../utils/externalLink'

const targetUrl = ref('')
const loadError = ref(false)
const currentPlatform = ref<'h5' | 'mp-weixin' | 'other'>('other')

// #ifdef H5
currentPlatform.value = 'h5'
// #endif

// #ifdef MP-WEIXIN
currentPlatform.value = 'mp-weixin'
// #endif

const showFallback = computed(() => shouldShowExternalLinkFallback({
  targetUrl: targetUrl.value,
  loadError: loadError.value,
  platform: currentPlatform.value,
}))

const fallbackText = computed(() => {
  if (loadError.value) {
    return '已为你复制链接，可以继续粘贴到浏览器中打开。'
  }

  return '未获取到可打开的第三方购买链接。'
})

const copyLink = (toastTitle = '链接已复制，请在浏览器中打开') => {
  if (!targetUrl.value) {
    return
  }

  uni.setClipboardData({
    data: targetUrl.value,
    success: () => {
      uni.showToast({
        title: toastTitle,
        icon: 'none',
        duration: 3000
      })
    }
  })
}

const handleLoadError = (error: unknown) => {
  console.error('External purchase web-view error:', error)
  loadError.value = true
  copyLink('页面打开失败，链接已复制')
}

// #ifdef H5
const openInBrowser = () => {
  if (!targetUrl.value) {
    return
  }

  window.location.href = targetUrl.value
}
// #endif

onLoad(((options?: Record<string, string | string[] | undefined>) => {
  const rawUrl = Array.isArray(options?.url) ? options.url[0] : options?.url

  if (!rawUrl) {
    uni.showToast({ title: '外链地址无效', icon: 'none' })
    return
  }

  targetUrl.value = resolveExternalLinkTarget(rawUrl)

  if (!targetUrl.value || !isSupportedExternalLinkUrl(targetUrl.value)) {
    targetUrl.value = ''
    uni.showToast({ title: '外链地址无效', icon: 'none' })
  }
}) as any)
</script>

<style scoped>
.webview-page {
  min-height: 100vh;
  background: #f7f8fa;
}

.fallback {
  min-height: 100vh;
  padding: 48rpx;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: stretch;
  gap: 24rpx;
}

.fallback-title {
  font-size: 36rpx;
  color: #1f2329;
  font-weight: 600;
  text-align: center;
}

.fallback-desc {
  font-size: 28rpx;
  color: #646a73;
  line-height: 1.6;
  text-align: center;
}

.fallback-actions {
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.fallback-button {
  width: 100%;
}

.fallback-button-secondary {
  background: #ffffff;
  color: #1f2329;
}
</style>
