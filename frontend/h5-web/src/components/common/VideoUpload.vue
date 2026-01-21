<template>
  <view class="video-upload">
    <!-- Video Preview -->
    <view v-if="modelValue" class="video-preview">
      <video
        :src="modelValue"
        class="preview-video"
        :controls="true"
        :show-center-play-btn="true"
      />
      <view v-if="!disabled" class="video-actions">
        <view class="action-btn delete" @click="removeVideo">
          <text class="action-icon">×</text>
        </view>
      </view>
    </view>
    
    <!-- Upload Button -->
    <view
      v-else
      class="upload-btn"
      :class="{ 'is-uploading': uploading }"
      @click="chooseVideo"
    >
      <view v-if="uploading" class="upload-progress">
        <view class="progress-circle">
          <text class="progress-text">{{ uploadProgress }}%</text>
        </view>
        <text class="progress-label">上传中...</text>
      </view>
      <view v-else class="upload-placeholder">
        <text class="upload-icon">📹</text>
        <text class="upload-text">{{ placeholder }}</text>
      </view>
    </view>
    
    <!-- Tip -->
    <view v-if="tip" class="upload-tip">{{ tip }}</view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { chooseAndUploadVideo, type UploadProgress } from '@/utils/upload'

const props = withDefaults(defineProps<{
  modelValue?: string
  maxSize?: number
  maxDuration?: number
  disabled?: boolean
  placeholder?: string
  tip?: string
}>(), {
  maxSize: 100,
  maxDuration: 60,
  disabled: false,
  placeholder: '上传视频',
  tip: ''
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'success', url: string): void
  (e: 'error', error: Error): void
  (e: 'remove'): void
  (e: 'progress', progress: number): void
}>()

const uploading = ref(false)
const uploadProgress = ref(0)

async function chooseVideo() {
  if (uploading.value || props.disabled) return
  
  uploading.value = true
  uploadProgress.value = 0
  
  try {
    const result = await chooseAndUploadVideo({
      maxSize: props.maxSize,
      maxDuration: props.maxDuration,
      onProgress: (progress: UploadProgress) => {
        uploadProgress.value = progress.percent
        emit('progress', progress.percent)
      }
    })
    
    emit('update:modelValue', result.url)
    emit('success', result.url)
    uni.showToast({ title: '上传成功', icon: 'success' })
  } catch (error) {
    emit('error', error as Error)
  } finally {
    uploading.value = false
    uploadProgress.value = 0
  }
}

function removeVideo() {
  emit('update:modelValue', '')
  emit('remove')
}
</script>

<style scoped>
.video-upload {
  width: 100%;
}

.video-preview {
  position: relative;
  width: 100%;
  border-radius: 8rpx;
  overflow: hidden;
}

.preview-video {
  width: 100%;
  height: 400rpx;
}

.video-actions {
  position: absolute;
  top: 16rpx;
  right: 16rpx;
}

.action-btn {
  width: 56rpx;
  height: 56rpx;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.action-btn.delete {
  background: rgba(0, 0, 0, 0.5);
}

.action-icon {
  color: #fff;
  font-size: 32rpx;
  line-height: 1;
}

.upload-btn {
  width: 100%;
  height: 300rpx;
  border: 2rpx dashed #dcdfe6;
  border-radius: 8rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: #fafafa;
}

.upload-btn.is-uploading {
  background: #f5f7fa;
}

.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16rpx;
}

.upload-icon {
  font-size: 64rpx;
}

.upload-text {
  font-size: 28rpx;
  color: #909399;
}

.upload-progress {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16rpx;
}

.progress-circle {
  width: 120rpx;
  height: 120rpx;
  border-radius: 50%;
  border: 4rpx solid #409eff;
  display: flex;
  align-items: center;
  justify-content: center;
}

.progress-text {
  font-size: 28rpx;
  color: #409eff;
  font-weight: bold;
}

.progress-label {
  font-size: 24rpx;
  color: #909399;
}

.upload-tip {
  margin-top: 16rpx;
  font-size: 24rpx;
  color: #909399;
  line-height: 1.5;
}
</style>
