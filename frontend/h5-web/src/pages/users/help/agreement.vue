<template>
  <view class="agreement-page">
    <!-- Loading State -->
    <view class="loading-state" v-if="loading">
      <text class="loading-icon">⏳</text>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- Agreement Content -->
    <view class="agreement-container" v-else-if="content">
      <view class="agreement-header">
        <text class="agreement-title">{{ title }}</text>
        <text class="update-time" v-if="updateTime">更新时间：{{ updateTime }}</text>
      </view>
      
      <view class="agreement-body">
        <rich-text :nodes="formattedContent" class="rich-content"></rich-text>
      </view>
    </view>

    <!-- Empty State -->
    <view class="empty-state" v-else>
      <text class="empty-icon">📄</text>
      <text class="empty-text">暂无内容</text>
    </view>

    <!-- Bottom Safe Area -->
    <view class="safe-area-bottom"></view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { getAgreementConfig } from '../../../api/content'
import { formatAgreementRichText } from '../../../utils/richText'

// State
const loading = ref(true)
const agreementType = ref<'user' | 'privacy'>('user')
const userAgreement = ref('')
const privacyPolicy = ref('')
const updateTime = ref('')

// Computed
const title = computed(() => {
  return agreementType.value === 'user' ? '用户服务协议' : '隐私政策'
})

const content = computed(() => {
  return agreementType.value === 'user' ? userAgreement.value : privacyPolicy.value
})
const formattedContent = computed(() => formatAgreementRichText(content.value))

// Load agreement config
async function loadAgreement() {
  loading.value = true
  try {
    const res = await getAgreementConfig()
    if (res) {
      userAgreement.value = res.user_agreement || ''
      privacyPolicy.value = res.privacy_policy || ''
    }
  } catch (error) {
    console.error('Failed to load agreement:', error)
  } finally {
    loading.value = false
  }
}

// Page load
onLoad((options: any) => {
  if (options?.type === 'privacy') {
    agreementType.value = 'privacy'
  } else {
    agreementType.value = 'user'
  }
  
  // Set navigation title
  uni.setNavigationBarTitle({
    title: agreementType.value === 'user' ? '用户服务协议' : '隐私政策'
  })
  
  loadAgreement()
})
</script>

<style scoped>
.agreement-page {
  min-height: 100vh;
  background: #fff;
}

/* Loading State */
.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
}

.loading-icon {
  font-size: 48rpx;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.loading-text {
  font-size: 28rpx;
  color: #999;
  margin-top: 16rpx;
}

/* Agreement Container */
.agreement-container {
  padding: 32rpx 24rpx;
}

/* Agreement Header */
.agreement-header {
  margin-bottom: 32rpx;
  padding-bottom: 24rpx;
  border-bottom: 1rpx solid #f5f5f5;
}

.agreement-title {
  font-size: 36rpx;
  color: #333;
  font-weight: bold;
  display: block;
}

.update-time {
  font-size: 24rpx;
  color: #999;
  margin-top: 12rpx;
  display: block;
}

/* Agreement Body */
.agreement-body {
  padding-bottom: 40rpx;
}

.rich-content {
  font-size: 28rpx;
  color: #333;
  line-height: 1.8;
}

/* Empty State */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
}

.empty-icon {
  font-size: 80rpx;
  margin-bottom: 24rpx;
}

.empty-text {
  font-size: 28rpx;
  color: #999;
}

/* Safe Area */
.safe-area-bottom {
  height: 40rpx;
}
</style>
