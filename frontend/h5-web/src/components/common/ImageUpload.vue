<template>
  <view class="image-upload">
    <!-- Image List -->
    <view class="image-list">
      <view
        v-for="(url, index) in imageList"
        :key="index"
        class="image-item"
      >
        <image :src="url" mode="aspectFill" class="preview-image" @click="previewImage(index)" />
        <view v-if="!disabled" class="delete-btn" @click.stop="removeImage(index)">
          <text class="delete-icon">×</text>
        </view>
      </view>
      
      <!-- Upload Button -->
      <view
        v-if="canUpload && !disabled"
        class="upload-btn"
        @click="chooseImage"
      >
        <view v-if="uploading" class="upload-progress">
          <text class="progress-text">{{ uploadProgress }}%</text>
        </view>
        <view v-else class="upload-placeholder">
          <text class="upload-icon">+</text>
          <text class="upload-text">{{ placeholder }}</text>
        </view>
      </view>
    </view>
    
    <!-- Tip -->
    <view v-if="tip" class="upload-tip">{{ tip }}</view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { chooseAndUploadImage, type UploadProgress } from '@/utils/upload'

const props = withDefaults(defineProps<{
  modelValue?: string | string[]
  multiple?: boolean
  limit?: number
  maxSize?: number
  compress?: boolean
  disabled?: boolean
  placeholder?: string
  tip?: string
}>(), {
  multiple: false,
  limit: 9,
  maxSize: 10,
  compress: true,
  disabled: false,
  placeholder: '上传图片',
  tip: ''
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string | string[]): void
  (e: 'success', url: string): void
  (e: 'error', error: Error): void
  (e: 'remove', url: string): void
}>()

const uploading = ref(false)
const uploadProgress = ref(0)

const imageList = computed(() => {
  if (!props.modelValue) return []
  return Array.isArray(props.modelValue) ? props.modelValue : [props.modelValue]
})

const canUpload = computed(() => {
  if (!props.multiple) return imageList.value.length === 0
  return imageList.value.length < props.limit
})

async function chooseImage() {
  if (uploading.value || props.disabled) return
  
  uploading.value = true
  uploadProgress.value = 0
  
  try {
    const count = props.multiple ? props.limit - imageList.value.length : 1
    
    const results = await chooseAndUploadImage({
      count,
      compress: props.compress,
      maxSize: props.maxSize,
      onProgress: (progress: UploadProgress) => {
        uploadProgress.value = progress.percent
      }
    })
    
    for (const result of results) {
      if (props.multiple) {
        const currentList = Array.isArray(props.modelValue) ? [...props.modelValue] : []
        currentList.push(result.url)
        emit('update:modelValue', currentList)
      } else {
        emit('update:modelValue', result.url)
      }
      emit('success', result.url)
    }
    
    uni.showToast({ title: '上传成功', icon: 'success' })
  } catch (error) {
    emit('error', error as Error)
  } finally {
    uploading.value = false
    uploadProgress.value = 0
  }
}

function removeImage(index: number) {
  const url = imageList.value[index]
  
  if (props.multiple && Array.isArray(props.modelValue)) {
    const newList = [...props.modelValue]
    newList.splice(index, 1)
    emit('update:modelValue', newList.length > 0 ? newList : [])
  } else {
    emit('update:modelValue', '')
  }
  
  emit('remove', url)
}

function previewImage(index: number) {
  uni.previewImage({
    current: index,
    urls: imageList.value
  })
}
</script>

<style scoped>
.image-upload {
  width: 100%;
}

.image-list {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.image-item {
  position: relative;
  width: 160rpx;
  height: 160rpx;
  border-radius: 8rpx;
  overflow: hidden;
}

.preview-image {
  width: 100%;
  height: 100%;
}

.delete-btn {
  position: absolute;
  top: 0;
  right: 0;
  width: 40rpx;
  height: 40rpx;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 0 8rpx 0 8rpx;
}

.delete-icon {
  color: #fff;
  font-size: 28rpx;
  line-height: 1;
}

.upload-btn {
  width: 160rpx;
  height: 160rpx;
  border: 2rpx dashed #dcdfe6;
  border-radius: 8rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #fafafa;
}

.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
}

.upload-icon {
  font-size: 48rpx;
  color: #909399;
  line-height: 1;
}

.upload-text {
  font-size: 22rpx;
  color: #909399;
}

.upload-progress {
  display: flex;
  align-items: center;
  justify-content: center;
}

.progress-text {
  font-size: 24rpx;
  color: #409eff;
}

.upload-tip {
  margin-top: 16rpx;
  font-size: 24rpx;
  color: #909399;
  line-height: 1.5;
}
</style>
