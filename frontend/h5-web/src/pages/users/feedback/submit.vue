<template>
  <view class="feedback-submit">
    <!-- Header -->
    <view class="header">
      <text class="header-title">意见反馈</text>
      <text class="header-desc">您的反馈将帮助我们改进产品</text>
    </view>

    <!-- Feedback Type Selection -->
    <view class="section">
      <view class="section-title">反馈类型 <text class="required">*</text></view>
      <view class="type-list">
        <view
          v-for="item in feedbackTypes"
          :key="item.value"
          :class="['type-item', { active: form.type === item.value }]"
          @click="selectType(item.value)"
        >
          <text class="type-icon">{{ item.icon }}</text>
          <text class="type-label">{{ item.label }}</text>
        </view>
      </view>
    </view>

    <!-- Title Input (Optional) -->
    <view class="section">
      <view class="section-title">标题</view>
      <view class="input-wrapper">
        <input
          v-model="form.title"
          class="title-input"
          type="text"
          placeholder="请输入反馈标题（选填）"
          maxlength="200"
        />
        <text class="char-count">{{ form.title.length }}/200</text>
      </view>
    </view>

    <!-- Content Input -->
    <view class="section">
      <view class="section-title">反馈内容 <text class="required">*</text></view>
      <view class="textarea-wrapper">
        <textarea
          v-model="form.content"
          class="content-textarea"
          placeholder="请详细描述您遇到的问题或建议，以便我们更好地为您服务..."
          maxlength="2000"
          :auto-height="false"
        />
        <text class="char-count">{{ form.content.length }}/2000</text>
      </view>
    </view>

    <!-- Image Upload -->
    <view class="section">
      <view class="section-title">上传图片 <text class="optional">（最多9张）</text></view>
      <view class="image-upload">
        <view
          v-for="(image, index) in form.images"
          :key="index"
          class="image-item"
        >
          <image :src="image" class="preview-image" mode="aspectFill" @click="previewImage(index)" />
          <view class="remove-btn" @click.stop="removeImage(index)">
            <text>✕</text>
          </view>
        </view>
        <view
          v-if="form.images.length < 9"
          class="upload-btn"
          @click="chooseImage"
        >
          <text class="upload-icon">📷</text>
          <text class="upload-text">添加图片</text>
        </view>
      </view>
    </view>

    <!-- Contact Input (Optional) -->
    <view class="section">
      <view class="section-title">联系方式</view>
      <view class="input-wrapper">
        <input
          v-model="form.contact"
          class="contact-input"
          type="text"
          placeholder="请输入手机号或邮箱（选填，方便我们联系您）"
          maxlength="100"
        />
      </view>
    </view>

    <!-- Submit Button -->
    <view class="submit-section">
      <button
        class="submit-btn"
        :class="{ disabled: !canSubmit || submitting }"
        :disabled="!canSubmit || submitting"
        @click="handleSubmit"
      >
        {{ submitting ? '提交中...' : '提交反馈' }}
      </button>
    </view>

    <!-- My Feedback Link -->
    <view class="my-feedback-link" @click="goMyFeedback">
      <text>查看我的反馈记录</text>
      <text class="arrow">›</text>
    </view>

    <!-- Bottom Safe Area -->
    <view class="safe-area-bottom"></view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { submitFeedback, type FeedbackType } from '../../../api/feedback'

// Feedback types
const feedbackTypes = [
  { value: 'suggestion' as FeedbackType, label: '建议', icon: '💡' },
  { value: 'bug' as FeedbackType, label: 'Bug反馈', icon: '🐛' },
  { value: 'complaint' as FeedbackType, label: '投诉', icon: '😤' },
  { value: 'other' as FeedbackType, label: '其他', icon: '📝' }
]

// Form state
const form = ref({
  type: 'suggestion' as FeedbackType,
  title: '',
  content: '',
  images: [] as string[],
  contact: ''
})

const submitting = ref(false)

// Computed
const canSubmit = computed(() => {
  return form.value.type && form.value.content.trim().length > 0
})

// Select feedback type
function selectType(type: FeedbackType) {
  form.value.type = type
}

// Choose image
function chooseImage() {
  const remainCount = 9 - form.value.images.length
  if (remainCount <= 0) {
    uni.showToast({ title: '最多上传9张图片', icon: 'none' })
    return
  }

  uni.chooseImage({
    count: remainCount,
    sizeType: ['compressed'],
    sourceType: ['album', 'camera'],
    success: (res) => {
      // In a real app, you would upload these images to your server
      // For now, we'll use the local paths as placeholders
      uploadImages(Array.isArray(res.tempFilePaths) ? res.tempFilePaths : [res.tempFilePaths])
    }
  })
}

// Upload images to server
async function uploadImages(tempFilePaths: string[]) {
  uni.showLoading({ title: '上传中...' })
  
  try {
    for (const filePath of tempFilePaths) {
      // In production, this should upload to your OSS/server
      // For demo purposes, we'll simulate the upload
      const uploadedUrl = await uploadSingleImage(filePath)
      if (uploadedUrl) {
        form.value.images.push(...(Array.isArray(uploadedUrl) ? uploadedUrl : [uploadedUrl]))
      }
    }
  } catch (error) {
    console.error('Upload failed:', error)
    uni.showToast({ title: '图片上传失败', icon: 'none' })
  } finally {
    uni.hideLoading()
  }
}

// Upload single image
function uploadSingleImage(filePath: string): Promise<string> {
  return new Promise((resolve, reject) => {
    // In production, replace with actual upload logic
    // Example:
    // uni.uploadFile({
    //   url: 'YOUR_UPLOAD_API',
    //   filePath: filePath,
    //   name: 'file',
    //   success: (res) => {
    //     const data = JSON.parse(res.data)
    //     resolve(data.url)
    //   },
    //   fail: reject
    // })
    
    // For demo, just use the local path
    setTimeout(() => {
      resolve(filePath)
    }, 500)
  })
}

// Remove image
function removeImage(index: number) {
  form.value.images.splice(index, 1)
}

// Preview image
function previewImage(index: number) {
  uni.previewImage({
    current: index,
    urls: form.value.images
  })
}

// Submit feedback
async function handleSubmit() {
  if (!canSubmit.value || submitting.value) return

  // Validate content
  if (form.value.content.trim().length < 10) {
    uni.showToast({ title: '反馈内容至少10个字符', icon: 'none' })
    return
  }

  submitting.value = true

  try {
    await submitFeedback({
      type: form.value.type,
      title: form.value.title.trim() || undefined,
      content: form.value.content.trim(),
      images: form.value.images.length > 0 ? form.value.images : undefined,
      contact: form.value.contact.trim() || undefined
    })

    uni.showToast({ title: '提交成功', icon: 'success' })
    
    // Reset form
    form.value = {
      type: 'suggestion',
      title: '',
      content: '',
      images: [],
      contact: ''
    }

    // Navigate to feedback list after delay
    setTimeout(() => {
      uni.navigateTo({
        url: '/pages/users/feedback/list'
      })
    }, 1500)
  } catch (error) {
    console.error('Submit failed:', error)
    uni.showToast({ title: '提交失败，请重试', icon: 'none' })
  } finally {
    submitting.value = false
  }
}

// Go to my feedback list
function goMyFeedback() {
  uni.navigateTo({
    url: '/pages/users/feedback/list'
  })
}
</script>


<style scoped>
.feedback-submit {
  min-height: 100vh;
  background: #f5f5f5;
  padding-bottom: env(safe-area-inset-bottom);
}

/* Header */
.header {
  background: linear-gradient(135deg, #ff6b35 0%, #ff8f5a 100%);
  padding: 40rpx 32rpx;
  color: #fff;
}

.header-title {
  font-size: 36rpx;
  font-weight: 600;
  display: block;
}

.header-desc {
  font-size: 26rpx;
  opacity: 0.9;
  margin-top: 8rpx;
  display: block;
}

/* Section */
.section {
  background: #fff;
  margin-top: 20rpx;
  padding: 24rpx 32rpx;
}

.section-title {
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
  margin-bottom: 20rpx;
}

.required {
  color: #ff4d4f;
  margin-left: 4rpx;
}

.optional {
  color: #999;
  font-size: 24rpx;
  font-weight: normal;
}

/* Type Selection */
.type-list {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
}

.type-item {
  flex: 1;
  min-width: calc(50% - 10rpx);
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24rpx 16rpx;
  background: #f8f8f8;
  border-radius: 12rpx;
  border: 2rpx solid transparent;
  transition: all 0.2s;
}

.type-item.active {
  background: #fff3ef;
  border-color: #ff6b35;
}

.type-icon {
  font-size: 40rpx;
  margin-bottom: 8rpx;
}

.type-label {
  font-size: 26rpx;
  color: #666;
}

.type-item.active .type-label {
  color: #ff6b35;
  font-weight: 500;
}

/* Input Wrapper */
.input-wrapper {
  position: relative;
}

.title-input,
.contact-input {
  width: 100%;
  height: 88rpx;
  background: #f8f8f8;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}

.char-count {
  position: absolute;
  right: 24rpx;
  bottom: 16rpx;
  font-size: 24rpx;
  color: #bbb;
}

/* Textarea */
.textarea-wrapper {
  position: relative;
}

.content-textarea {
  width: 100%;
  height: 240rpx;
  background: #f8f8f8;
  border-radius: 12rpx;
  padding: 24rpx;
  font-size: 28rpx;
  box-sizing: border-box;
  line-height: 1.6;
}

.textarea-wrapper .char-count {
  bottom: 24rpx;
}

/* Image Upload */
.image-upload {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.image-item {
  position: relative;
  width: 200rpx;
  height: 200rpx;
}

.preview-image {
  width: 100%;
  height: 100%;
  border-radius: 12rpx;
}

.remove-btn {
  position: absolute;
  top: -12rpx;
  right: -12rpx;
  width: 40rpx;
  height: 40rpx;
  background: rgba(0, 0, 0, 0.6);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.remove-btn text {
  color: #fff;
  font-size: 24rpx;
}

.upload-btn {
  width: 200rpx;
  height: 200rpx;
  background: #f8f8f8;
  border: 2rpx dashed #ddd;
  border-radius: 12rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.upload-icon {
  font-size: 48rpx;
  margin-bottom: 8rpx;
}

.upload-text {
  font-size: 24rpx;
  color: #999;
}

/* Submit Section */
.submit-section {
  padding: 40rpx 32rpx;
}

.submit-btn {
  width: 100%;
  height: 88rpx;
  background: linear-gradient(135deg, #ff6b35 0%, #ff8f5a 100%);
  color: #fff;
  font-size: 32rpx;
  font-weight: 500;
  border-radius: 44rpx;
  border: none;
  display: flex;
  align-items: center;
  justify-content: center;
}

.submit-btn.disabled {
  background: #ccc;
}

.submit-btn::after {
  border: none;
}

/* My Feedback Link */
.my-feedback-link {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24rpx;
  color: #666;
  font-size: 28rpx;
}

.my-feedback-link .arrow {
  margin-left: 8rpx;
  font-size: 32rpx;
}

/* Safe Area */
.safe-area-bottom {
  height: 40rpx;
}
</style>
